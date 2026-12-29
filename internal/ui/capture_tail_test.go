package appui

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"testing"
	"time"

	"github.com/alimy/graem/internal/config"
	"github.com/alimy/graem/internal/model"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestCaptureInvoice(t *testing.T) {
	dir := os.Getenv("GRAEM_SHOT_DIR")
	if dir == "" {
		t.Skip("set GRAEM_SHOT_DIR to capture screens")
	}
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true, Sig: ui.NewSignal(0)}
	alice := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Alice", Sig: ui.NewSignal(0)}
	svc := &fakeService{ready: true, self: self}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(alice)
	a.reg.Self = self
	a.reg.Dialogs = []*model.Dialog{model.NewDialog(alice)}
	a.reg.DialogsSig.Set(a.reg.Dialogs)
	a.OnReady(self)
	a.selected.Set(string(alice.Key))
	message := model.NewMessage()
	message.ID = 1
	message.Peer = alice.Key
	message.From = alice.Key
	message.Date = time.Now()
	message.Media = model.Media{
		Kind:        model.MediaInvoice,
		Title:       "Premium subscription",
		Description: "One month of Premium with custom emoji and more.",
		Currency:    "USD",
		TotalAmount: 599,
	}
	a.OnHistory(alice.Key, 0, []*model.Message{message}, true, false)
	tt := ui.NewTester(a.View, 800, 600)
	tt.Frame()
	saveImage(t, dir, "invoice.png", tt)
}

func TestCaptureDiceAndGame(t *testing.T) {
	dir := os.Getenv("GRAEM_SHOT_DIR")
	if dir == "" {
		t.Skip("set GRAEM_SHOT_DIR to capture screens")
	}
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true, Sig: ui.NewSignal(0)}
	alice := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Alice", Sig: ui.NewSignal(0)}
	svc := &fakeService{ready: true, self: self}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(alice)
	a.reg.Self = self
	a.reg.Dialogs = []*model.Dialog{model.NewDialog(alice)}
	a.reg.DialogsSig.Set(a.reg.Dialogs)
	a.OnReady(self)
	a.selected.Set(string(alice.Key))
	dice := model.NewMessage()
	dice.ID = 1
	dice.Peer = alice.Key
	dice.From = alice.Key
	dice.Date = time.Now()
	dice.Media = model.Media{Kind: model.MediaDice, DiceEmoticon: "🎲", DiceValue: 4}
	game := model.NewMessage()
	game.ID = 2
	game.Peer = alice.Key
	game.From = alice.Key
	game.Date = time.Now()
	game.Media = model.Media{
		Kind:          model.MediaGame,
		Title:         "2048",
		Description:   "Join the numbers and get to the 2048 tile!",
		GameShortName: "2048",
	}
	a.OnHistory(alice.Key, 0, []*model.Message{dice, game}, true, false)
	tt := ui.NewTester(a.View, 800, 600)
	tt.Frame()
	saveImage(t, dir, "dice-game.png", tt)
}

func TestCaptureWebPagePreview(t *testing.T) {
	dir := os.Getenv("GRAEM_SHOT_DIR")
	if dir == "" {
		t.Skip("set GRAEM_SHOT_DIR to capture screens")
	}
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true, Sig: ui.NewSignal(0)}
	alice := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Alice", Sig: ui.NewSignal(0)}
	svc := &fakeService{ready: true, self: self}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(alice)
	a.reg.Self = self
	a.reg.Dialogs = []*model.Dialog{model.NewDialog(alice)}
	a.reg.DialogsSig.Set(a.reg.Dialogs)
	a.OnReady(self)
	a.selected.Set(string(alice.Key))
	message := model.NewMessage()
	message.ID = 1
	message.Peer = alice.Key
	message.From = alice.Key
	message.Date = time.Now()
	message.Text = "https://example.com/article"
	message.Media = model.Media{
		Kind:        model.MediaWebPage,
		URL:         "https://example.com/article",
		WebPageType: "article",
		SiteName:    "Example",
		Title:       "How tdesktop lays out link previews",
		Description: "A short summary of the article and why the card is rendered this way.",
	}
	a.OnHistory(alice.Key, 0, []*model.Message{message}, true, false)
	tt := ui.NewTester(a.View, 800, 600)
	tt.Frame()
	saveImage(t, dir, "webpage-preview.png", tt)
}

