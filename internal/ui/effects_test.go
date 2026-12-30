package appui

import (
	"testing"
	"time"

	"github.com/alimy/graem/internal/config"
	"github.com/alimy/graem/internal/model"
)

func TestEffectPickerAndSend(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	alice := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Alice"}
	effect := model.MessageEffect{ID: 77, Emoji: "🎉"}
	svc := &fakeService{ready: true, effects: []model.MessageEffect{effect}}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(alice)
	a.reg.Dialogs = []*model.Dialog{model.NewDialog(alice)}
	a.ready.Set(true)
	a.selected.Set(string(alice.Key))
	a.openEffects()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if len(a.effects.Peek()) > 0 {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	if !a.effectsOpen.Peek() || len(a.effects.Peek()) != 1 {
		t.Fatalf("effects = %v %+v", a.effectsOpen.Peek(), a.effects.Peek())
	}
	a.chooseEffect(effect)
	if a.effectsOpen.Peek() || a.effectID.Peek() != 77 || a.effectEmoji.Peek() != "🎉" {
		t.Fatalf("chosen = %v %d %q", a.effectsOpen.Peek(), a.effectID.Peek(), a.effectEmoji.Peek())
	}
	a.draft.Set("party")
	a.send()
	if svc.sentEffect != 77 || len(svc.sent) != 1 || svc.sent[0] != "party" {
		t.Fatalf("sent effect = %d sent=%v", svc.sentEffect, svc.sent)
	}
	if a.effectID.Peek() != 0 {
		t.Fatal("effect should reset after send")
	}
}
