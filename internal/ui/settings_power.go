package appui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/i18n"
)

func (a *App) settingsPower() {
	ui.Text(i18n.T("settings.power")).Style(settingsTitle)
	ui.Text(i18n.T("settings.powerHint")).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.Padding(0, 0, 8, 0))
	ui.Row().Style(settingsRowStyle).Children(func() {
		ui.Column().Style(s.Grow(1), s.Gap(2), s.MinWidth(0)).Children(func() {
			ui.Text(i18n.T("settings.powerSaving")).Style(settingsLabel)
			ui.Text(i18n.T("settings.powerSavingHint")).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
		})
		ui.Switch(a.powerSaving, "")
	})
	ui.Watch(func() bool { return a.powerSaving.Get() }, func(v, prev bool) {
		if v != prev {
			a.setPowerSaving(v)
		}
	})
	ui.Row().Style(settingsRowStyle).Children(func() {
		ui.Column().Style(s.Grow(1), s.Gap(2), s.MinWidth(0)).Children(func() {
			ui.Text(i18n.T("settings.reduceAnimations")).Style(settingsLabel)
			ui.Text(i18n.T("settings.reduceAnimationsHint")).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
		})
		ui.Switch(a.reduceAnimations, "")
	})
	ui.Watch(func() bool { return a.reduceAnimations.Get() }, func(v, prev bool) {
		if v != prev {
			a.setReduceAnimations(v)
		}
	})
}
