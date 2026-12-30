package appui

import (
	"testing"

	"github.com/alimy/graem/internal/config"
	"github.com/alimy/graem/internal/model"
)

func TestCloseFriendsEditor(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	alice := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Alice", IsContact: true, IsCloseFriend: true}
	bob := &model.Peer{Key: model.UserKey(8), Kind: model.PeerUser, ID: 8, Title: "Bob", IsContact: true}
	svc := &fakeService{ready: true, self: self}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(alice)
	a.reg.UpsertPeer(bob)
	a.reg.Self = self
	a.OnReady(self)
	a.openCloseFriends()
	if !a.closeFriendsOpen.Peek() || !a.closeFriendsSel.Peek()[alice.Key] || a.closeFriendsSel.Peek()[bob.Key] {
		t.Fatalf("initial selection = %v %v", a.closeFriendsOpen.Peek(), a.closeFriendsSel.Peek())
	}
	a.toggleCloseFriend(alice)
	a.toggleCloseFriend(bob)
	a.saveCloseFriends()
	waitFor(t, func() bool { return !a.closeFriendsBusy.Peek() })
	if len(svc.closeFriends) != 1 || svc.closeFriends[0] != 8 {
		t.Fatalf("saved close friends = %v", svc.closeFriends)
	}
	if alice.IsCloseFriend || !bob.IsCloseFriend || a.closeFriendsOpen.Peek() {
		t.Fatalf("peer flags = alice:%v bob:%v open:%v", alice.IsCloseFriend, bob.IsCloseFriend, a.closeFriendsOpen.Peek())
	}
}
