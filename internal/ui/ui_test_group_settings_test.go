package appui

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/config"
	"github.com/alimy/graem/internal/model"
)

func TestGroupDefaultPermissionsAndSlowMode(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	group := &model.Peer{Key: model.ChannelKey(42), Kind: model.PeerChannel, ID: 42, AccessHash: 43, Title: "Group", IsGroup: true}
	perms := model.DefaultGroupPermissions()
	perms.SendMessages = false
	svc := &fakeService{ready: true, self: self, groupPerms: perms, groupSlow: 60}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(group)
	a.reg.Self = self
	a.OnReady(self)
	tt := ui.NewTester(a.View, 900, 700)
	tt.Frame()
	a.openGroupEditor(group)
	for i := 0; i < 200 && (a.groupPermsLoading.Peek() || a.groupSlowMode.Peek() != 60); i++ {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
	}
	if a.groupPerm[0].Peek() || !a.groupPerm[1].Peek() || a.groupSlowMode.Peek() != 60 {
		t.Fatalf("loaded group settings = %v %v slow=%d", a.groupPerm[0].Peek(), a.groupPerm[1].Peek(), a.groupSlowMode.Peek())
	}
	if !tt.HasText("What can members of this group do?") || !tt.HasText("Slow mode") || !tt.HasText("1 minute") {
		t.Fatalf("group settings UI missing: %v", tt.Texts())
	}
	a.groupPerm[1].Set(false)
	a.groupSlowMode.Set(300)
	a.saveGroupInfo()
	for i := 0; i < 200 && svc.savedSlowSeconds != 300; i++ {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
	}
	if svc.savedGroupPeer != group.Key || svc.savedGroupPerms.SendMedia || svc.savedGroupPerms.SendMessages ||
		svc.savedSlowPeer != group.Key || svc.savedSlowSeconds != 300 {
		t.Fatalf("saved group settings = %q %+v slow=%q/%d", svc.savedGroupPeer, svc.savedGroupPerms, svc.savedSlowPeer, svc.savedSlowSeconds)
	}
}
