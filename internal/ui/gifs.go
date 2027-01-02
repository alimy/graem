package appui

import (
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/i18n"
	"github.com/alimy/graem/internal/model"
)

func (a *App) openGifTab() {
	a.emojiTab.Set("gifs")
	if !a.savedGifsFetched && !a.savedGifsLoading.Peek() {
		a.fetchSavedGifs(false)
	}
}

func (a *App) fetchSavedGifs(force bool) {
	if a.savedGifsLoading.Peek() {
		return
	}
	if a.savedGifsFetched && !force {
		return
	}
	a.savedGifsLoading.Set(true)
	a.savedGifsErr.Set("")
	go func() {
		gifs, err := a.service.LoadSavedGifs()
		post := func(fn func()) {
			if a.ctx != nil {
				a.ctx.Post(fn)
				return
			}
			fn()
		}
		post(func() {
			a.savedGifsLoading.Set(false)
			if err != nil {
				a.savedGifsErr.Set(err.Error())
				return
			}
			a.savedGifsFetched = true
			a.savedGifsErr.Set("")
			a.savedGifs.Set(gifs)
		})
	}()
}

func (a *App) gifPanel() {
	ui.Column().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
		ui.TextInput(a.gifQuery).
			Placeholder(i18n.T("gifs.searchPlaceholder")).
			OnChange(func() { a.gifSearchChanged(a.gifQuery.Peek()) }).
			Style(searchDialogField, s.Height(32)).
			Label(i18n.T("gifs.searchPlaceholder"))
		ui.Dynamic(func() {
			if strings.TrimSpace(a.gifQuery.Get()) != "" {
				a.gifSearchResultsView()
				return
			}
			a.gifSavedContentView()
		})
	})
}

func (a *App) gifSearchChanged(query string) {
	a.gifSearchSeq++
	seq := a.gifSearchSeq
	query = strings.TrimSpace(query)
	if query == "" {
		a.gifSearching.Set(false)
		a.gifMoreLoading.Set(false)
		a.gifSearchErr.Set("")
		a.gifInline.Set(nil)
		return
	}
	a.gifSearching.Set(true)
	a.gifMoreLoading.Set(false)
	a.gifSearchErr.Set("")
	a.gifInline.Set(nil)
	if a.ctx == nil || a.service == nil {
		return
	}
	a.ctx.After(300*time.Millisecond, func() {
		if seq != a.gifSearchSeq || strings.TrimSpace(a.gifQuery.Peek()) == "" {
			return
		}
		peer := a.selectedPeer()
		if peer == nil {
			return
		}
		go func() {
			results, err := a.service.InlineQuery(peer, "gif", query)
			post := func(fn func()) {
				if a.ctx != nil {
					a.ctx.Post(fn)
					return
				}
				fn()
			}
			post(func() {
				if seq != a.gifSearchSeq {
					return
				}
				a.gifSearching.Set(false)
				if err != nil {
					a.gifSearchErr.Set(err.Error())
					return
				}
				a.gifInline.Set(results)
			})
		}()
	})
}

func (a *App) loadGifMore() {
	results := a.gifInline.Peek()
	query := strings.TrimSpace(a.gifQuery.Peek())
	if results == nil || results.NextOffset == "" || query == "" || a.gifSearching.Peek() || a.gifMoreLoading.Peek() {
		return
	}
	peer := a.selectedPeer()
	if peer == nil || a.service == nil {
		return
	}
	seq := a.gifSearchSeq
	offset := results.NextOffset
	a.gifMoreLoading.Set(true)
	go func() {
		page, err := a.service.InlineQueryPage(peer, "gif", query, offset)
		a.postUI(func() {
			if seq != a.gifSearchSeq {
				return
			}
			a.gifMoreLoading.Set(false)
			if err != nil {
				a.gifSearchErr.Set(err.Error())
				return
			}
			current := a.gifInline.Peek()
			if current == nil || page == nil {
				return
			}
			a.gifInline.Set(&model.InlineResults{
				QueryID:    current.QueryID,
				NextOffset: page.NextOffset,
				Results:    append(append([]model.InlineResult(nil), current.Results...), page.Results...),
			})
		})
	}()
}

