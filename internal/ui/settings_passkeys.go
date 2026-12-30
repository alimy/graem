package appui

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/i18n"
)

func (a *App) settingsPasskeys() {
	ui.Text(i18n.T("settings.passkeys")).Style(settingsTitle)
	ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Padding(0, 0, 8, 0)).Children(func() {
		ui.Text(i18n.T("settings.passkeysHint")).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.Grow(1))
		ui.Button(i18n.T("devices.refresh")).Style(s.Height(30)).OnClick(func() {
			a.twoStepStateReady = false
			a.loadTwoStepState()
		})
	})
	ui.Dynamic(func() {
		a.twoStepLoading.Get()
		a.twoStepErr.Get()
		a.twoStepPasskeys.Get()
		if a.twoStepLoading.Get() {
			ui.Row().Style(s.Width(s.Fill), s.Height(120), s.Align(s.Center), s.Justify(s.Center), s.Gap(8)).Children(func() {
				ui.Spinner()
				ui.Text(i18n.T("chats.loading")).Style(searchHintText)
			})
			return
		}
		if errText := a.twoStepErr.Get(); errText != "" {
			ui.Column().Style(s.Width(s.Fill), s.Height(120), s.Align(s.Center), s.Justify(s.Center), s.Gap(8)).Children(func() {
				ui.Text(i18n.T("twoStep.passkeysFailed")).Style(s.FontSize(12), s.TextColor(s.Palette.Danger))
				ui.Text(errText).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.MaxLines(2))
			})
			return
		}
		passkeys := a.twoStepPasskeys.Get()
		if len(passkeys) == 0 {
			ui.Column().Style(s.Width(s.Fill), s.Height(120), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
				ui.Text(i18n.T("twoStep.noPasskeys")).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
			})
			return
		}
		for _, passkey := range passkeys {
			passkey := passkey
			ui.Row().Style(settingsRowStyle).Children(func() {
				ui.Icon(iconLock).Style(s.Width(20), s.Height(20), s.TextColor(s.Palette.TextMuted))
				ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
					ui.Text(passkey.Name).Style(s.FontSize(14), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text), s.SingleLine(true))
					if !passkey.Date.IsZero() {
						ui.Text(i18n.DateLabel(passkey.Date, time.Now())).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
					}
				})
				ui.Button(i18n.T("twoStep.deletePasskey")).Style(s.Height(28)).
					OnClick(func() { a.deletePasskey(passkey) })
			})
		}
	})
}
