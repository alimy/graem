package appui

import (
	"testing"

	"github.com/alimy/graem/internal/config"
	"github.com/alimy/graem/internal/model"
)

func TestStoryDraftPersistence(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	saved := 0
	svc := &fakeService{ready: true, self: self}
	a := newTestApp(&cfg, svc, Hooks{SaveConfig: func() error { saved++; return nil }})
	a.reg.UpsertPeer(self)
	a.reg.Self = self
	a.OnReady(self)
	a.openStoryPostDialog()
	a.storyPostPath.Set("/tmp/story.png")
	a.storyPostCaption.Set("my draft")
	a.closeStoryPostDialog()
	if cfg.StoryDraftPath != "/tmp/story.png" || cfg.StoryDraftCaption != "my draft" || saved == 0 {
		t.Fatalf("draft = %q %q saved=%d", cfg.StoryDraftPath, cfg.StoryDraftCaption, saved)
	}
	a.storyPostPath.Set("")
	a.storyPostCaption.Set("")
	a.openStoryPostDialog()
	if a.storyPostPath.Peek() != "/tmp/story.png" || a.storyPostCaption.Peek() != "my draft" {
		t.Fatalf("restored = %q %q", a.storyPostPath.Peek(), a.storyPostCaption.Peek())
	}
	a.saveStoryPost()
	waitFor(t, func() bool { return !a.storyPostBusy.Peek() })
	if cfg.StoryDraftPath != "" || cfg.StoryDraftCaption != "" {
		t.Fatalf("draft not cleared: %q %q", cfg.StoryDraftPath, cfg.StoryDraftCaption)
	}
}
