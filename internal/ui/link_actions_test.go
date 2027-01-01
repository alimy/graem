package appui

import (
	"testing"
	"time"

	"github.com/alimy/graem/internal/config"
	"github.com/alimy/graem/internal/model"
	"github.com/egoist/mygo/ui"
)

func newLinkTestApp(t *testing.T, text string, entities []model.Entity) (*App, *fakeService, *ui.Tester, *[]string) {
	t.Helper()
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	alice := &model.Peer{Key: model.UserKey(8), Kind: model.PeerUser, ID: 8, Title: "Alice", Username: "alice"}
	svc := &fakeService{ready: true, self: self}
	var opened []string
	a := newTestApp(&cfg, svc, Hooks{OpenURL: func(url string) { opened = append(opened, url) }})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(alice)
	a.reg.Self = self
	a.OnReady(self)
	a.selected.Set(string(alice.Key))
	m := model.NewMessage()
	m.ID = 1
	m.Peer = alice.Key
	m.From = alice.Key
	m.Date = time.Now()
	m.Text = text
	m.Entities = entities
	a.OnHistory(alice.Key, 0, []*model.Message{m}, true, false)
	tt := ui.NewTester(a.View, 900, 640)
	tt.Frame()
	return a, svc, tt, &opened
}

func clickLinkRun(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	rect, ok := tt.Find(label)
	if !ok {
		t.Fatalf("link run %q not found: %v", label, tt.Texts())
	}
	tt.ClickAt(ui.Point{X: rect.X + 4, Y: rect.Y + rect.H/2})
	tt.Frame()
}

func TestMessageAutoURLLinkClick(t *testing.T) {
	text := "https://example.com/path"
	_, _, tt, opened := newLinkTestApp(t, text, []model.Entity{
		{Kind: model.EntityLink, Offset: 0, Length: len(text)},
	})
	clickLinkRun(t, tt, text)
	if len(*opened) != 1 || (*opened)[0] != text {
		t.Fatalf("opened urls = %v", *opened)
	}
}

func TestMessageTextURLLinkClick(t *testing.T) {
	_, _, tt, opened := newLinkTestApp(t, "site", []model.Entity{
		{Kind: model.EntityLink, Offset: 0, Length: 4, URL: "example.org/docs"},
	})
	clickLinkRun(t, tt, "site")
	if len(*opened) != 1 || (*opened)[0] != "https://example.org/docs" {
		t.Fatalf("opened urls = %v", *opened)
	}
}

func TestMessageEmailPhoneLinkClick(t *testing.T) {
	_, _, tt, opened := newLinkTestApp(t, "mail@example.com +15550101234", []model.Entity{
		{Kind: model.EntityEmail, Offset: 0, Length: len("mail@example.com")},
		{Kind: model.EntityPhone, Offset: len("mail@example.com") + 1, Length: len("+15550101234")},
	})
	clickLinkRun(t, tt, "mail@example.com")
	clickLinkRun(t, tt, "+15550101234")
	if len(*opened) != 2 || (*opened)[0] != "mailto:mail@example.com" || (*opened)[1] != "tel:+15550101234" {
		t.Fatalf("opened urls = %v", *opened)
	}
}

func TestMessageMentionLinkClick(t *testing.T) {
	_, svc, tt, _ := newLinkTestApp(t, "@alice", []model.Entity{
		{Kind: model.EntityMention, Offset: 0, Length: 6},
	})
	clickLinkRun(t, tt, "@alice")
	waitFor(t, func() bool { return svc.resolvedUsername == "alice" })
	if svc.resolvedMessage != 0 {
		t.Fatalf("mention resolve = %q %d", svc.resolvedUsername, svc.resolvedMessage)
	}
}

func TestMessageHashtagClickOpensSearch(t *testing.T) {
	a, _, tt, _ := newLinkTestApp(t, "#topic", []model.Entity{
		{Kind: model.EntityHashtag, Offset: 0, Length: 6},
	})
	clickLinkRun(t, tt, "#topic")
	if !a.searchOpen.Peek() || a.searchQuery.Peek() != "#topic" {
		t.Fatalf("hashtag search open=%v query=%q", a.searchOpen.Peek(), a.searchQuery.Peek())
	}
}

