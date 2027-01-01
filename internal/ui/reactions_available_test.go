package appui

import (
	"testing"

	"github.com/alimy/graem/internal/config"
	"github.com/alimy/graem/internal/model"
)

func TestAvailableReactionsUsedInChoices(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	svc := &fakeService{ready: true, self: self, availableReactions: []string{"👍", "🤔", "🥰"}}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.Self = self
	a.OnReady(self)
	waitFor(t, func() bool { return len(a.availableReactions) == 3 })
	choices := a.reactionEmojiChoices()
	if len(choices) != 3 || choices[1] != "🤔" || choices[2] != "🥰" {
		t.Fatalf("choices = %v", choices)
	}
	a.recentReactions.Set([]string{"🔥"})
	choices = a.reactionEmojiChoices()
	if len(choices) != 4 || choices[0] != "🔥" || choices[1] != "👍" {
		t.Fatalf("choices with recent = %v", choices)
	}
}

func TestAvailableReactionsFallback(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	svc := &fakeService{ready: true, self: self}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.Self = self
	a.OnReady(self)
	waitFor(t, func() bool { return a.availableReactionsSet })
	if got := a.reactionEmojiChoices(); len(got) != len(reactionEmojis) {
		t.Fatalf("fallback choices = %v", got)
	}
}
