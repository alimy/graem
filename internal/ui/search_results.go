package appui

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/alimy/graem/internal/i18n"
	"github.com/alimy/graem/internal/model"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (a *App) searchSuggestionsView() {
	ui.Dynamic(func() {
		if a.searchScope.Get() != "global" {
			return
		}
		query := strings.TrimSpace(a.searchQuery.Get())
		if query == "" {
			return
		}
		suggestions := a.localSearchSuggestions(query)
		if len(suggestions) == 0 {
			return
		}
		ui.Column().Style(s.Width(s.Fill), s.Gap(2), s.Padding(0, 0, 4, 0)).Children(func() {
			ui.Text(i18n.T("search.suggestions")).Style(settingsSectionTitle)
			for _, peer := range suggestions {
				a.searchSuggestionRow(peer)
			}
		})
	})
}

func (a *App) localSearchSuggestions(query string) []*model.Peer {
	query = strings.ToLower(strings.TrimSpace(query))
	if query == "" {
		return nil
	}
	out := make([]*model.Peer, 0, 8)
	for _, peer := range a.reg.Peers {
		if peer == nil || peer.IsSelf {
			continue
		}
		if strings.Contains(strings.ToLower(peer.DisplayName()), query) ||
			strings.Contains(strings.ToLower(peer.Username), query) ||
			strings.Contains(strings.ToLower(peer.Phone), query) {
			out = append(out, peer)
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		return strings.ToLower(out[i].DisplayName()) < strings.ToLower(out[j].DisplayName())
	})
	if len(out) > 5 {
		out = out[:5]
	}
	return out
}

func (a *App) searchSuggestionRow(peer *model.Peer) {
	if peer == nil {
		return
	}
	ui.Row().Style(searchSuggestionRow).Children(func() {
		ui.Box().Style(s.Width(30), s.Height(30), s.Radius(15)).Children(func() {
			a.avatarView(peer, 30)
		})
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(1)).Children(func() {
			ui.Text(func() string {
				peer.Sig.Get()
				return peer.DisplayName()
			}).Style(searchSuggestionName)
			if peer.Username != "" {
				ui.Text("@" + peer.Username).Style(searchSuggestionSub)
			}
		})
	}).OnClick(func() { a.openSearchSuggestion(peer) })
}

func (a *App) openSearchSuggestion(peer *model.Peer) {
	if peer == nil {
		return
	}
	a.recordRecentSearch(a.searchQuery.Peek())
	a.searchOpen.Set(false)
	a.openChat(peer.Key)
}

func (a *App) recordRecentSearch(query string) {
	query = strings.TrimSpace(query)
	if len([]rune(query)) < 2 {
		return
	}
	searches := a.recentSearches.Peek()
	out := make([]string, 0, len(searches)+1)
	out = append(out, query)
	for _, old := range searches {
		if strings.EqualFold(strings.TrimSpace(old), query) {
			continue
		}
		out = append(out, old)
		if len(out) >= 10 {
			break
		}
	}
	a.recentSearches.Set(out)
	a.cfg.RecentSearches = append([]string(nil), out...)
	if a.hooks.SaveConfig != nil {
		_ = a.hooks.SaveConfig()
	}
}

func (a *App) clearRecentSearches() {
	a.recentSearches.Set(nil)
	a.cfg.RecentSearches = nil
	if a.hooks.SaveConfig != nil {
		_ = a.hooks.SaveConfig()
	}
}

func (a *App) searchRecentView() {
	searches := a.recentSearches.Get()
	if len(searches) == 0 {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(8)).Children(func() {
			ui.Icon(iconSearch).Style(s.Width(30), s.Height(30), s.TextColor(s.Palette.TextMuted))
			ui.Text(i18n.T("search.hint")).Style(searchHintText)
		})
		return
	}
	ui.Column().Style(s.Width(s.Fill), s.Padding(4, 0), s.Gap(2)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Padding(6, 10), s.Align(s.Center)).Children(func() {
			ui.Text(i18n.T("search.recent")).Style(settingsSectionTitle, s.Grow(1))
			ui.Text(i18n.T("search.clearRecent")).Style(
				s.FontSize(11), s.TextColor(s.Palette.Accent), s.Cursor(s.CursorPointer),
			).OnClick(a.clearRecentSearches)
		})
		for _, query := range searches {
			value := query
			ui.Row().Style(searchRecentRow).Children(func() {
				ui.Icon(iconSearch).Style(s.Width(15), s.Height(15), s.TextColor(s.Palette.TextMuted))
				ui.Text(value).Style(searchRecentText)
			}).OnClick(func() {
				a.searchQuery.Set(value)
				a.searchChanged(value)
				a.recordRecentSearch(value)
			})
		}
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
		query := strings.TrimSpace(a.searchQuery.Get())
		if query == "" && a.searchScope.Get() == "global" {
			a.searchRecentView()
			return
		}
		if query != "" && len(a.localSearchSuggestions(query)) > 0 {
			return
		}
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(8)).Children(func() {
			ui.Icon(iconSearch).Style(s.Width(30), s.Height(30), s.TextColor(s.Palette.TextMuted))
			ui.Text(func() string {
				if len([]rune(query)) < 2 {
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
				ui.Text(i18n.TimeLabel(m.Date, time.Now())).Style(searchResultDate)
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
	text := a.messagePreview(m)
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

func (a *App) returnToLatest(peerKey model.PeerKey) {
	peer := a.reg.Peer(peerKey)
	if peer == nil {
		return
	}
	a.jumpContext.Set("")
	a.highlightPeer.Set("")
	a.highlightQuery.Set("")
	h := a.reg.EnsureHistory(peerKey)
	if h != nil {
		h.Loading = true
		h.Primed = false
		h.Rebuild()
	}
	a.service.LoadHistory(peer, a.topicIDFor(peer), 0, 50)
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
	a.recordRecentSearch(a.searchQuery.Peek())
	a.highlightPeer.Set(m.Peer)
	a.highlightQuery.Set(strings.TrimSpace(a.searchQuery.Peek()))
	a.searchOpen.Set(false)
	a.settingsOpen.Set(false)
	a.setInfoOpen(false)
	a.narrowChat.Set(true)
	if peer.IsForum {
		topicID := m.TopicID
		if topicID <= 0 {
			topicID = 1
		}
		a.topicByPeer[peer.Key] = topicID
		if a.selected.Peek() == string(peer.Key) && a.activeTopic.Peek() != topicID {
			a.prepareForumTopic(peer, topicID)
		}
	}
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
	a.jumpContext.Set(peer.Key)
	h.Loading = true
	h.Rebuild()
	a.service.LoadHistoryAt(peer, a.topicIDFor(peer), targetID)
}
