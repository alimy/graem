package appui

import (
	"testing"
	"time"

	"github.com/alimy/graem/internal/config"
	"github.com/alimy/graem/internal/model"
	"github.com/egoist/mygo/ui"
)

func TestSelectionBarSelectAll(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	alice := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Alice"}
	svc := &fakeService{ready: true, self: self}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(alice)
	a.reg.Self = self
	a.OnReady(self)
	a.selected.Set(string(alice.Key))
	msg := func(id int, text string) *model.Message {
		m := model.NewMessage()
		m.ID = id
		m.Peer = alice.Key
		m.From = alice.Key
		m.Date = time.Now()
		m.Text = text
		return m
	}
	a.OnHistory(alice.Key, 0, []*model.Message{msg(1, "one"), msg(2, "two"), msg(3, "three")}, true, false)
	a.startSelection(alice.Key, 1)
	tt := ui.NewTester(a.View, 900, 640)
	tt.Frame()
	if err := tt.Click("Select all"); err != nil {
		t.Fatalf("click select all: %v", err)
	}
	h := a.reg.Histories[alice.Key]
	if h == nil || len(h.SelectedMessages()) != 3 {
		t.Fatalf("selected messages = %d", len(h.SelectedMessages()))
	}
}

func TestChatHeaderTitleOpensInfo(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	peer := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "UniqueHeaderPeer"}
	svc := &fakeService{ready: true, self: self}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(peer)
	a.reg.Self = self
	a.OnReady(self)
	a.selected.Set(string(peer.Key))
	tt := ui.NewTester(a.View, 900, 640)
	tt.Frame()
	if err := tt.Click("UniqueHeaderPeer"); err != nil {
		t.Fatalf("click header title: %v", err)
	}
	if !a.infoDialogOpen.Peek() {
		t.Fatal("chat info dialog did not open")
	}
}
