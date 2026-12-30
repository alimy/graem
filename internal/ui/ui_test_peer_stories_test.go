package appui

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/config"
	"github.com/alimy/graem/internal/model"
)

func TestOpenPeerStoriesShowsViewer(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	alice := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Alice"}
	story := model.NewMessage()
	story.ID = 7
	story.StoryID = 7
	story.Peer = alice.Key
	story.From = alice.Key
	story.Date = time.Now()
	story.Media = model.Media{
		Kind: model.MediaPhoto, Width: 720, Height: 1280,
		Location: model.MediaLocation{Kind: model.LocationPhoto, PhotoID: 77, AccessHash: 9},
	}
	svc := &fakeService{ready: true, self: self, peerStories: []*model.Message{story}}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(alice)
	a.reg.Self = self
	a.OnReady(self)
	a.selected.Set(string(alice.Key))
	a.infoDialogOpen.Set(true)
	tt := ui.NewTester(a.View, 900, 640)
	tt.Frame()
	if !tt.HasText("Stories") {
		t.Fatalf("stories button missing: %v", tt.Texts())
	}
	a.openPeerStories(alice)
	for i := 0; i < 200 && !a.viewerOpen.Peek(); i++ {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
	}
	for i := 0; i < 200 && svc.readStoryID != 7; i++ {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
	}
	if svc.peerStoriesPeer != alice.Key || !a.viewerOpen.Peek() || a.viewerCount.Peek() != 1 ||
		svc.readStoryPeer != alice.Key || svc.readStoryID != 7 {
		t.Fatalf("peer stories = %q open=%v count=%d read=%q/%d", svc.peerStoriesPeer, a.viewerOpen.Peek(), a.viewerCount.Peek(), svc.readStoryPeer, svc.readStoryID)
	}
}
