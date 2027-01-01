package appui

import (
	"testing"
	"time"

	"github.com/alimy/graem/internal/config"
	"github.com/alimy/graem/internal/model"
	"github.com/egoist/mygo/ui"
)

func TestForwardOptionsPassedToService(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	bob := &model.Peer{Key: model.UserKey(8), Kind: model.PeerUser, ID: 8, Title: "Bob"}
	peer := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Alice"}
	svc := &fakeService{ready: true, self: self}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(bob)
	a.reg.UpsertPeer(peer)
	a.reg.Self = self
	a.OnReady(self)
	a.reg.Dialogs = []*model.Dialog{model.NewDialog(peer), model.NewDialog(bob)}
	m := model.NewMessage()
	m.ID = 5
	m.Peer = peer.Key
	m.From = peer.Key
	m.Date = time.Now()
	m.Text = "hello"
	a.openForward(m)
	tt := ui.NewTester(a.View, 900, 640)
	tt.Frame()
	a.forwardDropAuthor.Set(true)
	a.forwardDropCaptions.Set(true)
	a.forwardSilent.Set(true)
	tt.Frame()
	a.forwardTo(bob)
	waitFor(t, func() bool { return len(svc.forwards) == 1 })
	if got := svc.forwards[0].opts; !got.DropAuthor || !got.DropCaptions || !got.Silent {
		t.Fatalf("forward opts = %+v", got)
	}
}
