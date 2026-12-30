package appui

import (
	"errors"
	"testing"
	"time"

	"github.com/alimy/graem/internal/config"
	"github.com/alimy/graem/internal/model"
)

func TestTransferOwnershipDialog(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	channel := &model.Peer{
		Key: model.ChannelKey(42), Kind: model.PeerChannel, ID: 42, AccessHash: 43,
		Title: "Channel", IsChannel: true, IsCreator: true,
	}
	alice := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Alice"}
	svc := &fakeService{ready: true}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(channel)
	a.reg.UpsertPeer(alice)
	a.membersPeer = channel.Key
	a.openTransfer(alice)
	if !a.transferOpen.Peek() || a.transferPeer != channel.Key || a.transferTarget != alice.Key {
		t.Fatalf("transfer open = %v %q %q", a.transferOpen.Peek(), a.transferPeer, a.transferTarget)
	}
	a.transferPassword.Set("secret")
	a.confirmTransfer()
	waitFor(t, func() bool { return !a.transferBusy.Peek() })
	if svc.transferPeer != channel.Key || svc.transferMember != alice.Key || svc.transferPassword != "secret" {
		t.Fatalf("transfer = %q %q %q", svc.transferPeer, svc.transferMember, svc.transferPassword)
	}
	if a.transferOpen.Peek() {
		t.Fatal("dialog should close after success")
	}
	svc.transferErr = errors.New("PASSWORD_HASH_INVALID")
	a.openTransfer(alice)
	a.transferPassword.Set("bad")
	a.confirmTransfer()
	waitFor(t, func() bool { return !a.transferBusy.Peek() })
	if a.transferErr.Peek() != "PASSWORD_HASH_INVALID" || !a.transferOpen.Peek() {
		t.Fatalf("error = %q open=%v", a.transferErr.Peek(), a.transferOpen.Peek())
	}
}

func waitFor(t *testing.T, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatal("condition not met")
}
