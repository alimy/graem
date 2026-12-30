package appui

import (
	"testing"

	"github.com/alimy/graem/internal/config"
	"github.com/alimy/graem/internal/model"
)

func TestSilentSendToggle(t *testing.T) {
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
	a.toggleSilentSend()
	if !a.silent.Peek() {
		t.Fatal("silent not enabled")
	}
	a.draft.Set("quiet hello")
	a.send()
	if len(svc.sent) != 1 || svc.sent[0] != "quiet hello" || len(svc.silentSent) != 1 || !svc.silentSent[0] {
		t.Fatalf("sent = %v silent=%v", svc.sent, svc.silentSent)
	}
	if a.silent.Peek() {
		t.Fatal("silent should reset after send")
	}
	a.toggleSilentSend()
	a.cancelComposerMode()
	if a.silent.Peek() {
		t.Fatal("silent should clear on cancel")
	}
}
