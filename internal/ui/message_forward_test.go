package appui

import (
	"testing"
	"time"

	"github.com/alimy/graem/internal/config"
	"github.com/alimy/graem/internal/model"
	"github.com/egoist/mygo/ui"
)

func TestForwardedHeaderClickOpensSource(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	alice := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Alice"}
	channel := &model.Peer{Key: model.ChannelKey(42), Kind: model.PeerChannel, ID: 42, Title: "News"}
	svc := &fakeService{ready: true, self: self}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(alice)
	a.reg.UpsertPeer(channel)
	a.reg.Self = self
	a.reg.Dialogs = []*model.Dialog{model.NewDialog(alice), model.NewDialog(channel)}
	a.reg.DialogsSig.Set(a.reg.Dialogs)
	a.OnReady(self)
	a.selected.Set(string(alice.Key))
	msg := model.NewMessage()
	msg.ID = 1
	msg.Peer = alice.Key
	msg.From = alice.Key
	msg.Date = time.Now()
	msg.Text = "hello"
	msg.FwdFrom = "News"
	msg.FwdFromPeer = channel.Key
	msg.FwdFromMsgID = 42
	a.OnHistory(alice.Key, 0, []*model.Message{msg}, true, false)
	tt := ui.NewTester(a.View, 900, 640)
	tt.Frame()
	if err := tt.Click("Forwarded from News"); err != nil {
		t.Fatalf("click forwarded header: %v", err)
	}
	waitFor(t, func() bool {
		tt.Frame()
		for _, target := range svc.historyAt {
			if target.peer == channel.Key && target.id == 42 {
				return true
			}
		}
		return false
	})
}
