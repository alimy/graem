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

func TestAIComposeTone(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	alice := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Alice"}
	svc := &fakeService{
		ready: true,
		aiTones: []model.AIComposeTone{
			{Kind: "default", Tone: "formal", Title: "Formal"},
			{Kind: "custom", ID: 9, AccessHash: 10, Slug: "pirate", Title: "Pirate"},
		},
		aiToneText: "Ahoy there",
	}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(alice)
	a.reg.Dialogs = []*model.Dialog{model.NewDialog(alice)}
	a.ready.Set(true)
	a.selected.Set(string(alice.Key))
	a.draft.Set("hello there")
	a.openAICompose()
	waitFor(t, func() bool { return len(a.aiComposeTones.Peek()) == 2 })
	if tones := a.aiComposeTones.Peek(); tones[0].Title != "Formal" || tones[1].Slug != "pirate" {
		t.Fatalf("tones = %+v", tones)
	}
	a.runAIComposeTone(a.aiComposeTones.Peek()[1])
	waitFor(t, func() bool { return !a.aiComposeBusy.Peek() && a.draft.Peek() == "Ahoy there" })
	if len(svc.aiToneSaved) != 1 || svc.aiToneSaved[0].Slug != "pirate" {
		t.Fatalf("tone saved = %+v", svc.aiToneSaved)
	}
}

func TestAIComposeChatStyle(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	alice := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Alice"}
	svc := &fakeService{ready: true, aiResult: "Styled", aiStyleText: "Saved style"}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(alice)
	a.reg.Dialogs = []*model.Dialog{model.NewDialog(alice)}
	a.ready.Set(true)
	a.selected.Set(string(alice.Key))
	a.draft.Set("hello")
	a.openAICompose()
	a.aiComposeUseChatStyle.Set(true)
	a.runAICompose("proofread")
	waitFor(t, func() bool { return !a.aiComposeBusy.Peek() && a.draft.Peek() == "Styled" })
	d := a.reg.Dialog(alice.Key)
	if d == nil || d.AIStyle == nil || !d.AIStyle.Proofread {
		t.Fatalf("dialog style = %+v", d)
	}
	if svc.aiChatStylePeer != alice.Key || svc.aiChatStyle == nil || !svc.aiChatStyle.Proofread {
		t.Fatalf("service style = %q %+v", svc.aiChatStylePeer, svc.aiChatStyle)
	}
	a.draft.Set("hello again")
	a.openAICompose()
	if !a.aiComposeUseChatStyle.Peek() {
		t.Fatal("chat style checkbox should be enabled")
	}
	a.runAIComposeStyle(*d.AIStyle)
	waitFor(t, func() bool { return !a.aiComposeBusy.Peek() && a.draft.Peek() == "Saved style" })
	if len(svc.aiStyleSaved) != 1 || !svc.aiStyleSaved[0].Proofread {
		t.Fatalf("style saved = %+v", svc.aiStyleSaved)
	}
}

func TestAIToneCreateAndDelete(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	alice := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Alice"}
	svc := &fakeService{
		ready:         true,
		aiTones:       []model.AIComposeTone{{Kind: "default", Tone: "formal", Title: "Formal"}},
		aiToneCreated: model.AIComposeTone{Kind: "custom", ID: 9, AccessHash: 10, Slug: "poet", Title: "Poet"},
	}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(alice)
	a.reg.Dialogs = []*model.Dialog{model.NewDialog(alice)}
	a.ready.Set(true)
	a.selected.Set(string(alice.Key))
	a.draft.Set("hello")
	a.openAICompose()
	waitFor(t, func() bool { return len(a.aiComposeTones.Peek()) == 1 })
	a.openAIToneCreate()
	a.aiToneCreateTitle.Set("Poet")
	a.aiToneCreatePrompt.Set("Write like a poet")
	a.saveAIToneCreate()
	waitFor(t, func() bool { return !a.aiToneCreateBusy.Peek() && len(a.aiComposeTones.Peek()) == 2 })
	if svc.aiToneCreateTitle != "Poet" || svc.aiToneCreatePrompt != "Write like a poet" {
		t.Fatalf("tone create = %q %q", svc.aiToneCreateTitle, svc.aiToneCreatePrompt)
	}
	if a.aiToneCreateOpen.Peek() || a.aiComposeTones.Peek()[1].Slug != "poet" {
		t.Fatalf("tone state = open %v tones %+v", a.aiToneCreateOpen.Peek(), a.aiComposeTones.Peek())
	}
	a.deleteAITone(a.aiComposeTones.Peek()[1])
	waitFor(t, func() bool { return len(a.aiComposeTones.Peek()) == 1 && svc.aiToneDeleted.Slug == "poet" })
}
