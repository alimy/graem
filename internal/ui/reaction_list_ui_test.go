package appui

import (
	"testing"
	"time"

	"github.com/alimy/graem/internal/config"
	"github.com/alimy/graem/internal/model"
	"github.com/egoist/mygo/ui"
)

func TestReactionChipContextMenuOpensList(t *testing.T) {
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
	a.selected.Set(string(alice.Key))
	msg := model.NewMessage()
	msg.ID = 9
	msg.Peer = alice.Key
	msg.From = alice.Key
	msg.Date = time.Now()
	msg.Text = "hello"
	msg.Reactions = []model.MessageReaction{{Emoji: "🔥", Count: 3}}
	a.OnHistory(alice.Key, 0, []*model.Message{msg}, true, false)
	tt := ui.NewTester(a.View, 900, 640)
	tt.Frame()
	if err := tt.RightClick("🔥, 3 reactions"); err != nil {
		t.Fatalf("right click reaction chip: %v", err)
	}
	tt.Frame()
	if err := tt.Click("Reactions"); err != nil {
		t.Fatalf("click reaction list action: %v", err)
	}
	waitFor(t, func() bool { return svc.reactionUsersMsgID == 9 })
	if !a.reactionOpen.Peek() || svc.reactionUsersMsgID != 9 {
		t.Fatalf("reaction list = open %v msg %d", a.reactionOpen.Peek(), svc.reactionUsersMsgID)
	}
}