func TestMessageInviteLinkClick(t *testing.T) {
	a, _, tt, opened := newLinkTestApp(t, "https://t.me/+abc123", []model.Entity{
		{Kind: model.EntityLink, Offset: 0, Length: len("https://t.me/+abc123")},
	})
	clickLinkRun(t, tt, "https://t.me/+abc123")
	if !a.previewOpen.Peek() || a.previewInviteHash != "abc123" {
		t.Fatalf("invite preview = open %v hash %q", a.previewOpen.Peek(), a.previewInviteHash)
	}
	if len(*opened) != 0 {
		t.Fatalf("invite opened externally: %v", *opened)
	}
}

func TestMessageStickerLinkClick(t *testing.T) {
	a, _, tt, _ := newLinkTestApp(t, "https://t.me/addstickers/Cats", []model.Entity{
		{Kind: model.EntityLink, Offset: 0, Length: len("https://t.me/addstickers/Cats")},
	})
	clickLinkRun(t, tt, "https://t.me/addstickers/Cats")
	if !a.stickerAddOpen.Peek() || a.stickerAddName.Peek() != "Cats" {
		t.Fatalf("sticker add = open %v name %q", a.stickerAddOpen.Peek(), a.stickerAddName.Peek())
	}
}

func TestMessageProxyLinkClick(t *testing.T) {
	a, _, tt, _ := newLinkTestApp(t, "https://t.me/proxy?server=proxy.example&port=443", []model.Entity{
		{Kind: model.EntityLink, Offset: 0, Length: len("https://t.me/proxy?server=proxy.example&port=443")},
	})
	clickLinkRun(t, tt, "https://t.me/proxy?server=proxy.example&port=443")
	if !a.proxyImportOpen.Peek() || a.proxyImportText.Peek() == "" {
		t.Fatalf("proxy import = open %v text %q", a.proxyImportOpen.Peek(), a.proxyImportText.Peek())
	}
}

func TestTelegramSchemeUserAndOpenMessage(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	alice := &model.Peer{Key: model.UserKey(8), Kind: model.PeerUser, ID: 8, Title: "Alice"}
	channel := &model.Peer{Key: model.ChannelKey(42), Kind: model.PeerChannel, ID: 42, Title: "Channel"}
	svc := &fakeService{ready: true, self: self}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(alice)
	a.reg.UpsertPeer(channel)
	a.reg.Self = self
	a.OnReady(self)
	tt := ui.NewTester(a.View, 900, 640)
	tt.Frame()
	a.openTelegramLink("tg://openmessage?chat_id=42&message_id=7")
	if a.selected.Peek() != string(channel.Key) || len(svc.historyAt) == 0 ||
		svc.historyAt[len(svc.historyAt)-1] != (searchTarget{peer: channel.Key, id: 7}) {
		t.Fatalf("openmessage = selected %q historyAt %+v", a.selected.Peek(), svc.historyAt)
	}
	tt.Frame()
	a.selected.Set("")
	a.openTelegramLink("tg://user?id=8")
	tt.Frame()
	if a.selected.Peek() != string(alice.Key) {
		t.Fatalf("tg user selected = %q", a.selected.Peek())
	}
}

func TestSpoilerLinkClickRevealsInsteadOfOpening(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	alice := &model.Peer{Key: model.UserKey(8), Kind: model.PeerUser, ID: 8, Title: "Alice", Username: "alice"}
	svc := &fakeService{ready: true, self: self}
	var opened []string
	a := newTestApp(&cfg, svc, Hooks{OpenURL: func(url string) { opened = append(opened, url) }})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(alice)
	a.reg.Self = self
	a.OnReady(self)
	a.selected.Set(string(alice.Key))
	text := "https://example.com"
	m := model.NewMessage()
	m.ID = 1
	m.Peer = alice.Key
	m.From = alice.Key
	m.Date = time.Now()
	m.Text = text
	m.Entities = []model.Entity{
		{Kind: model.EntityLink, Offset: 0, Length: len(text)},
		{Kind: model.EntitySpoiler, Offset: 0, Length: len(text)},
	}
	a.OnHistory(alice.Key, 0, []*model.Message{m}, true, false)
	tt := ui.NewTester(a.View, 900, 640)
	tt.Frame()
	clickLinkRun(t, tt, text)
	if len(opened) != 0 {
		t.Fatalf("spoiler link opened externally: %v", opened)
	}
	if !m.SpoilersRevealed {
		t.Fatal("spoiler link did not reveal")
	}
}
