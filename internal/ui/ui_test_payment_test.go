package appui

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/config"
	"github.com/alimy/graem/internal/model"
)

func TestPaymentCardsPayAndUnlock(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	alice := &model.Peer{Key: model.UserKey(8), Kind: model.PeerUser, ID: 8, Title: "Alice"}
	svc := &fakeService{ready: true, self: self}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(alice)
	a.reg.Self = self
	a.OnReady(self)
	invoice := model.NewMessage()
	invoice.ID = 10
	invoice.Peer = alice.Key
	invoice.From = alice.Key
	invoice.Date = time.Now()
	invoice.Media = model.Media{
		Kind: model.MediaInvoice, Title: "Coffee", Currency: "USD", TotalAmount: 145,
	}
	paid := model.NewMessage()
	paid.ID = 11
	paid.Peer = alice.Key
	paid.From = alice.Key
	paid.Date = time.Now()
	paid.Media = model.Media{Kind: model.MediaPaidMedia, PaidStars: 25, PaidCount: 2}
	a.selected.Set(string(alice.Key))
	a.OnHistory(alice.Key, 0, []*model.Message{invoice, paid}, true, false)
	tt := ui.NewTester(a.View, 900, 640)
	tt.Frame()
	if _, ok := tt.Find("Pay"); !ok {
		t.Fatalf("pay button missing: %v", tt.Texts())
	}
	if _, ok := tt.Find("Unlock"); !ok {
		t.Fatalf("unlock button missing: %v", tt.Texts())
	}
	a.runPayment(invoice, alice)
	for i := 0; i < 100 && svc.payMsgID != 10; i++ {
		tt.Advance(10 * time.Millisecond)
	}
	if svc.payPeer != alice.Key || svc.payMsgID != 10 {
		t.Fatalf("invoice payment = %q %d", svc.payPeer, svc.payMsgID)
	}
	a.runPayment(paid, alice)
	for i := 0; i < 100 && svc.payMsgID != 11; i++ {
		tt.Advance(10 * time.Millisecond)
	}
	if svc.payPeer != alice.Key || svc.payMsgID != 11 {
		t.Fatalf("paid media payment = %q %d", svc.payPeer, svc.payMsgID)
	}
	a.OnPaidMediaUnlocked(alice.Key, 11, []model.Media{
		{Kind: model.MediaPhoto, Width: 640, Height: 480},
	})
	tt.Frame()
	if !paid.Media.PaidUnlocked || len(paid.Media.PaidItems) != 1 {
		t.Fatalf("paid media unlock = %+v", paid.Media)
	}
	if _, ok := tt.Find("Unlocked"); !ok {
		t.Fatalf("unlocked state missing: %v", tt.Texts())
	}
}

func TestGiftServiceCardShowsPrice(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	alice := &model.Peer{Key: model.UserKey(8), Kind: model.PeerUser, ID: 8, Title: "Alice"}
	a := newTestApp(&cfg, &fakeService{ready: true, self: self}, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(alice)
	a.reg.Self = self
	a.OnReady(self)
	gift := model.NewMessage()
	gift.ID = 12
	gift.Peer = alice.Key
	gift.From = alice.Key
	gift.Date = time.Now()
	gift.Service = true
	gift.ServiceAction = model.ServiceAction{
		Kind: model.ServiceActionGiftPremium, GiftDays: 90,
		GiftAmount: 300, GiftCurrency: "USD",
	}
	a.selected.Set(string(alice.Key))
	a.OnHistory(alice.Key, 0, []*model.Message{gift}, true, false)
	tt := ui.NewTester(a.View, 900, 640)
	tt.Frame()
	if !tt.HasText("Paid 3.00 USD") {
		t.Fatalf("gift price missing: %v", tt.Texts())
	}
}
