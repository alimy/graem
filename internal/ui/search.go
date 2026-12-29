package appui

import (
	"fmt"
	"strings"
	"time"

	"github.com/alimy/graem/internal/i18n"
	"github.com/alimy/graem/internal/model"
	s "github.com/egoist/mygo/style"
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
