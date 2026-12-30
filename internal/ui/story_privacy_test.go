package appui

import (
	"testing"

	"github.com/alimy/graem/internal/config"
	"github.com/alimy/graem/internal/model"
)

func TestStoryPostPrivacy(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	svc := &fakeService{ready: true, self: self}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.Self = self
	a.OnReady(self)
	a.openStoryPostDialog()
	a.storyPostPath.Set("/tmp/story.png")
	a.storyPostCaption.Set("hello")
	a.storyPostPrivacy.Set("contacts")
	a.saveStoryPost()
	waitFor(t, func() bool { return !a.storyPostBusy.Peek() })
	if svc.storyPostedPrivacy != "contacts" || svc.storyPostedCaption != "hello" {
		t.Fatalf("story privacy=%q caption=%q", svc.storyPostedPrivacy, svc.storyPostedCaption)
	}
}
