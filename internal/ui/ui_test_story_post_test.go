package appui

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/config"
	"github.com/alimy/graem/internal/model"
)

func TestStoryPostDialogPublishes(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	svc := &fakeService{ready: true, self: self}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.Self = self
	a.OnReady(self)
	tt := ui.NewTester(a.View, 900, 640)
	tt.Frame()
	a.openStoryPostDialog()
	tt.Frame()
	if !a.storyPostOpen.Peek() || !tt.HasText("Add to story") || !tt.HasText("Choose photo") {
		t.Fatalf("story dialog missing: open=%v texts=%v", a.storyPostOpen.Peek(), tt.Texts())
	}
	a.storyPostPath.Set("/tmp/story.png")
	a.storyPostCaption.Set("hello story")
	a.storyPostPinned.Set(true)
	tt.Frame()
	a.saveStoryPost()
	for i := 0; i < 200 && svc.storyPostedPath == ""; i++ {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
	}
	for i := 0; i < 200 && a.storyPostBusy.Peek(); i++ {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
	}
	if svc.storyPostedPeer != self.Key || svc.storyPostedPath != "/tmp/story.png" ||
		svc.storyPostedCaption != "hello story" || !svc.storyPostedPinned {
		t.Fatalf("story post = %q %q %q %v", svc.storyPostedPeer, svc.storyPostedPath, svc.storyPostedCaption, svc.storyPostedPinned)
	}
	if a.storyPostOpen.Peek() {
		t.Fatal("story dialog did not close")
	}
}
