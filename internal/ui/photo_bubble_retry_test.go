package appui

import (
	"testing"
	"time"

	"github.com/alimy/graem/internal/config"
	"github.com/alimy/graem/internal/model"
	"github.com/egoist/mygo/ui"
)

func TestPhotoBubbleLoadErrorRetry(t *testing.T) {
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
	id := time.Now().UnixNano()
	m := model.NewMessage()
	m.ID = 1
	m.Peer = alice.Key
	m.From = alice.Key
	m.Date = time.Now()
	m.Media = model.Media{Kind: model.MediaPhoto, Width: 400, Height: 300, Location: model.MediaLocation{Kind: model.LocationPhoto, PhotoID: id, AccessHash: id + 1}}
	a.selected.Set(string(alice.Key))
	a.OnHistory(alice.Key, 0, []*model.Message{m}, true, false)
	tt := ui.NewTester(a.View, 800, 600)
	waitFor(t, func() bool {
		tt.Advance(20 * time.Millisecond)
		tt.Frame()
		return tt.HasText("Could not load this photo.")
	})
	if err := tt.Click("Photo"); err != nil {
		t.Fatalf("open failed photo viewer: %v", err)
	}
	waitFor(t, func() bool {
		tt.Advance(20 * time.Millisecond)
		tt.Frame()
		return a.viewerOpen.Peek() && tt.HasText("Retry")
	})
	svc.download = gradientPNG(t, 400, 300)
	if err := tt.Click("Retry"); err != nil {
		t.Fatalf("click retry: %v", err)
	}
	waitFor(t, func() bool {
		tt.Advance(20 * time.Millisecond)
		tt.Frame()
		return a.media.Get(m.Media.Location, 1600).Peek() != nil
	})
}
