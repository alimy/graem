package appui

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/config"
	"github.com/alimy/graem/internal/model"
)

func TestMarkdownSendAndFormatting(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	alice := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Alice"}
	svc := &fakeService{ready: true}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(alice)
	a.reg.Dialogs = []*model.Dialog{model.NewDialog(alice)}
	a.ready.Set(true)
	a.selected.Set(string(alice.Key))
	a.draft.Set("Hello **bold** and ||secret||")
	a.send()
	if len(svc.sent) != 1 || svc.sent[0] != "Hello bold and secret" {
		t.Fatalf("sent = %v", svc.sent)
	}
	if len(svc.sentEntities) != 1 || len(svc.sentEntities[0]) != 2 {
		t.Fatalf("entities = %+v", svc.sentEntities)
	}
	if svc.sentEntities[0][0].Kind != model.EntityBold || svc.sentEntities[0][1].Kind != model.EntitySpoiler {
		t.Fatalf("entity kinds = %+v", svc.sentEntities[0])
	}
	a.draft.Set("word")
	a.boldSelection()
	if a.draft.Peek() != "**word**" {
		t.Fatalf("bold wrap = %q", a.draft.Peek())
	}
	a.spoilerSelection()
	if a.draft.Peek() != "||**word**||" {
		t.Fatalf("spoiler wrap = %q", a.draft.Peek())
	}
}

func TestComposerFormattingToolbar(t *testing.T) {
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
	a.reg.Dialogs = []*model.Dialog{model.NewDialog(alice)}
	a.selected.Set(string(alice.Key))
	tt := ui.NewTester(a.View, 900, 640)
	tt.Frame()
	a.draft.Set("hello")
	tt.Frame()
	if a.composerArea != nil {
		a.composerArea.SetTextSelection(0, 5)
	}
	if !tt.HasText("B") || !tt.HasText("Link") {
		t.Fatalf("format toolbar missing: %v", tt.Texts())
	}
	if err := tt.Click("Bold"); err != nil {
		t.Fatalf("click bold: %v", err)
	}
	tt.Frame()
	if a.draft.Peek() != "**hello**" {
		t.Fatalf("bold draft = %q", a.draft.Peek())
	}
	if err := tt.Click("Spoiler"); err != nil {
		t.Fatalf("click spoiler: %v", err)
	}
	tt.Frame()
	if a.draft.Peek() != "**||hello||**" {
		t.Fatalf("spoiler draft = %q", a.draft.Peek())
	}
}
