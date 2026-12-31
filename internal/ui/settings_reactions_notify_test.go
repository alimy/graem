package appui

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/config"
	"github.com/alimy/graem/internal/model"
)

func TestReactionNotificationSettings(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	svc := &fakeService{ready: true, reactionNotify: model.ReactionNotifySettings{
		MessagesFrom:  model.ReactionNotifyAll,
		StoriesFrom:   model.ReactionNotifyContacts,
		PollVotesFrom: model.ReactionNotifyNone,
		ShowPreviews:  false,
	}}
	a := newTestApp(&cfg, svc, Hooks{})
	a.screen.Set(ScreenMain)
	a.ready.Set(true)
	a.OpenSettings()
	a.settingsPage.Set("notifications")
	tt := ui.NewTester(a.View, 1000, 760)
	tt.Frame()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) && !a.reactionNotifyLoaded {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
	}
	tt.Frame()
	if !tt.HasText("Reaction notifications") || !tt.HasText("Message reactions") ||
		!tt.HasText("Story reactions") || !tt.HasText("Poll votes") || !tt.HasText("Everyone") ||
		!tt.HasText("My contacts") || !tt.HasText("Nobody") {
		t.Fatalf("reaction settings missing: %v", tt.Texts())
	}
	if a.reactionPreviews.Peek() {
		t.Fatal("reaction previews should be false")
	}
	a.setReactionNotifyFrom("messages", "contacts")
	if a.reactionNotify.Peek().MessagesFrom != model.ReactionNotifyContacts || len(svc.reactionNotifySaves) != 1 ||
		svc.reactionNotifySaves[0].MessagesFrom != model.ReactionNotifyContacts {
		t.Fatalf("messages update = %+v saves=%+v", a.reactionNotify.Peek(), svc.reactionNotifySaves)
	}
	a.reactionPreviews.Set(true)
	tt.Frame()
	if len(svc.reactionNotifySaves) != 2 || !svc.reactionNotifySaves[1].ShowPreviews || !a.reactionNotify.Peek().ShowPreviews {
		t.Fatalf("previews update = saves %+v signal %+v", svc.reactionNotifySaves, a.reactionNotify.Peek())
	}
}
