package appui

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/config"
	"github.com/alimy/graem/internal/model"
)

func TestStoryViewerAutoAdvance(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	alice := &model.Peer{Key: model.UserKey(8), Kind: model.PeerUser, ID: 8, Title: "Alice"}
	a := newTestApp(&cfg, &fakeService{ready: true, self: self}, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(alice)
	a.reg.Self = self
	a.OnReady(self)
	story := func(id int) *model.Message {
		m := model.NewMessage()
		m.ID = id
		m.StoryID = id
		m.Peer = alice.Key
		m.From = alice.Key
		m.Date = time.Now()
		m.Media = model.Media{
			Kind: model.MediaPhoto, Width: 720, Height: 1280,
			Location: model.MediaLocation{Kind: model.LocationPhoto, PhotoID: int64(id), AccessHash: 1},
		}
		return m
	}
	s1, s2 := story(1), story(2)
	tt := ui.NewTester(a.View, 900, 640)
	tt.Frame()
	a.showPhotoViewer([]*model.Message{s1, s2}, 0)
	tt.Frame()
	tt.Advance(6 * time.Second)
	tt.Frame()
	if a.viewerIndex.Peek() != 1 {
		t.Fatalf("story auto advance index = %d", a.viewerIndex.Peek())
	}
	tt.Advance(6 * time.Second)
	tt.Frame()
	if a.viewerIndex.Peek() != 1 || !a.viewerOpen.Peek() {
		t.Fatalf("last story = index %d open %v", a.viewerIndex.Peek(), a.viewerOpen.Peek())
	}
}
