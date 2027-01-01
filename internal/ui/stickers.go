package appui

import (
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/i18n"
	"github.com/alimy/graem/internal/model"
)

func (a *App) openStickerTab() {
	a.emojiTab.Set("stickers")
	a.stickerSearch.Set("")
	a.stickerSearchChanged("")
	if len(a.stickerSets.Peek()) == 0 && !a.stickerSetsLoading.Peek() && a.stickerErr.Peek() == "" {
		a.loadStickerSets()
	}
}

func (a *App) loadStickerSets() {
	if a.stickerSetsLoading.Peek() {
		return
	}
	if a.stickerSetsFetched {
		return
	}
	a.stickerErr.Set("")
	a.stickerSetsLoading.Set(true)
	a.stickerSets.Set(nil)
	store := a.hooks.Store
	if store == nil {
		a.fetchStickerSets(false)
		return
	}
	go func() {
		cachedSets, hasCache := store.CachedStickerSets()
		a.postUI(func() {
			if a.stickerSetsFetched {
				return
			}
			if hasCache && len(cachedSets) > 0 {
				a.stickerSets.Set(cachedSets)
				a.stickerSetsLoading.Set(false)
				index := a.stickerSetIndex.Peek()
				if index < 0 || index >= len(cachedSets) {
					index = 0
					a.stickerSetIndex.Set(0)
				}
				a.loadStickers(cachedSets[index])
				a.fetchStickerSets(true)
				return
			}
			a.fetchStickerSets(false)
		})
	}()
}

func (a *App) fetchStickerSets(quiet bool) {
	go func() {
		sets, err := a.service.LoadStickerSets()
		a.postUI(func() {
			a.stickerSetsLoading.Set(false)
			if err != nil {
				if !quiet {
					a.stickerErr.Set(err.Error())
				}
				return
			}
			a.stickerSetsFetched = true
			a.stickerErr.Set("")
			selected := model.StickerSet{}
			if old := a.stickerSets.Peek(); len(old) > 0 {
				if index := a.stickerSetIndex.Peek(); index >= 0 && index < len(old) {
					selected = old[index]
				}
			}
			a.stickerSets.Set(sets)
			if a.hooks.Store != nil {
				a.hooks.Store.PersistStickerSets(sets)
			}
			if len(sets) == 0 {
				a.stickers.Set(nil)
				a.stickersLoading.Set(false)
				return
			}
			index := 0
			if selected.ID != 0 {
				for i, set := range sets {
					if set.ID == selected.ID {
						index = i
						break
					}
				}
			}
			a.stickerSetIndex.Set(index)
			if selected.ID == 0 || sets[index].ID != selected.ID || len(a.stickers.Peek()) == 0 {
				a.loadStickers(sets[index])
			}
		})
	}()
}

func (a *App) loadStickers(set model.StickerSet) {
	a.stickerErr.Set("")
	if stickers, ok := a.stickerCache[set.ID]; ok && len(stickers) > 0 {
		a.stickers.Set(stickers)
		a.stickersLoading.Set(false)
		return
	}
	a.stickers.Set(nil)
	a.stickersLoading.Set(true)
	store := a.hooks.Store
	if store == nil {
		a.fetchStickerSet(set, false)
		return
	}
	go func() {
		stickers, ok := store.CachedStickerSet(set.ID)
		a.postUI(func() {
			if !a.selectedStickerSet(set.ID) {
				return
			}
			if !a.stickersLoading.Peek() && len(a.stickers.Peek()) > 0 {
				return
			}
			if ok && len(stickers) > 0 {
				a.stickerCache[set.ID] = stickers
				a.stickers.Set(stickers)
				a.stickersLoading.Set(false)
				a.fetchStickerSet(set, true)
				return
			}
			a.fetchStickerSet(set, false)
		})
	}()
}

func (a *App) fetchStickerSet(set model.StickerSet, quiet bool) {
	if a.stickerSetFetching[set.ID] {
		return
	}
	a.stickerSetFetching[set.ID] = true
	go func() {
		stickers, err := a.service.LoadStickerSet(set)
		a.postUI(func() {
			delete(a.stickerSetFetching, set.ID)
			if err != nil {
				if !quiet && a.selectedStickerSet(set.ID) {
					a.stickersLoading.Set(false)
					a.stickerErr.Set(err.Error())
				}
				return
			}
			a.stickerCache[set.ID] = stickers
			if a.hooks.Store != nil {
				a.hooks.Store.PersistStickerSet(set, stickers)
			}
			if !a.selectedStickerSet(set.ID) {
				return
			}
			a.stickersLoading.Set(false)
			a.stickerErr.Set("")
			a.stickers.Set(stickers)
		})
	}()
}

