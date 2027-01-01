package appui

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/config"
	"github.com/alimy/graem/internal/model"
)

func TestForwardToMultipleChats(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	alice := &model.Peer{Key: model.UserKey(8), Kind: model.PeerUser, ID: 8, Title: "Alice"}
	bob := &model.Peer{Key: model.UserKey(9), Kind: model.PeerUser, ID: 9, Title: "Bob"}
	carol := &model.Peer{Key: model.UserKey(10), Kind: model.PeerUser, ID: 10, Title: "Carol"}
	svc := &fakeService{ready: true, self: self}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(alice)
	a.reg.UpsertPeer(bob)
	a.reg.UpsertPeer(carol)
	a.reg.Self = self
	a.reg.Dialogs = []*model.Dialog{model.NewDialog(alice), model.NewDialog(bob), model.NewDialog(carol)}
	a.reg.DialogsSig.Set(a.reg.Dialogs)
	a.OnReady(self)
	m := model.NewMessage()
	m.ID = 5
	m.Peer = alice.Key
	m.From = alice.Key
	m.Date = time.Now()
	m.Text = "forward me"
	a.openForward(m)
	tt := ui.NewTester(a.View, 900, 640)
	tt.Advance(60 * time.Millisecond)
	tt.Frame()
	if err := tt.Click("Select multiple"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click("Bob"); err != nil {
		t.Fatal(err)
	}
	a.toggleForwardTarget(carol)
	tt.Frame()
	if !tt.HasText("Forward to 2 chats") {
		t.Fatalf("multi forward footer missing: %v", tt.Texts())
	}
	if err := tt.Click("Forward to 2 chats"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.forwardOpen.Peek() || len(svc.forwards) != 2 {
		t.Fatalf("multi forward = open %v forwards %+v", a.forwardOpen.Peek(), svc.forwards)
	}
	if svc.forwards[0].to != bob.Key || svc.forwards[1].to != carol.Key {
		t.Fatalf("targets = %+v", svc.forwards)
	}
}
