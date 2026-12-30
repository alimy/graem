package appui

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/config"
	"github.com/alimy/graem/internal/model"
)

func TestTextSpoilerRevealAndMessageCounters(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	alice := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Alice"}
	a := newTestApp(&cfg, &fakeService{ready: true, self: self}, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(alice)
	a.reg.Self = self
	a.OnReady(self)
	msg := model.NewMessage()
	msg.ID = 3
	msg.Peer = alice.Key
	msg.From = alice.Key
	msg.Date = time.Now()
	msg.Text = "the secret word"
	msg.Entities = []model.Entity{{Kind: model.EntitySpoiler, Offset: 4, Length: 6}}
	msg.Views = 1234
	msg.Forwards = 12
	a.selected.Set(string(alice.Key))
	a.OnHistory(alice.Key, 0, []*model.Message{msg}, true, false)
	tt := ui.NewTester(a.View, 900, 640)
	tt.Frame()
	if !tt.HasText("1.2K") || !tt.HasText("12") {
		t.Fatalf("counters missing: %v", tt.Texts())
	}
	if err := tt.Click("Tap to reveal spoiler"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !msg.SpoilersRevealed {
		t.Fatal("spoiler was not revealed")
	}
}
