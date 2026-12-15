package appui

import (
	"fmt"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/i18n"
	"github.com/alimy/graem/internal/model"
	"github.com/alimy/graem/internal/theme"
)

var (
	searchDialogField = s.Of(
		s.Width(s.Fill), s.Height(38), s.PaddingX(12), s.FontSize(13), s.Radius(8),
		s.Background(s.Palette.Surface),
		s.BorderWidth(1), s.BorderColor(s.Palette.Border),
	)
	searchScopeChipStyle = s.Of(
		s.Height(28), s.PaddingX(12), s.Radius(14),
		s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer),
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
	a.searchPeer = ""
	a.searchScope.Set("global")
	a.searchFilter.Set(model.SearchFilterAll)
	a.openSearchDialog()
}

func (a *App) openGlobalSearchFor(query string) {
	a.searchQuery.Set(query)
	a.openGlobalSearch()
}

func (a *App) openChatSearch() {
	peer := a.selectedPeer()
	if peer == nil {
		a.openGlobalSearch()
		return
	}
	a.searchPeer = peer.Key
	a.searchScope.Set("chat")
	a.searchFilter.Set(model.SearchFilterAll)
	a.searchQuery.Set("")
	a.searchResults.Set(nil)
	a.searchDone.Set(true)
	a.openSearchDialog()
}

func (a *App) openSearchDialog() {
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

func (a *App) closeGlobalSearch() {
	a.searchOpen.Set(false)
}

func (a *App) searchScopeChanged(scope string) {
	if scope != "chat" && scope != "global" {
		return
	}
	if scope == "chat" && a.searchPeer == "" {
		return
	}
	a.searchScope.Set(scope)
	a.searchSeq++
	a.searchResults.Set(nil)
	a.searchError.Set("")
	a.searchLoading.Set(false)
	a.searchMoreLoading.Set(false)
	a.searchDone.Set(true)
	a.scheduleSearch(a.searchQuery.Peek())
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
		a.searchMoreLoading.Set(false)
		a.searchError.Set("")
		a.searchResults.Set(nil)
		a.searchDone.Set(true)
		return
	}
	a.searchLoading.Set(true)
	a.searchMoreLoading.Set(false)
	a.searchError.Set("")
	if a.ctx == nil {
		return
	}
	a.ctx.After(350*time.Millisecond, func() {
		if seq != a.searchSeq || !a.searchOpen.Get() {
			return
		}
		a.runSearch(query)
	})
}

func (a *App) submitSearch() {
	query := strings.TrimSpace(a.searchQuery.Peek())
	if len([]rune(query)) < 2 {
		return
	}
	a.searchSeq++
	a.searchLoading.Set(true)
	a.searchMoreLoading.Set(false)
	a.searchError.Set("")
	a.searchResults.Set(nil)
	a.runSearch(query)
}

func (a *App) runSearch(query string) {
	filter := a.searchFilter.Peek()
	if a.searchScope.Peek() == "chat" && a.searchPeer != "" {
		peer := a.reg.Peer(a.searchPeer)
		if peer == nil {
			a.OnChatSearchFailed(a.searchPeer, query, filter, nil, false)
			return
		}
		a.service.SearchChat(peer, query, filter)
		return
	}
	a.service.SearchMessages(query, filter)
}

func (a *App) OnSearchResults(query string, filter model.SearchFilter, messages []*model.Message, done bool, more bool) {
	if a.searchScope.Peek() != "global" || filter != a.searchFilter.Peek() {
		return
	}
	if strings.TrimSpace(query) != strings.TrimSpace(a.searchQuery.Peek()) {
		return
	}
	a.applySearchResults(messages, done, more)
}

func (a *App) OnSearchFailed(query string, filter model.SearchFilter, _ error, more bool) {
	if a.searchScope.Peek() != "global" || filter != a.searchFilter.Peek() {
		return
	}
	if strings.TrimSpace(query) != strings.TrimSpace(a.searchQuery.Peek()) {
		return
	}
	a.searchFailed(more)
}