func (a *App) resetStickerSets() {
	a.stickerSets.Set(nil)
	a.stickers.Set(nil)
	a.stickerSetsLoading.Set(false)
	a.stickerSetsFetched = false
	a.stickerSetFetching = map[int64]bool{}
	a.stickerCache = map[int64][]model.Sticker{}
	a.stickerSetIndex.Set(0)
	a.stickerErr.Set("")
}

func (a *App) selectedStickerSet(setID int64) bool {
	sets := a.stickerSets.Peek()
	index := a.stickerSetIndex.Peek()
	return index >= 0 && index < len(sets) && sets[index].ID == setID
}

func (a *App) selectStickerSet(index int) {
	sets := a.stickerSets.Peek()
	if index < 0 || index >= len(sets) {
		return
	}
	a.stickerSetIndex.Set(index)
	a.loadStickers(sets[index])
}

func (a *App) uninstallStickerSet(set model.StickerSet, index int) {
	sets := a.stickerSets.Peek()
	if index < 0 || index >= len(sets) || sets[index].ID != set.ID {
		index = -1
		for i, item := range sets {
			if item.ID == set.ID {
				index = i
				break
			}
		}
		if index < 0 {
			return
		}
	}
	remaining := make([]model.StickerSet, 0, len(sets)-1)
	remaining = append(remaining, sets[:index]...)
	remaining = append(remaining, sets[index+1:]...)
	selected := a.stickerSetIndex.Peek()
	a.stickerSets.Set(remaining)
	if a.hooks.Store != nil {
		a.hooks.Store.PersistStickerSets(remaining)
	}
	delete(a.stickerCache, set.ID)
	next := selected
	if index < selected {
		next--
	}
	if next >= len(remaining) {
		next = len(remaining) - 1
	}
	if next < 0 {
		next = 0
	}
	a.stickerSetIndex.Set(next)
	if len(remaining) == 0 {
		a.stickers.Set(nil)
		a.stickersLoading.Set(false)
		a.stickerErr.Set("")
	} else {
		a.loadStickers(remaining[next])
	}
	go func() {
		if err := a.service.UninstallStickerSet(set); err != nil {
			post := func(fn func()) {
				if a.ctx != nil {
					a.ctx.Post(fn)
					return
				}
				fn()
			}
			post(func() {
				current := a.stickerSets.Peek()
				for _, item := range current {
					if item.ID == set.ID {
						return
					}
				}
				at := min(index, len(current))
				restored := make([]model.StickerSet, 0, len(current)+1)
				restored = append(restored, current[:at]...)
				restored = append(restored, set)
				restored = append(restored, current[at:]...)
				a.stickerSets.Set(restored)
				if a.hooks.Store != nil {
					a.hooks.Store.PersistStickerSets(restored)
				}
				if len(a.stickers.Peek()) == 0 {
					a.stickerSetIndex.Set(at)
					a.loadStickers(set)
				}
				a.toast(i18n.T("stickers.uninstallFailed"))
			})
		}
	}()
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
	ui.TextInput(a.stickerSearch).
		Placeholder(i18n.T("stickers.search")).
		OnChange(func() { a.stickerSearchChanged(a.stickerSearch.Peek()) }).
		Style(
			s.Width(s.Fill), s.Height(30), s.PaddingX(10), s.FontSize(12), s.Radius(6),
			s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		).
		Label(i18n.T("stickers.search"))
	ui.Dynamic(func() {
		if strings.TrimSpace(a.stickerSearch.Get()) != "" {
			a.stickerSearchResultsView()
			return
		}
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
			a.stickerGrid(a.stickers.Get())
		})
	})
}

