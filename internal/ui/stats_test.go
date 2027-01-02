package appui

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/config"
	"github.com/alimy/graem/internal/model"
)

func TestChannelStatsDialog(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	channel := &model.Peer{
		Key: model.ChannelKey(42), Kind: model.PeerChannel, ID: 42, AccessHash: 43,
		Title: "News", IsChannel: true,
	}
	alice := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Alice"}
	from := time.Unix(1700000000, 0)
	to := time.Unix(1700604800, 0)
	svc := &fakeService{ready: true, statsPeers: []*model.Peer{alice}, stats: &model.ChannelStats{
		PeriodFrom: from,
		PeriodTo:   to,
		Metrics: []model.ChannelStatMetric{
			{Key: "members", Current: 1200, Previous: 1000},
			{Key: "notifications", Current: 63.5, Percent: true},
		},
		Graph:      []model.ChannelStatPoint{{X: 0, Y: 100}, {X: 1, Y: 150}, {X: 2, Y: 120}},
		TopMembers: []model.ChannelTopMember{{Peer: alice.Key, Value: 321}},
	}}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(channel)
	a.reg.Dialogs = []*model.Dialog{model.NewDialog(channel)}
	a.ready.Set(true)
	a.selected.Set(string(channel.Key))
	tt := ui.NewTester(a.View, 900, 640)
	tt.Frame()
	a.openStats(channel)
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) && (a.statsLoading.Peek() || a.statsData.Peek() == nil) {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
	}
	if a.statsLoading.Peek() || a.statsData.Peek() == nil {
		t.Fatal("stats did not load")
	}
	tt.Frame()
	if svc.statsPeer != channel.Key || !a.statsOpen.Peek() {
		t.Fatalf("stats = peer %q open %v", svc.statsPeer, a.statsOpen.Peek())
	}
	if !tt.HasText("1.2K") || !tt.HasText("+200") || !tt.HasText("63.5%") || !tt.HasText("Alice") || !tt.HasText("321") || !tt.HasText("Growth") {
		t.Fatalf("stats texts = %v", tt.Texts())
	}
	a.closeStats()
	if a.statsOpen.Peek() {
		t.Fatal("stats dialog should close")
	}
}
