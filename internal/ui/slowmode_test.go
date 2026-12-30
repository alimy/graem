package appui

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/config"
	"github.com/alimy/graem/internal/model"
)

func TestSlowModeHintShown(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	group := &model.Peer{
		Key: model.ChannelKey(42), Kind: model.PeerChannel, ID: 42, AccessHash: 43,
		Title: "Group", IsGroup: true, SlowModeSeconds: 60,
	}
	self := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Kin", IsSelf: true}
	svc := &fakeService{ready: true, self: self}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(group)
	a.reg.Self = self
	a.OnReady(self)
	a.reg.Dialogs = []*model.Dialog{model.NewDialog(group)}
	a.selected.Set(string(group.Key))
	tt := ui.NewTester(a.View, 900, 640)
	tt.Frame()
	if !tt.HasText("Slow mode: one message every") {
		t.Fatalf("slow mode hint missing: %v", tt.Texts())
	}
}