func (a *App) stickerSearchChanged(query string) {
	a.stickerSearchSeq++
	seq := a.stickerSearchSeq
	query = strings.TrimSpace(query)
	if query == "" {
		a.stickerSearching.Set(false)
		a.stickerSearchErr.Set("")
		a.stickerSearchDocs.Set(nil)
		a.stickerSearchNext.Set(0)
		a.stickerSearchMoreBusy.Set(false)
		return
	}
	a.stickerSearching.Set(true)
	a.stickerSearchErr.Set("")
	a.stickerSearchDocs.Set(nil)
	a.stickerSearchNext.Set(0)
	a.stickerSearchMoreBusy.Set(false)
	if a.ctx == nil {
		return
	}
	a.ctx.After(300*time.Millisecond, func() {
		if seq != a.stickerSearchSeq || strings.TrimSpace(a.stickerSearch.Peek()) == "" {
			return
		}
		go func() {
			docs, next, err := a.service.SearchStickersPage(query, 0)
			post := func(fn func()) {
				if a.ctx != nil {
					a.ctx.Post(fn)
					return
				}
				fn()
			}
			post(func() {
				if seq != a.stickerSearchSeq {
					return
				}
				a.stickerSearching.Set(false)
				if err != nil {
					a.stickerSearchErr.Set(err.Error())
					return
				}
				a.stickerSearchDocs.Set(docs)
				a.stickerSearchNext.Set(next)
			})
		}()
	})
}

func (a *App) loadStickerSearchMore() {
	query := strings.TrimSpace(a.stickerSearch.Peek())
	offset := a.stickerSearchNext.Peek()
	if query == "" || offset <= 0 || a.stickerSearching.Peek() || a.stickerSearchMoreBusy.Peek() {
		return
	}
	seq := a.stickerSearchSeq
	a.stickerSearchMoreBusy.Set(true)
	go func() {
		docs, next, err := a.service.SearchStickersPage(query, offset)
		a.postUI(func() {
			if seq != a.stickerSearchSeq {
				return
			}
			a.stickerSearchMoreBusy.Set(false)
			if err != nil {
				a.stickerSearchErr.Set(err.Error())
				return
			}
			current := a.stickerSearchDocs.Peek()
			merged := append(append([]model.Sticker(nil), current...), docs...)
			a.stickerSearchDocs.Set(merged)
			a.stickerSearchNext.Set(next)
		})
	}()
}

func (a *App) stickerSearchResultsView() {
	if a.stickerSearching.Get() {
		ui.Row().Style(s.Width(s.Fill), s.Height(250), s.Align(s.Center), s.Justify(s.Center), s.Gap(8)).Children(func() {
			ui.Spinner()
			ui.Text(i18n.T("stickers.searching")).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
		})
		return
	}
	if errText := a.stickerSearchErr.Get(); errText != "" {
		ui.Text(errText).Style(s.FontSize(11), s.TextColor(s.Palette.Danger), s.MaxLines(2), s.Padding(8))
		return
	}
	docs := a.stickerSearchDocs.Get()
	if len(docs) == 0 {
		ui.Column().Style(s.Width(s.Fill), s.Height(250), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			ui.Text(i18n.T("stickers.noResults")).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
		})
		return
	}
	ui.ScrollView().Style(s.Width(s.Fill), s.Height(250)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(2)).Children(func() {
			for i := 0; i < len(docs); i += 4 {
				ui.Row().Style(s.Width(s.Fill), s.Gap(2)).Children(func() {
					for _, sticker := range docs[i:min(i+4, len(docs))] {
						a.stickerCell(sticker)
					}
				})
			}
			if a.stickerSearchNext.Get() > 0 {
				ui.Row().Style(s.Width(s.Fill), s.Justify(s.Center), s.Padding(6)).Children(func() {
					if a.stickerSearchMoreBusy.Get() {
						ui.Spinner()
						return
					}
					ui.Button(i18n.T("stickers.loadMore")).Style(s.Height(28), s.FontSize(11)).
						OnClick(a.loadStickerSearchMore)
				})
			}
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
				el := ui.Box().Style(
					s.Height(28), s.PaddingX(8), s.Radius(6),
					s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer),
					s.Background(func() s.Color {
						if a.stickerSetIndex.Get() == index {
							return s.Palette.SurfacePressed
						}
						return s.Transparent
					}),
					s.Hover(s.Background(s.Palette.SurfaceHover)),
				).Label(label).Tooltip(label).Focusable().Role(ui.RoleButton)
				el.Children(func() {
					ui.Text(label).Style(s.FontSize(11), s.TextColor(s.Palette.Text))
				}).OnClick(func() { a.selectStickerSet(index) })
				el.ContextMenu(func(m *ui.Menu) {
					styleMenu(m)
					a.menuItem(m, i18n.T("stickers.uninstall"), iconDelete).OnClick(func() {
						a.uninstallStickerSet(set, index)
					})
				})
			}
		})
	})
}

func (a *App) stickerGrid(stickers []model.Sticker) {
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
