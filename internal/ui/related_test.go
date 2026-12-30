package appui

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/config"
	"github.com/alimy/graem/internal/model"
)

func TestCommonChatsDialog(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	alice := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Alice"}
	group := &model.Peer{Key: model.ChannelKey(42), Kind: model.PeerChannel, ID: 42, AccessHash: 43, Title: "Friends", IsGroup: true}
	svc := &fakeService{ready: true, self: self, related: []*model.Peer{group}}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(alice)
	a.reg.Self = self
	a.OnReady(self)
	a.reg.Dialogs = []*model.Dialog{model.NewDialog(alice)}
	a.selected.Set(string(alice.Key))
	tt := ui.NewTester(a.View, 900, 640)
	tt.Frame()
	a.openRelated(alice, "common")
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) && (a.relatedLoading.Peek() || a.relatedPeers.Peek() == nil) {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
	}
	tt.Frame()
	if svc.relatedPeer != alice.Key || svc.relatedKind != "common" || !a.relatedOpen.Peek() {
		t.Fatalf("related = peer %q kind %q open %v", svc.relatedPeer, svc.relatedKind, a.relatedOpen.Peek())
	}
	if !tt.HasText("Friends") || !tt.HasText("Common chats") {
		t.Fatalf("related texts = %v", tt.Texts())
	}
	a.closeRelated()
}
