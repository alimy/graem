package appui

import (
	"testing"
	"time"

	"github.com/alimy/graem/internal/config"
	"github.com/alimy/graem/internal/model"
	"github.com/egoist/mygo/ui"
)

func newComposerAccessTest(t *testing.T, peer *model.Peer, configure func(*App, *model.Peer)) (*App, *fakeService, *ui.Tester) {
	t.Helper()
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	svc := &fakeService{ready: true, self: self}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(peer)
	a.reg.Self = self
	a.OnReady(self)
	a.reg.Dialogs = []*model.Dialog{model.NewDialog(peer)}
	if configure != nil {
		configure(a, peer)
	}
	a.selected.Set(string(peer.Key))
	tt := ui.NewTester(a.View, 900, 640)
	tt.Frame()
	return a, svc, tt
}

func waitComposerUI(tt *ui.Tester, cond func() bool) bool {
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if cond() {
			return true
		}
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
	}
	return cond()
}

func TestComposerBlockedUserShowsUnblock(t *testing.T) {
	alice := &model.Peer{Key: model.UserKey(9), Kind: model.PeerUser, ID: 9, AccessHash: 90, Title: "Alice", Blocked: true}
	a, svc, tt := newComposerAccessTest(t, alice, nil)
	if !tt.HasText("Unblock user") || a.composer.Valid() {
		t.Fatalf("blocked composer = unblock %v valid %v texts %v", tt.HasText("Unblock user"), a.composer.Valid(), tt.Texts())
	}
	if err := tt.Click("Unblock user"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if svc.blockCalls != 1 || svc.blockedPeer != alice.Key || svc.blockedValue {
		t.Fatalf("unblock call = %d %q %v", svc.blockCalls, svc.blockedPeer, svc.blockedValue)
	}
}

func TestComposerChannelJoinButton(t *testing.T) {
	group := &model.Peer{Key: model.ChannelKey(8), Kind: model.PeerChannel, ID: 8, AccessHash: 88, Title: "Group", IsGroup: true, Left: true}
	a, svc, tt := newComposerAccessTest(t, group, nil)
	if !tt.HasText("Join channel") || a.composer.Valid() {
		t.Fatalf("left channel composer = join %v valid %v texts %v", tt.HasText("Join channel"), a.composer.Valid(), tt.Texts())
	}
	if err := tt.Click("Join channel"); err != nil {
		t.Fatal(err)
	}
	if !waitComposerUI(tt, func() bool { return svc.joinedPeer == group && !group.Left }) {
		t.Fatalf("join = peer %v left %v", svc.joinedPeer, group.Left)
	}
	tt.Frame()
	if !a.composer.Valid() || tt.HasText("Join channel") {
		t.Fatalf("joined composer valid=%v texts=%v", a.composer.Valid(), tt.Texts())
	}
}

func TestComposerBroadcastMuteButton(t *testing.T) {
	channel := &model.Peer{Key: model.ChannelKey(9), Kind: model.PeerChannel, ID: 9, AccessHash: 99, Title: "News", IsChannel: true}
	a, svc, tt := newComposerAccessTest(t, channel, nil)
	if !tt.HasText("Mute") || a.composer.Valid() {
		t.Fatalf("broadcast composer = mute %v valid %v texts %v", tt.HasText("Mute"), a.composer.Valid(), tt.Texts())
	}
	if err := tt.Click("Mute"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	d := a.reg.Dialog(channel.Key)
	if d == nil || !d.Muted || svc.notifyPeer != channel.Key || !tt.HasText("Unmute") {
		t.Fatalf("muted = dialog %v notify %q texts %v", d, svc.notifyPeer, tt.Texts())
	}
	if err := tt.Click("Unmute"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if d.Muted || !tt.HasText("Mute") {
		t.Fatalf("unmuted = %v texts %v", d.Muted, tt.Texts())
	}
}

func TestComposerBotStartButton(t *testing.T) {
	bot := &model.Peer{Key: model.UserKey(10), Kind: model.PeerUser, ID: 10, AccessHash: 100, Title: "Helper", IsBot: true}
	a, svc, tt := newComposerAccessTest(t, bot, func(a *App, peer *model.Peer) {
		h := model.NewHistory(peer)
		h.Primed = true
		h.Rebuild()
		a.reg.Histories[peer.Key] = h
	})
	if !tt.HasText("Start bot") || a.composer.Valid() {
		t.Fatalf("bot composer = start %v valid %v texts %v", tt.HasText("Start bot"), a.composer.Valid(), tt.Texts())
	}
	if err := tt.Click("Start bot"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if len(svc.sent) != 1 || svc.sent[0] != "/start" {
		t.Fatalf("bot sent = %v", svc.sent)
	}
	if !a.composer.Valid() || tt.HasText("Start bot") {
		t.Fatalf("after start composer valid=%v texts=%v", a.composer.Valid(), tt.Texts())
	}
}

func TestComposerRestrictedGroupStates(t *testing.T) {
	mediaOnly := &model.Peer{
		Key: model.ChannelKey(11), Kind: model.PeerChannel, ID: 11, AccessHash: 111, Title: "Media only",
		IsGroup: true, WriteKnown: true, AllowTexts: false, AllowMedia: true,
	}
	a, _, tt := newComposerAccessTest(t, mediaOnly, nil)
	if !tt.HasText("You can only send media in this chat") || a.composer.Valid() {
		t.Fatalf("media-only = text %v valid %v texts %v", tt.HasText("You can only send media in this chat"), a.composer.Valid(), tt.Texts())
	}
	restricted := &model.Peer{
		Key: model.ChannelKey(12), Kind: model.PeerChannel, ID: 12, AccessHash: 121, Title: "Read only",
		IsGroup: true, WriteKnown: true,
	}
	a, _, tt = newComposerAccessTest(t, restricted, nil)
	if !tt.HasText("You can't send messages in this chat") || a.composer.Valid() {
		t.Fatalf("restricted = text %v valid %v texts %v", tt.HasText("You can't send messages in this chat"), a.composer.Valid(), tt.Texts())
	}
}

func TestComposerChannelCreatorCanPost(t *testing.T) {
	channel := &model.Peer{Key: model.ChannelKey(13), Kind: model.PeerChannel, ID: 13, AccessHash: 131, Title: "Mine", IsChannel: true, IsCreator: true}
	a, _, tt := newComposerAccessTest(t, channel, nil)
	if !a.composer.Valid() || tt.HasText("Mute") {
		t.Fatalf("creator composer valid=%v texts=%v", a.composer.Valid(), tt.Texts())
	}
}
