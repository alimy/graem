package appui

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/config"
	"github.com/alimy/graem/internal/model"
)

func TestRecentSearchesAndSuggestions(t *testing.T) {
	cfg := config.Default()
	saved := 0
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	alice := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Alice", Username: "alice"}
	bob := &model.Peer{Key: model.UserKey(8), Kind: model.PeerUser, ID: 8, Title: "Bob", Username: "bobby"}
	a := newTestApp(&cfg, &fakeService{ready: true, self: self}, Hooks{SaveConfig: func() error {
		saved++
		return nil
	}})
	for _, peer := range []*model.Peer{self, alice, bob} {
		a.reg.UpsertPeer(peer)
	}
	a.reg.Self = self
	a.reg.Dialogs = []*model.Dialog{model.NewDialog(alice), model.NewDialog(bob)}
	a.OnReady(self)
	a.selected.Set(string(alice.Key))

	suggestions := a.localSearchSuggestions("ali")
	if len(suggestions) != 1 || suggestions[0].Key != alice.Key {
		t.Fatalf("suggestions = %v", suggestions)
	}
	if got := a.localSearchSuggestions("bob"); len(got) != 1 || got[0].Key != bob.Key {
		t.Fatalf("bob suggestions = %v", got)
	}

	a.recordRecentSearch("hello")
	a.recordRecentSearch("Hello")
	a.recordRecentSearch("world")
	searches := a.recentSearches.Peek()
	if len(searches) != 2 || searches[0] != "world" || searches[1] != "Hello" {
		t.Fatalf("recent = %v", searches)
	}
	if saved != 3 || len(cfg.RecentSearches) != 2 || cfg.RecentSearches[0] != "world" {
		t.Fatalf("saved = %d %v", saved, cfg.RecentSearches)
	}
	for i := 0; i < 20; i++ {
		a.recordRecentSearch("query" + string(rune('a'+i)))
	}
	if got := len(a.recentSearches.Peek()); got != 10 {
		t.Fatalf("recent cap = %d", got)
	}
	a.clearRecentSearches()
	if len(a.recentSearches.Peek()) != 0 || len(cfg.RecentSearches) != 0 {
		t.Fatal("recent searches not cleared")
	}
}

func TestSearchDialogShowsRecentAndSuggestions(t *testing.T) {
	cfg := config.Default()
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	alice := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Alice", Username: "alice"}
	a := newTestApp(&cfg, &fakeService{ready: true, self: self}, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(alice)
	a.reg.Self = self
	a.reg.Dialogs = []*model.Dialog{model.NewDialog(alice)}
	a.OnReady(self)
	a.selected.Set(string(alice.Key))
	a.recordRecentSearch("dinner plans")
	a.openGlobalSearch()
	tt := ui.NewTester(a.View, 900, 640)
	tt.Frame()
	if !tt.HasText("Recent searches") || !tt.HasText("dinner plans") {
		t.Fatalf("recent searches missing: %v", tt.Texts())
	}
	a.searchQuery.Set("ali")
	a.searchChanged("ali")
	tt.Frame()
	if !tt.HasText("Chats and contacts") {
		t.Fatalf("suggestions missing: %v", tt.Texts())
	}
	a.closeGlobalSearch()
}