func (a *App) OnChatSearchResults(peer model.PeerKey, query string, filter model.SearchFilter, messages []*model.Message, done bool, more bool) {
	if a.searchScope.Peek() != "chat" || peer != a.searchPeer || filter != a.searchFilter.Peek() {
		return
	}
	if strings.TrimSpace(query) != strings.TrimSpace(a.searchQuery.Peek()) {
		return
	}
	a.applySearchResults(messages, done, more)
}

func (a *App) OnChatSearchFailed(peer model.PeerKey, query string, filter model.SearchFilter, _ error, more bool) {
	if a.searchScope.Peek() != "chat" || peer != a.searchPeer || filter != a.searchFilter.Peek() {
		return
	}
	if strings.TrimSpace(query) != strings.TrimSpace(a.searchQuery.Peek()) {
		return
	}
	a.searchFailed(more)
}

func (a *App) searchFilterChanged(filter model.SearchFilter) {
	a.searchFilter.Set(filter)
	a.searchSeq++
	a.searchResults.Set(nil)
	a.searchError.Set("")
	a.searchDone.Set(true)
	a.searchMoreLoading.Set(false)
	query := strings.TrimSpace(a.searchQuery.Peek())
	if len([]rune(query)) < 2 {
		a.searchLoading.Set(false)
		return
	}
	a.searchLoading.Set(true)
	a.runSearch(query)
}

func (a *App) searchFailed(more bool) {
	if more {
		a.searchMoreLoading.Set(false)
		a.toast(i18n.T("search.failed"))
		return
	}
	a.searchLoading.Set(false)
	a.searchResults.Set(nil)
	a.searchError.Set(i18n.T("search.failed"))
}

func (a *App) applySearchResults(messages []*model.Message, done bool, more bool) {
	if more {
		a.searchResults.Set(appendSearchResults(a.searchResults.Peek(), messages))
	} else {
		a.searchResults.Set(messages)
	}
	a.searchLoading.Set(false)
	a.searchMoreLoading.Set(false)
	a.searchError.Set("")
	a.searchDone.Set(done)
}

func appendSearchResults(existing, add []*model.Message) []*model.Message {
	seen := make(map[string]bool, len(existing)+len(add))
	out := make([]*model.Message, 0, len(existing)+len(add))
	for _, list := range [][]*model.Message{existing, add} {
		for _, m := range list {
			if m == nil {
				continue
			}
			key := fmt.Sprintf("%s:%d", m.Peer, m.ID)
			if seen[key] {
				continue
			}
			seen[key] = true
			out = append(out, m)
		}
	}
	return out
}

func (a *App) loadMoreSearch() {
	query := strings.TrimSpace(a.searchQuery.Peek())
	if len([]rune(query)) < 2 || a.searchDone.Peek() || a.searchLoading.Peek() || a.searchMoreLoading.Peek() {
		return
	}
	a.searchMoreLoading.Set(true)
	if a.searchScope.Peek() == "chat" && a.searchPeer != "" {
		peer := a.reg.Peer(a.searchPeer)
		if peer == nil {
			a.searchMoreLoading.Set(false)
			return
		}
		a.service.SearchChatMore(peer, query, a.searchFilter.Peek())
		return
	}
	a.service.SearchMessagesMore(query, a.searchFilter.Peek())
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
		ui.Show(func() bool { return a.searchPeer != "" }, func() {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(6)).Children(func() {
				a.searchScopeChip("chat", i18n.T("search.thisChat"))
				a.searchScopeChip("global", i18n.T("search.global"))
			})
		})
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(6)).Children(func() {
			a.searchFilterChip(model.SearchFilterAll, i18n.T("search.filter.all"))
			a.searchFilterChip(model.SearchFilterPhotos, i18n.T("search.filter.photos"))
			a.searchFilterChip(model.SearchFilterVideos, i18n.T("search.filter.videos"))
			a.searchFilterChip(model.SearchFilterFiles, i18n.T("search.filter.files"))
			a.searchFilterChip(model.SearchFilterLinks, i18n.T("search.filter.links"))
		})
		ui.TextInput(a.searchQuery).
			Placeholder(func() string {
				if a.searchScope.Get() == "chat" {
					return i18n.T("search.chatPlaceholder")
				}
				return i18n.T("search.placeholder")
			}).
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

