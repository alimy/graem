package appui

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/config"
	"github.com/alimy/graem/internal/model"
)

func TestInviteMemberByUsername(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	group := &model.Peer{Key: model.ChannelKey(42), Kind: model.PeerChannel, ID: 42, AccessHash: 43, Title: "Friends", IsGroup: true}
	svc := &fakeService{ready: true, self: self}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(group)
	a.reg.Self = self
	a.OnReady(self)
	a.openMembers(group)
	tt := ui.NewTester(a.View, 900, 700)
	tt.Frame()
	a.OnMembers(group.Key, []*model.Peer{self}, 1, true)
	tt.Frame()
	if !tt.HasText("Invite member") {
		t.Fatalf("invite row missing: %v", tt.Texts())
	}
	a.membersInviteUser.Set("@alice")
	tt.Frame()
	if err := tt.Click("Invite member"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, func() bool {
		tt.Frame()
		return !a.membersInviteBusy.Peek() && a.membersInviteUser.Peek() == ""
	})
	if svc.invitedMemberPeer != group.Key || svc.invitedMemberUsername != "alice" {
		t.Fatalf("invite = peer %q username %q", svc.invitedMemberPeer, svc.invitedMemberUsername)
	}
	if len(svc.memberLoads) != 2 {
		t.Fatalf("member reloads = %v", svc.memberLoads)
	}
}

func TestRestrictMember(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	other := &model.Peer{Key: model.UserKey(8), Kind: model.PeerUser, ID: 8, Title: "Alice"}
	group := &model.Peer{Key: model.ChannelKey(42), Kind: model.PeerChannel, ID: 42, AccessHash: 43, Title: "Friends", IsGroup: true}
	svc := &fakeService{ready: true, self: self}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(other)
	a.reg.UpsertPeer(group)
	a.reg.Self = self
	a.OnReady(self)
	a.openMembers(group)
	a.OnMembers(group.Key, []*model.Peer{self, other}, 2, true)
	start := time.Now()
	a.restrictMember(other, time.Hour)
	waitFor(t, func() bool { return svc.restrictedMemberKey == other.Key })
	if svc.restrictedMemberPeer != group.Key || svc.restrictUntil.Before(start.Add(55*time.Minute)) || !other.Blocked {
		t.Fatalf("restrict = peer %q member %q until %v blocked %v", svc.restrictedMemberPeer, svc.restrictedMemberKey, svc.restrictUntil, other.Blocked)
	}
	a.restrictMember(other, 0)
	waitFor(t, func() bool { return !svc.restrictUntil.IsZero() == false })
	if !svc.restrictUntil.IsZero() {
		t.Fatalf("forever until = %v", svc.restrictUntil)
	}
}

func TestInviteMultipleMembersByUsername(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	group := &model.Peer{Key: model.ChannelKey(42), Kind: model.PeerChannel, ID: 42, AccessHash: 43, Title: "Friends", IsGroup: true}
	svc := &fakeService{ready: true, self: self, inviteMemberFail: map[string]bool{"bob": true}}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(group)
	a.reg.Self = self
	a.OnReady(self)
	a.openMembers(group)
	a.OnMembers(group.Key, []*model.Peer{self}, 1, true)
	a.membersInviteUser.Set("@alice, @bob\n@alice")
	a.inviteMemberByUsername()
	waitFor(t, func() bool { return !a.membersInviteBusy.Peek() })
	if got := svc.invitedMemberUsernames; len(got) != 2 || got[0] != "alice" || got[1] != "bob" {
		t.Fatalf("invited usernames = %v", got)
	}
	if a.membersInviteUser.Peek() != "bob" || !strings.Contains(a.membersInviteErr.Peek(), "Could not invite 1 users.") {
		t.Fatalf("partial invite input=%q err=%q", a.membersInviteUser.Peek(), a.membersInviteErr.Peek())
	}
	if len(svc.memberLoads) != 2 {
		t.Fatalf("member reloads = %v", svc.memberLoads)
	}
}
