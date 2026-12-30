package appui

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/config"
	"github.com/alimy/graem/internal/model"
)

func TestSettingsStarsPage(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	svc := &fakeService{ready: true, self: self, starsState: model.StarsState{
		Balance:     123,
		TonBalance:  2500000000,
		Topup:       []model.StarsTopup{{Stars: 500, Currency: "USD", Amount: 499}},
		PremiumText: "You are on Telegram Premium",
		Premium: []model.PremiumOption{
			{Months: 1, Currency: "USD", Amount: 999, BotURL: "https://t.me/premium_bot"},
		},
		Transactions: []model.StarsTransaction{
			{ID: "tx1", Amount: -25, Date: time.Now(), Title: "Coffee", Description: "Paid media"},
		},
	}}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.Self = self
	a.OnReady(self)
	tt := ui.NewTester(a.View, 1000, 720)
	tt.Frame()
	a.openSettings()
	a.settingsPage.Set("stars")
	a.loadStars()
	for i := 0; i < 200 && (a.starsLoading.Peek() || a.starsState.Peek().Balance == 0); i++ {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
	}
	tt.Frame()
	if !tt.HasText("⭐ 123") || !tt.HasText("Coffee") || !tt.HasText("You are on Telegram Premium") ||
		!tt.HasText("⭐ -25") || !tt.HasText("9.99 USD") || !tt.HasText("2.5000 TON") ||
		!tt.HasText("⭐ 500") || !tt.HasText("4.99 USD") {
		t.Fatalf("stars page missing content: %v", tt.Texts())
	}
}
