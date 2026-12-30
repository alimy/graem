package appui

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/config"
	"github.com/alimy/graem/internal/model"
)

func TestContactCopyAndReportActions(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	alice := &model.Peer{
		Key: model.UserKey(7), Kind: model.PeerUser, ID: 7,
		Title: "Alice", Username: "alice", Phone: "+15550100", IsContact: true,
	}
	svc := &fakeService{ready: true, self: self}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(alice)
	a.reg.Self = self
	a.OnReady(self)
	a.selected.Set(string(alice.Key))
	a.infoDialogOpen.Set(true)
	tt := ui.NewTester(a.View, 900, 640)
	tt.Frame()
	for _, label := range []string{"Send message", "Copy username", "Copy link", "Copy phone", "Report spam"} {
		if !tt.HasText(label) {
			t.Fatalf("missing contact action %q: %v", label, tt.Texts())
		}
	}
	a.copyContactValue("@" + alice.Username)
	tt.Frame()
	if got := tt.Clipboard(); got != "@alice" {
		t.Fatalf("copied username = %q", got)
	}
	a.copyContactLink(alice)
	tt.Frame()
	if got := tt.Clipboard(); got != "https://t.me/alice" {
		t.Fatalf("copied link = %q", got)
	}
	a.reportPeerNow(alice)
	for i := 0; i < 100 && svc.reportedPeer == ""; i++ {
		tt.Advance(10 * time.Millisecond)
	}
	if svc.reportedPeer != alice.Key {
		t.Fatalf("reported peer = %q", svc.reportedPeer)
	}
}
