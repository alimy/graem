package appui

import (
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"net"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	_ "golang.org/x/image/webp"

	"github.com/alimy/graem/internal/config"
	"github.com/alimy/graem/internal/i18n"
	"github.com/alimy/graem/internal/system"
	graemtg "github.com/alimy/graem/internal/tg"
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

func (a *App) proxyDialog() {
	ui.Dialog(a.proxyOpen, func(panel ui.Element) {
		panel.Label(i18n.T("proxy.settings"))
		panel.Style(s.Width(s.Percent(92)), s.MaxWidth(480), s.Height(s.Percent(96)), s.MaxHeight(680), s.Padding(18), s.Gap(8))
		ui.Text(i18n.T("proxy.settings")).Style(
			s.FontSize(20), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text),
		)
		ui.Show(func() bool {
			return a.proxyChoice.Get() == "system" || a.proxyChoice.Get() == "disabled"
		}, func() {
			ui.Text(i18n.T("proxy.about")).Style(
				s.FontSize(13), s.TextColor(s.Palette.TextMuted), s.LineHeight(1.4), s.MaxWidth(430),
			)
		})
		ui.Box().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0), s.Overflow(s.Scroll)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(10)).Children(func() {
				a.proxyOptionRow("disabled", i18n.T("proxy.disable"), i18n.T("proxy.disableHint"))
				a.proxyOptionRow("system", i18n.T("proxy.useSystem"), i18n.T("proxy.useSystemHint"))
				a.proxyOptionRow("manual", i18n.T("proxy.manual"), i18n.T("proxy.manualHint"))
				a.proxyOptionRow("mtproxy", i18n.T("proxy.mtproto"), i18n.T("proxy.mtprotoHint"))
				a.proxyOptionRow("pac", i18n.T("proxy.pac"), i18n.T("proxy.pacHint"))
				ui.Show(func() bool { return a.proxyChoice.Get() == "manual" }, func() {
					a.proxyManualForm()
				}, func() {
					ui.Show(func() bool { return a.proxyChoice.Get() == "pac" }, func() {
						a.proxyPACForm()
					}, func() {
						ui.Show(func() bool { return a.proxyChoice.Get() == "mtproxy" }, func() {
							a.proxyMTProtoForm()
						}, func() {
							a.proxyDetectedBox()
						})
					})
				})
			})
		})
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8), s.PaddingTop(2)).Children(func() {
			ui.Button(i18n.T("proxy.import")).OnClick(a.openProxyImport)
			ui.Box().Style(s.Grow(1))
			ui.Button(i18n.T("proxy.detectAgain")).OnClick(a.refreshProxyInfo)
			ui.Show(func() bool {
				return a.proxyChoice.Get() == "manual" || a.proxyChoice.Get() == "pac" || a.proxyChoice.Get() == "mtproxy"
			}, func() {
				ui.Button(i18n.T("proxy.cancel")).OnClick(a.cancelProxyManual)
				ui.PrimaryButton(i18n.T("proxy.save")).OnClick(a.saveProxyChoice)
			}, func() {
				ui.Button(i18n.T("proxy.close")).OnClick(a.closeProxySettings)
			})
		})
	})
}

func (a *App) openProxyImport() {
	a.proxyImportText.Set("")
	a.proxyImportErr.Set("")
	a.proxyImportOpen.Set(true)
}

func (a *App) closeProxyImport() {
	a.proxyImportOpen.Set(false)
}

func (a *App) proxyImportDialog() {
	ui.Dialog(a.proxyImportOpen, func(panel ui.Element) {
		panel.Label(i18n.T("proxy.importTitle"))
		panel.Style(s.Width(s.Percent(90)), s.MaxWidth(480), s.Padding(18), s.Gap(10))
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Text(i18n.T("proxy.importTitle")).Style(
				s.FontSize(18), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text), s.Grow(1),
			)
			a.iconButton(iconClose, 32, a.closeProxyImport)
		})
		ui.Text(i18n.T("proxy.importHint")).Style(
			s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.MaxLines(3),
		)
		ui.TextInput(a.proxyImportText).
			Placeholder("https://t.me/proxy?server=…&port=…&secret=…").
			OnSubmit(a.applyProxyImport).
			Style(proxyField).
			Label(i18n.T("proxy.importLink"))
		ui.Show(func() bool { return a.proxyImportErr.Get() != "" }, func() {
			ui.Text(func() string { return a.proxyImportErr.Get() }).Style(proxyFormErr)
		})
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Button(i18n.T("proxy.importQR")).OnClick(a.chooseProxyQR)
			ui.Box().Style(s.Grow(1))
			ui.Button(i18n.T("common.cancel")).OnClick(a.closeProxyImport)
			ui.PrimaryButton(i18n.T("proxy.importAction")).OnClick(a.applyProxyImport)
		})
	})
}

