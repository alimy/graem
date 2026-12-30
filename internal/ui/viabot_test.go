package appui

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/config"
	"github.com/alimy/graem/internal/model"
)

func TestViaBotRendering(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	alice := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Alice"}
	bot := &model.Peer{Key: model.UserKey(9), Kind: model.PeerUser, ID: 9, Title: "Helper", Username: "helperbot", IsBot: true}
	svc := &fakeService{ready: true, self: self}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(alice)
	a.reg.UpsertPeer(bot)
	a.reg.Self = self
	a.OnReady(self)
	msg := model.NewMessage()
	msg.ID = 5
	msg.Peer = alice.Key
	msg.From = alice.Key
	msg.ViaBot = bot.Key
	msg.Date = time.Now()
	msg.Text = "hello"
	a.selected.Set(string(alice.Key))
	a.OnHistory(alice.Key, 0, []*model.Message{msg}, true, false)
	tt := ui.NewTester(a.View, 900, 640)
	tt.Frame()
	if !tt.HasText("via @helperbot") {
		t.Fatalf("via bot text missing: %v", tt.Texts())
	}
}
