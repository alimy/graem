package appui

import (
	"testing"
	"time"

	"github.com/alimy/graem/internal/config"
	"github.com/alimy/graem/internal/model"
	"github.com/egoist/mygo/ui"
)

func TestContactMessageOpensAddContact(t *testing.T) {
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
	m := model.NewMessage()
	m.ID = 3
	m.Peer = alice.Key
	m.From = alice.Key
	m.Date = time.Now()
	m.Media = model.Media{Kind: model.MediaContact, ContactName: "Bob Cooper", ContactFirst: "Bob", ContactLast: "Cooper", ContactPhone: "+15550109999"}
	a.selected.Set(string(alice.Key))
	a.OnHistory(alice.Key, 0, []*model.Message{m}, true, false)
	tt := ui.NewTester(a.View, 800, 600)
	tt.Frame()
	if err := tt.Click("Add to contacts"); err != nil {
		t.Fatalf("contact card click: %v", err)
	}
	tt.Frame()
	if !a.contactOpen.Peek() || a.contactPhone.Peek() != "+15550109999" || a.contactFirst.Peek() != "Bob" || a.contactLast.Peek() != "Cooper" {
		t.Fatalf("contact dialog = open %v phone %q first %q last %q", a.contactOpen.Peek(), a.contactPhone.Peek(), a.contactFirst.Peek(), a.contactLast.Peek())
	}
	a.saveContact()
	waitFor(t, func() bool { return svc.contactPhone != "" })
	if svc.contactPhone != "+15550109999" || svc.contactFirst != "Bob" || svc.contactLast != "Cooper" {
		t.Fatalf("saved contact = %q %q %q", svc.contactPhone, svc.contactFirst, svc.contactLast)
	}
}
