package appui

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/config"
	"github.com/alimy/graem/internal/model"
)

func TestBlockedUsersSettingsDialog(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	alice := &model.Peer{Key: model.UserKey(8), Kind: model.PeerUser, ID: 8, Title: "Alice", Blocked: true}
	svc := &fakeService{ready: true, self: self}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(alice)
	a.reg.Self = self
	a.OnReady(self)
	a.screen.Set(ScreenMain)
	a.OpenSettings()
	a.settingsPage.Set("privacy")
	tt := ui.NewTester(a.View, 1000, 720)
	tt.Frame()
	if !tt.HasText("Blocked users") || !tt.HasText("1 blocked") {
		t.Fatalf("privacy blocked row missing: %v", tt.Texts())
	}
	a.openBlockedUsers()
	tt.Frame()
	if !a.blockedOpen.Peek() || !tt.HasText("Alice") {
		t.Fatalf("blocked dialog = open %v texts %v", a.blockedOpen.Peek(), tt.Texts())
	}
	if err := tt.Click("Unblock user"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if svc.blockCalls != 1 || svc.blockedValue {
		t.Fatalf("unblock = calls %d value %v", svc.blockCalls, svc.blockedValue)
	}
	a.OnPeerBlocked(alice.Key, false)
	tt.Frame()
	if tt.HasText("Alice") || !tt.HasText("No blocked users.") {
		t.Fatalf("blocked dialog after unblock: %v", tt.Texts())
	}
}
