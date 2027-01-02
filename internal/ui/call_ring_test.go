package appui

import (
	"testing"

	"github.com/alimy/graem/internal/config"
	"github.com/alimy/graem/internal/model"
)

type ringCall struct {
	on     bool
	volume float64
}

func TestCallRingHookToggles(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	alice := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Alice"}
	svc := &fakeService{ready: true, self: self}
	var rings []ringCall
	a := newTestApp(&cfg, svc, Hooks{CallRing: func(on bool, volume float64) {
		rings = append(rings, ringCall{on, volume})
	}})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(alice)
	a.reg.Self = self
	a.OnReady(self)
	a.startCall(alice)
	if len(rings) == 0 || !rings[len(rings)-1].on || rings[len(rings)-1].volume != cfg.CallVolume {
		t.Fatalf("outgoing ring = %+v", rings)
	}
	a.OnCallState(alice, model.CallConnected, nil)
	if len(rings) == 0 || rings[len(rings)-1].on {
		t.Fatalf("connected ring = %+v", rings)
	}
	a.closeCallWindow()
	a.callState.Set(model.CallIdle)
	a.OnIncomingCall(alice, false)
	if len(rings) == 0 || !rings[len(rings)-1].on {
		t.Fatalf("incoming ring = %+v", rings)
	}
	a.rejectCall()
	if len(rings) == 0 || rings[len(rings)-1].on {
		t.Fatalf("rejected ring = %+v", rings)
	}
}
