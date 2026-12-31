package appui

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/config"
	"github.com/alimy/graem/internal/model"
)

func TestStoryArchiveListsViewsAndDeletes(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	story := model.NewMessage()
	story.ID = 9
	story.StoryID = 9
	story.Peer = self.Key
	story.From = self.Key
	story.Date = time.Now()
	story.Text = "archived story"
	story.Media = model.Media{
		Kind: model.MediaPhoto, Width: 720, Height: 1280,
		Location: model.MediaLocation{Kind: model.LocationPhoto, PhotoID: 11, AccessHash: 12},
	}
	svc := &fakeService{ready: true, self: self, archiveStories: []*model.Message{story}}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.Self = self
	a.OnReady(self)
	tt := ui.NewTester(a.View, 900, 640)
	tt.Frame()
	a.openStoryArchive()
	for i := 0; i < 200 && (a.storyArchiveLoad.Peek() || len(a.storyArchiveItems.Peek()) == 0); i++ {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
	}
	if svc.archivePeer != self.Key || !a.storyArchiveOpen.Peek() || !tt.HasText("archived story") {
		t.Fatalf("archive = %q open=%v texts=%v", svc.archivePeer, a.storyArchiveOpen.Peek(), tt.Texts())
	}
	if err := tt.Click("View"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !a.viewerOpen.Peek() || a.viewerMsg.Peek() != story {
		t.Fatalf("archive view = open=%v msg=%+v", a.viewerOpen.Peek(), a.viewerMsg.Peek())
	}
	a.closePhotoViewer()
	a.toggleStoryPin(story)
	for i := 0; i < 200 && (svc.pinnedStoryID == 0 || !story.Pinned); i++ {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
	}
	if svc.pinnedStoryPeer != self.Key || svc.pinnedStoryID != 9 || !svc.pinnedStoryValue || !story.Pinned {
		t.Fatalf("pin story = %q %d %v pinned=%v", svc.pinnedStoryPeer, svc.pinnedStoryID, svc.pinnedStoryValue, story.Pinned)
	}
	a.deleteStoryNow(story)
	for i := 0; i < 200 && len(a.storyArchiveItems.Peek()) != 0; i++ {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
	}
	if svc.deletedStoriesPeer != self.Key || len(svc.deletedStoryIDs) != 1 || svc.deletedStoryIDs[0] != 9 {
		t.Fatalf("deleted stories = %q %v", svc.deletedStoriesPeer, svc.deletedStoryIDs)
	}
	if len(a.storyArchiveItems.Peek()) != 0 {
		t.Fatalf("archive after delete = %+v", a.storyArchiveItems.Peek())
	}
}
