package app

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/config"
	"github.com/alimy/graem/internal/logging"
	"github.com/alimy/graem/internal/model"
	"github.com/alimy/graem/internal/systemproxy"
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
	proxy         *systemproxy.Proxy
	proxyDetail   string
	proxyDetected bool
	tgCancel      context.CancelFunc
	tgDone        chan struct{}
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

	a := &App{cfg: cfg, paths: paths, log: log}
	a.ctx, a.cancel = context.WithCancel(context.Background())
	mygo.App.OnBeforeQuit(func(*mygo.QuitEvent) {
		a.cancel()
	})
	mygo.App.OnDidBecomeActive(a.checkSystemProxy)
	mygo.App.WhenReady(a.start)
	return mygo.App.Run()
}

func (a *App) start() {
	a.ui = appui.New(a.cfg, a.paths, a, appui.Hooks{
		Notify:       a.notify,
		Badge:        func(n int) { mygo.App.SetBadgeCount(n) },
		ReloadConfig: a.reloadConfig,
		SaveConfig:   a.saveConfig,
		IsActive: func() bool {
			return a.win != nil && a.win.IsFocused()
		},
	})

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

	a.log.Zap.Info("Graem started",
		zapString("config", a.paths.ConfigFile),
		zapString("data", a.paths.DataDir),
		zapBool("configured", a.cfg.Configured()),
	)
	if a.cfg.Configured() {
		a.startTG()
	}
}

func (a *App) startTG() {
	a.mu.Lock()
	if a.tg != nil {
		a.mu.Unlock()
		return
	}
	a.mu.Unlock()

	proxy := a.detectProxy()
	clientCtx, cancel := context.WithCancel(a.ctx)
	done := make(chan struct{})

	a.mu.Lock()
	if a.tg != nil {
		a.mu.Unlock()
		cancel()
		return
	}
	a.proxy = proxy
	a.proxyDetected = proxy != nil
	if proxy != nil {
		a.proxyDetail = proxy.Display()
	} else {
		a.proxyDetail = ""
	}
	a.tgCancel = cancel
	a.tgDone = done
	client := graemtg.New(a.cfg, a.paths, a.log, a, proxy)
	a.tg = client
	a.mu.Unlock()

	go func() {
		defer close(done)
		if err := client.Start(clientCtx); err != nil && !errors.Is(err, context.Canceled) {
			a.log.Zap.Error("telegram client stopped", zapErr(err))
			a.post(func() { a.ui.ShowToast(graemtg.FriendlyError(err)) })
		}
	}()
}

func (a *App) detectProxy() *systemproxy.Proxy {
	if a.cfg.ProxyMode == "disabled" {
		return nil
	}
	ctx, cancel := context.WithTimeout(a.ctx, 4*time.Second)
	defer cancel()
	proxy, err := systemproxy.Detect(ctx)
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

func (a *App) stopTG() {
	a.mu.Lock()
	cancel := a.tgCancel
	done := a.tgDone
	a.tg = nil
	a.tgCancel = nil
	a.tgDone = nil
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
		ctx, cancel := context.WithTimeout(a.ctx, 4*time.Second)
		defer cancel()
		detected, err := systemproxy.Detect(ctx)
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

func proxyKey(p *systemproxy.Proxy) string {
	if p == nil || p.URL == nil {
		return ""
	}
	return p.Display() + "|" + p.Source
}

func proxyDisplay(p *systemproxy.Proxy) string {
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
	if a.win == nil {
		return
	}
	a.win.Update(fn)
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

func (a *App) notify(peer *model.Peer, body string) {
	if peer == nil || !a.cfg.Notifications || !mygo.NotificationsSupported() {
		return
	}
	if a.win != nil && a.win.IsFocused() {
		return
	}
	if body == "" {
		body = "New message"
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

func (a *App) LoadHistory(peer *model.Peer, offsetID, limit int) {
	if c := a.tgClient(); c != nil {
		c.LoadHistory(peer, offsetID, limit)
	}
}

func (a *App) SendText(peer *model.Peer, text string, replyTo int) int64 {
	if c := a.tgClient(); c != nil {
		return c.SendText(peer, text, replyTo)
	}
	return 0
}

func (a *App) SendFile(peer *model.Peer, path, caption string, replyTo int) {
	if c := a.tgClient(); c != nil {
		c.SendFile(peer, path, caption, replyTo)
	}
}

func (a *App) EditMessage(peer *model.Peer, id int, text string) {
	if c := a.tgClient(); c != nil {
		c.EditMessage(peer, id, text)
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

func (a *App) ReadHistory(peer *model.Peer, maxID int) {
	if c := a.tgClient(); c != nil {
		c.ReadHistory(peer, maxID)
	}
}

func (a *App) SetTyping(peer *model.Peer) {
	if c := a.tgClient(); c != nil {
		c.SetTyping(peer)
	}
}

func (a *App) SetMuted(peer *model.Peer, muted bool) {
	if c := a.tgClient(); c != nil {
		c.SetMuted(peer, muted)
	}
}

func (a *App) PinDialog(peer *model.Peer, pinned bool) {
	if c := a.tgClient(); c != nil {
		c.PinDialog(peer, pinned)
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

func (a *App) GetFullPeer(peer *model.Peer) {
	if c := a.tgClient(); c != nil {
		c.GetFullPeer(peer)
	}
}

func (a *App) Download(ctx context.Context, loc model.MediaLocation) ([]byte, error) {
	if c := a.tgClient(); c != nil {
		return c.Download(ctx, loc)
	}
	return nil, fmt.Errorf("Telegram is not connected")
}

func (a *App) AvatarLocation(peer *model.Peer) (model.MediaLocation, bool) {
	if c := a.tgClient(); c != nil {
		return c.AvatarLocation(peer)
	}
	return model.MediaLocation{}, false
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

func (a *App) ProxyStatus() (string, string, bool) {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.cfg.ProxyMode, a.proxyDetail, a.proxyDetected
}

func (a *App) DetectSystemProxy() (string, bool) {
	ctx, cancel := context.WithTimeout(a.ctx, 4*time.Second)
	defer cancel()
	proxy, err := systemproxy.Detect(ctx)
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
	a.post(func() {
		a.ui.OnReady(self)
	})
}

func (a *App) OnLoggedOut() {
	a.log.Zap.Info("Telegram session logged out")
	a.post(func() {
		mygo.App.SetBadgeCount(0)
		a.ui.OnLoggedOut()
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

func (a *App) OnHistory(peer model.PeerKey, messages []*model.Message, done bool, older bool) {
	a.post(func() {
		a.ui.OnHistory(peer, messages, done, older)
	})
}

func (a *App) OnHistoryFailed(peer model.PeerKey, older bool) {
	a.post(func() {
		a.ui.OnHistoryFailed(peer, older)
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

func (a *App) OnChatDeleted(peer model.PeerKey) {
	a.post(func() {
		a.ui.OnChatDeleted(peer)
	})
}

func (a *App) OnMessageID(randomID int64, id int) {
	a.post(func() {
		a.ui.OnMessageID(randomID, id)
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
