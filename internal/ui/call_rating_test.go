package appui

import (
	"testing"
	"time"

	"github.com/alimy/graem/internal/config"
	"github.com/alimy/graem/internal/model"
	"github.com/egoist/mygo/ui"
)

func TestCallRatingDialogAfterConnectedCall(t *testing.T) {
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
	tt := ui.NewTester(a.View, 900, 640)
	tt.Frame()
	a.startCall(alice)
	tt.Frame()
	a.OnCallState(alice, model.CallConnected, nil)
	a.callSeconds.Set(15)
	tt.Frame()
	a.endCall()
	tt.Frame()
	if !a.callRatingOpen.Peek() || a.callRatingPeer.Peek() != alice {
		t.Fatalf("call rating open=%v peer=%v", a.callRatingOpen.Peek(), a.callRatingPeer.Peek())
	}
	if err := tt.Click("5"); err != nil {
		t.Fatalf("click rating star: %v", err)
	}
	a.callRatingComment.Set("great call")
	tt.Frame()
	if err := tt.Click("Send"); err != nil {
		t.Fatalf("send rating: %v", err)
	}
	waitFor(t, func() bool {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
		return svc.callRatingValue == 5 && !a.callRatingOpen.Peek()
	})
	if svc.callRatingPeer != alice.Key || svc.callRatingComment != "great call" {
		t.Fatalf("call rating = peer %q value %d comment %q", svc.callRatingPeer, svc.callRatingValue, svc.callRatingComment)
	}
}
