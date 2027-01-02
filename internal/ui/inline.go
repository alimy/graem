package appui

import (
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/i18n"
	"github.com/alimy/graem/internal/model"
	"github.com/alimy/graem/internal/theme"
)

func parseInlineQuery(text string) (username, query string, ok bool) {
	text = strings.TrimLeft(text, " \t\n")
	if !strings.HasPrefix(text, "@") {
		return "", "", false
	}
	rest := text[1:]
	index := strings.IndexAny(rest, " \t\n")
	if index <= 0 {
		return "", "", false
	}
	username = rest[:index]
	for _, r := range username {
		if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '_') {
			return "", "", false
		}
	}
	query = strings.TrimSpace(rest[index+1:])
	return username, query, true
}

func (a *App) inlineQueryChanged(text string) {
	username, query, ok := parseInlineQuery(text)
	if !ok {
		a.closeInline()
		return
	}
	if a.inlineOpen.Peek() && a.inlineBot == username && a.inlineQuery == query {
		return
	}
	a.inlineBot, a.inlineQuery = username, query
	a.pendingBotStart = ""
	a.inlineSeq++
	seq := a.inlineSeq
	a.attachOpen.Set(false)
	a.emojiOpen.Set(false)
	a.inlineResults.Set(nil)
	a.inlineErr.Set("")
	a.inlineLoading.Set(true)
	a.inlineOpen.Set(true)
	run := func() {
		if seq != a.inlineSeq {
			return
		}
		peer := a.selectedPeer()
		if peer == nil {
			a.closeInline()
			return
		}
		results, err := a.service.InlineQuery(peer, username, query)
		post := func(fn func()) {
			if a.ctx != nil {
				a.ctx.Post(fn)
				return
			}
			fn()
		}
		post(func() {
			if seq != a.inlineSeq {
				return
			}
			a.inlineLoading.Set(false)
			if err != nil {
				a.inlineErr.Set(err.Error())
				a.inlineResults.Set(nil)
				return
			}
			a.inlineResults.Set(results)
		})
	}
	if a.ctx == nil {
		go run()
		return
	}
	a.ctx.After(300*time.Millisecond, run)
}

func (a *App) loadInlineMore() {
	results := a.inlineResults.Peek()
	if results == nil || results.NextOffset == "" || a.inlineLoading.Peek() || a.inlineMoreLoading.Peek() {
		return
	}
	peer := a.selectedPeer()
	if peer == nil || a.service == nil {
		return
	}
	seq := a.inlineSeq
	bot, query, offset := a.inlineBot, a.inlineQuery, results.NextOffset
	a.inlineMoreLoading.Set(true)
	run := func() {
		page, err := a.service.InlineQueryPage(peer, bot, query, offset)
		a.postUI(func() {
			if seq != a.inlineSeq {
				return
			}
			a.inlineMoreLoading.Set(false)
			if err != nil {
				a.inlineErr.Set(err.Error())
				return
			}
			current := a.inlineResults.Peek()
			if current == nil || page == nil {
				return
			}
			merged := &model.InlineResults{
				QueryID:    current.QueryID,
				NextOffset: page.NextOffset,
				Results:    append(append([]model.InlineResult(nil), current.Results...), page.Results...),
			}
			a.inlineResults.Set(merged)
		})
	}
	go run()
}

func (a *App) switchInlinePM() {
	results := a.inlineResults.Peek()
	bot := a.inlineBot
	if results == nil || results.SwitchPMText == "" || bot == "" || a.service == nil {
		return
	}
	param := results.SwitchPMStart
	a.pendingBotStart = param
	a.closeInline()
	a.service.ResolveUsername(bot, 0)
}

func (a *App) switchInlineWebView() {
	results := a.inlineResults.Peek()
	if results == nil || results.SwitchWebViewURL == "" {
		return
	}
	url := results.SwitchWebViewURL
	a.closeInline()
	a.openWebApp(url)
}

func (a *App) closeInline() {
	a.inlineSeq++
	a.inlineOpen.Set(false)
	a.inlineResults.Set(nil)
	a.inlineErr.Set("")
	a.inlineLoading.Set(false)
	a.inlineMoreLoading.Set(false)
	a.inlineBot = ""
	a.inlineQuery = ""
}

