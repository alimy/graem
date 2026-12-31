package appui

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/config"
	"github.com/alimy/graem/internal/model"
)

func TestChatHeaderBackReturnsToPreviousChat(t *testing.T) {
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
	a.OnReady(self)
	a.openChat(alice.Key)
	tt := ui.NewTester(a.View, 900, 640)
	tt.Frame()
	if _, ok := tt.Find("Back"); ok {
		t.Fatal("back button should be hidden without history")
	}
	a.openServicePeer(bob.Key)
	tt.Frame()
	waitFor(t, func() bool {
		tt.Frame()
		return a.selected.Peek() == string(bob.Key) && a.openedKey == bob.Key
	})
	if _, ok := tt.Find("Back"); !ok {
		t.Fatalf("back button missing after opening linked chat: %v", tt.Texts())
	}
	a.openServicePeer(carol.Key)
	tt.Frame()
	waitFor(t, func() bool {
		tt.Frame()
		return a.selected.Peek() == string(carol.Key) && a.openedKey == carol.Key
	})
	if err := tt.Click("Back"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, func() bool {
		tt.Frame()
		return a.selected.Peek() == string(bob.Key) && a.openedKey == bob.Key
	})
	if err := tt.Click("Back"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, func() bool {
		tt.Frame()
		return a.selected.Peek() == string(alice.Key) && a.openedKey == alice.Key
	})
	if _, ok := tt.Find("Back"); ok {
		t.Fatal("back button should disappear at start of history")
	}
}
