package app

import (
	"context"
	"errors"
	"os"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/alimy/graem/assets"
	"github.com/alimy/graem/internal/config"
	"github.com/alimy/graem/internal/i18n"
	"github.com/alimy/graem/internal/logging"
	"github.com/alimy/graem/internal/model"
	"github.com/alimy/graem/internal/secure"
	"github.com/alimy/graem/internal/store"
	"github.com/alimy/graem/internal/system"
	graemtg "github.com/alimy/graem/internal/tg"
	"github.com/alimy/graem/internal/theme"
	appui "github.com/alimy/graem/internal/ui"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/audio"
	"github.com/egoist/mygo/ui"
)

type App struct {
	cfg   *config.Config
	paths config.Paths
	log   *logging.Logger

	win *mygo.Window
	ui  *appui.App
	tg  *graemtg.Client

	ctx    context.Context
	cancel context.CancelFunc

	mu            sync.Mutex
	restartMu     sync.Mutex
	storeMu       sync.Mutex
	storeOpenMu   sync.Mutex
	dataStore     *store.Store
	storeUser     int64
	cachePreview  atomic.Bool
	uiBeat        atomic.Int64
	proxy         *system.Proxy
	proxyDetail   string
	proxyDetected bool
	tgCancel      context.CancelFunc
	tgDone        chan struct{}
	tgStarting    bool
	tgStartGen    int
	sessionStore  *secure.Store
	sessionMu     sync.Mutex
	sessionLocked bool
	accountsMu    sync.Mutex
	accounts      accountIndex
	sound         *audio.Sound
	soundPath     string
	soundMu       sync.Mutex
	ringtone      *audio.Sound
	ringtonePath  string
	ringPlayer    *audio.Player
	ringMu        sync.Mutex
	tray          *mygo.Tray
}

func Run() error {
	mygo.App.SetName("graem")
	if !mygo.App.RequestSingleInstanceLock() {
		return nil
	}
	cfg, paths, err := config.Load()
	if err != nil {
		return err
	}
	log, err := logging.New(cfg, paths)
	if err != nil {
		return err
	}
	defer func() { _ = log.Close() }()

	a := &App{cfg: cfg, paths: paths, log: log}
	a.soundPath = strings.TrimSpace(cfg.NotificationSoundFile)
	a.sound = notificationSoundFromFile(a.soundPath)
	a.ringtonePath = strings.TrimSpace(cfg.CallRingtoneFile)
	a.ringtone = ringtoneSoundFromFile(a.ringtonePath)
	mygo.App.OnSecondInstance(func(args []string, workingDir string) {
		a.focusMainWindow()
	})
	a.ctx, a.cancel = context.WithCancel(context.Background())
	mygo.App.OnBeforeQuit(func(*mygo.QuitEvent) {
		a.saveActiveSession()
		a.cancel()
	})
	mygo.App.OnDidBecomeActive(a.checkSystemProxy)
	mygo.App.OnDidResignActive(func() {
		if a.ui != nil {
			a.ui.CloseComposerPopovers()
		}
	})
	mygo.App.WhenReady(a.start)
	err = mygo.App.Run()
	a.closeStore()
	return err
}

