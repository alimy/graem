package appui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/i18n"
	"github.com/alimy/graem/internal/model"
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
						if item.ShortName != "" {
							linkBtn := a.iconButtonElement(iconLink, 28, func() { a.copyStickerSetLink(item) })
							linkBtn.Label(i18n.T("settings.stickersCopyLink")).Tooltip(i18n.T("settings.stickersCopyLink"))
						}
						if index > 0 {
							ui.Button("↑").Label(i18n.T("settings.stickersMoveUp")).Tooltip(i18n.T("settings.stickersMoveUp")).
								Style(s.Width(28), s.Height(28), s.Padding(0), s.FontSize(13)).
								OnClick(func() { a.moveStickerSet(index, -1) })
						}
						if index < len(sets)-1 {
							ui.Button("↓").Label(i18n.T("settings.stickersMoveDown")).Tooltip(i18n.T("settings.stickersMoveDown")).
								Style(s.Width(28), s.Height(28), s.Padding(0), s.FontSize(13)).
								OnClick(func() { a.moveStickerSet(index, 1) })
						}
						ui.Button(i18n.T("settings.stickersRemove")).Style(s.Height(28)).
							OnClick(func() { a.uninstallStickerSet(item, index) })
					})
				}
			})
		}
	})
}

func (a *App) moveStickerSet(index, delta int) {
	sets := append([]model.StickerSet(nil), a.stickerSets.Peek()...)
	target := index + delta
	if index < 0 || index >= len(sets) || target < 0 || target >= len(sets) {
		return
	}
	old := append([]model.StickerSet(nil), sets...)
	sets[index], sets[target] = sets[target], sets[index]
	a.stickerSets.Set(sets)
	if a.service == nil {
		return
	}
	ids := make([]int64, len(sets))
	for i, set := range sets {
		ids[i] = set.ID
	}
	go func() {
		err := a.service.ReorderStickerSets(ids)
		if err == nil {
			return
		}
		a.postUI(func() {
			a.stickerSets.Set(old)
			a.toast(i18n.T("settings.stickersReorderFailed"))
		})
	}()
}

func (a *App) copyStickerSetLink(set model.StickerSet) {
	if set.ShortName == "" {
		return
	}
	link := "https://t.me/addstickers/" + set.ShortName
	if a.ctx != nil {
		a.ctx.WriteClipboard(link)
	}
	a.toast(i18n.T("settings.stickersLinkCopied"))
}
