package tg

import (
	"testing"

	"github.com/gotd/td/tg"

	"github.com/alimy/graem/internal/model"
)

func TestReactionNotifyConversions(t *testing.T) {
	if reactionNotifyFromTG(&tg.ReactionNotificationsFromContacts{}) != model.ReactionNotifyContacts ||
		reactionNotifyFromTG(&tg.ReactionNotificationsFromAll{}) != model.ReactionNotifyAll ||
		reactionNotifyFromTG(nil) != model.ReactionNotifyNone {
		t.Fatal("reaction notify from conversion")
	}
	if _, ok := reactionNotifyToTG(model.ReactionNotifyContacts).(*tg.ReactionNotificationsFromContacts); !ok {
		t.Fatal("contacts conversion")
	}
	if _, ok := reactionNotifyToTG(model.ReactionNotifyAll).(*tg.ReactionNotificationsFromAll); !ok {
		t.Fatal("all conversion")
	}
	if reactionNotifyToTG(model.ReactionNotifyNone) != nil {
		t.Fatal("none conversion")
	}
}
