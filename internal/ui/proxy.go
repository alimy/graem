package appui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/i18n"
)

func (a *App) proxyLabel() string {
	switch a.proxyMode.Get() {
	case "disabled":
		return i18n.T("proxy.disabledValue")
	default:
		detail := a.proxyDetail.Get()
		if a.proxyDetected.Get() && detail != "" {
			return i18n.Tf("proxy.systemValue", detail)
		}
		return i18n.T("proxy.systemNoProxy")
	}
}

func (a *App) openProxySettings() {
	a.proxyOpen.Set(true)
	a.refreshProxyInfo()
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

func (a *App) proxyDialog() {
	ui.Dialog(a.proxyOpen, func(panel ui.Element) {
		panel.Label(i18n.T("proxy.settings"))
		panel.Style(s.Width(s.Percent(92)), s.MaxWidth(460), s.Padding(22), s.Gap(12))
		ui.Text(i18n.T("proxy.settings")).Style(
			s.FontSize(20), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text),
		)
		ui.Text(i18n.T("proxy.about")).Style(
			s.FontSize(13), s.TextColor(s.Palette.TextMuted), s.LineHeight(1.4), s.MaxWidth(410),
		)
		a.proxyOptionRow("disabled", i18n.T("proxy.disable"), i18n.T("proxy.disableHint"))
		a.proxyOptionRow("system", i18n.T("proxy.useSystem"), i18n.T("proxy.useSystemHint"))
		ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(s.Palette.Border), s.MarginY(4))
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
		})
		ui.Row().Style(s.Width(s.Fill), s.Justify(s.End), s.Gap(8), s.PaddingTop(4)).Children(func() {
			ui.Button(i18n.T("proxy.detectAgain")).OnClick(a.refreshProxyInfo)
			ui.PrimaryButton(i18n.T("proxy.close")).OnClick(func() { a.proxyOpen.Set(false) })
		})
	})
}

func (a *App) proxyOptionRow(mode, title, hint string) {
	ui.Row().Style(
		s.Width(s.Fill), s.MinHeight(52), s.Padding(8, 10), s.Gap(10),
		s.Direction(s.Horizontal), s.Align(s.Center), s.Radius(8),
		s.Background(func() s.Color {
			if a.proxyMode.Get() == mode {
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
			ui.Show(func() bool { return a.proxyMode.Get() == mode }, func() {
				ui.Box().Style(s.Width(10), s.Height(10), s.Radius(5), s.Background(s.Palette.Accent))
			})
		})
		ui.Column().Style(s.Grow(1), s.Gap(1)).Children(func() {
			ui.Text(title).Style(s.FontSize(14), s.FontWeight(s.Medium), s.TextColor(s.Palette.Text))
			ui.Text(hint).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.MaxLines(2))
		})
	}).OnClick(func() {
		a.selectProxyMode(mode)
	})
}
