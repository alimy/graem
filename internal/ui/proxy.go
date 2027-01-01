package appui

import (
	"fmt"
	"net"
	"strconv"
	"strings"

	"github.com/alimy/graem/internal/config"
	"github.com/alimy/graem/internal/i18n"
	s "github.com/egoist/mygo/style"
)

var (
	proxyField = s.Of(
		s.Width(s.Fill), s.Height(34), s.PaddingX(10), s.FontSize(13), s.Radius(6),
		s.Background(s.Palette.Background),
		s.BorderWidth(1), s.BorderColor(s.Palette.Border),
	)
	proxyFieldLabel = s.Of(s.FontSize(11), s.FontWeight(s.Semibold), s.TextColor(s.Palette.TextMuted))
	proxyFormErr    = s.Of(s.FontSize(12), s.TextColor(s.Palette.Danger))
	proxyChip       = s.Of(
		s.Height(30), s.PaddingX(14), s.Radius(15),
		s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer),
	)
)

func (a *App) proxyLabel() string {
	switch a.proxyMode.Get() {
	case "disabled":
		return i18n.T("proxy.disabledValue")
	case "manual":
		detail := manualProxyDisplay(a.cfg)
		if detail == "" {
			return i18n.T("proxy.manualNoProxy")
		}
		return i18n.Tf("proxy.manualValue", detail)
	case "pac":
		detail := strings.TrimSpace(a.cfg.ProxyPACURL)
		if detail == "" {
			return i18n.T("proxy.pacNoSource")
		}
		return i18n.Tf("proxy.pacValue", detail)
	case "mtproxy":
		host := strings.TrimSpace(a.cfg.ProxyMTProtoHost)
		if host == "" {
			return i18n.T("proxy.mtprotoNoSource")
		}
		port := a.cfg.ProxyMTProtoPort
		if port == 0 {
			port = 443
		}
		return i18n.Tf("proxy.mtprotoValue", net.JoinHostPort(host, strconv.Itoa(port)))
	default:
		detail := a.proxyDetail.Get()
		if a.proxyDetected.Get() && detail != "" {
			return i18n.Tf("proxy.systemValue", detail)
		}
		return i18n.T("proxy.systemNoProxy")
	}
}

func proxySchemeValue(scheme string) string {
	if scheme == "" {
		return "socks5"
	}
	return scheme
}

func proxyPortText(port int) string {
	if port > 0 {
		return strconv.Itoa(port)
	}
	return ""
}

func manualProxyDisplay(cfg *config.Config) string {
	if cfg == nil || strings.TrimSpace(cfg.ProxyHost) == "" {
		return ""
	}
	scheme := cfg.ProxyScheme
	if scheme == "" {
		scheme = "socks5"
	}
	port := cfg.ProxyPort
	if port == 0 {
		if scheme == "socks5" {
			port = 1080
		} else {
			port = 80
		}
	}
	return fmt.Sprintf("%s://%s:%d", scheme, cfg.ProxyHost, port)
}

func (a *App) openProxySettings() {
	if a.hooks.OpenWindow != nil {
		a.settingsPage.Set("advanced")
		a.openSettings()
	}
	a.proxyOpen.Set(true)
	a.proxyChoice.Set(a.proxyMode.Peek())
	a.proxyFormErr.Set("")
	a.loadProxyForm()
	a.refreshProxyInfo()
}

func (a *App) closeProxySettings() {
	a.proxyImportOpen.Set(false)
	a.proxyChoice.Set(a.proxyMode.Peek())
	a.proxyFormErr.Set("")
	a.proxyOpen.Set(false)
}

func (a *App) cancelProxyManual() {
	a.proxyChoice.Set(a.proxyMode.Peek())
	a.loadProxyForm()
	a.proxyFormErr.Set("")
	a.proxyOpen.Set(false)
}

func (a *App) loadProxyForm() {
	scheme := a.cfg.ProxyScheme
	if scheme == "" {
		scheme = "socks5"
	}
	a.proxyScheme.Set(scheme)
	a.proxyHost.Set(a.cfg.ProxyHost)
	port := ""
	if a.cfg.ProxyPort > 0 {
		port = strconv.Itoa(a.cfg.ProxyPort)
	}
	a.proxyPort.Set(port)
	a.proxyUser.Set(a.cfg.ProxyUsername)
	a.proxyPass.Set(a.cfg.ProxyPassword)
	a.proxyPACURL.Set(a.cfg.ProxyPACURL)
	a.proxyMTHost.Set(a.cfg.ProxyMTProtoHost)
	port = ""
	if a.cfg.ProxyMTProtoPort > 0 {
		port = strconv.Itoa(a.cfg.ProxyMTProtoPort)
	}
	a.proxyMTPort.Set(port)
	a.proxyMTSecret.Set(a.cfg.ProxyMTProtoSecret)
}

