package appui

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/i18n"
)

func normalizeStickerPackName(value string) string {
	value = strings.TrimSpace(value)
	for _, prefix := range []string{"https://t.me/addstickers/", "http://t.me/addstickers/", "t.me/addstickers/", "telegram.me/addstickers/"} {
		if strings.HasPrefix(strings.ToLower(value), prefix) {
			return strings.TrimSpace(value[len(prefix):])
		}
	}
	if strings.HasPrefix(value, "@") {
		return strings.TrimSpace(value[1:])
	}
	return value
}

func (a *App) openStickerAdd() {
	a.stickerAddName.Set("")
	a.stickerAddErr.Set("")
	a.stickerAddBusy.Set(false)
	a.stickerAddOpen.Set(true)
}

func (a *App) closeStickerAdd() {
	if a.stickerAddBusy.Peek() {
		return
	}
	a.stickerAddOpen.Set(false)
}

func (a *App) saveStickerAdd() {
	if a.stickerAddBusy.Peek() || a.service == nil {
		return
	}
	name := normalizeStickerPackName(a.stickerAddName.Peek())
	if name == "" {
		a.stickerAddErr.Set(i18n.T("settings.stickersAddRequired"))
		return
	}
	a.stickerAddBusy.Set(true)
	a.stickerAddErr.Set("")
	go func() {
		err := a.service.InstallStickerPack(name)
		a.postUI(func() {
			a.stickerAddBusy.Set(false)
			if err != nil {
				a.stickerAddErr.Set(err.Error())
				return
			}
			a.stickerAddOpen.Set(false)
			a.toast(i18n.T("settings.stickersAdded"))
			a.resetStickerSets()
			a.openStickerTab()
		})
	}()
}

func (a *App) stickerAddDialog() {
	ui.Dialog(a.stickerAddOpen, func(panel ui.Element) {
		panel.Label(i18n.T("settings.stickersAdd"))
		panel.Style(s.Width(420), s.MaxWidth(s.Percent(92)), s.Padding(18), s.Gap(12))
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Text(i18n.T("settings.stickersAdd")).Style(
				s.FontSize(19), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text), s.Grow(1),
			)
			a.iconButton(iconClose, 32, a.closeStickerAdd)
		})
		ui.Text(i18n.T("settings.stickersAddHint")).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
		ui.TextInput(a.stickerAddName).
			Placeholder("t.me/addstickers/…").
			OnSubmit(a.saveStickerAdd).
			Style(profileField).
			Label(i18n.T("settings.stickersAdd"))
		ui.Show(func() bool { return a.stickerAddErr.Get() != "" }, func() {
			ui.Text(func() string { return a.stickerAddErr.Get() }).Style(profileError)
		})
		ui.Row().Style(s.Width(s.Fill), s.Justify(s.End), s.Gap(8)).Children(func() {
			ui.Button(i18n.T("common.cancel")).OnClick(a.closeStickerAdd)
			ui.PrimaryButton(i18n.T("settings.stickersAdd")).
				Disabled(func() bool { return a.stickerAddBusy.Get() }).
				OnClick(a.saveStickerAdd)
		})
	})
}
