package appui

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/config"
	"github.com/alimy/graem/internal/model"
)

func TestPinnedMessagesList(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	alice := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Alice"}
	msg := model.NewMessage()
	msg.ID = 5
	msg.Peer = alice.Key
	msg.From = alice.Key
	msg.Date = time.Now()
	msg.Text = "pinned hello"
	msg.Pinned = true
	svc := &fakeService{ready: true, self: self, pinnedList: []*model.Message{msg}}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(alice)
	a.reg.Self = self
	a.OnReady(self)
	a.reg.Dialogs = []*model.Dialog{model.NewDialog(alice)}
	a.selected.Set(string(alice.Key))
	a.OnHistory(alice.Key, 0, []*model.Message{msg}, true, false)
	tt := ui.NewTester(a.View, 900, 640)
	tt.Frame()
	a.openPinnedList(alice)
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) && (a.pinnedListLoading.Peek() || a.pinnedListItems.Peek() == nil) {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
	}
	tt.Frame()
	if svc.pinnedListPeer != alice.Key || !tt.HasText("pinned hello") {
		t.Fatalf("pinned list = peer %q texts=%v", svc.pinnedListPeer, tt.Texts())
	}
	a.unpinListItem(msg)
	if msg.Pinned || len(a.pinnedListItems.Peek()) != 0 {
		t.Fatalf("unpin pinned=%v items=%d", msg.Pinned, len(a.pinnedListItems.Peek()))
	}
	msg.Pinned = true
	a.pinnedListItems.Set([]*model.Message{msg})
	a.unpinAllPinnedItems()
	deadline = time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) && (svc.unpinnedAllPeer != alice.Key || len(a.pinnedListItems.Peek()) != 0) {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
	}
	if msg.Pinned {
		t.Fatal("unpin all did not clear message pin")
	}
	a.closePinnedList()
}
