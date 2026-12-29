package app

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/audio"
	"github.com/egoist/mygo/ui"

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
	tray          *mygo.Tray
}

func Run() error {
	cfg, paths, err := config.Load()
	if err != nil {
		return err
	}
	log, err := logging.New(cfg, paths)
	if err != nil {
		return err
	}
	defer func() { _ = log.Close() }()

	a := &App{cfg: cfg, paths: paths, log: log, sound: notificationSound()}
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
	a.loadAccounts()
	a.sessionStore = secure.New(a.paths.SessionFile)
	a.sessionLocked = a.sessionStore.Encrypted()
	a.ui = appui.New(a.cfg, a.paths, a, appui.Hooks{
		Notify:       a.notify,
		OpenWindow:   a.openWindowHandle,
		SaveFile:     a.saveFile,
		ResizeMain:   a.resizeMainWindow,
		Badge:        func(n int) { mygo.App.SetBadgeCount(n) },
		ReloadConfig: a.reloadConfig,
		SaveConfig:   a.saveConfig,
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
	return nil
}

func (a *App) saveConfig() error {
	return a.cfg.Save(a.paths)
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
	if a.cfg.NotificationSound && !opts.SoundOff && a.sound != nil {
		a.sound.Play()
	}
	if !mygo.NotificationsSupported() {
		return
	}
	if !opts.ShowPreviews {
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

func (a *App) StartQR() {
	if c := a.tgClient(); c != nil {
		c.StartQR()
	}
}

func (a *App) UsePhone() {
	if c := a.tgClient(); c != nil {
		c.UsePhone()
	}
}

func (a *App) SendCode(phone string) {
	if c := a.tgClient(); c != nil {
		c.SendCode(phone)
	}
}

func (a *App) ResendCode() {
	if c := a.tgClient(); c != nil {
		c.ResendCode()
	}
}

func (a *App) SubmitCode(code string) {
	if c := a.tgClient(); c != nil {
		c.SubmitCode(code)
	}
}

func (a *App) SubmitPassword(password string) {
	if c := a.tgClient(); c != nil {
		c.SubmitPassword(password)
	}
}

func (a *App) SubmitSignUp(first, last string) {
	if c := a.tgClient(); c != nil {
		c.SubmitSignUp(first, last)
	}
}

func (a *App) Logout() {
	if c := a.tgClient(); c != nil {
		c.Logout()
	}
}

func (a *App) LoadDialogs() {
	if c := a.tgClient(); c != nil {
		c.LoadDialogs()
	}
}

func (a *App) DeleteFolder(folderID int) {
	if c := a.tgClient(); c != nil {
		c.DeleteFolder(folderID)
	}
}

func (a *App) RenameFolder(folderID int, title, emoticon string) {
	if c := a.tgClient(); c != nil {
		c.RenameFolder(folderID, title, emoticon)
	}
}

func (a *App) CreateFolder(title, emoticon string, peers []*model.Peer) {
	if c := a.tgClient(); c != nil {
		c.CreateFolder(title, emoticon, peers)
	}
}

func (a *App) ReorderFolders(ids []int) {
	if c := a.tgClient(); c != nil {
		c.ReorderFolders(ids)
	}
}

func (a *App) SetFolderColor(folderID, color int) {
	if c := a.tgClient(); c != nil {
		c.SetFolderColor(folderID, color)
	}
}

func (a *App) LoadFolderDialogs(folderID int) {
	if c := a.tgClient(); c != nil {
		c.LoadFolderDialogs(folderID)
	}
}

func (a *App) LoadHistory(peer *model.Peer, topicID, offsetID, limit int) {
	if c := a.tgClient(); c != nil {
		c.LoadHistory(peer, topicID, offsetID, limit)
	}
}

func (a *App) LoadHistoryAt(peer *model.Peer, topicID, targetID int) {
	if c := a.tgClient(); c != nil {
		c.LoadHistoryAt(peer, topicID, targetID)
	}
}

func (a *App) LoadThemes() {
	if c := a.tgClient(); c != nil {
		c.LoadThemes()
	}
}

func (a *App) OnThemes(themes []model.CloudTheme) {
	a.post(func() {
		a.ui.OnThemes(themes)
	})
}

func (a *App) LoadTopics(peer *model.Peer) {
	if c := a.tgClient(); c != nil {
		c.LoadTopics(peer)
	}
}

func (a *App) CreateTopic(peer *model.Peer, title string) {
	if c := a.tgClient(); c != nil {
		c.CreateTopic(peer, title)
	}
}

func (a *App) SearchMessages(query string, opts model.SearchOptions) {
	if c := a.tgClient(); c != nil {
		c.SearchMessages(query, opts)
	}
}

func (a *App) SearchMessagesMore(query string, opts model.SearchOptions) {
	if c := a.tgClient(); c != nil {
		c.SearchMessagesMore(query, opts)
	}
}

func (a *App) SearchChat(peer *model.Peer, query string, opts model.SearchOptions) {
	if c := a.tgClient(); c != nil {
		c.SearchChat(peer, query, opts)
	}
}

func (a *App) SearchChatMore(peer *model.Peer, query string, opts model.SearchOptions) {
	if c := a.tgClient(); c != nil {
		c.SearchChatMore(peer, query, opts)
	}
}

func (a *App) SendText(peer *model.Peer, text string, replyTo, topicID int) int64 {
	if c := a.tgClient(); c != nil {
		return c.SendText(peer, text, replyTo, topicID)
	}
	return 0
}

func (a *App) SendTextScheduled(peer *model.Peer, text string, when time.Time, replyTo, topicID, repeat int) int64 {
	if c := a.tgClient(); c != nil {
		return c.SendTextScheduled(peer, text, when, replyTo, topicID, repeat)
	}
	return 0
}

func (a *App) ReplaceScheduledMedia(peer *model.Peer, id int, path, caption string, when time.Time, repeat int) {
	if c := a.tgClient(); c != nil {
		c.ReplaceScheduledMedia(peer, id, path, caption, when, repeat)
	}
}

func (a *App) LoadPrivacy() ([]model.PrivacySetting, error) {
	if c := a.tgClient(); c != nil {
		return c.LoadPrivacy()
	}
	return nil, errors.New("telegram client is not ready")
}

func (a *App) SetPrivacy(key, value string, allow, disallow []model.PrivacyUser) error {
	if c := a.tgClient(); c != nil {
		return c.SetPrivacy(key, value, allow, disallow)
	}
	return errors.New("telegram client is not ready")
}

func (a *App) LoadAuthorizations() ([]model.Authorization, error) {
	if c := a.tgClient(); c != nil {
		return c.LoadAuthorizations()
	}
	return nil, errors.New("telegram client is not ready")
}

func (a *App) TerminateAuthorization(hash int64) error {
	if c := a.tgClient(); c != nil {
		return c.TerminateAuthorization(hash)
	}
	return errors.New("telegram client is not ready")
}

func (a *App) TerminateOtherAuthorizations() error {
	if c := a.tgClient(); c != nil {
		return c.TerminateOtherAuthorizations()
	}
	return errors.New("telegram client is not ready")
}

func (a *App) LoadPeerPreview(peer *model.Peer) (*model.PeerPreview, error) {
	if c := a.tgClient(); c != nil {
		return c.LoadPeerPreview(peer)
	}
	return nil, errors.New("telegram client is not ready")
}

func (a *App) LoadStory(peer *model.Peer, storyID int) (*model.Message, error) {
	if c := a.tgClient(); c != nil {
		return c.LoadStory(peer, storyID)
	}
	return nil, errors.New("telegram client is not ready")
}

func (a *App) JoinPeer(peer *model.Peer) error {
	if c := a.tgClient(); c != nil {
		return c.JoinPeer(peer)
	}
	return errors.New("telegram client is not ready")
}

func (a *App) CheckInvite(hash string) (*model.PeerPreview, error) {
	if c := a.tgClient(); c != nil {
		return c.CheckInvite(hash)
	}
	return nil, errors.New("telegram client is not ready")
}

func (a *App) JoinInvite(hash string) (*model.Peer, error) {
	if c := a.tgClient(); c != nil {
		return c.JoinInvite(hash)
	}
	return nil, errors.New("telegram client is not ready")
}

func (a *App) ExportInviteLink(peer *model.Peer) (string, error) {
	if c := a.tgClient(); c != nil {
		return c.ExportInviteLink(peer)
	}
	return "", errors.New("telegram client is not ready")
}

func (a *App) LoadInviteLinks(peer *model.Peer, allAdmins bool) ([]model.ExportedInvite, error) {
	if c := a.tgClient(); c != nil {
		return c.LoadInviteLinks(peer, allAdmins)
	}
	return nil, errors.New("telegram client is not ready")
}

func (a *App) CreateInviteLink(peer *model.Peer, title string, usageLimit int, expireDate time.Time, requestNeeded bool) (model.ExportedInvite, error) {
	if c := a.tgClient(); c != nil {
		return c.CreateInviteLink(peer, title, usageLimit, expireDate, requestNeeded)
	}
	return model.ExportedInvite{}, errors.New("telegram client is not ready")
}

func (a *App) EditInviteLink(peer *model.Peer, link, title string, usageLimit int, revoke bool) (model.ExportedInvite, error) {
	if c := a.tgClient(); c != nil {
		return c.EditInviteLink(peer, link, title, usageLimit, revoke)
	}
	return model.ExportedInvite{}, errors.New("telegram client is not ready")
}

func (a *App) DeleteInviteLink(peer *model.Peer, link string) error {
	if c := a.tgClient(); c != nil {
		return c.DeleteInviteLink(peer, link)
	}
	return errors.New("telegram client is not ready")
}

func (a *App) BlockPeer(peer *model.Peer, blocked bool) {
	if c := a.tgClient(); c != nil {
		c.BlockPeer(peer, blocked)
	}
}

func (a *App) LoadBlockedPeers() {
	if c := a.tgClient(); c != nil {
		c.LoadBlockedPeers()
	}
}

func (a *App) CheckUsername(username string) (bool, error) {
	if c := a.tgClient(); c != nil {
		return c.CheckUsername(username)
	}
	return false, errors.New("telegram client is not ready")
}

func (a *App) LoadTwoStepState() (model.TwoStepState, error) {
	if c := a.tgClient(); c != nil {
		return c.LoadTwoStepState()
	}
	return model.TwoStepState{}, errors.New("telegram client is not ready")
}

func (a *App) UpdateTwoStepPassword(current, next, hint string) error {
	if c := a.tgClient(); c != nil {
		return c.UpdateTwoStepPassword(current, next, hint)
	}
	return errors.New("telegram client is not ready")
}

func (a *App) TranslateMessage(peer *model.Peer, msgID int, toLang string) (string, error) {
	if c := a.tgClient(); c != nil {
		return c.TranslateMessage(peer, msgID, toLang)
	}
	return "", errors.New("telegram client is not ready")
}

func (a *App) EditScheduled(peer *model.Peer, id int, text string, when time.Time, repeat int) {
	if c := a.tgClient(); c != nil {
		c.EditScheduled(peer, id, text, when, repeat)
	}
}

func (a *App) LoadScheduled(peer *model.Peer) {
	if c := a.tgClient(); c != nil {
		c.LoadScheduled(peer)
	}
}

func (a *App) DeleteScheduled(peer *model.Peer, ids []int) {
	if c := a.tgClient(); c != nil {
		c.DeleteScheduled(peer, ids)
	}
}

func (a *App) SendScheduledNow(peer *model.Peer, ids []int) {
	if c := a.tgClient(); c != nil {
		c.SendScheduledNow(peer, ids)
	}
}

func (a *App) SendFile(peer *model.Peer, path, caption string, replyTo, topicID int) {
	if c := a.tgClient(); c != nil {
		c.SendFile(peer, path, caption, replyTo, topicID)
	}
}

func (a *App) SendLocation(peer *model.Peer, lat, lon float64, title, address, caption string, replyTo, topicID int) {
	if c := a.tgClient(); c != nil {
		c.SendLocation(peer, lat, lon, title, address, caption, replyTo, topicID)
	}
}

func (a *App) SendContact(peer, contact *model.Peer, caption string, replyTo, topicID int) {
	if c := a.tgClient(); c != nil {
		c.SendContact(peer, contact, caption, replyTo, topicID)
	}
}

func (a *App) CreatePoll(peer *model.Peer, draft model.PollDraft, replyTo, topicID int) {
	if c := a.tgClient(); c != nil {
		c.CreatePoll(peer, draft, replyTo, topicID)
	}
}

func (a *App) CreateTodo(peer *model.Peer, draft model.TodoDraft, replyTo, topicID int) {
	if c := a.tgClient(); c != nil {
		c.CreateTodo(peer, draft, replyTo, topicID)
	}
}

func (a *App) ToggleTodo(peer *model.Peer, msgID int, ids []int, done bool) {
	if c := a.tgClient(); c != nil {
		c.ToggleTodo(peer, msgID, ids, done)
	}
}

func (a *App) SendReaction(peer *model.Peer, msgID int, emoji string, documentID int64) {
	if c := a.tgClient(); c != nil {
		c.SendReaction(peer, msgID, emoji, documentID)
	}
}

func (a *App) LoadReactionList(peer *model.Peer, msgID int) ([]model.ReactionUser, error) {
	if c := a.tgClient(); c != nil {
		return c.LoadReactionList(peer, msgID)
	}
	return nil, errors.New("telegram client is not ready")
}

func (a *App) LoadCustomEmoji(ids []int64) ([]model.Sticker, error) {
	if c := a.tgClient(); c != nil {
		return c.LoadCustomEmoji(ids)
	}
	return nil, errors.New("telegram client is not ready")
}

func (a *App) EditMessage(peer *model.Peer, id int, text string) {
	if c := a.tgClient(); c != nil {
		c.EditMessage(peer, id, text)
	}
}

func (a *App) UpdateProfile(first, last, bio string) {
	if c := a.tgClient(); c != nil {
		c.UpdateProfile(first, last, bio)
	}
}

func (a *App) UpdateUsername(username string) {
	if c := a.tgClient(); c != nil {
		c.UpdateUsername(username)
	}
}

func (a *App) EditPeerInfo(peer *model.Peer, title, about string) {
	if c := a.tgClient(); c != nil {
		c.EditPeerInfo(peer, title, about)
	}
}

func (a *App) UploadPeerPhoto(peer *model.Peer, path string) {
	if c := a.tgClient(); c != nil {
		c.UploadPeerPhoto(peer, path)
	}
}

func (a *App) ResolveUsername(username string, messageID int) {
	if c := a.tgClient(); c != nil {
		c.ResolveUsername(username, messageID)
	}
}

func (a *App) RefreshMessages(peer *model.Peer, ids []int) {
	if c := a.tgClient(); c != nil {
		c.RefreshMessages(peer, ids)
	}
}

func (a *App) LoadMembers(peer *model.Peer) {
	if c := a.tgClient(); c != nil {
		c.LoadMembers(peer)
	}
}

func (a *App) LoadJoinRequests(peer *model.Peer) {
	if c := a.tgClient(); c != nil {
		c.LoadJoinRequests(peer)
	}
}

func (a *App) ResolveJoinRequest(peer, user *model.Peer, approve bool) {
	if c := a.tgClient(); c != nil {
		c.ResolveJoinRequest(peer, user, approve)
	}
}

func (a *App) RemoveMember(peer, member *model.Peer) {
	if c := a.tgClient(); c != nil {
		c.RemoveMember(peer, member)
	}
}

func (a *App) PromoteMember(peer, member *model.Peer, rights model.AdminRights, rank string) {
	if c := a.tgClient(); c != nil {
		c.PromoteMember(peer, member, rights, rank)
	}
}

func (a *App) DemoteMember(peer, member *model.Peer) {
	if c := a.tgClient(); c != nil {
		c.DemoteMember(peer, member)
	}
}

func (a *App) UploadProfilePhoto(path string) {
	if c := a.tgClient(); c != nil {
		c.UploadProfilePhoto(path)
	}
}

func (a *App) AddContact(phone, first, last string) {
	if c := a.tgClient(); c != nil {
		c.AddContact(phone, first, last)
	}
}

func (a *App) SaveContact(peer *model.Peer, phone, first, last, note string) {
	if c := a.tgClient(); c != nil {
		c.SaveContact(peer, phone, first, last, note)
	}
}

func (a *App) DeleteContact(peer *model.Peer) {
	if c := a.tgClient(); c != nil {
		c.DeleteContact(peer)
	}
}

func (a *App) ForwardMessages(to, from *model.Peer, ids []int) {
	if c := a.tgClient(); c != nil {
		c.ForwardMessages(to, from, ids)
	}
}

func (a *App) DeleteMessages(peer *model.Peer, ids []int) {
	if c := a.tgClient(); c != nil {
		c.DeleteMessages(peer, ids)
	}
}

func (a *App) PinMessage(peer *model.Peer, id int, unpin bool) {
	if c := a.tgClient(); c != nil {
		c.PinMessage(peer, id, unpin)
	}
}

func (a *App) VotePoll(peer *model.Peer, msgID int, options [][]byte) {
	if c := a.tgClient(); c != nil {
		c.VotePoll(peer, msgID, options)
	}
}

func (a *App) ReadReactions(peer *model.Peer, topicID int) {
	if c := a.tgClient(); c != nil {
		c.ReadReactions(peer, topicID)
	}
}

func (a *App) ReadHistory(peer *model.Peer, maxID int) {
	if c := a.tgClient(); c != nil {
		c.ReadHistory(peer, maxID)
	}
}

func (a *App) MarkDialogUnread(peer *model.Peer, unread bool) {
	if c := a.tgClient(); c != nil {
		c.MarkDialogUnread(peer, unread)
	}
}

func (a *App) SetTyping(peer *model.Peer, topicID int) {
	if c := a.tgClient(); c != nil {
		c.SetTyping(peer, topicID)
	}
}

func (a *App) SetNotifySettings(peer *model.Peer, settings model.NotifySettings) {
	if c := a.tgClient(); c != nil {
		c.SetNotifySettings(peer, settings)
	}
}

func (a *App) PinDialog(peer *model.Peer, pinned bool) {
	if c := a.tgClient(); c != nil {
		c.PinDialog(peer, pinned)
	}
}

func (a *App) SetArchived(peer *model.Peer, archived bool) {
	if c := a.tgClient(); c != nil {
		c.SetArchived(peer, archived)
	}
}

func (a *App) DeleteChat(peer *model.Peer, clear bool) {
	if c := a.tgClient(); c != nil {
		c.DeleteChat(peer, clear)
	}
}

func (a *App) ClearHistory(peer *model.Peer) {
	if c := a.tgClient(); c != nil {
		c.ClearHistory(peer)
	}
}

func (a *App) LoadSharedMedia(peer *model.Peer, filter model.SearchFilter, offsetID int) ([]*model.Message, bool, error) {
	if c := a.tgClient(); c != nil {
		return c.LoadSharedMedia(peer, filter, offsetID)
	}
	return nil, true, errors.New("telegram client is not ready")
}

func (a *App) GetFullPeer(peer *model.Peer) {
	if c := a.tgClient(); c != nil {
		c.GetFullPeer(peer)
	}
}

func (a *App) StreamMedia(ctx context.Context, loc model.MediaLocation, offset int64, w io.Writer) error {
	if c := a.tgClient(); c != nil {
		return c.StreamMedia(ctx, loc, offset, w)
	}
	return errors.New("telegram client is not ready")
}

func (a *App) Download(ctx context.Context, loc model.MediaLocation) ([]byte, error) {
	if c := a.tgClient(); c != nil {
		return c.Download(ctx, loc)
	}
	return nil, fmt.Errorf("Telegram is not connected")
}

func (a *App) ExportHistory(peer *model.Peer, since time.Time) ([]*model.Message, []*model.Peer, error) {
	if c := a.tgClient(); c != nil {
		return c.ExportHistory(peer, since)
	}
	return nil, nil, errors.New("telegram client is not ready")
}

func (a *App) InlineQuery(peer *model.Peer, username, query string) (*model.InlineResults, error) {
	if c := a.tgClient(); c != nil {
		return c.InlineQuery(peer, username, query)
	}
	return nil, errors.New("telegram client is not ready")
}

func (a *App) SendInlineResult(peer *model.Peer, queryID int64, resultID string, replyTo, topicID int) int64 {
	if c := a.tgClient(); c != nil {
		return c.SendInlineResult(peer, queryID, resultID, replyTo, topicID)
	}
	return 0
}

func (a *App) LoadStickerSets() ([]model.StickerSet, error) {
	if c := a.tgClient(); c != nil {
		return c.LoadStickerSets()
	}
	return nil, errors.New("telegram client is not ready")
}

func (a *App) LoadStickerSet(set model.StickerSet) ([]model.Sticker, error) {
	if c := a.tgClient(); c != nil {
		return c.LoadStickerSet(set)
	}
	return nil, errors.New("telegram client is not ready")
}

func (a *App) SearchStickers(query string) ([]model.Sticker, error) {
	if c := a.tgClient(); c != nil {
		return c.SearchStickers(query)
	}
	return nil, errors.New("telegram client is not ready")
}

func (a *App) SendSticker(peer *model.Peer, sticker model.Sticker, replyTo, topicID int) int64 {
	if c := a.tgClient(); c != nil {
		return c.SendSticker(peer, sticker, replyTo, topicID)
	}
	return 0
}

func (a *App) LoadSavedGifs() ([]model.Sticker, error) {
	if c := a.tgClient(); c != nil {
		return c.LoadSavedGifs()
	}
	return nil, errors.New("telegram client is not ready")
}

func (a *App) SendGif(peer *model.Peer, gif model.Sticker, replyTo, topicID int) int64 {
	if c := a.tgClient(); c != nil {
		return c.SendGif(peer, gif, replyTo, topicID)
	}
	return 0
}

func (a *App) RemoveSavedGif(gif model.Sticker) error {
	if c := a.tgClient(); c != nil {
		return c.RemoveSavedGif(gif)
	}
	return errors.New("telegram client is not ready")
}

func (a *App) UninstallStickerSet(set model.StickerSet) error {
	if c := a.tgClient(); c != nil {
		return c.UninstallStickerSet(set)
	}
	return errors.New("telegram client is not ready")
}

func (a *App) resizeMainWindow(delta int) {
	if a.win == nil || delta == 0 {
		return
	}
	width, height := a.win.Size()
	width += delta
	if width < theme.MinWidth {
		width = theme.MinWidth
	}
	a.win.SetSize(width, height)
}

func (a *App) saveFile(title, name string) (string, error) {
	return mygo.Dialog.Save(mygo.SaveDialogOptions{
		Parent:      a.win,
		Title:       title,
		DefaultPath: name,
		Filters: []mygo.FileFilter{{
			Name:       "ZIP archive",
			Extensions: []string{"zip"},
		}},
	})
}

func (a *App) DownloadWithProgress(ctx context.Context, loc model.MediaLocation, progress func(done, total int64)) ([]byte, error) {
	if c := a.tgClient(); c != nil {
		return c.DownloadWithProgress(ctx, loc, progress)
	}
	return nil, errors.New("telegram client is not ready")
}

func (a *App) AvatarLocation(peer *model.Peer) (model.MediaLocation, bool) {
	if c := a.tgClient(); c != nil {
		return c.AvatarLocation(peer)
	}
	return model.MediaLocation{}, false
}

func (a *App) TestConnection() {
	if c := a.tgClient(); c != nil {
		c.TestConnection()
	}
}

func (a *App) OnConnectionCheck(latency time.Duration, err error) {
	a.post(func() {
		a.ui.OnConnectionCheck(latency, err)
	})
}

func (a *App) SessionLocked() bool {
	a.sessionMu.Lock()
	defer a.sessionMu.Unlock()
	return a.sessionLocked
}

func (a *App) SessionPasscodeEnabled() bool {
	return a.sessionStore != nil && a.sessionStore.Encrypted()
}

func (a *App) UnlockSession(passcode string) error {
	if a.sessionStore == nil {
		return nil
	}
	if err := a.sessionStore.Unlock(passcode); err != nil {
		return err
	}
	a.sessionMu.Lock()
	a.sessionLocked = false
	a.sessionMu.Unlock()
	if a.cfg.Configured() {
		a.loadCachedAccount()
		a.startTG()
	}
	return nil
}

func (a *App) SetSessionPasscode(current, next string) error {
	if a.sessionStore == nil {
		return errors.New("no session to protect")
	}
	var (
		keyPath  string
		cacheKey []byte
	)
	if dataStore := a.currentStore(); dataStore != nil {
		keyPath = filepath.Join(filepath.Dir(dataStore.Path()), "cache.key")
		cacheKey, _ = secure.ReadCacheKey(keyPath, a.sessionStore.MasterKey())
	}
	if err := a.sessionStore.SetPasscode(current, next); err != nil {
		return err
	}
	if len(cacheKey) == 32 {
		if err := secure.WriteCacheKey(keyPath, cacheKey, a.sessionStore.MasterKey()); err != nil {
			return err
		}
	}
	return nil
}

func (a *App) SetProxyMode(mode string) {
	switch mode {
	case "system", "disabled":
	default:
		return
	}
	a.cfg.ProxyMode = mode
	_ = a.saveConfig()
	go a.restartTG()
}

func (a *App) SetMTProxy(host string, port int, secret string) error {
	proxy, err := graemtg.ParseMTProxy(host, port, secret)
	if err != nil {
		return err
	}
	normalizedHost, normalizedPort, _ := net.SplitHostPort(proxy.Addr)
	parsedPort, _ := strconv.Atoi(normalizedPort)
	old := *a.cfg
	a.cfg.ProxyMode = "mtproxy"
	a.cfg.ProxyMTProtoHost = normalizedHost
	a.cfg.ProxyMTProtoPort = parsedPort
	a.cfg.ProxyMTProtoSecret = strings.TrimSpace(secret)
	if err := a.saveConfig(); err != nil {
		*a.cfg = old
		return err
	}
	go a.restartTG()
	return nil
}

func (a *App) SetPACProxy(source string) error {
	source = strings.TrimSpace(source)
	if err := system.ValidatePACSource(source); err != nil {
		return err
	}
	old := *a.cfg
	a.cfg.ProxyMode = "pac"
	a.cfg.ProxyPACURL = source
	if err := a.saveConfig(); err != nil {
		*a.cfg = old
		return err
	}
	go a.restartTG()
	return nil
}

func (a *App) SetManualProxy(scheme, host string, port int, username, password string) error {
	proxy, err := system.Manual(scheme, host, port, username, password)
	if err != nil {
		return err
	}
	normalizedPort, _ := strconv.Atoi(proxy.URL.Port())
	old := *a.cfg
	a.cfg.ProxyMode = "manual"
	a.cfg.ProxyScheme = proxy.URL.Scheme
	a.cfg.ProxyHost = proxy.URL.Hostname()
	a.cfg.ProxyPort = normalizedPort
	a.cfg.ProxyUsername = username
	a.cfg.ProxyPassword = password
	if err := a.saveConfig(); err != nil {
		*a.cfg = old
		return err
	}
	go a.restartTG()
	return nil
}

func (a *App) ProxyStatus() (string, string, bool) {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.cfg.ProxyMode, a.proxyDetail, a.proxyDetected
}

func (a *App) DetectSystemProxy() (string, bool) {
	ctx, cancel := context.WithTimeout(a.ctx, 4*time.Second)
	defer cancel()
	proxy, err := system.Detect(ctx)
	if err != nil || proxy == nil {
		return "", false
	}
	return proxy.Display(), true
}

func (a *App) IsReady() bool {
	c := a.tgClient()
	return c != nil && c.IsReady()
}

func (a *App) Self() *model.Peer {
	if c := a.tgClient(); c != nil {
		return c.Self()
	}
	return nil
}

func (a *App) OnAuth(state graemtg.AuthState) {
	if a.cachePreview.Load() && state.Step == graemtg.StepWelcome {
		a.cachePreview.Store(false)
		a.closeStore()
		_ = os.Remove(a.paths.AccountFile)
		a.post(func() {
			a.ui.OnLoggedOut()
		})
		return
	}
	a.post(func() {
		a.ui.OnAuth(state)
	})
}

func (a *App) OnQRToken(token graemtg.QRToken) {
	a.post(func() {
		a.ui.OnQRToken(token)
	})
}

func (a *App) OnReady(self *model.Peer) {
	a.log.Zap.Info("Telegram session ready")
	a.cachePreview.Store(false)
	if self != nil {
		a.saveAccount(self)
		a.registerAccount(self)
	}
	var snapshot *store.Snapshot
	if self != nil {
		snapshot = a.openStore(self.ID)
	}
	a.post(func() {
		a.ui.OnReady(self)
		if snapshot != nil {
			a.ui.OnCache(snapshot.Peers, snapshot.Dialogs)
		}
	})
}

func (a *App) OnLoggedOut() {
	a.log.Zap.Info("Telegram session logged out")
	a.cachePreview.Store(false)
	a.closeStore()
	_ = os.Remove(a.paths.AccountFile)
	if a.sessionStore != nil {
		a.sessionStore.Reset()
	} else {
		_ = os.Remove(a.paths.SessionFile)
	}
	a.sessionMu.Lock()
	a.sessionLocked = false
	a.sessionMu.Unlock()
	accounts := a.removeActiveAccount()
	a.post(func() {
		mygo.App.SetBadgeCount(0)
		a.ui.OnLoggedOut()
		a.ui.OnAccountsChanged(accounts)
	})
}

func (a *App) OnContacts(peers []*model.Peer) {
	a.post(func() {
		a.ui.OnContacts(peers)
	})
}

func (a *App) OnPeers(peers []*model.Peer) {
	a.post(func() {
		a.ui.OnPeers(peers)
	})
}

func (a *App) OnDialogs(dialogs []*model.Dialog, peers []*model.Peer) {
	a.post(func() {
		a.ui.OnDialogs(dialogs, peers)
	})
}

func (a *App) OnFolders(folders []model.Folder) {
	a.post(func() {
		a.ui.OnFolders(folders)
	})
}

func (a *App) OnFolderColor(folderID int, color int) {
	a.post(func() {
		a.ui.OnFolderColor(folderID, color)
	})
}

func (a *App) OnFoldersOrder(ids []int) {
	a.post(func() {
		a.ui.OnFoldersOrder(ids)
	})
}

func (a *App) OnFolderRenamed(folderID int, title, emoticon string) {
	a.post(func() {
		a.ui.OnFolderRenamed(folderID, title, emoticon)
	})
}

func (a *App) OnFolderDeleted(folderID int) {
	a.post(func() {
		a.ui.OnFolderDeleted(folderID)
	})
}

func (a *App) OnFolderDialogs(folderID int, dialogs []*model.Dialog, peers []*model.Peer) {
	a.post(func() {
		a.ui.OnFolderDialogs(folderID, dialogs, peers)
	})
}

func (a *App) OnHistory(peer model.PeerKey, topicID int, messages []*model.Message, done bool, older bool) {
	a.post(func() {
		a.ui.OnHistory(peer, topicID, messages, done, older)
	})
}

func (a *App) OnHistoryFailed(peer model.PeerKey, topicID int, older bool) {
	a.post(func() {
		a.ui.OnHistoryFailed(peer, topicID, older)
	})
}

func (a *App) OnHistoryAt(peer model.PeerKey, topicID int, messages []*model.Message, targetID int) {
	a.post(func() {
		a.ui.OnHistoryAt(peer, topicID, messages, targetID)
	})
}

func (a *App) OnTopics(peer model.PeerKey, topics []*model.Topic) {
	a.post(func() {
		a.ui.OnTopics(peer, topics)
	})
}

func (a *App) OnTopicsFailed(peer model.PeerKey) {
	a.post(func() {
		a.ui.OnTopicsFailed(peer)
	})
}

func (a *App) OnTopicCreated(peer model.PeerKey, topic *model.Topic) {
	a.post(func() {
		a.ui.OnTopicCreated(peer, topic)
	})
}

func (a *App) OnSearchResults(query string, opts model.SearchOptions, messages []*model.Message, done bool, more bool) {
	a.post(func() {
		a.ui.OnSearchResults(query, opts, messages, done, more)
	})
}

func (a *App) OnArchived(peer model.PeerKey, archived bool) {
	a.post(func() {
		a.ui.OnArchived(peer, archived)
	})
}

func (a *App) OnMembers(peer model.PeerKey, members []*model.Peer, count int, canManage bool) {
	a.post(func() {
		a.ui.OnMembers(peer, members, count, canManage)
	})
}

func (a *App) OnMemberPromoted(peer, member model.PeerKey, rights model.AdminRights, rank string) {
	a.post(func() {
		a.ui.OnMemberPromoted(peer, member, rights, rank)
	})
}

func (a *App) OnMemberDemoted(peer, member model.PeerKey) {
	a.post(func() {
		a.ui.OnMemberDemoted(peer, member)
	})
}

func (a *App) OnMemberRemoved(peer, member model.PeerKey) {
	a.post(func() {
		a.ui.OnMemberRemoved(peer, member)
	})
}

func (a *App) OnJoinRequests(peer model.PeerKey, requests []model.JoinRequest, count int) {
	a.post(func() {
		a.ui.OnJoinRequests(peer, requests, count)
	})
}

func (a *App) OnJoinRequestResolved(peer, user model.PeerKey, approved bool) {
	a.post(func() {
		a.ui.OnJoinRequestResolved(peer, user, approved)
	})
}

func (a *App) OnLinkResolved(peer *model.Peer, messageID int) {
	a.post(func() {
		a.ui.OnLinkResolved(peer, messageID)
	})
}

func (a *App) OnPeerInfo(peer model.PeerKey, title, about string) {
	a.post(func() {
		a.ui.OnPeerInfo(peer, title, about)
	})
}

func (a *App) OnUsername(username string) {
	a.post(func() {
		a.ui.OnUsername(username)
	})
}

func (a *App) OnContact(peer model.PeerKey, contact bool) {
	a.post(func() {
		a.ui.OnContact(peer, contact)
	})
}

func (a *App) OnContactFailed(err error) {
	a.post(func() {
		a.ui.OnContactFailed(err)
	})
}

func (a *App) OnContactNote(peer model.PeerKey, note string) {
	a.post(func() {
		a.ui.OnContactNote(peer, note)
	})
}

func (a *App) OnPeerBlocked(peer model.PeerKey, blocked bool) {
	a.post(func() {
		a.ui.OnPeerBlocked(peer, blocked)
	})
}

func (a *App) OnScheduledMessages(peer model.PeerKey, messages []*model.Message) {
	a.post(func() {
		a.ui.OnScheduledMessages(peer, messages)
	})
}

func (a *App) OnScheduledRemoved(peer model.PeerKey, ids []int) {
	a.post(func() {
		a.ui.OnScheduledRemoved(peer, ids)
	})
}

func (a *App) OnScheduled(peer model.PeerKey) {
	a.post(func() {
		a.ui.OnScheduled(peer)
	})
}

func (a *App) OnForwarded(peer model.PeerKey) {
	a.post(func() {
		a.ui.OnForwarded(peer)
	})
}

func (a *App) OnSearchFailed(query string, opts model.SearchOptions, err error, more bool) {
	a.post(func() {
		a.ui.OnSearchFailed(query, opts, err, more)
	})
}

func (a *App) OnChatSearchResults(peer model.PeerKey, query string, opts model.SearchOptions, messages []*model.Message, done bool, more bool) {
	a.post(func() {
		a.ui.OnChatSearchResults(peer, query, opts, messages, done, more)
	})
}

func (a *App) OnChatSearchFailed(peer model.PeerKey, query string, opts model.SearchOptions, err error, more bool) {
	a.post(func() {
		a.ui.OnChatSearchFailed(peer, query, opts, err, more)
	})
}

func (a *App) OnNewMessage(msg *model.Message) {
	a.post(func() {
		a.ui.OnNewMessage(msg)
	})
}

func (a *App) OnEditMessage(msg *model.Message) {
	a.post(func() {
		a.ui.OnEditMessage(msg)
	})
}

func (a *App) OnDeleteMessages(peer model.PeerKey, ids []int) {
	a.post(func() {
		a.ui.OnDeleteMessages(peer, ids)
	})
}

func (a *App) OnReadInbox(peer model.PeerKey, maxID, stillUnread int) {
	a.post(func() {
		a.ui.OnReadInbox(peer, maxID, stillUnread)
	})
}

func (a *App) OnReadOutbox(peer model.PeerKey, maxID int) {
	a.post(func() {
		a.ui.OnReadOutbox(peer, maxID)
	})
}

func (a *App) OnTyping(peer, from model.PeerKey, until time.Time, name string) {
	a.post(func() {
		a.ui.OnTyping(peer, from, until, name)
	})
}

func (a *App) OnUserStatus(peer model.PeerKey, online bool, seen time.Time) {
	a.post(func() {
		a.ui.OnUserStatus(peer, online, seen)
	})
}

func (a *App) OnPinnedMessages(peer model.PeerKey, ids []int, pinned bool) {
	a.post(func() {
		a.ui.OnPinnedMessages(peer, ids, pinned)
	})
}

func (a *App) OnDialogPinned(peer model.PeerKey, pinned bool) {
	a.post(func() {
		a.ui.OnDialogPinned(peer, pinned)
	})
}

func (a *App) OnNotifySettings(peer model.PeerKey, settings model.NotifySettings) {
	a.post(func() {
		a.ui.OnNotifySettings(peer, settings)
	})
}

func (a *App) OnChatDeleted(peer model.PeerKey) {
	a.post(func() {
		a.ui.OnChatDeleted(peer)
	})
}

func (a *App) OnPollUpdate(peer model.PeerKey, msgID int, poll *model.Poll) {
	a.post(func() {
		a.ui.OnPollUpdate(peer, msgID, poll)
	})
}

func (a *App) OnMessageID(randomID int64, id int) {
	a.post(func() {
		a.ui.OnMessageID(randomID, id)
	})
}

func (a *App) OnMessageReactions(peer model.PeerKey, msgID int, reactions []model.MessageReaction) {
	a.post(func() {
		a.ui.OnMessageReactions(peer, msgID, reactions)
	})
}

func (a *App) OnSendFailed(randomID int64, err error) {
	a.log.Zap.Warn("send failed", zapErr(err))
	a.post(func() {
		a.ui.OnSendFailed(randomID, err)
	})
}

func (a *App) OnError(err error) {
	if err == nil {
		return
	}
	a.log.Zap.Warn("telegram error", zapErr(err))
	a.post(func() {
		a.ui.OnError(err)
	})
}

func (a *App) openStore(selfID int64) *store.Snapshot {
	a.storeOpenMu.Lock()
	defer a.storeOpenMu.Unlock()
	a.storeMu.Lock()
	if a.dataStore != nil && a.storeUser == selfID {
		a.storeMu.Unlock()
		return nil
	}
	old := a.dataStore
	a.dataStore = nil
	a.storeUser = 0
	a.storeMu.Unlock()
	if old != nil {
		_ = old.Close()
	}
	path := a.storePath(selfID)
	keyPath := filepath.Join(filepath.Dir(path), "cache.key")
	var master []byte
	if a.sessionStore != nil {
		master = a.sessionStore.MasterKey()
	}
	key, keyErr := secure.LoadOrCreateCacheKey(keyPath, master)
	if keyErr != nil {
		a.log.Zap.Warn("load cache key", zapErr(keyErr))
	}
	var dataStore *store.Store
	var err error
	if len(key) > 0 {
		dataStore, err = store.OpenEncrypted(path, key, func(err error) {
			a.log.Zap.Warn("message store", zapErr(err))
		})
	} else {
		dataStore, err = store.Open(path, func(err error) {
			a.log.Zap.Warn("message store", zapErr(err))
		})
	}
	if err != nil {
		a.log.Zap.Warn("open message store", zapErr(err))
		return nil
	}
	ctx, cancel := context.WithTimeout(a.ctx, 5*time.Second)
	snapshot, err := dataStore.LoadSnapshot(ctx)
	cancel()
	if err != nil {
		a.log.Zap.Warn("load message cache", zapErr(err))
	}
	a.storeMu.Lock()
	a.dataStore = dataStore
	a.storeUser = selfID
	a.storeMu.Unlock()
	if err != nil {
		return nil
	}
	return &snapshot
}

func (a *App) storePath(selfID int64) string {
	return filepath.Join(a.paths.DataDir, "accounts", strconv.FormatInt(selfID, 10), "cache.db")
}

func (a *App) saveAccount(self *model.Peer) {
	if self == nil {
		return
	}
	if err := writeAccount(a.paths.AccountFile, accountFromPeer(self)); err != nil {
		a.log.Zap.Warn("save account metadata", zapErr(err))
	}
}

func (a *App) loadCachedAccount() {
	if info, err := os.Stat(a.paths.SessionFile); err != nil || info.Size() == 0 {
		return
	}
	meta, err := readAccount(a.paths.AccountFile)
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			a.log.Zap.Warn("read account metadata", zapErr(err))
		}
		return
	}
	if info, err := os.Stat(a.storePath(meta.UserID)); err != nil || info.Size() == 0 {
		return
	}
	go func() {
		snapshot := a.openStore(meta.UserID)
		if snapshot == nil {
			return
		}
		self := cachedSelf(snapshot.Peers, meta)
		if self == nil {
			return
		}
		a.post(func() {
			if a.ui == nil {
				return
			}
			a.cachePreview.Store(true)
			a.ui.OnCached(self, snapshot.Peers, snapshot.Dialogs)
			if len(snapshot.Folders) > 0 {
				a.ui.OnFolders(snapshot.Folders)
			}
			a.log.Zap.Info("showing cached account",
				zapInt64("user_id", meta.UserID),
				zapInt("dialogs", len(snapshot.Dialogs)),
			)
		})
	}()
}

func cachedSelf(peers []*model.Peer, meta accountMeta) *model.Peer {
	for _, p := range peers {
		if p != nil && (p.IsSelf || (p.Kind == model.PeerUser && p.ID == meta.UserID)) {
			return p
		}
	}
	if meta.UserID <= 0 {
		return nil
	}
	return &model.Peer{
		Key:      model.UserKey(meta.UserID),
		Kind:     model.PeerUser,
		ID:       meta.UserID,
		Title:    meta.Title,
		Username: meta.Username,
		IsSelf:   true,
	}
}

func (a *App) closeStore() {
	a.storeOpenMu.Lock()
	defer a.storeOpenMu.Unlock()
	a.storeMu.Lock()
	dataStore := a.dataStore
	a.dataStore = nil
	a.storeUser = 0
	a.storeMu.Unlock()
	if dataStore != nil {
		_ = dataStore.Close()
	}
}

func (a *App) currentStore() *store.Store {
	a.storeMu.Lock()
	defer a.storeMu.Unlock()
	return a.dataStore
}

func (a *App) PersistPeers(peers []*model.Peer) {
	if s := a.currentStore(); s != nil {
		s.SavePeers(peers)
	}
}

func (a *App) PersistContacts(peers []*model.Peer, replace bool) {
	if s := a.currentStore(); s != nil {
		s.SaveContacts(peers, replace)
	}
}

func (a *App) PersistFolders(folders []model.Folder) {
	if s := a.currentStore(); s != nil {
		s.SaveFolders(folders)
	}
}

func (a *App) PersistNote(peer model.PeerKey, note string) {
	if s := a.currentStore(); s != nil {
		s.SaveContactNote(peer, note)
	}
}

func (a *App) PersistTopics(peer model.PeerKey, topics []model.Topic) {
	if s := a.currentStore(); s != nil {
		s.SaveTopics(peer, topics)
	}
}

func (a *App) CachedTopics(peer model.PeerKey) ([]model.Topic, bool) {
	if s := a.currentStore(); s != nil {
		return s.LoadTopics(peer)
	}
	return nil, false
}

func (a *App) PersistDialogs(dialogs []*model.Dialog) {
	if s := a.currentStore(); s != nil {
		s.SaveDialogs(dialogs)
	}
}

func (a *App) PersistDialog(dialog *model.Dialog) {
	if s := a.currentStore(); s != nil {
		s.SaveDialog(dialog)
	}
}

func (a *App) PersistDraft(peer model.PeerKey, text string, entities []model.Entity, replyTo int) {
	if s := a.currentStore(); s != nil {
		s.SaveDraft(peer, text, entities, replyTo)
	}
}

func (a *App) PersistMessages(peer model.PeerKey, messages []*model.Message) {
	if s := a.currentStore(); s != nil {
		s.SaveMessages(peer, messages)
	}
}

func (a *App) PersistDeleteMessages(peer model.PeerKey, ids []int) {
	if s := a.currentStore(); s != nil {
		s.DeleteMessages(peer, ids)
	}
}

func (a *App) PersistClearHistory(peer model.PeerKey) {
	if s := a.currentStore(); s != nil {
		s.ClearHistory(peer)
	}
}

func (a *App) PersistDeleteChat(peer model.PeerKey) {
	if s := a.currentStore(); s != nil {
		s.DeleteChat(peer)
	}
}

func (a *App) PersistStickerSets(sets []model.StickerSet) {
	if s := a.currentStore(); s != nil {
		s.SaveStickerSets(sets)
	}
}

func (a *App) PersistStickerSet(set model.StickerSet, stickers []model.Sticker) {
	if s := a.currentStore(); s != nil {
		s.SaveStickerSet(set, stickers)
	}
}

func (a *App) CachedStickerSets() ([]model.StickerSet, bool) {
	if s := a.currentStore(); s != nil {
		return s.LoadStickerSets()
	}
	return nil, false
}

func (a *App) CachedStickerSet(setID int64) ([]model.Sticker, bool) {
	if s := a.currentStore(); s != nil {
		return s.LoadStickerSet(setID)
	}
	return nil, false
}

func (a *App) PersistCustomEmoji(docs []model.Sticker) {
	if s := a.currentStore(); s != nil {
		s.SaveCustomEmoji(docs)
	}
}

func (a *App) CachedCustomEmoji(ids []int64) ([]model.Sticker, bool) {
	if s := a.currentStore(); s != nil {
		return s.LoadCustomEmoji(ids)
	}
	return nil, false
}

func (a *App) DatabaseSize() int64 {
	if s := a.currentStore(); s != nil {
		return s.Size()
	}
	return 0
}

func (a *App) CompactDatabase() error {
	s := a.currentStore()
	if s == nil {
		return errors.New("message cache is not ready")
	}
	ctx, cancel := context.WithTimeout(a.ctx, 30*time.Second)
	defer cancel()
	return s.Compact(ctx)
}

func (a *App) CachedMessages(peer model.PeerKey, limit int) ([]*model.Message, bool) {
	s := a.currentStore()
	if s == nil {
		return nil, false
	}
	start := time.Now()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	messages, err := s.LoadMessages(ctx, peer, limit)
	if err != nil {
		a.log.Zap.Warn("load cached messages", zapString("elapsed", time.Since(start).String()), zapErr(err))
		return nil, false
	}
	if elapsed := time.Since(start); elapsed > 500*time.Millisecond {
		a.log.Zap.Debug("load cached messages slow", zapString("elapsed", elapsed.String()), zapInt("messages", len(messages)))
	}
	return messages, true
}
