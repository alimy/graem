package appui

import (
	"testing"
	"time"

	"github.com/alimy/graem/internal/config"
	"github.com/alimy/graem/internal/model"
)

func TestParseInlineQuery(t *testing.T) {
	for _, tc := range []struct {
		text, user, query string
		ok                bool
	}{
		{"@gif cat", "gif", "cat", true},
		{"@gif", "", "", false},
		{"hello", "", "", false},
		{"@gif ", "gif", "", true},
		{"@gif@bad x", "", "", false},
		{" @Gif_2 dogs and cats ", "Gif_2", "dogs and cats", true},
	} {
		user, query, ok := parseInlineQuery(tc.text)
		if ok != tc.ok || user != tc.user || query != tc.query {
			t.Fatalf("parse %q = %q %q %v", tc.text, user, query, ok)
		}
	}
}

func TestInlineBotFlow(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	alice := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Alice"}
	svc := &fakeService{ready: true, inlineResults: &model.InlineResults{
		QueryID: 42,
		Results: []model.InlineResult{{ID: "r1", Type: "gif", Title: "Cat"}},
	}}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(alice)
	a.reg.Dialogs = []*model.Dialog{model.NewDialog(alice)}
	a.ready.Set(true)
	a.selected.Set(string(alice.Key))
	a.draft.Set("@gif cat")
	a.inlineQueryChanged("@gif cat")
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if results := a.inlineResults.Peek(); results != nil && len(results.Results) > 0 {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	if svc.inlineUser != "gif" || svc.inlineText != "cat" {
		t.Fatalf("inline query = %q %q", svc.inlineUser, svc.inlineText)
	}
	if !a.inlineOpen.Peek() || a.inlineResults.Peek() == nil || a.inlineResults.Peek().QueryID != 42 {
		t.Fatalf("inline state = %v %+v", a.inlineOpen.Peek(), a.inlineResults.Peek())
	}
	a.sendInlineResult(a.inlineResults.Peek().Results[0])
	if svc.inlineSentQuery != 42 || svc.inlineSentResult != "r1" {
		t.Fatalf("sent inline = %d %q", svc.inlineSentQuery, svc.inlineSentResult)
	}
	if a.inlineOpen.Peek() || a.draft.Peek() != "" {
		t.Fatalf("after send = %v %q", a.inlineOpen.Peek(), a.draft.Peek())
	}
}

func TestInlineBotPagination(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	alice := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Alice"}
	svc := &fakeService{
		ready: true,
		inlineResults: &model.InlineResults{
			QueryID:    42,
			NextOffset: "page2",
			Results:    []model.InlineResult{{ID: "r1", Type: "gif", Title: "Cat"}},
		},
		inlinePages: []*model.InlineResults{{
			QueryID: 42,
			Results: []model.InlineResult{{ID: "r2", Type: "gif", Title: "Dog"}},
		}},
	}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(alice)
	a.reg.Dialogs = []*model.Dialog{model.NewDialog(alice)}
	a.ready.Set(true)
	a.selected.Set(string(alice.Key))
	a.inlineQueryChanged("@gif cat")
	waitFor(t, func() bool { return a.inlineResults.Peek() != nil })
	a.loadInlineMore()
	waitFor(t, func() bool { return len(a.inlineResults.Peek().Results) == 2 })
	if got := svc.inlinePageOffsets; len(got) != 1 || got[0] != "page2" {
		t.Fatalf("page offsets = %v", got)
	}
	results := a.inlineResults.Peek()
	if results.QueryID != 42 || results.NextOffset != "" || results.Results[0].ID != "r1" || results.Results[1].ID != "r2" {
		t.Fatalf("merged results = %+v", results)
	}
}

func TestInlineSwitchPMAndWebView(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	alice := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Alice"}
	bot := &model.Peer{Key: model.UserKey(9), Kind: model.PeerUser, ID: 9, Title: "GifBot", Username: "gif", IsBot: true}
	svc := &fakeService{ready: true, inlineResults: &model.InlineResults{
		QueryID:           42,
		SwitchPMText:      "Open bot",
		SwitchPMStart:     "cats",
		SwitchWebViewText: "Open app",
		SwitchWebViewURL:  "https://t.me/app",
		Results:           []model.InlineResult{{ID: "r1", Type: "gif", Title: "Cat"}},
	}}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(alice)
	a.reg.UpsertPeer(bot)
	a.reg.Self = self
	a.OnReady(self)
	a.reg.Dialogs = []*model.Dialog{model.NewDialog(alice), model.NewDialog(bot)}
	a.selected.Set(string(alice.Key))
	a.draft.Set("@gif cat")
	a.inlineQueryChanged("@gif cat")
	waitFor(t, func() bool { return a.inlineResults.Peek() != nil })
	results := a.inlineResults.Peek()
	if results.SwitchPMText != "Open bot" || results.SwitchPMStart != "cats" ||
		results.SwitchWebViewText != "Open app" || results.SwitchWebViewURL != "https://t.me/app" {
		t.Fatalf("switch fields = %+v", results)
	}
	a.switchInlinePM()
	waitFor(t, func() bool { return svc.resolvedUsername == "gif" })
	if a.pendingBotStart != "cats" || a.inlineOpen.Peek() {
		t.Fatalf("pending start = %q open=%v", a.pendingBotStart, a.inlineOpen.Peek())
	}
	a.OnLinkResolved(bot, 0)
	if a.pendingBotStart != "" {
		t.Fatalf("pending start not cleared: %q", a.pendingBotStart)
	}
	if len(svc.sent) == 0 || svc.sent[len(svc.sent)-1] != "/start cats" {
		t.Fatalf("start messages = %v", svc.sent)
	}
}