func (a *App) chooseProxyQR() {
	ctx := a.ctx
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Title:   i18n.T("proxy.importQR"),
			Filters: []mygo.FileFilter{{Name: i18n.T("proxy.importQR"), MIMETypes: []string{"image/*"}}},
		})
		if err != nil || len(paths) == 0 {
			return
		}
		file, err := os.Open(paths[0])
		if err != nil {
			if ctx != nil {
				ctx.Post(func() { a.proxyImportErr.Set(err.Error()) })
			}
			return
		}
		img, _, decodeErr := image.Decode(file)
		_ = file.Close()
		if decodeErr != nil {
			if ctx != nil {
				ctx.Post(func() { a.proxyImportErr.Set(decodeErr.Error()) })
			}
			return
		}
		payload, err := system.DecodeProxyQR(img)
		if ctx == nil {
			return
		}
		ctx.Post(func() {
			if err != nil {
				a.proxyImportErr.Set(err.Error())
				return
			}
			a.proxyImportText.Set(payload)
			a.proxyImportErr.Set("")
			a.applyProxyImport()
		})
	}()
}

func (a *App) applyProxyImport() {
	link, err := system.ParseProxyLink(a.proxyImportText.Peek())
	if err != nil {
		a.proxyImportErr.Set(err.Error())
		return
	}
	switch link.Kind {
	case "mtproxy":
		if _, err := graemtg.ParseMTProxy(link.Host, link.Port, link.Secret); err != nil {
			a.proxyImportErr.Set(err.Error())
			return
		}
		a.proxyMTHost.Set(link.Host)
		a.proxyMTPort.Set(strconv.Itoa(link.Port))
		a.proxyMTSecret.Set(link.Secret)
		a.proxyChoice.Set("mtproxy")
	case "socks":
		a.proxyScheme.Set(link.Scheme)
		a.proxyHost.Set(link.Host)
		a.proxyPort.Set(strconv.Itoa(link.Port))
		a.proxyUser.Set(link.Username)
		a.proxyPass.Set(link.Password)
		a.proxyChoice.Set("manual")
	default:
		a.proxyImportErr.Set(i18n.T("proxy.importInvalid"))
		return
	}
	a.proxyFormErr.Set("")
	a.proxyImportOpen.Set(false)
	a.toast(i18n.T("proxy.imported"))
}

func (a *App) proxyDetectedBox() {
	ui.Column().Style(s.Width(s.Fill), s.Gap(3)).Children(func() {
		ui.Text(i18n.T("proxy.detected")).Style(
			s.FontSize(12), s.FontWeight(s.Semibold), s.TextColor(s.Palette.TextMuted),
		)
		ui.Text(func() string {
			if a.proxyMode.Get() == "disabled" {
				return i18n.T("proxy.disabledValue")
			}
			detail := a.proxyDetail.Get()
			if a.proxyDetected.Get() && detail != "" {
				return detail
			}
			return i18n.T("proxy.notDetected")
		}).Selectable().Style(
			s.FontSize(13), s.Font("monospace"), s.TextColor(s.Palette.Text),
			s.Background(s.Palette.Surface), s.Padding(8), s.Radius(6),
		)
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(10), s.PaddingTop(6)).Children(func() {
			ui.Button(i18n.T("proxy.test")).OnClick(a.testConnection)
			ui.Show(func() bool { return a.connectionChecking.Get() }, func() {
				ui.Row().Style(s.Align(s.Center), s.Gap(6)).Children(func() {
					ui.Spinner()
					ui.Text(i18n.T("proxy.testing")).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
				})
			}, func() {
				ui.Text(func() string { return a.connectionResult.Get() }).Style(
					s.FontSize(12), s.TextColor(func() s.Color {
						if a.connectionFailed.Get() {
							return s.Palette.Danger
						}
						return s.Palette.TextMuted
					}),
				)
			})
		})
	})
}

func (a *App) testConnection() {
	if !a.service.IsReady() {
		a.connectionFailed.Set(true)
		a.connectionResult.Set(i18n.T("proxy.testNotConnected"))
		return
	}
	a.connectionChecking.Set(true)
	a.connectionFailed.Set(false)
	a.connectionResult.Set("")
	a.service.TestConnection()
}

func (a *App) OnConnectionCheck(latency time.Duration, err error) {
	a.connectionChecking.Set(false)
	if err != nil {
		a.connectionFailed.Set(true)
		a.connectionResult.Set(i18n.Tf("proxy.testFailed", graemtg.FriendlyError(err)))
		return
	}
	a.connectionFailed.Set(false)
	millis := latency.Milliseconds()
	if millis <= 0 {
		millis = 1
	}
	a.connectionResult.Set(i18n.Tf("proxy.testOK", millis))
}

