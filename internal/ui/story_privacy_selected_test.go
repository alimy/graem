package appui

import (
	"testing"

	"github.com/alimy/graem/internal/config"
	"github.com/alimy/graem/internal/model"
)

func TestStorySelectedPrivacy(t *testing.T) {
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
	a.openStoryPostDialog()
	a.storyPostPath.Set("/tmp/story.png")
	a.storyPostPrivacy.Set("selected")
	a.saveStoryPost()
	if a.storyPostErr.Peek() == "" || a.storyPostBusy.Peek() {
		t.Fatalf("expected selection error, got err=%q busy=%v", a.storyPostErr.Peek(), a.storyPostBusy.Peek())
	}
	a.openStoryPrivacyPicker()
	a.toggleStoryPrivacyPeer(alice.Key)
	a.saveStoryPrivacyPicker()
	a.saveStoryPost()
	waitFor(t, func() bool { return !a.storyPostBusy.Peek() })
	if svc.storyPostedPrivacy != "selected" || len(svc.storyPostedSelected) != 1 || svc.storyPostedSelected[0].Key != alice.Key {
		t.Fatalf("story selected privacy = %q %+v", svc.storyPostedPrivacy, svc.storyPostedSelected)
	}
}
