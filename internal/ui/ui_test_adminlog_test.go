package appui

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/config"
	"github.com/alimy/graem/internal/model"
)

func TestAdminLogDialogLoadsAndSearches(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	alice := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Alice"}
	channel := &model.Peer{Key: model.ChannelKey(42), Kind: model.PeerChannel, ID: 42, AccessHash: 43, Title: "Channel", IsChannel: true}
	events := []model.AdminLogEvent{
		{ID: 1, Date: time.Now(), Actor: alice.Key, Kind: "change_title", Prev: "Old", New: "New Title"},
		{ID: 2, Date: time.Now(), Actor: alice.Key, Kind: "slow_mode", New: "60"},
	}
	svc := &fakeService{ready: true, self: self, adminLogEvents: events, adminLogPeers: []*model.Peer{alice}}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(alice)
	a.reg.UpsertPeer(channel)
	a.reg.Self = self
	a.OnReady(self)
	tt := ui.NewTester(a.View, 1000, 720)
	tt.Frame()
	a.openAdminLog(channel)
	for i := 0; i < 200 && (a.adminLogLoading.Peek() || len(a.adminLogItems.Peek()) == 0); i++ {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
	}
	tt.Frame()
	if svc.adminLogPeer != channel.Key || !tt.HasText("New Title") || !tt.HasText("changed title to “New Title”") ||
		!tt.HasText("Alice") {
		t.Fatalf("admin log = peer=%q texts=%v", svc.adminLogPeer, tt.Texts())
	}
	a.adminLogQuery.Set("kick")
	a.loadAdminLog()
	for i := 0; i < 200 && svc.adminLogQuery != "kick"; i++ {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
	}
	if svc.adminLogQuery != "kick" {
		t.Fatalf("admin log query = %q", svc.adminLogQuery)
	}
}

func TestAdminLogEventFilters(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	a := newTestApp(&cfg, &fakeService{ready: true}, Hooks{})
	a.adminLogItems.Set([]model.AdminLogEvent{
		{ID: 1, Kind: "change_title"},
		{ID: 2, Kind: "delete_message"},
		{ID: 3, Kind: "invite"},
		{ID: 4, Kind: "slow_mode"},
	})
	for filter, want := range map[string]int{"all": 4, "info": 1, "messages": 1, "members": 1, "settings": 1} {
		a.adminLogFilter.Set(filter)
		if got := len(a.filteredAdminLogEvents()); got != want {
			t.Fatalf("filter %q = %d, want %d", filter, got, want)
		}
	}
}
