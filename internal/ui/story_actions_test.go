package appui

import (
	"testing"
	"time"

	"github.com/alimy/graem/internal/config"
	"github.com/alimy/graem/internal/model"
)

func TestStoryLinkAndHideActions(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	alice := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Alice"}
	svc := &fakeService{ready: true, self: self, storyLink: "https://t.me/alice/s/9"}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(alice)
	a.reg.Self = self
	a.OnReady(self)
	story := model.NewMessage()
	story.ID = 3
	story.Peer = alice.Key
	story.From = alice.Key
	story.StoryID = 9
	story.Media.Kind = model.MediaPhoto
	a.copyStoryLink(story)
	waitFor(t, func() bool { return svc.storyActionPeer == alice.Key && svc.storyActionID == 9 })
	a.hidePeerStories(story)
	waitFor(t, func() bool { return svc.storyHidden })
	if svc.storyActionErr != nil {
		t.Fatalf("story action err = %v", svc.storyActionErr)
	}
	a.reportStory(story)
	_ = time.Now()
}
