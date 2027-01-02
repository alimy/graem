package appui

import (
	"testing"
	"time"

	"github.com/alimy/graem/internal/config"
	"github.com/alimy/graem/internal/model"
	"github.com/egoist/mygo/ui"
)

func TestGIFSearchUsesInlineBot(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	alice := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Alice"}
	svc := &fakeService{ready: true, self: self, inlineResults: &model.InlineResults{
		QueryID:    77,
		NextOffset: "page2",
		Results:    []model.InlineResult{{ID: "gif1", Type: "gif", Title: "Cat GIF", ThumbURL: "https://example.com/cat.gif"}},
	}, inlinePages: []*model.InlineResults{{
		QueryID: 77,
		Results: []model.InlineResult{{ID: "gif2", Type: "gif", Title: "Dog GIF"}},
	}}}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(alice)
	a.reg.Self = self
	a.reg.Dialogs = []*model.Dialog{model.NewDialog(alice)}
	a.reg.DialogsSig.Set(a.reg.Dialogs)
	a.OnReady(self)
	a.selected.Set(string(alice.Key))
	tt := ui.NewTester(a.View, 900, 640)
	tt.Frame()
	a.gifQuery.Set("cat")
	a.gifSearchChanged("cat")
	waitFor(t, func() bool {
		tt.Advance(50 * time.Millisecond)
		tt.Frame()
		return a.gifInline.Peek() != nil && !a.gifSearching.Peek()
	})
	if svc.inlineUser != "gif" || svc.inlineText != "cat" {
		t.Fatalf("gif inline query = %q %q", svc.inlineUser, svc.inlineText)
	}
	a.loadGifMore()
	waitFor(t, func() bool {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
		return len(a.gifInline.Peek().Results) == 2
	})
	if got := svc.inlinePageOffsets; len(got) != 1 || got[0] != "page2" {
		t.Fatalf("gif page offsets = %v", got)
	}
	if a.gifInline.Peek().NextOffset != "" || a.gifInline.Peek().Results[1].ID != "gif2" {
		t.Fatalf("merged gif results = %+v", a.gifInline.Peek())
	}
	a.sendGifInlineResult(a.gifInline.Peek().Results[0])
	if svc.inlineSentQuery != 77 || svc.inlineSentResult != "gif1" {
		t.Fatalf("sent gif = %d %q", svc.inlineSentQuery, svc.inlineSentResult)
	}
}
