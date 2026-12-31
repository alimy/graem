package appui

import (
	"testing"

	"github.com/alimy/graem/internal/config"
	"github.com/alimy/graem/internal/model"
)

func TestAIComposeProofread(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	alice := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Alice"}
	svc := &fakeService{ready: true, aiResult: "Hello there"}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(alice)
	a.reg.Dialogs = []*model.Dialog{model.NewDialog(alice)}
	a.ready.Set(true)
	a.selected.Set(string(alice.Key))
	a.draft.Set("hello thre")
	a.openAICompose()
	if !a.aiComposeOpen.Peek() {
		t.Fatal("AI compose dialog did not open")
	}
	a.runAICompose("proofread")
	waitFor(t, func() bool { return !a.aiComposeBusy.Peek() })
	if !svc.aiProofread || svc.aiEmojify || svc.aiText != "hello thre" {
		t.Fatalf("AI request = %+v", svc)
	}
	if a.draft.Peek() != "Hello there" || a.aiComposeOpen.Peek() {
		t.Fatalf("draft=%q open=%v", a.draft.Peek(), a.aiComposeOpen.Peek())
	}
}
