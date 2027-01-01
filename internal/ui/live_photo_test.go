package appui

import (
	"testing"
	"time"

	"github.com/alimy/graem/internal/config"
	"github.com/alimy/graem/internal/model"
	"github.com/egoist/mygo/ui"
)

func TestLivePhotoBadgeAndViewerPlay(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	alice := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Alice"}
	a := newTestApp(&cfg, &fakeService{ready: true, self: self}, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(alice)
	a.reg.Self = self
	a.OnReady(self)
	m := model.NewMessage()
	m.ID = 1
	m.Peer = alice.Key
	m.From = alice.Key
	m.Date = time.Now()
	m.Media = model.Media{
		Kind: model.MediaPhoto, Width: 640, Height: 480,
		Location:     model.MediaLocation{Kind: model.LocationPhoto, PhotoID: 1, AccessHash: 2},
		HasLiveVideo: true,
		LiveVideo:    model.MediaLocation{Kind: model.LocationDocument, PhotoID: 20, AccessHash: 21},
		LiveSize:     1234,
	}
	a.selected.Set(string(alice.Key))
	a.OnHistory(alice.Key, 0, []*model.Message{m}, true, false)
	tt := ui.NewTester(a.View, 900, 640)
	tt.Frame()
	if !tt.HasText("Live") {
		t.Fatalf("live photo badge missing: %v", tt.Texts())
	}
	a.openPhoto(m)
	tt.Frame()
	if !a.viewerOpen.Peek() {
		t.Fatal("viewer did not open")
	}
	if err := tt.Click("Play live photo"); err != nil {
		t.Fatalf("live play button missing: %v", err)
	}
	waitFor(t, func() bool {
		tt.Frame()
		return a.videoOpen.Peek()
	})
	if v := a.videoMsg.Peek(); v == nil || v.Media.Kind != model.MediaVideo || v.Media.Location.PhotoID != 20 {
		t.Fatalf("live video message = %+v", v)
	}
	a.closeVideo()
}