func (a *App) sendInlineResult(result model.InlineResult) {
	peer := a.selectedPeer()
	results := a.inlineResults.Peek()
	if peer == nil || results == nil || result.ID == "" {
		return
	}
	reply := 0
	if m := a.replyTo.Peek(); m != nil {
		reply = m.ID
	}
	a.service.SendInlineResult(peer, results.QueryID, result.ID, reply, a.topicIDFor(peer))
	a.closeInline()
	a.clearComposerAfterSend(peer)
}

func (a *App) inlinePanel(panel ui.Element) {
	panel.Label(i18n.T("chat.inline.title"))
	panel.Style(
		s.Width(420), s.MaxWidth(s.Percent(92)), s.Padding(6), s.Gap(4), s.Radius(8),
		s.Background(theme.MenuBG), s.BorderWidth(1), s.BorderColor(theme.MenuBorder),
	)
	ui.Dynamic(func() {
		loading := a.inlineLoading.Get()
		errText := a.inlineErr.Get()
		results := a.inlineResults.Get()
		switch {
		case loading:
			ui.Row().Style(s.Width(s.Fill), s.Padding(12), s.Gap(8), s.Align(s.Center)).Children(func() {
				ui.Spinner()
				ui.Text(i18n.T("chat.inline.loading")).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
			})
		case errText != "":
			ui.Text(errText).Style(s.FontSize(12), s.TextColor(s.Palette.Danger), s.Padding(8, 12), s.MaxLines(3))
		case results == nil || len(results.Results) == 0:
			ui.Text(i18n.T("chat.inline.empty")).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.Padding(8, 12))
		default:
			if results.SwitchWebViewText != "" || results.SwitchWebViewURL != "" {
				ui.Row().Style(s.Width(s.Fill), s.Padding(4, 6)).Children(func() {
					ui.Button(results.SwitchWebViewText).Style(s.Width(s.Fill), s.Height(30), s.FontSize(12)).
						OnClick(a.switchInlineWebView)
				})
			} else if results.SwitchPMText != "" {
				ui.Row().Style(s.Width(s.Fill), s.Padding(4, 6)).Children(func() {
					ui.Button(results.SwitchPMText).Style(s.Width(s.Fill), s.Height(30), s.FontSize(12)).
						OnClick(a.switchInlinePM)
				})
			}
			ui.List(func() []model.InlineResult {
				if current := a.inlineResults.Get(); current != nil {
					return current.Results
				}
				return nil
			}, func(result model.InlineResult) string { return result.ID }, func(result model.InlineResult, _ ui.ListRow) {
				a.inlineResultRow(result)
			}).
				EstimatedRowHeight(54).
				RowStyle(s.Of(s.Width(s.Fill), s.Height(54))).
				Style(s.Width(s.Fill), s.Height(280)).
				Label(i18n.T("chat.inline.title"))
			if results.NextOffset != "" {
				ui.Box().Style(s.Width(s.Fill), s.Padding(6, 10), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
					if a.inlineMoreLoading.Get() {
						ui.Spinner()
						return
					}
					ui.Button(i18n.T("chat.inline.more")).Style(s.Height(28)).OnClick(a.loadInlineMore)
				})
			}
		}
	})
}

func (a *App) inlineResultRow(result model.InlineResult) {
	ui.Row().Style(
		s.Width(s.Fill), s.Height(54), s.Padding(6, 10), s.Gap(8),
		s.Align(s.Center), s.Radius(6),
		s.Hover(s.Background(s.Palette.SurfaceHover)),
		s.Cursor(s.CursorPointer),
	).Children(func() {
		ui.Box().Style(
			s.Width(38), s.Height(38), s.Radius(8), s.Overflow(s.Clip),
			s.Background(s.Palette.Accent.Alpha(0.14)),
			s.Align(s.Center), s.Justify(s.Center),
		).Children(func() {
			ui.Dynamic(func() {
				if result.ThumbURL != "" {
					if bitmap := a.remoteImage(result.ThumbURL).Get(); bitmap != nil {
						ui.Image(bitmap).Fit(ui.Cover).Style(s.Width(s.Fill), s.Height(s.Fill))
						return
					}
				}
				ui.Icon(iconSearch).Style(s.Width(15), s.Height(15), s.TextColor(s.Palette.Accent))
			})
		})
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
			title := result.Title
			if title == "" {
				title = result.Type
			}
			ui.Text(title).Style(s.FontSize(13), s.FontWeight(s.Semibold), s.SingleLine(true))
			if result.Description != "" {
				ui.Text(result.Description).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
			}
		})
	}).OnClick(func() { a.sendInlineResult(result) })
}