func (a *App) start() {
	registerFonts()
	a.loadAccounts()
	a.sessionStore = secure.New(a.paths.SessionFile)
	a.sessionLocked = a.sessionStore.Encrypted()
	a.ui = appui.New(a.cfg, a.paths, a, appui.Hooks{
		Notify:        a.notify,
		CallRing:      a.callRing,
		OpenWindow:    a.openWindowHandle,
		OpenWebWindow: a.openWebWindowHandle,
		SaveFile:      a.saveFile,
		ResizeMain:    a.resizeMainWindow,
		Badge:         func(n int) { mygo.App.SetBadgeCount(n) },
		ReloadConfig:  a.reloadConfig,
		SaveConfig:    a.saveConfig,
		IsActive: func() bool {
			return a.win != nil && a.win.IsFocused()
		},
		Heartbeat: a.beatUI,
		Store:     a,
	})

	hasSession := false
	if info, err := os.Stat(a.paths.SessionFile); err == nil && info.Size() > 0 {
		hasSession = true
	}
	a.ui.SetStarting(a.cfg.Configured() && !a.sessionLocked && hasSession)

	a.startUIWatchdog()
	a.win = mygo.NewWindow(mygo.WindowOptions{
		Title:           config.AppDisplay,
		Width:           theme.WindowWidth,
		Height:          theme.WindowHeight,
		MinWidth:        theme.MinWidth,
		MinHeight:       theme.MinHeight,
		StateKey:        "main",
		UseContentSize:  true,
		TitleBarStyle:   mygo.TitleBarHidden,
		TitleBarHeight:  40,
		BackgroundColor: theme.BackgroundColorCSS(a.cfg.Theme),
		Content:         ui.View(a.ui.View),
	})
	if err := a.win.SetIcon(assets.Icon); err != nil {
		a.log.Zap.Debug("set window icon", zapErr(err))
	}

	a.createTray()
	go func() {
		if a.ui != nil {
			a.ui.SetNetworkMetered(mygo.Network.Status().Metered)
		}
	}()
	mygo.Network.OnChanged(func(status mygo.NetworkStatus) {
		a.ui.SetNetworkMetered(status.Metered)
	})
	a.log.Zap.Info("Graem started",
		zapString("config", a.paths.ConfigFile),
		zapString("data", a.paths.DataDir),
		zapBool("configured", a.cfg.Configured()),
	)
	if a.cfg.Configured() && !a.sessionLocked {
		a.loadCachedAccount()
		a.startTG()
	}
}

func (a *App) startTG() {
	a.mu.Lock()
	if a.tg != nil || a.tgStarting {
		a.mu.Unlock()
		return
	}
	a.tgStarting = true
	a.tgStartGen++
	gen := a.tgStartGen
	a.mu.Unlock()
	go func() {
		proxy := a.detectProxy()
		clientCtx, cancel := context.WithCancel(a.ctx)
		done := make(chan struct{})

		a.mu.Lock()
		if a.tg != nil || gen != a.tgStartGen {
			a.tgStarting = false
			a.mu.Unlock()
			cancel()
			return
		}
		mtproxy := a.detectMTProxy()
		a.proxy = proxy
		a.proxyDetected = proxy != nil || mtproxy != nil
		switch {
		case mtproxy != nil:
			a.proxyDetail = mtproxy.Display()
		case proxy != nil:
			a.proxyDetail = proxy.Display()
		default:
			a.proxyDetail = ""
		}
		a.tgCancel = cancel
		a.tgDone = done
		client := graemtg.New(a.cfg, a.paths, a.log, a, proxy, a.sessionStore, mtproxy)
		a.tg = client
		a.tgStarting = false
		a.mu.Unlock()

		go func() {
			defer close(done)
			if err := client.Start(clientCtx); err != nil && !errors.Is(err, context.Canceled) {
				a.log.Zap.Error("telegram client stopped", zapErr(err))
				a.post(func() { a.ui.ShowToast(graemtg.FriendlyError(err)) })
			}
		}()
	}()
}

func (a *App) detectProxy() *system.Proxy {
	switch a.cfg.ProxyMode {
	case "disabled":
		return nil
	case "manual":
		proxy, err := system.Manual(a.cfg.ProxyScheme, a.cfg.ProxyHost, a.cfg.ProxyPort, a.cfg.ProxyUsername, a.cfg.ProxyPassword)
		if err != nil {
			a.log.Zap.Warn("manual proxy is invalid", zapErr(err))
			return nil
		}
		return proxy
	case "mtproxy":
		return nil
	case "pac":
		ctx, cancel := context.WithTimeout(a.ctx, 20*time.Second)
		defer cancel()
		proxy, err := system.PAC(ctx, a.cfg.ProxyPACURL)
		if err != nil {
			a.log.Zap.Warn("PAC proxy is invalid", zapErr(err))
			a.post(func() { a.ui.ShowToast(i18n.T("proxy.pacFailed")) })
			return nil
		}
		return proxy
	}
	ctx, cancel := context.WithTimeout(a.ctx, 10*time.Second)
	defer cancel()
	proxy, err := system.Detect(ctx)
	if err != nil {
		a.log.Zap.Warn("detect system proxy", zapErr(err))
		return nil
	}
	if proxy != nil {
		a.log.Zap.Info("system proxy detected",
			zapString("proxy", proxy.Display()),
			zapString("source", proxy.Source),
		)
	}
	return proxy
}