func TestCaptureServiceMessages(t *testing.T) {
	dir := os.Getenv("GRAEM_SHOT_DIR")
	if dir == "" {
		t.Skip("set GRAEM_SHOT_DIR to capture screens")
	}
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true, Sig: ui.NewSignal(0)}
	alice := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Alice", Sig: ui.NewSignal(0)}
	bob := &model.Peer{Key: model.UserKey(8), Kind: model.PeerUser, ID: 8, Title: "Bob", Sig: ui.NewSignal(0)}
	group := &model.Peer{Key: model.ChatKey(100), Kind: model.PeerChat, ID: 100, Title: "Design", IsGroup: true, Sig: ui.NewSignal(0)}
	community := &model.Peer{Key: model.ChannelKey(200), Kind: model.PeerChannel, ID: 200, Title: "Design Hub", IsChannel: true, Sig: ui.NewSignal(0)}
	svc := &fakeService{ready: true, self: self}
	a := newTestApp(&cfg, svc, Hooks{})
	for _, peer := range []*model.Peer{self, alice, bob, group, community} {
		a.reg.UpsertPeer(peer)
	}
	a.reg.Self = self
	a.reg.Dialogs = []*model.Dialog{model.NewDialog(group)}
	a.reg.DialogsSig.Set(a.reg.Dialogs)
	a.OnReady(self)
	a.selected.Set(string(group.Key))
	now := time.Now()
	service := func(id int, from *model.Peer, action model.ServiceAction) *model.Message {
		m := model.NewMessage()
		m.ID = id
		m.Peer = group.Key
		m.From = from.Key
		m.Date = now.Add(time.Duration(id) * time.Minute)
		m.Service = true
		m.ServiceAction = action
		return m
	}
	messages := []*model.Message{
		service(1, alice, model.ServiceAction{Kind: model.ServiceActionChatCreate, Title: "Design"}),
		service(2, alice, model.ServiceAction{Kind: model.ServiceActionChatAddUser, Users: []model.PeerKey{alice.Key}}),
		service(3, alice, model.ServiceAction{Kind: model.ServiceActionChatAddUser, Users: []model.PeerKey{bob.Key}}),
		service(4, bob, model.ServiceAction{Kind: model.ServiceActionChatDeleteUser, Users: []model.PeerKey{bob.Key}}),
		service(5, alice, model.ServiceAction{Kind: model.ServiceActionChatJoinedViaCommunity, Target: community.Key}),
	}
	a.OnHistory(group.Key, 0, messages, true, false)
	tt := ui.NewTester(a.View, 800, 600)
	tt.Frame()
	saveImage(t, dir, "service-messages.png", tt)
}

func TestCaptureScrollingAvatars(t *testing.T) {
	dir := os.Getenv("GRAEM_SHOT_DIR")
	if dir == "" {
		t.Skip("set GRAEM_SHOT_DIR to capture screens")
	}
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true, Sig: ui.NewSignal(0)}
	alice := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Alice", Sig: ui.NewSignal(0)}
	bob := &model.Peer{Key: model.UserKey(8), Kind: model.PeerUser, ID: 8, Title: "Bob", Sig: ui.NewSignal(0)}
	group := &model.Peer{Key: model.ChatKey(100), Kind: model.PeerChat, ID: 100, Title: "Design", IsGroup: true, Sig: ui.NewSignal(0)}
	svc := &fakeService{ready: true, self: self}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(alice)
	a.reg.UpsertPeer(bob)
	a.reg.UpsertPeer(group)
	a.reg.Self = self
	a.reg.Dialogs = []*model.Dialog{model.NewDialog(group)}
	a.reg.DialogsSig.Set(a.reg.Dialogs)
	a.OnReady(self)
	a.selected.Set(string(group.Key))
	now := time.Now()
	messages := make([]*model.Message, 0, 80)
	for i := 1; i <= 80; i++ {
		m := model.NewMessage()
		m.ID = i
		m.Peer = group.Key
		m.From = alice.Key
		if i > 40 {
			m.From = bob.Key
		}
		m.Date = now.Add(time.Duration(i) * time.Minute)
		m.Text = fmt.Sprintf("Message %d", i)
		messages = append(messages, m)
	}
	a.OnHistory(group.Key, 0, messages, true, false)
	h := a.reg.Histories[group.Key]
	indexOf := func(id int) int {
		for i, row := range h.Rows {
			if row.Msg != nil && row.Msg.ID == id {
				return i
			}
		}
		return 0
	}
	tt := ui.NewTester(a.View, 800, 600)
	a.msgList.ScrollTo(indexOf(60), s.Center)
	tt.Advance(400 * time.Millisecond)
	saveImage(t, dir, "avatars-scroll.png", tt)
	a.msgList.ScrollToEnd()
	tt.Advance(400 * time.Millisecond)
	saveImage(t, dir, "avatars-scroll-end.png", tt)
}

