package appui

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/config"
	"github.com/alimy/graem/internal/model"
)

func TestSponsoredMessageBanner(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	channel := &model.Peer{Key: model.ChannelKey(42), Kind: model.PeerChannel, ID: 42, AccessHash: 43, Title: "News", IsChannel: true}
	first := model.SponsoredMessage{
		RandomID: []byte{1, 2, 3}, URL: "https://t.me/news", Title: "Big Sale",
		Text: "Limited time offer", ButtonText: "Learn more", SponsorInfo: "Acme",
	}
	second := model.SponsoredMessage{
		RandomID: []byte{4, 5, 6}, URL: "https://t.me/news", Title: "Recommended Channel",
		Text: "Try this", ButtonText: "Open", Recommended: true,
	}
	svc := &fakeService{ready: true, sponsored: &model.SponsoredMessages{Messages: []model.SponsoredMessage{first, second}}}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(channel)
	a.reg.Dialogs = []*model.Dialog{model.NewDialog(channel)}
	a.OnReady(nil)
	a.openChat(channel.Key)
	tt := ui.NewTester(a.View, 900, 640)
	tt.Frame()
	waitFor(t, func() bool {
		tt.Frame()
		return a.sponsored.Peek() != nil
	})
	tt.Frame()
	if svc.sponsoredPeer != channel.Key || !tt.HasText("Sponsored") || !tt.HasText("Big Sale") ||
		!tt.HasText("Limited time offer") || !tt.HasText("Acme") || !tt.HasText("Learn more") {
		t.Fatalf("sponsored banner missing: peer=%q texts=%v", svc.sponsoredPeer, tt.Texts())
	}
	if len(svc.sponsoredViewed) != 1 || string(svc.sponsoredViewed[0]) != string(first.RandomID) {
		t.Fatalf("sponsored viewed = %v", svc.sponsoredViewed)
	}
	if err := tt.Click("Learn more"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if len(svc.sponsoredClicked) != 1 || string(svc.sponsoredClicked[0]) != string(first.RandomID) {
		t.Fatalf("sponsored clicked = %v", svc.sponsoredClicked)
	}
	if err := tt.Click("Hide"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.sponsored.Peek() == nil || a.sponsored.Peek().Title != second.Title || !tt.HasText("Recommended") {
		t.Fatalf("after hide = %+v texts %v", a.sponsored.Peek(), tt.Texts())
	}
	if err := tt.Click("Hide"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.sponsored.Peek() != nil || tt.HasText("Recommended Channel") {
		t.Fatalf("hidden sponsored still visible: %v", tt.Texts())
	}
	a.openChat(channel.Key)
	for i := 0; i < 50; i++ {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
	}
	if a.sponsored.Peek() != nil {
		t.Fatalf("hidden sponsored reloaded: %+v", a.sponsored.Peek())
	}
}

func TestSponsoredMessageNotLoadedForDirectChat(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	alice := &model.Peer{Key: model.UserKey(8), Kind: model.PeerUser, ID: 8, Title: "Alice"}
	svc := &fakeService{ready: true}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(alice)
	a.OnReady(nil)
	a.openChat(alice.Key)
	tt := ui.NewTester(a.View, 900, 640)
	tt.Frame()
	for i := 0; i < 20; i++ {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
	}
	if svc.sponsoredPeer != "" {
		t.Fatalf("sponsored loaded for direct chat: %q", svc.sponsoredPeer)
	}
}