func (a *App) refreshProxyInfo() {
	service := a.service
	ctx := a.ctx
	go func() {
		detail, detected := service.DetectSystemProxy()
		if ctx == nil {
			return
		}
		ctx.Post(func() {
			a.proxyDetail.Set(detail)
			a.proxyDetected.Set(detected)
		})
	}()
}

func (a *App) selectProxyChoice(mode string) {
	a.proxyFormErr.Set("")
	if mode == "manual" || mode == "pac" || mode == "mtproxy" {
		a.proxyChoice.Set(mode)
		return
	}
	a.proxyChoice.Set(mode)
	a.selectProxyMode(mode)
}

func (a *App) selectProxyMode(mode string) {
	if a.proxyMode.Peek() == mode {
		return
	}
	a.proxyMode.Set(mode)
	a.service.SetProxyMode(mode)
	if mode == "system" {
		a.toast(i18n.T("proxy.reconnectingSystem"))
	} else {
		a.toast(i18n.T("proxy.reconnectingDirect"))
	}
	a.refreshProxyInfo()
}

func (a *App) saveProxyChoice() {
	switch a.proxyChoice.Peek() {
	case "pac":
		a.savePACProxy()
	case "mtproxy":
		a.saveMTProxy()
	default:
		a.saveManualProxy()
	}
}

func (a *App) saveMTProxy() {
	if a.proxyChoice.Peek() != "mtproxy" {
		return
	}
	host := strings.TrimSpace(a.proxyMTHost.Peek())
	secret := strings.TrimSpace(a.proxyMTSecret.Peek())
	if host == "" {
		a.proxyFormErr.Set(i18n.T("proxy.hostRequired"))
		return
	}
	if secret == "" {
		a.proxyFormErr.Set(i18n.T("proxy.secretRequired"))
		return
	}
	port := 443
	if raw := strings.TrimSpace(a.proxyMTPort.Peek()); raw != "" {
		value, err := strconv.Atoi(raw)
		if err != nil || value < 1 || value > 65535 {
			a.proxyFormErr.Set(i18n.T("proxy.invalidPort"))
			return
		}
		port = value
	}
	if err := a.service.SetMTProxy(host, port, secret); err != nil {
		a.proxyFormErr.Set(err.Error())
		return
	}
	a.proxyFormErr.Set("")
	a.proxyMode.Set("mtproxy")
	a.proxyChoice.Set("mtproxy")
	a.proxyDetail.Set(i18n.Tf("proxy.mtprotoValue", net.JoinHostPort(host, strconv.Itoa(port))))
	a.proxyDetected.Set(true)
	a.proxyOpen.Set(false)
	a.toast(i18n.T("proxy.reconnectingMTProto"))
}

func (a *App) savePACProxy() {
	if a.proxyChoice.Peek() != "pac" {
		return
	}
	source := strings.TrimSpace(a.proxyPACURL.Peek())
	if source == "" {
		a.proxyFormErr.Set(i18n.T("proxy.pacRequired"))
		return
	}
	if err := a.service.SetPACProxy(source); err != nil {
		a.proxyFormErr.Set(err.Error())
		return
	}
	a.proxyFormErr.Set("")
	a.proxyMode.Set("pac")
	a.proxyChoice.Set("pac")
	a.proxyDetail.Set(i18n.Tf("proxy.pacValue", source))
	a.proxyDetected.Set(true)
	a.proxyOpen.Set(false)
	a.toast(i18n.T("proxy.reconnectingPAC"))
}

func (a *App) saveManualProxy() {
	if a.proxyChoice.Peek() != "manual" {
		return
	}
	scheme := a.proxyScheme.Peek()
	host := strings.TrimSpace(a.proxyHost.Peek())
	if host == "" {
		a.proxyFormErr.Set(i18n.T("proxy.hostRequired"))
		return
	}
	port := 0
	if raw := strings.TrimSpace(a.proxyPort.Peek()); raw != "" {
		value, err := strconv.Atoi(raw)
		if err != nil || value < 1 || value > 65535 {
			a.proxyFormErr.Set(i18n.T("proxy.invalidPort"))
			return
		}
		port = value
	}
	username := strings.TrimSpace(a.proxyUser.Peek())
	password := a.proxyPass.Peek()
	if err := a.service.SetManualProxy(scheme, host, port, username, password); err != nil {
		a.proxyFormErr.Set(err.Error())
		return
	}
	a.proxyFormErr.Set("")
	a.proxyMode.Set("manual")
	a.proxyChoice.Set("manual")
	a.proxyDetail.Set(manualProxyDisplay(a.cfg))
	a.proxyOpen.Set(false)
	a.toast(i18n.T("proxy.reconnectingManual"))
}
