package appui

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/i18n"
	"github.com/alimy/graem/internal/model"
)

func (a *App) openStickerTab() {
	a.emojiTab.Set("stickers")
	if len(a.stickerSets.Peek()) == 0 && !a.stickerSetsLoading.Peek() && a.stickerErr.Peek() == "" {
		a.loadStickerSets()
	}
}

func (a *App) loadStickerSets() {
	a.stickerSetsLoading.Set(true)
	a.stickerErr.Set("")
	go func() {
		sets, err := a.service.LoadStickerSets()
		post := func(fn func()) {
			if a.ctx != nil {
				a.ctx.Post(fn)
				return
			}
			fn()
		}
		post(func() {
			a.stickerSetsLoading.Set(false)
			if err != nil {
				a.stickerErr.Set(err.Error())
				return
			}
			a.stickerSets.Set(sets)
			if len(sets) > 0 {
				a.stickerSetIndex.Set(0)
				a.loadStickers(sets[0])
			}
		})
	}()
}

func (a *App) loadStickers(set model.StickerSet) {
	if stickers, ok := a.stickerCache[set.ID]; ok {
		a.stickers.Set(stickers)
		a.stickersLoading.Set(false)
		return
	}
	a.stickers.Set(nil)
	a.stickersLoading.Set(true)
	a.stickerErr.Set("")
	go func() {
		stickers, err := a.service.LoadStickerSet(set)
		post := func(fn func()) {
			if a.ctx != nil {
				a.ctx.Post(fn)
				return
			}
			fn()
		}
		post(func() {
			if a.stickerSetIndex.Peek() < 0 || a.stickerSetIndex.Peek() >= len(a.stickerSets.Peek()) ||
				a.stickerSets.Peek()[a.stickerSetIndex.Peek()].ID != set.ID {
				return
			}
			a.stickersLoading.Set(false)
			if err != nil {
				a.stickerErr.Set(err.Error())
				return
			}
			a.stickerCache[set.ID] = stickers
			a.stickers.Set(stickers)
		})
	}()
}

func (a *App) selectStickerSet(index int) {
	sets := a.stickerSets.Peek()
	if index < 0 || index >= len(sets) {
		return
	}
	a.stickerSetIndex.Set(index)
	a.loadStickers(sets[index])
}

func (a *App) sendSticker(sticker model.Sticker) {
	peer := a.selectedPeer()
	if peer == nil || sticker.DocumentID == 0 {
		return
	}
	reply := 0
	if m := a.replyTo.Peek(); m != nil {
		reply = m.ID
	}
	a.service.SendSticker(peer, sticker, reply, a.topicIDFor(peer))
	a.emojiOpen.Set(false)
	a.replyTo.Set(nil)
	a.focusComposer()
}

func (a *App) stickerPanel() {
	ui.Dynamic(func() {
		if a.stickerSetsLoading.Get() {
			ui.Row().Style(s.Width(s.Fill), s.Height(260), s.Align(s.Center), s.Justify(s.Center), s.Gap(8)).Children(func() {
				ui.Spinner()
				ui.Text(i18n.T("stickers.loading")).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
			})
			return
		}
		if errText := a.stickerErr.Get(); errText != "" {
			ui.Column().Style(s.Width(s.Fill), s.Height(260), s.Align(s.Center), s.Justify(s.Center), s.Gap(8)).Children(func() {
				ui.Text(i18n.T("stickers.error")).Style(s.FontSize(12), s.TextColor(s.Palette.Danger))
				ui.Text(errText).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.MaxLines(2), s.MaxWidth(260))
				ui.Button(i18n.T("common.retry")).Style(s.Height(28)).OnClick(func() {
					a.stickerCache = map[int64][]model.Sticker{}
					a.loadStickerSets()
				})
			})
			return
		}
		sets := a.stickerSets.Get()
		if len(sets) == 0 {
			ui.Column().Style(s.Width(s.Fill), s.Height(260), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
				ui.Text(i18n.T("stickers.empty")).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
			})
			return
		}
		a.stickerSetBar(sets)
		ui.Box().Style(s.Width(s.Fill), s.Height(250)).Children(func() {
			if a.stickersLoading.Get() {
				ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(8)).Children(func() {
					ui.Spinner()
					ui.Text(i18n.T("stickers.loading")).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
				})
				return
			}
			a.stickerGrid()
		})
	})
}

func (a *App) stickerSetBar(sets []model.StickerSet) {
	ui.ScrollView().Style(s.Width(s.Fill), s.Height(34), s.Overflow(s.ScrollBoth)).Children(func() {
		ui.Row().Style(s.Gap(4), s.Align(s.Center)).Children(func() {
			for i, set := range sets {
				index := i
				label := set.Title
				if label == "" {
					label = set.ShortName
				}
				label = model.FirstLine(label, 18)
				ui.Box().Style(
					s.Height(28), s.PaddingX(8), s.Radius(6),
					s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer),
					s.Background(func() s.Color {
						if a.stickerSetIndex.Get() == index {
							return s.Palette.SurfacePressed
						}
						return s.Transparent
					}),
					s.Hover(s.Background(s.Palette.SurfaceHover)),
				).Children(func() {
					ui.Text(label).Style(s.FontSize(11), s.TextColor(s.Palette.Text))
				}).OnClick(func() { a.selectStickerSet(index) })
			}
		})
	})
}

func (a *App) stickerGrid() {
	stickers := a.stickers.Get()
	if len(stickers) == 0 {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			ui.Text(i18n.T("stickers.empty")).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
		})
		return
	}
	if len(stickers) > 80 {
		stickers = stickers[:80]
	}
	ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(2)).Children(func() {
			for i := 0; i < len(stickers); i += 4 {
				ui.Row().Style(s.Width(s.Fill), s.Gap(2)).Children(func() {
					for _, sticker := range stickers[i:min(i+4, len(stickers))] {
						a.stickerCell(sticker)
					}
				})
			}
		})
	})
}

func (a *App) stickerCell(sticker model.Sticker) {
	ui.Box().Style(
		s.Width(66), s.Height(66), s.Radius(6),
		s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer),
		s.Hover(s.Background(s.Palette.SurfaceHover)),
	).Children(func() {
		emoji := sticker.Emoji
		if emoji == "" {
			emoji = "🙂"
		}
		location := sticker.Thumb
		if location.Kind == model.LocationNone && strings.HasPrefix(strings.ToLower(sticker.MimeType), "image/") {
			location = sticker.Location
		}
		if location.Kind == model.LocationNone {
			ui.Text(emoji).Style(s.FontSize(24))
			return
		}
		ui.Dynamic(func() {
			if a.media == nil {
				ui.Text(emoji).Style(s.FontSize(24))
				return
			}
			if bitmap := a.media.Get(location, 128).Get(); bitmap != nil {
				ui.Image(bitmap).Fit(ui.Contain).Style(s.Width(58), s.Height(58))
				return
			}
			ui.Text(emoji).Style(s.FontSize(24))
		})
	}).OnClick(func() { a.sendSticker(sticker) })
}