func (a *App) proxyManualForm() {
	ui.Column().Style(
		s.Width(s.Fill), s.Gap(6), s.Padding(8), s.Radius(8),
		s.Background(s.Palette.Surface),
	).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(6), s.Align(s.Center)).Children(func() {
			ui.Text(i18n.T("proxy.type")).Style(proxyFieldLabel)
			a.proxySchemeChip("socks5", "SOCKS5")
			a.proxySchemeChip("http", "HTTP")
			ui.Box().Style(s.Grow(1))
		})
		ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.End)).Children(func() {
			ui.TextInput(a.proxyHost).
				Placeholder(i18n.T("proxy.host")).
				Style(proxyField, s.Grow(1)).
				Label(i18n.T("proxy.host"))
			ui.TextInput(a.proxyPort).
				Placeholder(func() string {
					if a.proxyScheme.Get() == "socks5" {
						return "1080"
					}
					return "80"
				}).
				Style(proxyField, s.Width(78)).
				Label(i18n.T("proxy.port"))
		})
		ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.End)).Children(func() {
			ui.TextInput(a.proxyUser).
				Placeholder(i18n.T("proxy.username")).
				Style(proxyField, s.Grow(1)).
				Label(i18n.T("proxy.username"))
			ui.TextInput(a.proxyPass).
				Password(true).
				Placeholder(i18n.T("proxy.password")).
				Style(proxyField, s.Grow(1)).
				Label(i18n.T("proxy.password"))
		})
		ui.Show(func() bool { return a.proxyFormErr.Get() != "" }, func() {
			ui.Text(func() string { return a.proxyFormErr.Get() }).Style(proxyFormErr)
		})
	})
}

func (a *App) proxyMTProtoForm() {
	ui.Column().Style(
		s.Width(s.Fill), s.Gap(6), s.Padding(8), s.Radius(8),
		s.Background(s.Palette.Surface),
	).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.End)).Children(func() {
			ui.TextInput(a.proxyMTHost).
				Placeholder(i18n.T("proxy.host")).
				Style(proxyField, s.Grow(1)).
				Label(i18n.T("proxy.host"))
			ui.TextInput(a.proxyMTPort).
				Placeholder(i18n.T("proxy.port")).
				Style(proxyField, s.Width(78)).
				Label(i18n.T("proxy.port"))
		})
		ui.TextInput(a.proxyMTSecret).
			Password(true).
			Placeholder(i18n.T("proxy.secret")).
			Style(proxyField).
			Label(i18n.T("proxy.secret"))
		ui.Show(func() bool { return a.proxyFormErr.Get() != "" }, func() {
			ui.Text(func() string { return a.proxyFormErr.Get() }).Style(proxyFormErr)
		})
	})
}

func (a *App) proxyPACForm() {
	ui.Column().Style(
		s.Width(s.Fill), s.Gap(6), s.Padding(8), s.Radius(8),
		s.Background(s.Palette.Surface),
	).Children(func() {
		ui.Text(i18n.T("proxy.pacURL")).Style(proxyFieldLabel)
		ui.TextInput(a.proxyPACURL).
			Placeholder(i18n.T("proxy.pacPlaceholder")).
			Style(proxyField).
			Label(i18n.T("proxy.pacURL"))
		ui.Text(i18n.T("proxy.pacFormHint")).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.MaxLines(3))
		ui.Show(func() bool { return a.proxyFormErr.Get() != "" }, func() {
			ui.Text(func() string { return a.proxyFormErr.Get() }).Style(proxyFormErr)
		})
	})
}

func (a *App) proxySchemeChip(mode, label string) {
	ui.Box().Style(
		proxyChip,
		s.Background(func() s.Color {
			if a.proxyScheme.Get() == mode {
				return s.Palette.Accent
			}
			return s.Palette.Background
		}),
		s.Hover(s.Background(s.Palette.SurfaceHover)),
	).Children(func() {
		ui.Text(label).Style(
			s.FontSize(12), s.FontWeight(s.Semibold),
			s.TextColor(func() s.Color {
				if a.proxyScheme.Get() == mode {
					return s.Palette.AccentText
				}
				return s.Palette.Text
			}),
		)
	}).OnClick(func() {
		a.proxyScheme.Set(mode)
		a.proxyFormErr.Set("")
	})
}

func (a *App) proxyOptionRow(mode, title, hint string) {
	ui.Row().Style(
		s.Width(s.Fill), s.MinHeight(46), s.Padding(5, 10), s.Gap(8),
		s.Direction(s.Horizontal), s.Align(s.Center), s.Radius(8),
		s.Background(func() s.Color {
			if a.proxyChoice.Get() == mode {
				return s.Palette.SurfacePressed
			}
			return s.Palette.Surface
		}),
		s.Hover(s.Background(s.Palette.SurfaceHover)),
		s.Cursor(s.CursorPointer),
	).Children(func() {
		ui.Box().Style(
			s.Width(18), s.Height(18), s.Radius(9),
			s.BorderWidth(1), s.BorderColor(s.Palette.BorderStrong),
			s.Align(s.Center), s.Justify(s.Center),
		).Children(func() {
			ui.Show(func() bool { return a.proxyChoice.Get() == mode }, func() {
				ui.Box().Style(s.Width(10), s.Height(10), s.Radius(5), s.Background(s.Palette.Accent))
			})
		})
		ui.Column().Style(s.Grow(1), s.Gap(1)).Children(func() {
			ui.Text(title).Style(s.FontSize(13), s.FontWeight(s.Medium), s.TextColor(s.Palette.Text))
			ui.Show(func() bool { return a.proxyChoice.Get() == mode }, func() {
				ui.Text(hint).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.MaxLines(1))
			})
		})
	}).OnClick(func() {
		a.selectProxyChoice(mode)
	})
}