func (a *App) gifSearchResultsView() {
	if a.gifSearching.Get() {
		ui.Row().Style(s.Width(s.Fill), s.Height(240), s.Align(s.Center), s.Justify(s.Center), s.Gap(8)).Children(func() {
			ui.Spinner()
			ui.Text(i18n.T("gifs.loading")).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
		})
		return
	}
	if errText := a.gifSearchErr.Get(); errText != "" {
		ui.Text(errText).Style(s.FontSize(11), s.TextColor(s.Palette.Danger), s.MaxLines(2), s.Padding(8))
		return
	}
	results := a.gifInline.Get()
	if results == nil || len(results.Results) == 0 {
		ui.Column().Style(s.Width(s.Fill), s.Height(240), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			ui.Text(i18n.T("gifs.empty")).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
		})
		return
	}
	ui.ScrollView().Style(s.Width(s.Fill), s.Height(240)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(2)).Children(func() {
			items := results.Results
			if len(items) > 40 {
				items = items[:40]
			}
			for i := 0; i < len(items); i += 4 {
				ui.Row().Style(s.Width(s.Fill), s.Gap(2)).Children(func() {
					for _, result := range items[i:min(i+4, len(items))] {
						a.gifSearchCell(result)
					}
				})
			}
			if results.NextOffset != "" {
				ui.Row().Style(s.Width(s.Fill), s.Justify(s.Center), s.Padding(6)).Children(func() {
					if a.gifMoreLoading.Get() {
						ui.Spinner()
						return
					}
					ui.Button(i18n.T("chat.inline.more")).Style(s.Height(28), s.FontSize(11)).
						OnClick(a.loadGifMore)
				})
			}
		})
	})
}

func (a *App) gifSearchCell(result model.InlineResult) {
	el := ui.Box().Style(
		s.Width(66), s.Height(66), s.Radius(6), s.Overflow(s.Clip),
		s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer),
		s.Background(s.Palette.Surface), s.Hover(s.Background(s.Palette.SurfaceHover)),
	).Label(result.Title).Tooltip(result.Title).Focusable().Role(ui.RoleButton)
	el.Children(func() {
		ui.Dynamic(func() {
			if result.ThumbURL != "" {
				if bitmap := a.remoteImage(result.ThumbURL).Get(); bitmap != nil {
					ui.Image(bitmap).Fit(ui.Cover).Style(s.Width(s.Fill), s.Height(s.Fill))
					return
				}
			}
			a.gifBadge()
		})
	})
	el.OnClick(func() { a.sendGifInlineResult(result) })
}

func (a *App) sendGifInlineResult(result model.InlineResult) {
	peer := a.selectedPeer()
	results := a.gifInline.Peek()
	if peer == nil || results == nil || result.ID == "" || a.service == nil {
		return
	}
	reply := 0
	if m := a.replyTo.Peek(); m != nil {
		reply = m.ID
	}
	a.service.SendInlineResult(peer, results.QueryID, result.ID, reply, a.topicIDFor(peer))
	a.CloseComposerPopovers()
	a.clearComposerAfterSend(peer)
}

func (a *App) gifSavedContentView() {
	ui.Dynamic(func() {
		if a.savedGifsLoading.Get() {
			ui.Row().Style(s.Width(s.Fill), s.Height(260), s.Align(s.Center), s.Justify(s.Center), s.Gap(8)).Children(func() {
				ui.Spinner()
				ui.Text(i18n.T("gifs.loading")).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
			})
			return
		}
		if errText := a.savedGifsErr.Get(); errText != "" {
			ui.Column().Style(s.Width(s.Fill), s.Height(260), s.Align(s.Center), s.Justify(s.Center), s.Gap(8)).Children(func() {
				ui.Text(i18n.T("gifs.error")).Style(s.FontSize(12), s.TextColor(s.Palette.Danger))
				ui.Text(errText).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.MaxLines(2), s.MaxWidth(260))
				ui.Button(i18n.T("common.retry")).Style(s.Height(28)).OnClick(func() {
					a.fetchSavedGifs(true)
				})
			})
			return
		}
		gifs := a.savedGifs.Get()
		if len(gifs) == 0 {
			ui.Column().Style(s.Width(s.Fill), s.Height(260), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
				ui.Text(i18n.T("gifs.empty")).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
			})
			return
		}
		a.gifGrid(gifs)
	})
}