func (a *App) searchScopeChip(scope, label string) {
	ui.Box().Style(
		searchScopeChipStyle,
		s.Background(func() s.Color {
			if a.searchScope.Get() == scope {
				return theme.Accent
			}
			return s.Palette.Surface
		}),
	).Children(func() {
		ui.Text(label).Style(
			s.FontSize(12), s.FontWeight(s.Semibold),
			s.TextColor(func() s.Color {
				if a.searchScope.Get() == scope {
					return theme.ServiceFG
				}
				return s.Palette.TextMuted
			}),
		)
	}).OnClick(func() { a.searchScopeChanged(scope) })
}

func (a *App) searchFilterChip(filter model.SearchFilter, label string) {
	ui.Box().Style(
		searchScopeChipStyle,
		s.Background(func() s.Color {
			if a.searchFilter.Get() == filter {
				return s.Palette.SurfacePressed
			}
			return s.Transparent
		}),
	).Children(func() {
		ui.Text(label).Style(
			s.FontSize(12), s.FontWeight(s.Semibold),
			s.TextColor(func() s.Color {
				if a.searchFilter.Get() == filter {
					return s.Palette.Text
				}
				return s.Palette.TextMuted
			}),
		)
	}).OnClick(func() { a.searchFilterChanged(filter) })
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
				ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Padding(4, 2), s.Gap(8)).Children(func() {
					ui.Show(func() bool { return a.searchMoreLoading.Get() }, func() {
						ui.Spinner()
						ui.Text(i18n.T("search.loadingMore")).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
					}, func() {
						ui.Text(i18n.T("search.loadMore")).Style(
							s.FontSize(12), s.TextColor(s.Palette.Accent), s.Cursor(s.CursorPointer),
						).OnClick(a.loadMoreSearch)
					})
				})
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
					if a.searchScope.Peek() == "chat" {
						if name := a.searchSenderName(m); name != "" {
							return name
						}
					}
					if peer == nil {
						return string(m.Peer)
					}
					peer.Sig.Get()
					return peer.DisplayName()
				}).Style(searchResultName)
				ui.Text(model.TimeLabel(m.Date, time.Now())).Style(searchResultDate)
			})
			a.searchResultTextView(m)
		})
	}).OnClick(func() { a.openSearchResult(m) })
}

func (a *App) searchSenderName(m *model.Message) string {
	from := a.reg.Peer(m.From)
	if from == nil {
		return ""
	}
	if a.reg.Self != nil && from.Key == a.reg.Self.Key {
		return i18n.T("search.you")
	}
	if from.Key == m.Peer {
		return ""
	}
	from.Sig.Get()
	return from.DisplayName()
}

func (a *App) searchResultText(m *model.Message) string {
	text := model.PreviewText(m)
	if a.searchScope.Peek() == "global" {
		from := a.reg.Peer(m.From)
		if from != nil && from.Key != m.Peer && (a.reg.Self == nil || from.Key != a.reg.Self.Key) {
			text = from.DisplayName() + ": " + text
		}
	}
	return model.FirstLine(text, 160)
}

func (a *App) searchResultTextView(m *model.Message) {
	text := a.searchResultText(m)
	query := strings.TrimSpace(a.searchQuery.Get())
	if query == "" {
		ui.Text(text).Style(searchResultText)
		return
	}
	lowerText, lowerQuery := strings.ToLower(text), strings.ToLower(query)
	if !strings.Contains(lowerText, lowerQuery) {
		ui.Text(text).Style(searchResultText)
		return
	}
	ui.RichText(func() {
		for len(text) > 0 {
			i := strings.Index(lowerText, lowerQuery)
			if i < 0 {
				ui.Text(text)
				return
			}
			if i > 0 {
				ui.Text(text[:i])
			}
			end := i + len(lowerQuery)
			if end > len(text) {
				ui.Text(text)
				return
			}
			ui.Text(text[i:end]).Style(
				s.TextColor(s.Palette.Accent), s.FontWeight(s.Semibold),
			)
			text = text[end:]
			lowerText = lowerText[end:]
		}
	}).Style(searchResultText)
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
