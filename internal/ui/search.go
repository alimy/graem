package appui

import (
	"fmt"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/i18n"
	"github.com/alimy/graem/internal/model"
)

var (
	searchDialogField = s.Of(
		s.Width(s.Fill), s.Height(38), s.PaddingX(12), s.FontSize(13), s.Radius(8),
		s.Background(s.Palette.Surface),
		s.BorderWidth(1), s.BorderColor(s.Palette.Border),
	)
	searchResultRow = s.Of(
		s.Width(s.Fill), s.Height(62), s.Padding(9, 12),
		s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(10),
		s.Hover(s.Background(s.Palette.SurfaceHover)),
		s.Cursor(s.CursorPointer),
	)
	searchResultName = s.Of(s.FontSize(13), s.FontWeight(s.Semibold), s.SingleLine(true), s.Grow(1))
	searchResultDate = s.Of(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
	searchResultText = s.Of(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
	searchHintText   = s.Of(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
)

func (a *App) openGlobalSearch() {
	if !a.ready.Get() {
		return
	}
	if !a.service.IsReady() {
		a.toast(i18n.T("auth.connecting"))
		return
	}
	a.searchError.Set("")
	a.searchOpen.Set(true)
	a.scheduleSearch(a.searchQuery.Peek())
	if a.ctx != nil {
		a.ctx.After(50*time.Millisecond, func() {
			if a.searchDialogEl.Valid() {
				a.searchDialogEl.Focus()
			}
		})
	}
}

func (a *App) openGlobalSearchFor(query string) {
	a.searchQuery.Set(query)
	a.openGlobalSearch()
}

func (a *App) closeGlobalSearch() {
	a.searchOpen.Set(false)
}

func (a *App) searchChanged(query string) {
	a.scheduleSearch(query)
}

func (a *App) scheduleSearch(query string) {
	query = strings.TrimSpace(query)
	a.searchSeq++
	seq := a.searchSeq
	if len([]rune(query)) < 2 {
		a.searchLoading.Set(false)
		a.searchError.Set("")
		a.searchResults.Set(nil)
		a.searchDone.Set(true)
		return
	}
	a.searchLoading.Set(true)
	a.searchError.Set("")
	if a.ctx == nil {
		return
	}
	a.ctx.After(350*time.Millisecond, func() {
		if seq != a.searchSeq || !a.searchOpen.Get() {
			return
		}
		a.service.SearchMessages(query)
	})
}

func (a *App) submitSearch() {
	query := strings.TrimSpace(a.searchQuery.Peek())
	if len([]rune(query)) < 2 {
		return
	}
	a.searchSeq++
	a.searchLoading.Set(true)
	a.searchError.Set("")
	a.searchResults.Set(nil)
	a.service.SearchMessages(query)
}

func (a *App) OnSearchResults(query string, messages []*model.Message, done bool) {
	if strings.TrimSpace(query) != strings.TrimSpace(a.searchQuery.Peek()) {
		return
	}
	a.searchResults.Set(messages)
	a.searchLoading.Set(false)
	a.searchError.Set("")
	a.searchDone.Set(done)
}

func (a *App) OnSearchFailed(query string, _ error) {
	if strings.TrimSpace(query) != strings.TrimSpace(a.searchQuery.Peek()) {
		return
	}
	a.searchLoading.Set(false)
	a.searchResults.Set(nil)
	a.searchError.Set(i18n.T("search.failed"))
}

func (a *App) searchDialog() {
	ui.Dialog(a.searchOpen, func(panel ui.Element) {
		panel.Label(i18n.T("search.title"))
		panel.Style(
			s.Width(s.Percent(92)), s.MaxWidth(720),
			s.Height(s.Percent(74)), s.MaxHeight(680),
			s.Padding(18), s.Gap(10),
		)
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Text(i18n.T("search.title")).Style(
				s.FontSize(19), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text), s.Grow(1),
			)
			a.iconButton(iconClose, 32, a.closeGlobalSearch)
		})
		ui.TextInput(a.searchQuery).
			Placeholder(i18n.T("search.placeholder")).
			OnChange(func() { a.searchChanged(a.searchQuery.Peek()) }).
			OnSubmit(a.submitSearch).
			Style(searchDialogField).
			Label(i18n.T("search.placeholder")).
			Ref(&a.searchDialogEl)
		ui.Box().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(func() {
			ui.Show(func() bool { return a.searchLoading.Get() }, func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(8)).Children(func() {
					ui.Spinner()
					ui.Text(i18n.T("search.loading")).Style(searchHintText)
				})
			}, func() {
				ui.Show(func() bool {
					return a.searchError.Get() != ""
				}, func() {
					ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(6)).Children(func() {
						ui.Text(func() string { return a.searchError.Get() }).Style(searchHintText)
						ui.Text(i18n.T("search.hint")).Style(searchHintText)
					})
				}, func() {
					a.searchResultsView()
				})
			})
		})
	})
}