func (a *App) detectMTProxy() *graemtg.MTProxy {
	if a.cfg.ProxyMode != "mtproxy" {
		return nil
	}
	proxy, err := graemtg.ParseMTProxy(a.cfg.ProxyMTProtoHost, a.cfg.ProxyMTProtoPort, a.cfg.ProxyMTProtoSecret)
	if err != nil {
		a.log.Zap.Warn("MTProto proxy is invalid", zapErr(err))
		return nil
	}
	return proxy
}

func (a *App) stopTG() {
	a.mu.Lock()
	cancel := a.tgCancel
	done := a.tgDone
	a.tg = nil
	a.tgCancel = nil
	a.tgDone = nil
	a.tgStarting = false
	a.tgStartGen++
	a.mu.Unlock()
	if cancel != nil {
		cancel()
	}
	if done != nil {
		select {
		case <-done:
		case <-time.After(3 * time.Second):
		}
	}
}

func (a *App) checkSystemProxy() {
	if a.cfg.ProxyMode != "system" || !a.cfg.Configured() {
		return
	}
	a.mu.Lock()
	client := a.tg
	current := a.proxy
	a.mu.Unlock()
	if client == nil || !client.IsReady() {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(a.ctx, 10*time.Second)
		defer cancel()
		detected, err := system.Detect(ctx)
		if err != nil || a.cfg.ProxyMode != "system" {
			return
		}
		if proxyKey(current) == proxyKey(detected) {
			return
		}
		a.log.Zap.Info("system proxy changed; reconnecting",
			zapString("proxy", proxyDisplay(detected)),
		)
		a.restartTG()
	}()
}

func proxyKey(p *system.Proxy) string {
	if p == nil {
		return ""
	}
	return p.Display() + "|" + p.Source
}

func proxyDisplay(p *system.Proxy) string {
	if p == nil {
		return "direct"
	}
	return p.Display()
}

func (a *App) restartTG() {
	a.restartMu.Lock()
	defer a.restartMu.Unlock()
	a.stopTG()
	if a.cfg.Configured() {
		a.startTG()
	}
}

func (a *App) tgClient() *graemtg.Client {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.tg
}

func (a *App) post(fn func()) {
	if a.win == nil || a.ctx == nil || a.ctx.Err() != nil {
		return
	}
	a.win.Update(fn)
}

func (a *App) beatUI() {
	a.uiBeat.Store(time.Now().UnixNano())
}

func (a *App) startUIWatchdog() {
	a.beatUI()
	go func() {
		ticker := time.NewTicker(2 * time.Second)
		defer ticker.Stop()
		var lastDump time.Time
		for {
			select {
			case <-a.ctx.Done():
				return
			case <-ticker.C:
				last := time.Unix(0, a.uiBeat.Load())
				if time.Since(last) < 4*time.Second {
					continue
				}
				if time.Since(lastDump) < 20*time.Second {
					continue
				}
				lastDump = time.Now()
				buf := make([]byte, 2<<20)
				n := runtime.Stack(buf, true)
				a.log.Zap.Error("ui thread stalled",
					zapString("age", time.Since(last).String()),
					zapString("stacks", string(buf[:n])),
				)
			}
		}
	}()
}

func (a *App) reloadConfig() error {
	cfg, _, err := config.Load()
	if err != nil {
		return err
	}
	oldMode := a.cfg.ProxyMode
	*a.cfg = *cfg
	if a.cfg.Configured() {
		a.mu.Lock()
		running := a.tg != nil
		a.mu.Unlock()
		if running && oldMode != a.cfg.ProxyMode {
			go a.restartTG()
		} else {
			a.startTG()
		}
	}
	a.reloadNotificationSound()
	a.reloadCallRingtone()
	return nil
}

func (a *App) reloadNotificationSound() {
	path := strings.TrimSpace(a.cfg.NotificationSoundFile)
	if path == a.soundPath {
		return
	}
	a.soundPath = path
	go func(p string) {
		sound := notificationSoundFromFile(p)
		a.soundMu.Lock()
		if a.soundPath == p {
			a.sound = sound
		}
		a.soundMu.Unlock()
	}(path)
}

