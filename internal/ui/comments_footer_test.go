package appui

import (
	"testing"
	"time"

	"github.com/alimy/graem/internal/config"
	"github.com/alimy/graem/internal/model"
	"github.com/egoist/mygo/ui"
)

func TestChannelPostFooterOpensComments(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	channel := &model.Peer{Key: model.ChannelKey(42), Kind: model.PeerChannel, ID: 42, Title: "News", IsChannel: true}
	svc := &fakeService{ready: true, self: self}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(channel)
	a.reg.Self = self
	a.OnReady(self)
	a.selected.Set(string(channel.Key))
	msg := model.NewMessage()
	msg.ID = 5
	msg.Peer = channel.Key
	msg.From = channel.Key
	msg.Date = time.Now()
	msg.Text = "post"
	msg.RepliesComments = true
	msg.Replies = 3
	a.OnHistory(channel.Key, 0, []*model.Message{msg}, true, false)
	tt := ui.NewTester(a.View, 900, 640)
	tt.Frame()
	if !tt.HasText("3") {
		t.Fatalf("comments count missing: %v", tt.Texts())
	}
	if err := tt.Click("Comments"); err != nil {
		t.Fatalf("click comments footer: %v", err)
	}
	if !a.commentsOpen.Peek() || svc.commentsPeer != channel.Key || svc.commentsID != 5 {
		t.Fatalf("comments = open %v peer %q id %d", a.commentsOpen.Peek(), svc.commentsPeer, svc.commentsID)
	}
}
