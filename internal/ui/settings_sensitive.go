package appui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/i18n"
)

func (a *App) ensureContentSettingsLoaded() {
	if a.sensitiveLoaded || a.sensitiveLoading.Peek() {
		return
	}
	a.loadContentSettings()
}

func (a *App) loadContentSettings() {
	if a.service == nil {
		return
	}
	a.sensitiveLoading.Set(true)
	a.sensitiveErr.Set("")
	go func() {
		settings, err := a.service.LoadContentSettings()
		a.postUI(func() {
			a.sensitiveLoading.Set(false)
			if err != nil {
				a.sensitiveErr.Set(err.Error())
				return
			}
			a.sensitiveLoaded = true
			a.sensitiveCurrent = settings.SensitiveEnabled
			a.sensitiveApplying = true
			a.sensitiveCanChange.Set(settings.SensitiveCanChange)
			a.sensitiveContent.Set(settings.SensitiveEnabled)
			a.sensitiveApplying = false
		})
	}()
}

func (a *App) retryContentSettings() {
	a.sensitiveLoaded = false
	a.loadContentSettings()
}

func (a *App) setSensitiveContent(on bool) {
	if a.sensitiveApplying || !a.sensitiveCanChange.Peek() || on == a.sensitiveCurrent {
		return
	}
	old := a.sensitiveCurrent
	a.sensitiveCurrent = on
	if a.service == nil {
		return
	}
	go func() {
		err := a.service.SetContentSettings(on)
		a.postUI(func() {
			if err == nil {
				return
			}
			if a.sensitiveCurrent == on {
				a.sensitiveCurrent = old
				a.sensitiveApplying = true
				a.sensitiveContent.Set(old)
				a.sensitiveApplying = false
			}
			a.toast(i18n.T("settings.sensitiveFailed"))
		})
	}()
}

func (a *App) sensitiveContentSection() {
	ui.Text(i18n.T("settings.sensitive")).Style(settingsSectionTitle)
	ui.Dynamic(func() {
		a.sensitiveLoading.Get()
		a.sensitiveErr.Get()
		a.sensitiveContent.Get()
		a.sensitiveCanChange.Get()
		if a.sensitiveLoading.Peek() {
			ui.Row().Style(s.Width(s.Fill), s.Height(64), s.Align(s.Center), s.Justify(s.Center), s.Gap(8)).Children(func() {
				ui.Spinner()
				ui.Text(i18n.T("chats.loading")).Style(searchHintText)
			})
			return
		}
		if errText := a.sensitiveErr.Get(); errText != "" {
			ui.Row().Style(s.Width(s.Fill), s.Padding(8, 12), s.Align(s.Center), s.Gap(8)).Children(func() {
				ui.Text(i18n.T("settings.sensitiveFailed")).Style(s.FontSize(12), s.TextColor(s.Palette.Danger), s.Grow(1))
				ui.Button(i18n.T("common.retry")).Style(s.Height(28)).OnClick(a.retryContentSettings)
			})
			return
		}
		ui.Row().Style(settingsRowStyle).Children(func() {
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
				ui.Text(i18n.T("settings.sensitiveToggle")).Style(settingsLabel)
				ui.Text(i18n.T("settings.sensitiveHint")).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
			})
			ui.Switch(a.sensitiveContent, "").Disabled(func() bool { return !a.sensitiveCanChange.Get() })
		})
	})
}
