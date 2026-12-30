package appui

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/config"
	"github.com/alimy/graem/internal/model"
)

func TestOutgoingCallWindowAndControls(t *testing.T) {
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
	if !a.callOpen.Peek() || svc.callStartedPeer != alice.Key || a.callState.Peek() != model.CallCalling {
		t.Fatalf("start call = open=%v peer=%q state=%q", a.callOpen.Peek(), svc.callStartedPeer, a.callState.Peek())
	}
	if !tt.HasText("Calling…") || !tt.HasText("End call") {
		t.Fatalf("calling UI missing: %v", tt.Texts())
	}
	a.OnCallState(alice, model.CallConnected, nil)
	tt.Frame()
	if a.callState.Peek() != model.CallConnected || !tt.HasText("Connected") {
		t.Fatalf("connected = %q texts=%v", a.callState.Peek(), tt.Texts())
	}
	if err := tt.Click("Mute"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !a.callMuted.Peek() || !tt.HasText("Unmute") {
		t.Fatalf("mute = %v texts=%v", a.callMuted.Peek(), tt.Texts())
	}
	if err := tt.Click("End call"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !svc.callEnded || a.callOpen.Peek() || a.callState.Peek() != model.CallIdle {
		t.Fatalf("end call = ended=%v open=%v state=%q", svc.callEnded, a.callOpen.Peek(), a.callState.Peek())
	}
}

func TestIncomingCallAcceptAndReject(t *testing.T) {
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
	a.OnIncomingCall(alice, true)
	tt.Frame()
	if !a.callOpen.Peek() || !a.callIncoming.Peek() || !a.callVideo.Peek() ||
		!strings.Contains(strings.Join(tt.Texts(), "|"), "Incoming video call") {
		t.Fatalf("incoming UI = open=%v texts=%v", a.callOpen.Peek(), tt.Texts())
	}
	if err := tt.Click("Accept"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !svc.callAccepted || a.callState.Peek() != model.CallConnecting || a.callIncoming.Peek() {
		t.Fatalf("accept = %v state=%q incoming=%v", svc.callAccepted, a.callState.Peek(), a.callIncoming.Peek())
	}
	a.OnCallState(alice, model.CallEnded, nil)
	tt.Frame()
	a.OnIncomingCall(alice, false)
	tt.Frame()
	if err := tt.Click("Decline"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !svc.callRejected || a.callOpen.Peek() {
		t.Fatalf("decline = %v open=%v", svc.callRejected, a.callOpen.Peek())
	}
}