func (a *App) searchResultsView() {
	ui.Show(func() bool { return len(a.searchResults.Get()) > 0 }, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Gap(4)).Children(func() {
			ui.List(func() []*model.Message { return a.searchResults.Get() },
				func(m *model.Message) string {
					if m == nil {
						return ""
					}
					return fmt.Sprintf("%s:%d", m.Peer, m.ID)
				},
				func(m *model.Message, _ ui.ListRow) {
					a.searchResultRow(m)
				}).
				EstimatedRowHeight(62).
				RowStyle(s.Of(s.Width(s.Fill), s.Height(62))).
				Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).
				Label(i18n.T("search.title"))
			ui.Show(func() bool { return !a.searchDone.Get() }, func() {
				ui.Text(i18n.T("search.more")).Style(
					s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.Padding(4, 2),
				)
			})
		})
	}, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(8)).Children(func() {
			ui.Icon(iconSearch).Style(s.Width(30), s.Height(30), s.TextColor(s.Palette.TextMuted))
			ui.Text(func() string {
				if len([]rune(strings.TrimSpace(a.searchQuery.Get()))) < 2 {
					return i18n.T("search.hint")
				}
				return i18n.T("search.empty")
			}).Style(searchHintText)
		})
	})
}

func (a *App) searchResultRow(m *model.Message) {
	if m == nil {
		return
	}
	peer := a.reg.Peer(m.Peer)
	ui.Row().Style(searchResultRow).Children(func() {
		ui.Box().Style(s.Width(36), s.Height(36), s.Radius(18)).Children(func() {
			if peer != nil {
				a.avatarView(peer, 36)
			} else {
				ui.Box().Style(s.Width(36), s.Height(36), s.Radius(18), s.Background(s.Palette.Surface))
			}
		})
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(3)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(6)).Children(func() {
				ui.Text(func() string {
					if peer == nil {
						return string(m.Peer)
					}
					peer.Sig.Get()
					return peer.DisplayName()
				}).Style(searchResultName)
				ui.Text(model.TimeLabel(m.Date, time.Now())).Style(searchResultDate)
			})
			ui.Text(func() string { return a.searchResultText(m) }).Style(searchResultText)
		})
	}).OnClick(func() { a.openSearchResult(m) })
}

func (a *App) searchResultText(m *model.Message) string {
	text := model.PreviewText(m)
	from := a.reg.Peer(m.From)
	if from != nil && from.Key != m.Peer && (a.reg.Self == nil || from.Key != a.reg.Self.Key) {
		text = from.DisplayName() + ": " + text
	}
	return model.FirstLine(text, 160)
}

func (a *App) openSearchResult(m *model.Message) {
	if m == nil {
		return
	}
	peer := a.reg.Peer(m.Peer)
	if peer == nil {
		a.toast(i18n.T("search.failed"))
		return
	}
	a.searchOpen.Set(false)
	a.settingsOpen.Set(false)
	a.infoOpen.Set(false)
	a.narrowChat.Set(true)
	if a.selected.Peek() == string(peer.Key) {
		a.loadSearchTarget(peer, m.ID)
		return
	}
	a.jumpID = m.ID
	a.jumpPeer = peer.Key
	a.selected.Set(string(peer.Key))
}

func (a *App) loadSearchTarget(peer *model.Peer, targetID int) {
	if peer == nil || targetID <= 0 {
		return
	}
	a.startHistoryAt(peer, targetID)
}

func (a *App) startHistoryAt(peer *model.Peer, targetID int) {
	h := a.reg.EnsureHistory(peer.Key)
	if h == nil {
		return
	}
	a.jumpContext = peer.Key
	h.Loading = true
	h.Rebuild()
	a.service.LoadHistoryAt(peer, targetID)
}
