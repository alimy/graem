package appui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/i18n"
)

func (a *App) settingsStickers() {
	ui.Text(i18n.T("settings.stickers")).Style(settingsSectionTitle)
	ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Padding(0, 0, 8, 0)).Children(func() {
		ui.Text(i18n.T("settings.stickersHint")).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.Grow(1))
		ui.Button(i18n.T("settings.stickersAdd")).Style(s.Height(30)).OnClick(a.openStickerAdd)
	})
	ui.Dynamic(func() {
		a.stickerSetsLoading.Get()
		a.stickerErr.Get()
		sets := a.stickerSets.Get()
		switch {
		case a.stickerSetsLoading.Get():
			ui.Row().Style(s.Width(s.Fill), s.Height(120), s.Align(s.Center), s.Justify(s.Center), s.Gap(8)).Children(func() {
				ui.Spinner()
				ui.Text(i18n.T("chats.loading")).Style(searchHintText)
			})
		case a.stickerErr.Get() != "":
			ui.Column().Style(s.Width(s.Fill), s.Height(120), s.Align(s.Center), s.Justify(s.Center), s.Gap(8)).Children(func() {
				ui.Text(i18n.T("settings.stickersFailed")).Style(s.FontSize(12), s.TextColor(s.Palette.Danger))
				ui.Text(a.stickerErr.Get()).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.MaxLines(2))
				ui.Button(i18n.T("common.retry")).Style(s.Height(28)).OnClick(func() {
					a.resetStickerSets()
					a.openStickerTab()
				})
			})
		case len(sets) == 0:
			ui.Text(i18n.T("settings.stickersEmpty")).Style(searchHintText)
		default:
			ui.Column().Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
				for i, set := range sets {
					index, item := i, set
					ui.Row().Style(
						s.Width(s.Fill), s.Align(s.Center), s.Gap(10), s.Padding(8, 12), s.Radius(8),
						s.Background(s.Palette.Surface),
					).Children(func() {
						ui.Icon(iconEmoji).Style(s.Width(20), s.Height(20), s.TextColor(s.Palette.TextMuted))
						ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
							ui.Text(item.Title).Style(s.FontSize(13), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text), s.SingleLine(true))
							ui.Text(i18n.Tf("settings.stickersCount", item.Count)).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
						})
						ui.Button(i18n.T("settings.stickersRemove")).Style(s.Height(28)).
							OnClick(func() { a.uninstallStickerSet(item, index) })
					})
				}
			})
		}
	})
}