func TestCaptureInlineCustomEmoji(t *testing.T) {
	dir := os.Getenv("GRAEM_SHOT_DIR")
	if dir == "" {
		t.Skip("set GRAEM_SHOT_DIR to capture screens")
	}
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true, Sig: ui.NewSignal(0)}
	alice := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Alice", Sig: ui.NewSignal(0)}
	var pngData bytes.Buffer
	img := image.NewRGBA(image.Rect(0, 0, 32, 32))
	for y := 0; y < 32; y++ {
		for x := 0; x < 32; x++ {
			img.Set(x, y, color.RGBA{R: 242, G: 92, B: 140, A: 255})
		}
	}
	if err := png.Encode(&pngData, img); err != nil {
		t.Fatal(err)
	}
	svc := &fakeService{ready: true, self: self, download: pngData.Bytes(), emojiDocs: []model.Sticker{{
		DocumentID: 88, MimeType: "image/png", Emoji: "😺",
		Location: model.MediaLocation{Kind: model.LocationDocument, PhotoID: 88},
	}}}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(alice)
	a.reg.Self = self
	a.reg.Dialogs = []*model.Dialog{model.NewDialog(alice)}
	a.reg.DialogsSig.Set(a.reg.Dialogs)
	a.OnReady(self)
	a.selected.Set(string(alice.Key))
	msg := model.NewMessage()
	msg.ID = 1
	msg.Peer = alice.Key
	msg.From = alice.Key
	msg.Date = time.Now()
	msg.Text = "Hello 😺 inline!"
	msg.Entities = []model.Entity{{Kind: model.EntityCustomEmoji, Offset: 6, Length: 2, UserID: 88}}
	a.OnHistory(alice.Key, 0, []*model.Message{msg}, true, false)
	tt := ui.NewTester(a.View, 800, 600)
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		tt.Frame()
		if len(a.customEmoji) > 0 {
			tt.Advance(100 * time.Millisecond)
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	saveImage(t, dir, "inline-emoji.png", tt)
}

func TestCaptureSpoiler(t *testing.T) {
	dir := os.Getenv("GRAEM_SHOT_DIR")
	if dir == "" {
		t.Skip("set GRAEM_SHOT_DIR to capture screens")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true, Sig: ui.NewSignal(0)}
	alice := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Alice", Sig: ui.NewSignal(0)}
	svc := &fakeService{ready: true, self: self, download: gradientPNG(t, 640, 480)}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(alice)
	a.reg.Self = self
	a.reg.Dialogs = []*model.Dialog{model.NewDialog(alice)}
	a.reg.DialogsSig.Set(a.reg.Dialogs)
	a.OnReady(self)
	a.selected.Set(string(alice.Key))
	a.narrowChat.Set(true)
	revealed := model.NewMessage()
	revealed.ID = 1
	revealed.Peer = alice.Key
	revealed.From = alice.Key
	revealed.Date = time.Now().Add(-time.Minute)
	revealed.Media = model.Media{
		Kind: model.MediaPhoto, Width: 640, Height: 480, Spoiler: true,
		Location: model.MediaLocation{Kind: model.LocationPhoto, PhotoID: 1, AccessHash: 1},
	}
	revealed.MediaRevealed = true
	hidden := model.NewMessage()
	hidden.ID = 2
	hidden.Peer = alice.Key
	hidden.From = alice.Key
	hidden.Date = time.Now()
	hidden.Text = "Spoiler inside"
	hidden.Media = model.Media{
		Kind: model.MediaPhoto, Width: 640, Height: 480, Spoiler: true,
		Location: model.MediaLocation{Kind: model.LocationPhoto, PhotoID: 2, AccessHash: 1},
	}
	a.OnHistory(alice.Key, 0, []*model.Message{revealed, hidden}, true, false)
	tt := ui.NewTester(a.View, 1000, 700)
	for i := 0; i < 50; i++ {
		tt.Frame()
		if a.media.Get(revealed.Media.Location, 900).Peek() != nil {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	tt.Frame()
	saveImage(t, dir, "spoiler.png", tt)
}
