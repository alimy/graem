package appui

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/config"
	"github.com/alimy/graem/internal/model"
)

func TestChannelBoostsDialog(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	channel := &model.Peer{
		Key: model.ChannelKey(42), Kind: model.PeerChannel, ID: 42, AccessHash: 43,
		Title: "News", IsChannel: true,
	}
	svc := &fakeService{ready: true, boosts: &model.ChannelBoosts{
		Level: 3, Boosts: 12, CurrentLevelBoosts: 2, NextLevelBoosts: 5,
		MyBoost: true, GiftBoosts: 4, BoostURL: "https://t.me/boost/news",
	}}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(channel)
	a.reg.Dialogs = []*model.Dialog{model.NewDialog(channel)}
	a.ready.Set(true)
	a.selected.Set(string(channel.Key))
	tt := ui.NewTester(a.View, 900, 640)
	tt.Frame()
	a.openBoosts(channel)
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) && (a.boostsLoading.Peek() || a.boostsData.Peek() == nil) {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
	}
	tt.Frame()
	if svc.boostsPeer != channel.Key || !a.boostsOpen.Peek() {
		t.Fatalf("boosts = peer %q open %v", svc.boostsPeer, a.boostsOpen.Peek())
	}
	if !tt.HasText("Level") || !tt.HasText("12") || !tt.HasText("2/5") || !tt.HasText("https://t.me/boost/news") {
		t.Fatalf("boost texts = %v", tt.Texts())
	}
	a.closeBoosts()
	if a.boostsOpen.Peek() {
		t.Fatal("boosts dialog should close")
	}
}
