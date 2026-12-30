package appui

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/config"
	"github.com/alimy/graem/internal/model"
)

func TestBusinessLinksPageCreateDeleteCopy(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	svc := &fakeService{ready: true, self: self, businessLinks: []model.BusinessLink{
		{Link: "https://t.me/m/old", Slug: "old", Title: "Support", Message: "How can I help?", Views: 5},
	}}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.Self = self
	a.OnReady(self)
	tt := ui.NewTester(a.View, 1000, 720)
	tt.Frame()
	a.openSettings()
	a.settingsPage.Set("business")
	a.loadBusinessLinks()
	for i := 0; i < 200 && (a.businessLoading.Peek() || len(a.businessLinks.Peek()) == 0); i++ {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
	}
	tt.Frame()
	if !tt.HasText("Support") || !tt.HasText("How can I help?") || !tt.HasText("5 views") {
		t.Fatalf("business page missing content: %v", tt.Texts())
	}
	a.copyBusinessLink("https://t.me/m/old")
	tt.Frame()
	if got := tt.Clipboard(); got != "https://t.me/m/old" {
		t.Fatalf("copied link = %q", got)
	}
	a.businessTitle.Set("Sales")
	a.businessMessage.Set("Buy now")
	a.createBusinessLink()
	for i := 0; i < 200 && a.businessBusy.Peek(); i++ {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
	}
	if svc.createdBusinessTitle != "Sales" || svc.createdBusinessMsg != "Buy now" || len(a.businessLinks.Peek()) != 2 {
		t.Fatalf("create = %q %q links=%+v", svc.createdBusinessTitle, svc.createdBusinessMsg, a.businessLinks.Peek())
	}
	a.deleteBusinessLink(model.BusinessLink{Link: "https://t.me/m/old"})
	for i := 0; i < 200 && a.businessBusy.Peek(); i++ {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
	}
	if svc.deletedBusinessLink != "https://t.me/m/old" || len(a.businessLinks.Peek()) != 1 {
		t.Fatalf("delete = %q links=%+v", svc.deletedBusinessLink, a.businessLinks.Peek())
	}
}
