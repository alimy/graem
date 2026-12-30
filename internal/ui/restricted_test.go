package appui

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/config"
	"github.com/alimy/graem/internal/model"
)

func TestRestrictedMembersDialogAndUnban(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	channel := &model.Peer{
		Key: model.ChannelKey(42), Kind: model.PeerChannel, ID: 42, AccessHash: 43,
		Title: "Group", IsGroup: true,
	}
	alice := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Alice"}
	svc := &fakeService{ready: true, restricted: []*model.Peer{alice}}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(channel)
	a.reg.UpsertPeer(alice)
	a.reg.Dialogs = []*model.Dialog{model.NewDialog(channel)}
	a.ready.Set(true)
	a.selected.Set(string(channel.Key))
	tt := ui.NewTester(a.View, 900, 640)
	tt.Frame()
	a.openRestricted(channel)
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) && (a.restrictedLoading.Peek() || a.restrictedPeers.Peek() == nil) {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
	}
	tt.Frame()
	if svc.restrictedPeer != channel.Key || !a.restrictedOpen.Peek() || !tt.HasText("Alice") {
		t.Fatalf("restricted = peer %q open %v texts=%v", svc.restrictedPeer, a.restrictedOpen.Peek(), tt.Texts())
	}
	a.unbanMember(alice)
	deadline = time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) && len(a.restrictedPeers.Peek()) > 0 {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
	}
	if len(a.restrictedPeers.Peek()) > 0 {
		t.Fatal("restricted member not removed after unban")
	}
	if svc.unbanPeer != channel.Key || svc.unbanMember != alice.Key {
		t.Fatalf("unban = %q %q", svc.unbanPeer, svc.unbanMember)
	}
	a.closeRestricted()
}
