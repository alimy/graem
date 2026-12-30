package appui

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/config"
	"github.com/alimy/graem/internal/model"
)

func TestStoryViewersDialog(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	alice := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Alice"}
	svc := &fakeService{ready: true, self: self, storyViewsPeers: []*model.Peer{alice}, storyViews: &model.StoryViews{
		ViewsCount: 12, ForwardsCount: 2, ReactionsCount: 3,
		Viewers: []model.StoryViewer{{Peer: alice.Key, Date: time.Now(), Emoji: "❤️"}},
	}}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(alice)
	a.reg.Self = self
	a.OnReady(self)
	story := model.NewMessage()
	story.ID = 3
	story.Peer = self.Key
	story.From = self.Key
	story.StoryID = 9
	story.Media.Kind = model.MediaPhoto
	tt := ui.NewTester(a.View, 900, 640)
	tt.Frame()
	a.openStoryViews(story)
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) && (a.storyViewsLoading.Peek() || a.storyViewsData.Peek() == nil) {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
	}
	tt.Frame()
	if svc.storyViewsPeer != self.Key || svc.storyViewsID != 9 || !a.storyViewsOpen.Peek() {
		t.Fatalf("story views = peer %q id %d open %v", svc.storyViewsPeer, svc.storyViewsID, a.storyViewsOpen.Peek())
	}
	if !tt.HasText("12") || !tt.HasText("Alice") || !tt.HasText("❤️") {
		t.Fatalf("story views texts = %v", tt.Texts())
	}
	a.closeStoryViews()
}
