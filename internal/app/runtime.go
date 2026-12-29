package app

import (
	"context"
	"errors"
	"net"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/alimy/graem/internal/model"
	"github.com/alimy/graem/internal/secure"
	"github.com/alimy/graem/internal/system"
	graemtg "github.com/alimy/graem/internal/tg"
	"github.com/alimy/graem/internal/theme"
	"github.com/egoist/mygo"
)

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