func (a *App) gifGrid(gifs []model.Sticker) {
	if len(gifs) > 80 {
		gifs = gifs[:80]
	}
	ui.ScrollView().Style(s.Width(s.Fill), s.Height(260)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(2)).Children(func() {
			for i := 0; i < len(gifs); i += 4 {
				ui.Row().Style(s.Width(s.Fill), s.Gap(2)).Children(func() {
					for _, gif := range gifs[i:min(i+4, len(gifs))] {
						a.gifCell(gif)
					}
				})
			}
		})
	})
}

func (a *App) gifCell(gif model.Sticker) {
	el := ui.Box().Style(
		s.Width(66), s.Height(66), s.Radius(6),
		s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer),
		s.Hover(s.Background(s.Palette.SurfaceHover)),
	).Label(i18n.T("gifs.item")).Tooltip(i18n.T("gifs.item")).
		Focusable().Role(ui.RoleButton).
		Children(func() {
			location := gif.Thumb
			if location.Kind == model.LocationNone {
				a.gifBadge()
				return
			}
			ui.Dynamic(func() {
				if a.media != nil {
					if bitmap := a.media.Get(location, 128).Get(); bitmap != nil {
						ui.Image(bitmap).Fit(ui.Cover).Style(s.Width(66), s.Height(66), s.Radius(6))
						return
					}
				}
				a.gifBadge()
			})
		}).OnClick(func() { a.sendGif(gif) })
	el.ContextMenu(func(m *ui.Menu) {
		styleMenu(m)
		a.menuItem(m, i18n.T("gifs.send"), iconForward).OnClick(func() { a.sendGif(gif) })
		a.menuItem(m, i18n.T("gifs.remove"), iconDelete).OnClick(func() { a.removeSavedGif(gif) })
	})
}

func (a *App) removeSavedGif(gif model.Sticker) {
	gifs := a.savedGifs.Peek()
	index := -1
	for i, item := range gifs {
		if item.DocumentID == gif.DocumentID {
			index = i
			break
		}
	}
	if index < 0 {
		return
	}
	remaining := make([]model.Sticker, 0, len(gifs)-1)
	remaining = append(remaining, gifs[:index]...)
	remaining = append(remaining, gifs[index+1:]...)
	a.savedGifs.Set(remaining)
	go func() {
		if err := a.service.RemoveSavedGif(gif); err != nil {
			post := func(fn func()) {
				if a.ctx != nil {
					a.ctx.Post(fn)
					return
				}
				fn()
			}
			post(func() {
				current := a.savedGifs.Peek()
				for _, item := range current {
					if item.DocumentID == gif.DocumentID {
						return
					}
				}
				at := min(index, len(current))
				restored := make([]model.Sticker, 0, len(current)+1)
				restored = append(restored, current[:at]...)
				restored = append(restored, gif)
				restored = append(restored, current[at:]...)
				a.savedGifs.Set(restored)
				a.toast(i18n.T("gifs.removeFailed"))
			})
		}
	}()
}

func (a *App) gifBadge() {
	ui.Box().Style(
		s.Width(36), s.Height(22), s.Radius(4),
		s.Background(s.Palette.SurfacePressed),
		s.Align(s.Center), s.Justify(s.Center),
	).Children(func() {
		ui.Text("GIF").Style(s.FontSize(10), s.FontWeight(s.Semibold), s.TextColor(s.Palette.TextMuted))
	})
}

func (a *App) sendGif(gif model.Sticker) {
	peer := a.selectedPeer()
	if peer == nil || gif.DocumentID == 0 {
		return
	}
	reply := 0
	if m := a.replyTo.Peek(); m != nil {
		reply = m.ID
	}
	a.service.SendGif(peer, gif, reply, a.topicIDFor(peer))
	a.emojiOpen.Set(false)
	a.replyTo.Set(nil)
	a.focusComposer()
}