func (a *App) reloadCallRingtone() {
	path := strings.TrimSpace(a.cfg.CallRingtoneFile)
	if path == a.ringtonePath {
		return
	}
	a.ringtonePath = path
	go func(p string) {
		sound := ringtoneSoundFromFile(p)
		a.ringMu.Lock()
		if a.ringtonePath == p {
			a.ringtone = sound
			if a.ringPlayer != nil {
				a.ringPlayer.Close()
				a.ringPlayer = nil
			}
		}
		a.ringMu.Unlock()
	}(path)
}

func (a *App) saveConfig() error {
	err := a.cfg.Save(a.paths)
	a.reloadNotificationSound()
	a.reloadCallRingtone()
	return err
}

func (a *App) showAbout() {
	go func() {
		_, _ = mygo.Dialog.Message(mygo.MessageOptions{
			Type:    mygo.MessageNone,
			Message: "Græm " + config.Version,
			Detail:  "A Telegram desktop client built with Go, MyGo and gotd.\n\nMyGo v1.0.0-beta.13\ngotd/td v0.180.0",
			Buttons: []string{"OK"},
		})
	}()
}

func (a *App) openWebWindowHandle(opts appui.WebWindowSpec) appui.WindowHandle {
	width, height := opts.Width, opts.Height
	if width <= 0 {
		width = 900
	}
	if height <= 0 {
		height = 650
	}
	w := mygo.NewWindow(mygo.WindowOptions{
		Title:           opts.Title,
		URL:             opts.URL,
		Width:           width,
		Height:          height,
		MinWidth:        480,
		MinHeight:       360,
		UseContentSize:  true,
		Parent:          a.win,
		Page:            mygo.PageOptions{Untrusted: true},
		BackgroundColor: theme.BackgroundColorCSS(a.cfg.Theme),
	})
	if opts.OnClosed != nil {
		w.OnClosed(opts.OnClosed)
	}
	return w
}

func (a *App) openWindowHandle(opts appui.WindowSpec, view func()) appui.WindowHandle {
	width, height := opts.Width, opts.Height
	if width <= 0 {
		width = 960
	}
	if height <= 0 {
		height = 640
	}
	w := mygo.NewWindow(mygo.WindowOptions{
		Title:             opts.Title,
		Width:             width,
		Height:            height,
		MinWidth:          480,
		MinHeight:         360,
		UseContentSize:    true,
		Parent:            a.win,
		Modal:             opts.Modal,
		TitleBarStyle:     mygo.TitleBarHidden,
		HideWindowButtons: true,
		BackgroundColor:   theme.BackgroundColorCSS(a.cfg.Theme),
		Content:           ui.View(view),
	})
	if opts.OnClosed != nil {
		w.OnClosed(opts.OnClosed)
	}
	return w
}

func (a *App) notify(peer *model.Peer, body string, opts appui.NotifyOptions) {
	if peer == nil || !a.cfg.Notifications {
		return
	}
	if a.win != nil && a.win.IsFocused() {
		return
	}
	if a.cfg.NotificationSound && !a.cfg.PowerSaving && !opts.SoundOff {
		a.soundMu.Lock()
		sound := a.sound
		a.soundMu.Unlock()
		if sound != nil {
			sound.Play()
		}
	}
	if !mygo.NotificationsSupported() {
		return
	}
	if !opts.ShowPreviews || !a.cfg.NotificationPreviews {
		body = ""
	}
	if body == "" {
		body = i18n.T("chat.notifications.newMessage")
	}
	id := "graem:" + string(peer.Key)
	n := mygo.NewNotification(mygo.NotificationOptions{
		ID:    id,
		Group: string(peer.Key),
		Title: peer.DisplayName(),
		Body:  body,
	})
	n.OnClick(func() {
		n.Close()
		a.post(func() {
			if a.win != nil {
				a.win.Show()
				a.win.Focus()
			}
			a.ui.OpenChatKey(peer.Key)
		})
	})
	if err := n.Show(); err != nil {
		a.log.Zap.Debug("show notification", zapErr(err))
	}
}

func (a *App) focusMainWindow() {
	if a.win == nil {
		return
	}
	a.win.Show()
	a.win.Focus()
	mygo.App.Focus()
}
