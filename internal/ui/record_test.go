package appui

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/config"
	"github.com/alimy/graem/internal/model"
)

func TestRecordingFallbackDialog(t *testing.T) {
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
	a.openRecord("video")
	tt.Frame()
	if !a.recordOpen.Peek() || a.recordKind.Peek() != "video" {
		t.Fatalf("record = open=%v kind=%q", a.recordOpen.Peek(), a.recordKind.Peek())
	}
	if !tt.HasText("Video message") || !tt.HasText("Record message") || !tt.HasText("Choose file") {
		t.Fatalf("record texts = %v", tt.Texts())
	}
	a.closeRecord()
	if a.recordOpen.Peek() {
		t.Fatal("record dialog should close")
	}
}
