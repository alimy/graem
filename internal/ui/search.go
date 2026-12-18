package appui

import (
	"fmt"
	"sort"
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
	searchResultName    = s.Of(s.FontSize(13), s.FontWeight(s.Semibold), s.SingleLine(true), s.Grow(1))
	searchResultDate    = s.Of(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
	searchResultText    = s.Of(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
	searchHintText      = s.Of(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
	searchSuggestionRow = s.Of(
		s.Width(s.Fill), s.Height(46), s.Padding(4, 10),
		s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8), s.Radius(6),
		s.Hover(s.Background(s.Palette.SurfaceHover)), s.Cursor(s.CursorPointer),
	)
	searchSuggestionName = s.Of(s.FontSize(13), s.FontWeight(s.Semibold), s.SingleLine(true))
	searchSuggestionSub  = s.Of(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
	searchRecentRow      = s.Of(
		s.Width(s.Fill), s.MinHeight(38), s.Padding(6, 10),
		s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8), s.Radius(6),
		s.Hover(s.Background(s.Palette.SurfaceHover)), s.Cursor(s.CursorPointer),
	)
	searchRecentText = s.Of(s.FontSize(13), s.SingleLine(true), s.Grow(1))
)

func (a *App) openGlobalSearch() {
	a.searchPeer = ""
	a.searchScope.Set("global")
	a.resetSearchFilters()
	a.openSearchDialog()
}

func (a *App) resetSearchFilters() {
	a.searchFilter.Set(model.SearchFilterAll)
	a.searchFrom.Set("")
	a.searchDate.Set("any")
	a.searchSince.Set(time.Time{})
	a.searchFolder.Set(-1)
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
	a.resetSearchFilters()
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
	if scope != "chat" {
		a.searchFromOpen.Set(false)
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
	a.recordRecentSearch(query)
	a.runSearch(query)
}

func (a *App) searchOptions() model.SearchOptions {
	opts := model.SearchOptions{
		Filter:  a.searchFilter.Peek(),
		MinDate: a.searchSince.Peek(),
	}
	if a.searchScope.Peek() == "chat" {
		opts.From = model.PeerKey(a.searchFrom.Peek())
		opts.FolderID = -1
	} else {
		opts.FolderID = a.searchFolder.Peek()
	}
	return opts
}

func (a *App) runSearch(query string) {
	opts := a.searchOptions()
	if a.searchScope.Peek() == "chat" && a.searchPeer != "" {
		peer := a.reg.Peer(a.searchPeer)
		if peer == nil {
			a.OnChatSearchFailed(a.searchPeer, query, opts, nil, false)
			return
		}
		a.service.SearchChat(peer, query, opts)
		return
	}
	a.service.SearchMessages(query, opts)
}

func (a *App) OnSearchResults(query string, opts model.SearchOptions, messages []*model.Message, done bool, more bool) {
	if a.searchScope.Peek() != "global" || opts != a.searchOptions() {
		return
	}
	if strings.TrimSpace(query) != strings.TrimSpace(a.searchQuery.Peek()) {
		return
	}
	a.applySearchResults(messages, done, more)
}

func (a *App) OnSearchFailed(query string, opts model.SearchOptions, _ error, more bool) {
	if a.searchScope.Peek() != "global" || opts != a.searchOptions() {
		return
	}
	if strings.TrimSpace(query) != strings.TrimSpace(a.searchQuery.Peek()) {
		return
	}
	a.searchFailed(more)
}

func (a *App) OnChatSearchResults(peer model.PeerKey, query string, opts model.SearchOptions, messages []*model.Message, done bool, more bool) {
	if a.searchScope.Peek() != "chat" || peer != a.searchPeer || opts != a.searchOptions() {
		return
	}
	if strings.TrimSpace(query) != strings.TrimSpace(a.searchQuery.Peek()) {
		return
	}
	a.applySearchResults(messages, done, more)
}

func (a *App) OnChatSearchFailed(peer model.PeerKey, query string, opts model.SearchOptions, _ error, more bool) {
	if a.searchScope.Peek() != "chat" || peer != a.searchPeer || opts != a.searchOptions() {
		return
	}
	if strings.TrimSpace(query) != strings.TrimSpace(a.searchQuery.Peek()) {
		return
	}
	a.searchFailed(more)
}

func (a *App) restartSearch() {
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

func (a *App) searchFilterChanged(filter model.SearchFilter) {
	a.searchFilter.Set(filter)
	a.restartSearch()
}

func (a *App) setSearchDate(preset string) {
	now := time.Now()
	var since time.Time
	switch preset {
	case "week":
		since = now.AddDate(0, 0, -7)
	case "month":
		since = now.AddDate(0, -1, 0)
	case "year":
		since = now.AddDate(-1, 0, 0)
	default:
		preset = "any"
	}
	a.searchDate.Set(preset)
	a.searchSince.Set(since)
	a.restartSearch()
}

func (a *App) setSearchFolder(folderID int) {
	a.searchFolder.Set(folderID)
	a.restartSearch()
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
		a.service.SearchChatMore(peer, query, a.searchOptions())
		return
	}
	a.service.SearchMessagesMore(query, a.searchOptions())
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
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(6)).Children(func() {
			ui.Show(func() bool {
				return a.searchScope.Get() == "chat" && a.searchFromAvailable()
			}, func() {
				a.searchOptionChip(
					func() string { return i18n.Tf("search.fromChip", a.searchFromLabel()) },
					func() bool { return a.searchFrom.Get() != "" },
					a.openSearchFromPicker,
					nil,
				)
			})
			a.searchOptionChip(
				func() string { return i18n.Tf("search.dateChip", a.searchDateLabel()) },
				func() bool { return a.searchDate.Get() != "any" },
				nil,
				a.openSearchDateMenu,
			)
			ui.Show(func() bool { return a.searchScope.Get() == "global" }, func() {
				a.searchOptionChip(
					func() string { return i18n.Tf("search.folderChip", a.searchFolderLabel()) },
					func() bool { return a.searchFolder.Get() >= 0 },
					nil,
					a.openSearchFolderMenu,
				)
			})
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
		a.searchSuggestionsView()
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

func (a *App) searchOptionChip(label func() string, active func() bool, onClick func(), menu func(*ui.Menu)) {
	el := ui.Box().Style(
		searchScopeChipStyle,
		s.Direction(s.Horizontal), s.Gap(4),
		s.Background(s.Palette.Surface),
		s.Hover(s.Background(s.Palette.SurfaceHover)),
	)
	el.Children(func() {
		ui.Text(label).Style(
			s.FontSize(12), s.FontWeight(s.Semibold), s.SingleLine(true),
			s.TextColor(func() s.Color {
				if active() {
					return s.Palette.Accent
				}
				return s.Palette.TextMuted
			}),
		)
		ui.Icon(iconDown).Style(s.Width(10), s.Height(10), s.TextColor(s.Palette.TextMuted))
	})
	if menu != nil {
		el.Menu(menu)
	} else if onClick != nil {
		el.OnClick(onClick)
	}
}

func (a *App) searchFromLabel() string {
	key := model.PeerKey(a.searchFrom.Peek())
	if key == "" {
		return i18n.T("search.fromAnyone")
	}
	if peer := a.reg.Peer(key); peer != nil {
		return peer.DisplayName()
	}
	return string(key)
}

func (a *App) searchDateLabel() string {
	switch a.searchDate.Peek() {
	case "week":
		return i18n.T("search.dateWeek")
	case "month":
		return i18n.T("search.dateMonth")
	case "year":
		return i18n.T("search.dateYear")
	default:
		return i18n.T("search.dateAny")
	}
}

func (a *App) searchFolderLabel() string {
	switch id := a.searchFolder.Peek(); id {
	case -1:
		return i18n.T("search.folderAll")
	case 0:
		return i18n.T("chats.title")
	case 1:
		return i18n.T("chats.archive")
	default:
		for _, folder := range a.folders.Peek() {
			if folder.ID == id {
				return searchFolderName(folder)
			}
		}
		return i18n.T("search.folder")
	}
}

func searchFolderName(folder model.Folder) string {
	if folder.Emoticon != "" {
		return folder.Emoticon + " " + folder.Title
	}
	return folder.Title
}

func (a *App) openSearchDateMenu(menu *ui.Menu) {
	styleMenu(menu)
	options := []struct {
		key   string
		label string
	}{
		{key: "any", label: i18n.T("search.dateAny")},
		{key: "week", label: i18n.T("search.dateWeek")},
		{key: "month", label: i18n.T("search.dateMonth")},
		{key: "year", label: i18n.T("search.dateYear")},
	}
	for _, option := range options {
		option := option
		menu.Item(option.label).
			Radio(a.searchDate.Peek() == option.key).
			OnClick(func() { a.setSearchDate(option.key) })
	}
}

func (a *App) openSearchFolderMenu(menu *ui.Menu) {
	styleMenu(menu)
	current := a.searchFolder.Peek()
	menu.Item(i18n.T("search.folderAll")).Radio(current < 0).OnClick(func() { a.setSearchFolder(-1) })
	menu.Separator()
	menu.Item(i18n.T("chats.title")).Radio(current == 0).OnClick(func() { a.setSearchFolder(0) })
	menu.Item(i18n.T("chats.archive")).Radio(current == 1).OnClick(func() { a.setSearchFolder(1) })
	for _, folder := range a.folders.Peek() {
		folder := folder
		menu.Item(searchFolderName(folder)).
			Radio(current == folder.ID).
			OnClick(func() { a.setSearchFolder(folder.ID) })
	}
}

func (a *App) searchFromAvailable() bool {
	peer := a.reg.Peer(a.searchPeer)
	return peer != nil && (peer.Kind == model.PeerUser || peer.IsChannel)
}

func (a *App) openSearchFromPicker() {
	peer := a.reg.Peer(a.searchPeer)
	if peer == nil || a.searchScope.Peek() != "chat" || !a.searchFromAvailable() {
		return
	}
	if !a.service.IsReady() {
		a.toast(i18n.T("auth.connecting"))
		return
	}
	a.searchFromPeer = peer.Key
	a.searchFromSeq++
	seq := a.searchFromSeq
	a.searchFromQuery.Set("")
	a.searchFromList.Set(nil)
	a.searchFromLoading.Set(true)
	a.searchFromOpen.Set(true)
	if peer.IsChannel {
		a.service.LoadMembers(peer)
	} else {
		members := make([]*model.Peer, 0, 2)
		if self := a.reg.Self; self != nil {
			members = append(members, self)
		}
		if peer.Kind == model.PeerUser && !peer.IsSelf {
			members = append(members, peer)
		}
		a.searchFromList.Set(members)
		a.searchFromLoading.Set(false)
	}
	if a.ctx != nil {
		a.ctx.After(50*time.Millisecond, func() {
			if a.searchFromEl.Valid() {
				a.searchFromEl.Focus()
			}
		})
		a.ctx.After(8*time.Second, func() {
			if seq == a.searchFromSeq && a.searchFromOpen.Peek() {
				a.searchFromLoading.Set(false)
			}
		})
	}
}

func (a *App) closeSearchFromPicker() {
	a.searchFromOpen.Set(false)
}

func (a *App) filteredSearchFrom() []*model.Peer {
	members := a.searchFromList.Get()
	query := strings.ToLower(strings.TrimSpace(a.searchFromQuery.Get()))
	if query == "" {
		return members
	}
	out := make([]*model.Peer, 0, len(members))
	for _, member := range members {
		if member == nil {
			continue
		}
		if strings.Contains(strings.ToLower(member.DisplayName()), query) ||
			strings.Contains(strings.ToLower(member.Username), query) {
			out = append(out, member)
		}
	}
	return out
}

func (a *App) selectSearchFrom(member *model.Peer) {
	if member == nil {
		return
	}
	a.reg.UpsertPeer(member)
	a.searchFrom.Set(string(member.Key))
	a.searchFromOpen.Set(false)
	a.restartSearch()
}

func (a *App) clearSearchFrom() {
	a.searchFrom.Set("")
	a.searchFromOpen.Set(false)
	a.restartSearch()
}

func (a *App) searchFromDialog() {
	ui.Dialog(a.searchFromOpen, func(panel ui.Element) {
		panel.Label(i18n.T("search.fromTitle"))
		panel.Style(
			s.Width(s.Percent(92)), s.MaxWidth(460),
			s.Height(s.Percent(70)), s.MaxHeight(600),
			s.Padding(18), s.Gap(10),
		)
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Text(i18n.T("search.fromTitle")).Style(
				s.FontSize(19), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text), s.Grow(1),
			)
			a.iconButton(iconClose, 32, a.closeSearchFromPicker)
		})
		ui.TextInput(a.searchFromQuery).
			Placeholder(i18n.T("chat.searchMembers")).
			Style(searchDialogField).
			Label(i18n.T("chat.searchMembers")).
			Ref(&a.searchFromEl)
		ui.Row().Style(memberRowStyle).Children(func() {
			ui.Text(i18n.T("search.fromAnyone")).Style(memberName)
			ui.Show(func() bool { return a.searchFrom.Get() == "" }, func() {
				ui.Icon(iconCheck).Style(s.Width(16), s.Height(16), s.TextColor(s.Palette.Accent))
			})
		}).OnClick(a.clearSearchFrom)
		ui.Box().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(func() {
			ui.Show(func() bool { return a.searchFromLoading.Get() }, func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(8)).Children(func() {
					ui.Spinner()
					ui.Text(i18n.T("chats.loading")).Style(searchHintText)
				})
			}, func() {
				ui.List(func() []*model.Peer { return a.filteredSearchFrom() },
					func(member *model.Peer) string {
						if member == nil {
							return ""
						}
						return string(member.Key)
					},
					func(member *model.Peer, _ ui.ListRow) {
						a.searchFromRow(member)
					}).
					EstimatedRowHeight(54).
					RowStyle(s.Of(s.Width(s.Fill), s.Height(54))).
					Style(s.Width(s.Fill), s.Height(s.Fill)).
					Label(i18n.T("search.fromTitle")).
					Children(func() {
						ui.Text(i18n.T("chats.noResults")).Style(searchHintText)
					})
			})
		})
	})
}

func (a *App) searchFromRow(member *model.Peer) {
	if member == nil {
		return
	}
	row := ui.Row().Style(memberRowStyle)
	row.Children(func() {
		a.avatarView(member, 36)
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
			ui.Text(func() string {
				member.Sig.Get()
				return member.DisplayName()
			}).Style(memberName)
			ui.Text(func() string {
				member.Sig.Get()
				if member.Username != "" {
					return "@" + member.Username
				}
				return member.Phone
			}).Style(memberSub)
		})
		ui.Show(func() bool { return a.searchFrom.Get() == string(member.Key) }, func() {
			ui.Icon(iconCheck).Style(s.Width(16), s.Height(16), s.TextColor(s.Palette.Accent))
		})
	})
	row.OnClick(func() { a.selectSearchFrom(member) })
}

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
