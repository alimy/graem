package appui

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/alimy/graem/internal/config"
	"github.com/alimy/graem/internal/model"
	"github.com/alimy/graem/internal/theme"
	"github.com/egoist/mygo/ui"
)

func TestReactionUpdateReplacesChips(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	alice := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Alice"}
	a := newTestApp(&cfg, &fakeService{ready: true}, Hooks{})
	a.reg.UpsertPeer(alice)
	msg := model.NewMessage()
	msg.ID = 4
	msg.Peer = alice.Key
	msg.From = alice.Key
	a.reg.Histories[alice.Key] = model.NewHistory(alice)
	a.reg.Histories[alice.Key].Messages = []*model.Message{msg}
	a.OnMessageReactions(alice.Key, 4, []model.MessageReaction{{Emoji: "🔥", Count: 3, Chosen: true}})
	if len(msg.Reactions) != 1 || msg.Reactions[0].Count != 3 || !msg.Reactions[0].Chosen {
		t.Fatalf("reaction update = %+v", msg.Reactions)
	}
}

func TestCustomEmojiReactionLoadsDocument(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	alice := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Alice"}
	svc := &fakeService{ready: true, emojiDocs: []model.Sticker{{
		DocumentID: 88, MimeType: "application/x-tgsticker", Emoji: "🐱",
		Location: model.MediaLocation{Kind: model.LocationDocument, PhotoID: 88},
	}}}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(alice)
	a.ensureCustomEmoji(88)
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if _, ok := a.customEmoji[88]; ok {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	if len(svc.emojiIDs) != 1 || svc.emojiIDs[0] != 88 {
		t.Fatalf("custom emoji request = %v", svc.emojiIDs)
	}
	if sticker, ok := a.customEmoji[88]; !ok || sticker.MimeType != "application/x-tgsticker" {
		t.Fatalf("custom emoji cache = %+v", a.customEmoji)
	}
}

func TestReactionListDialog(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	alice := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Alice"}
	svc := &fakeService{
		ready: true, self: self,
		reactionUsers: []model.ReactionUser{{Peer: alice, Emoji: "❤️", Date: time.Now()}},
	}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(alice)
	a.reg.Self = self
	a.selected.Set(string(alice.Key))
	msg := model.NewMessage()
	msg.ID = 7
	msg.Peer = alice.Key
	msg.From = alice.Key
	msg.Text = "reactions"
	msg.Reactions = []model.MessageReaction{{Emoji: "❤️", Count: 1}}
	a.reg.Histories[alice.Key] = model.NewHistory(alice)
	a.reg.Histories[alice.Key].Messages = []*model.Message{msg}
	tt := ui.NewTester(a.View, 800, 600)
	a.openReactionList(msg)
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) && a.reactionLoading.Peek() {
		tt.Frame()
		time.Sleep(5 * time.Millisecond)
	}
	tt.Frame()
	if svc.reactionUsersMsgID != 7 || svc.reactionUsersPeer != alice || !tt.HasText("Alice") {
		t.Fatalf("reaction list = peer=%v id=%d texts=%v", svc.reactionUsersPeer, svc.reactionUsersMsgID, tt.Texts())
	}
	if !a.reactionOpen.Peek() {
		t.Fatal("reaction list dialog closed")
	}
	a.closeReactionList()
}

func TestScheduledMediaReplacement(t *testing.T) {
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
	a.reg.Dialogs = []*model.Dialog{model.NewDialog(alice)}
	a.reg.DialogsSig.Set(a.reg.Dialogs)
	a.OnReady(self)
	a.selected.Set(string(alice.Key))
	msg := model.NewMessage()
	msg.ID = 21
	msg.Peer = alice.Key
	msg.From = self.Key
	msg.Out = true
	msg.Date = time.Now().Add(time.Hour)
	msg.Media = model.Media{Kind: model.MediaPhoto, FileName: "old.jpg"}
	a.scheduledPeer = alice.Key
	a.scheduledMsgs.Set([]*model.Message{msg})
	a.openReschedule(msg)
	if a.scheduleExistingID != 21 || a.scheduleExistingMedia != model.MediaPhoto || a.scheduleExistingName != "old.jpg" {
		t.Fatalf("reschedule media = %d %v %q", a.scheduleExistingID, a.scheduleExistingMedia, a.scheduleExistingName)
	}
	a.scheduleMediaPath = "/tmp/new.jpg"
	a.scheduleMediaName = "new.jpg"
	a.scheduleText.Set("")
	a.scheduleDate.Set(time.Now().Add(2 * time.Hour))
	a.saveSchedule()
	if svc.replacedMedia == nil || svc.replacedMedia.id != 21 || svc.replacedMedia.path != "/tmp/new.jpg" ||
		svc.replacedMedia.caption != "" || svc.replacedMedia.repeat != 0 {
		t.Fatalf("replaced media = %+v", svc.replacedMedia)
	}
	if a.scheduleOpen.Peek() {
		t.Fatal("schedule dialog stayed open")
	}
}

func TestMarkActiveChatReadClearsUnreadReactions(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	alice := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Alice"}
	svc := &fakeService{ready: true}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(alice)
	d := model.NewDialog(alice)
	d.TopMessageID = 10
	d.ReadInboxMaxID = 10
	d.UnreadReactions = 2
	a.reg.Dialogs = []*model.Dialog{d}
	a.reg.DialogsSig.Set(a.reg.Dialogs)
	h := model.NewHistory(alice)
	h.Messages = []*model.Message{func() *model.Message {
		m := model.NewMessage()
		m.ID = 10
		m.Peer = alice.Key
		m.From = alice.Key
		m.Text = "hello"
		return m
	}()}
	h.Rebuild()
	a.reg.Histories[alice.Key] = h
	a.selected.Set(string(alice.Key))
	tt := ui.NewTester(a.View, 800, 600)
	tt.Frame()
	a.markActiveChatRead()
	if svc.readReactionPeer != alice.Key || d.UnreadReactions != 0 {
		t.Fatalf("read reactions = %q %d", svc.readReactionPeer, d.UnreadReactions)
	}
}

func TestCustomEmojiCacheUsedOffline(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	storage := &fakeStore{emojiDocs: map[int64]model.Sticker{77: {
		DocumentID: 77, MimeType: "application/x-tgsticker", Emoji: "🔥",
		Location: model.MediaLocation{Kind: model.LocationDocument, PhotoID: 77},
	}}}
	svc := &fakeService{ready: true, emojiErr: errors.New("offline")}
	a := newTestApp(&cfg, svc, Hooks{Store: storage})
	tt := ui.NewTester(a.View, 800, 600)
	tt.Frame()
	a.ensureCustomEmoji(77)
	for i := 0; i < 200; i++ {
		if _, ok := a.customEmoji[77]; ok {
			break
		}
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
	}
	if sticker, ok := a.customEmoji[77]; !ok || sticker.MimeType != "application/x-tgsticker" {
		t.Fatalf("cached custom emoji = %+v", a.customEmoji)
	}
	if len(svc.emojiIDs) != 0 {
		t.Fatalf("network custom emoji loaded despite cache: %v", svc.emojiIDs)
	}
}

func TestInlineCustomEmojiRequestsDocument(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	alice := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Alice"}
	svc := &fakeService{ready: true, self: self, emojiDocs: []model.Sticker{{
		DocumentID: 88, MimeType: "application/x-tgsticker", Emoji: "😺",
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
	msg.Text = "hi 😺"
	msg.Entities = []model.Entity{{Kind: model.EntityCustomEmoji, Offset: 3, Length: 2, UserID: 88}}
	a.OnHistory(alice.Key, 0, []*model.Message{msg}, true, false)
	tt := ui.NewTester(a.View, 800, 600)
	tt.Frame()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) && len(svc.emojiIDs) == 0 {
		tt.Frame()
		time.Sleep(5 * time.Millisecond)
	}
	if len(svc.emojiIDs) != 1 || svc.emojiIDs[0] != 88 {
		t.Fatalf("inline custom emoji request = %v", svc.emojiIDs)
	}
}

func TestCustomEmojiDoesNotCreateVideoRuntimes(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	alice := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Alice"}
	svc := &fakeService{ready: true, self: self, emojiDocs: []model.Sticker{{
		DocumentID: 88, MimeType: "application/x-tgsticker", Emoji: "😺",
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
	msg.Text = "hi 😺"
	msg.Entities = []model.Entity{{Kind: model.EntityCustomEmoji, Offset: 3, Length: 2, UserID: 88}}
	msg.Reactions = []model.MessageReaction{{DocumentID: 88, Count: 1}}
	a.OnHistory(alice.Key, 0, []*model.Message{msg}, true, false)
	tt := ui.NewTester(a.View, 800, 600)
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		tt.Frame()
		if len(a.customEmoji) > 0 {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	if len(a.stickerRuntimes) != 0 {
		t.Fatalf("custom emoji created video runtimes: %d", len(a.stickerRuntimes))
	}
}

func TestSwitchChatsWithCustomEmojiDoesNotHang(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	alice := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Alice"}
	bob := &model.Peer{Key: model.UserKey(8), Kind: model.PeerUser, ID: 8, Title: "Bob"}
	svc := &fakeService{ready: true, self: self, emojiDocs: []model.Sticker{{
		DocumentID: 88, MimeType: "image/png", Emoji: "😺",
		Location: model.MediaLocation{Kind: model.LocationDocument, PhotoID: 88},
	}}}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(alice)
	a.reg.UpsertPeer(bob)
	a.reg.Self = self
	a.reg.Dialogs = []*model.Dialog{model.NewDialog(alice), model.NewDialog(bob)}
	a.reg.DialogsSig.Set(a.reg.Dialogs)
	a.OnReady(self)
	newMsg := func(peer *model.Peer, id int) *model.Message {
		m := model.NewMessage()
		m.ID = id
		m.Peer = peer.Key
		m.From = peer.Key
		m.Text = "hi 😺"
		m.Entities = []model.Entity{{Kind: model.EntityCustomEmoji, Offset: 3, Length: 2, UserID: 88}}
		m.Reactions = []model.MessageReaction{{DocumentID: 88, Count: 1}}
		return m
	}
	a.OnHistory(alice.Key, 0, []*model.Message{newMsg(alice, 1)}, true, false)
	a.OnHistory(bob.Key, 0, []*model.Message{newMsg(bob, 2)}, true, false)
	tt := ui.NewTester(a.View, 800, 600)
	for i := 0; i < 10; i++ {
		a.openChat(alice.Key)
		tt.Frame()
		a.openChat(bob.Key)
		tt.Frame()
	}
	if len(a.stickerRuntimes) != 0 {
		t.Fatalf("custom emoji switch created video runtimes: %d", len(a.stickerRuntimes))
	}
}

func TestProxyLinkImport(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	svc := &fakeService{ready: true, proxyMode: "system"}
	a := newTestApp(&cfg, svc, Hooks{})
	a.screen.Set(ScreenMain)
	a.ready.Set(true)
	a.settingsPage.Set("advanced")
	a.OpenSettings()
	tt := ui.NewTester(a.View, 900, 640)
	tt.Frame()
	if err := tt.Click("Connection type"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click("Import link or QR"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	a.proxyImportText.Set("https://t.me/socks?server=proxy.example&port=1081&user=u&pass=p")
	tt.Frame()
	if err := tt.Click("Import"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.proxyChoice.Peek() != "manual" || a.proxyHost.Peek() != "proxy.example" ||
		a.proxyPort.Peek() != "1081" || a.proxyUser.Peek() != "u" || a.proxyPass.Peek() != "p" || a.proxyImportOpen.Peek() {
		t.Fatalf("imported manual proxy = %q %q %q %q %q open=%v", a.proxyChoice.Peek(), a.proxyHost.Peek(), a.proxyPort.Peek(), a.proxyUser.Peek(), a.proxyPass.Peek(), a.proxyImportOpen.Peek())
	}
	a.proxyImportText.Set("https://t.me/proxy?server=mtproxy.example&port=443&secret=dd0123456789abcdef0123456789abcdef")
	a.applyProxyImport()
	if a.proxyChoice.Peek() != "mtproxy" || a.proxyMTHost.Peek() != "mtproxy.example" || a.proxyMTSecret.Peek() == "" {
		t.Fatalf("imported MTProto proxy = %q %q", a.proxyChoice.Peek(), a.proxyMTHost.Peek())
	}
}

func TestStickerSearchShowsResults(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	results := []model.Sticker{{DocumentID: 501, AccessHash: 502, Emoji: "🐱", MimeType: "image/webp"}}
	svc := &fakeService{ready: true, stickerSearchResults: results}
	a := newTestApp(&cfg, svc, Hooks{})
	tt := ui.NewTester(a.View, 800, 600)
	a.openStickerTab()
	a.stickerSearch.Set("cat")
	a.stickerSearchChanged("cat")
	for i := 0; i < 200 && (svc.stickerSearchQuery == "" || a.stickerSearching.Peek()); i++ {
		tt.Advance(50 * time.Millisecond)
		tt.Frame()
	}
	if svc.stickerSearchQuery != "cat" {
		t.Fatalf("sticker search query = %q", svc.stickerSearchQuery)
	}
	if a.stickerSearching.Peek() || len(a.stickerSearchDocs.Peek()) != 1 || a.stickerSearchDocs.Peek()[0].DocumentID != 501 {
		t.Fatalf("sticker search state = searching=%v docs=%+v", a.stickerSearching.Peek(), a.stickerSearchDocs.Peek())
	}
}

func TestSavedGifsPanel(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	gifs := []model.Sticker{{DocumentID: 601, AccessHash: 602, MimeType: "video/mp4"}}
	svc := &fakeService{ready: true, savedGifs: gifs}
	a := newTestApp(&cfg, svc, Hooks{})
	tt := ui.NewTester(a.View, 800, 600)
	a.emojiOpen.Set(true)
	a.openGifTab()
	for i := 0; i < 200 && (a.savedGifsLoading.Peek() || len(a.savedGifs.Peek()) == 0); i++ {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
	}
	if a.emojiTab.Peek() != "gifs" || a.savedGifsLoading.Peek() || len(a.savedGifs.Peek()) != 1 || a.savedGifs.Peek()[0].DocumentID != 601 {
		t.Fatalf("gif panel state = tab=%q loading=%v gifs=%+v", a.emojiTab.Peek(), a.savedGifsLoading.Peek(), a.savedGifs.Peek())
	}
	tt.Frame()
}

func TestRemoveSavedGif(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	gif := model.Sticker{DocumentID: 701, AccessHash: 702, MimeType: "video/mp4"}
	svc := &fakeService{ready: true}
	a := newTestApp(&cfg, svc, Hooks{})
	tt := ui.NewTester(a.View, 800, 600)
	a.savedGifsFetched = true
	a.savedGifs.Set([]model.Sticker{gif, {DocumentID: 703, AccessHash: 704}})
	a.removeSavedGif(gif)
	for i := 0; i < 200 && svc.removedGif.DocumentID == 0; i++ {
		tt.Advance(50 * time.Millisecond)
		tt.Frame()
	}
	if svc.removedGif.DocumentID != 701 || len(a.savedGifs.Peek()) != 1 || a.savedGifs.Peek()[0].DocumentID != 703 {
		t.Fatalf("removed gif = %+v, remaining = %+v", svc.removedGif, a.savedGifs.Peek())
	}
	svc.removeGifErr = errors.New("network")
	a.savedGifs.Set([]model.Sticker{gif})
	a.removeSavedGif(gif)
	for i := 0; i < 200 && len(a.savedGifs.Peek()) == 0; i++ {
		tt.Advance(50 * time.Millisecond)
		tt.Frame()
	}
	if len(a.savedGifs.Peek()) != 1 || a.savedGifs.Peek()[0].DocumentID != 701 {
		t.Fatalf("gif not restored after error: %+v", a.savedGifs.Peek())
	}
}

func TestUninstallStickerSet(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	first := model.StickerSet{ID: 1, AccessHash: 11, Title: "Cats", Count: 2}
	second := model.StickerSet{ID: 2, AccessHash: 22, Title: "Dogs", Count: 1}
	svc := &fakeService{ready: true}
	a := newTestApp(&cfg, svc, Hooks{})
	tt := ui.NewTester(a.View, 800, 600)
	tt.Frame()
	a.stickerSetsFetched = true
	a.stickerSets.Set([]model.StickerSet{first, second})
	a.stickerSetIndex.Set(0)
	a.stickerCache[first.ID] = []model.Sticker{{DocumentID: 101}}
	a.uninstallStickerSet(first, 0)
	for i := 0; i < 200 && svc.uninstalledSet.ID == 0; i++ {
		tt.Advance(50 * time.Millisecond)
		tt.Frame()
	}
	if svc.uninstalledSet.ID != 1 || len(a.stickerSets.Peek()) != 1 || a.stickerSets.Peek()[0].ID != 2 {
		t.Fatalf("uninstalled set = %+v, remaining = %+v", svc.uninstalledSet, a.stickerSets.Peek())
	}
	svc.uninstallSetErr = errors.New("network")
	a.stickerSets.Set([]model.StickerSet{second})
	a.uninstallStickerSet(second, 0)
	for i := 0; i < 200 && len(a.stickerSets.Peek()) == 0; i++ {
		tt.Advance(50 * time.Millisecond)
		tt.Frame()
	}
	if len(a.stickerSets.Peek()) != 1 || a.stickerSets.Peek()[0].ID != 2 {
		t.Fatalf("sticker set not restored after error: %+v", a.stickerSets.Peek())
	}
}

func TestMessageTranslationDialog(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	cfg.Language = "en"
	cfg.TranslateLanguage = "ru"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	alice := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Alice"}
	svc := &fakeService{ready: true, self: self, translation: "Hello, how are you?"}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(alice)
	a.reg.Self = self
	a.reg.Dialogs = []*model.Dialog{model.NewDialog(alice)}
	a.reg.DialogsSig.Set(a.reg.Dialogs)
	a.OnReady(self)
	a.reg.Histories[alice.Key] = model.NewHistory(alice)
	a.selected.Set(string(alice.Key))
	msg := model.NewMessage()
	msg.ID = 7
	msg.Peer = alice.Key
	msg.From = alice.Key
	msg.Text = "Привет, как дела?"
	a.reg.Histories[alice.Key].Messages = []*model.Message{msg}
	tt := ui.NewTester(a.View, 800, 600)
	a.openTranslation(msg)
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) && a.translationLoading.Peek() {
		tt.Frame()
		time.Sleep(5 * time.Millisecond)
	}
	tt.Frame()
	if svc.translatedPeer != alice || svc.translatedMsgID != 7 || svc.translatedLang != "ru" {
		t.Fatalf("translation request = %v %d %q", svc.translatedPeer, svc.translatedMsgID, svc.translatedLang)
	}
	if !a.translationOpen.Peek() || !tt.HasText("Hello, how are you?") {
		t.Fatalf("translation dialog = open=%v texts=%v", a.translationOpen.Peek(), tt.Texts())
	}
	a.closeTranslation()
}

func TestInlineTranslationToggle(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	alice := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Alice"}
	svc := &fakeService{ready: true, self: self, translation: "Hello, how are you?"}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(alice)
	a.reg.Self = self
	a.reg.Dialogs = []*model.Dialog{model.NewDialog(alice)}
	a.reg.DialogsSig.Set(a.reg.Dialogs)
	a.OnReady(self)
	a.reg.Histories[alice.Key] = model.NewHistory(alice)
	a.selected.Set(string(alice.Key))
	msg := model.NewMessage()
	msg.ID = 7
	msg.Peer = alice.Key
	msg.From = alice.Key
	msg.Text = "Привет, как дела?"
	a.reg.Histories[alice.Key].Messages = []*model.Message{msg}
	tt := ui.NewTester(a.View, 800, 600)
	a.translateInline(msg)
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) && msg.Translation == "" {
		tt.Frame()
		time.Sleep(5 * time.Millisecond)
	}
	tt.Frame()
	if msg.Translation != "Hello, how are you?" || !msg.ShowTranslation || !tt.HasText("Hello, how are you?") {
		t.Fatalf("inline translation = %q show=%v texts=%v", msg.Translation, msg.ShowTranslation, tt.Texts())
	}
	a.translateInline(msg)
	tt.Frame()
	if msg.ShowTranslation {
		t.Fatal("inline translation did not hide")
	}
}

func TestAudioQueueForHistory(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	peer := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Alice", Sig: ui.NewSignal(0)}
	svc := &fakeService{ready: true}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(peer)
	audioMessage := func(id int) *model.Message {
		m := model.NewMessage()
		m.ID = id
		m.Peer = peer.Key
		m.Media = model.Media{Kind: model.MediaAudio, Location: model.MediaLocation{Kind: model.LocationDocument, PhotoID: int64(id)}}
		return m
	}
	photo := model.NewMessage()
	photo.ID = 99
	photo.Peer = peer.Key
	photo.Media = model.Media{Kind: model.MediaPhoto}
	a.OnHistory(peer.Key, 0, []*model.Message{audioMessage(1), photo, audioMessage(2)}, true, false)
	queue := a.audioQueueFor(a.reg.Histories[peer.Key].Messages[0])
	if len(queue) != 2 || audioQueueIndex(queue, queue[1]) != 1 {
		t.Fatalf("audio queue = %+v", queue)
	}
}

func TestAudioSpeedSetting(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	saved := 0
	a := newTestApp(&cfg, &fakeService{ready: true}, Hooks{SaveConfig: func() error {
		saved++
		return nil
	}})
	a.setAudioSpeed(1.5)
	if a.audioSpeed.Peek() != 1.5 || cfg.AudioSpeed != 1.5 || saved != 1 {
		t.Fatalf("audio speed = %v cfg=%v saves=%d", a.audioSpeed.Peek(), cfg.AudioSpeed, saved)
	}
	a.setAudioSpeed(3)
	if a.audioSpeed.Peek() != 1 || cfg.AudioSpeed != 1 {
		t.Fatalf("invalid audio speed = %v cfg=%v", a.audioSpeed.Peek(), cfg.AudioSpeed)
	}
}

func TestVolumeSetting(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	saved := 0
	a := newTestApp(&cfg, &fakeService{ready: true}, Hooks{SaveConfig: func() error {
		saved++
		return nil
	}})
	a.setVolume(0.5)
	if a.volume.Peek() != 0.5 || cfg.Volume != 0.5 || saved != 1 {
		t.Fatalf("volume = %v cfg=%v saves=%d", a.volume.Peek(), cfg.Volume, saved)
	}
	a.setVolume(2)
	if a.volume.Peek() != 1 || cfg.Volume != 1 {
		t.Fatalf("clamped volume = %v cfg=%v", a.volume.Peek(), cfg.Volume)
	}
	a.setVolume(-1)
	if a.volume.Peek() != 0 || cfg.Volume != 0 {
		t.Fatalf("muted volume = %v cfg=%v", a.volume.Peek(), cfg.Volume)
	}
	if volumeLabel(0.75) != "75%" {
		t.Fatalf("volume label = %q", volumeLabel(0.75))
	}
}

func TestPhotoDisplaySize(t *testing.T) {
	cases := []struct {
		name         string
		w, h         int
		maxW, maxH   float32
		minW, minH   float32
		wantW, wantH float32
	}{
		{"landscape", 960, 640, 430, 430, 200, 100, 430, 430 * 640.0 / 960.0},
		{"tiny", 80, 80, 430, 430, 200, 100, 200, 100},
		{"portrait", 100, 1000, 430, 430, 200, 100, 200, 430},
		{"bounded", 960, 640, 300, 200, 0, 0, 300, 200},
	}
	for _, tc := range cases {
		gotW, gotH := photoDisplaySize(model.Media{Width: tc.w, Height: tc.h}, tc.maxW, tc.maxH, tc.minW, tc.minH)
		if absf(gotW-tc.wantW) > 0.5 || absf(gotH-tc.wantH) > 0.5 {
			t.Errorf("%s: size = %.2f x %.2f, want %.2f x %.2f", tc.name, gotW, gotH, tc.wantW, tc.wantH)
		}
	}
}

func TestPhotoCaptionMinWidth(t *testing.T) {
	if got := photoCaptionMinWidth(""); got != 0 {
		t.Fatalf("empty caption width = %v", got)
	}
	if got := photoCaptionMinWidth("short"); got != 200 {
		t.Fatalf("short caption width = %v", got)
	}
	long := strings.Repeat("wide caption ", 20)
	if got := photoCaptionMinWidth(long); got != theme.BubbleContentMaxWidth {
		t.Fatalf("long caption width = %v", got)
	}
	if theme.BubbleContentMaxWidth+2*theme.BubblePadX != theme.BubbleMaxWidth {
		t.Fatalf("bubble content width %v does not fit max width %v", theme.BubbleContentMaxWidth, theme.BubbleMaxWidth)
	}
}

func TestAlbumLayoutsStayInBounds(t *testing.T) {
	message := func(id, w, h int) *model.Message {
		m := model.NewMessage()
		m.ID = id
		m.Media = model.Media{Kind: model.MediaPhoto, Width: w, Height: h}
		return m
	}
	for count := 2; count <= 10; count++ {
		messages := make([]*model.Message, 0, count)
		for i := 0; i < count; i++ {
			messages = append(messages, message(i+1, 960, 640))
		}
		layouts, height := albumLayouts(messages, 430)
		if len(layouts) != count || height <= 0 {
			t.Fatalf("%d album layouts = %d height %v", count, len(layouts), height)
		}
		for _, layout := range layouts {
			if layout.x < 0 || layout.y < 0 || layout.w <= 0 || layout.h <= 0 ||
				layout.x+layout.w > 430.5 || layout.y+layout.h > height+0.5 {
				t.Fatalf("%d album layout out of bounds: %+v height=%v", count, layout, height)
			}
		}
	}
}

func TestStickerSearchLoadMore(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	first := []model.Sticker{{DocumentID: 501}}
	second := []model.Sticker{{DocumentID: 502}}
	svc := &fakeService{ready: true, stickerSearchResults: first, stickerSearchNext: 50, stickerSearchMoreResults: second}
	a := newTestApp(&cfg, svc, Hooks{})
	tt := ui.NewTester(a.View, 900, 640)
	a.openStickerTab()
	a.stickerSearch.Set("cat")
	a.stickerSearchChanged("cat")
	waitFor(t, func() bool {
		tt.Advance(50 * time.Millisecond)
		tt.Frame()
		return !a.stickerSearching.Peek() && len(a.stickerSearchDocs.Peek()) == 1
	})
	if a.stickerSearchNext.Peek() != 50 {
		t.Fatalf("sticker next = %d", a.stickerSearchNext.Peek())
	}
	a.loadStickerSearchMore()
	waitFor(t, func() bool {
		tt.Advance(50 * time.Millisecond)
		tt.Frame()
		return len(a.stickerSearchDocs.Peek()) == 2
	})
	if got := svc.stickerSearchPageOffsets; len(got) != 1 || got[0] != 50 {
		t.Fatalf("sticker offsets = %v", got)
	}
	if a.stickerSearchNext.Peek() != 0 || a.stickerSearchDocs.Peek()[1].DocumentID != 502 {
		t.Fatalf("sticker merged = next %d docs %+v", a.stickerSearchNext.Peek(), a.stickerSearchDocs.Peek())
	}
}

func TestInlineCustomEmojiBatchLoad(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	alice := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Alice"}
	const count = 40
	docs := make([]model.Sticker, 0, count)
	var text strings.Builder
	var entities []model.Entity
	for i := 0; i < count; i++ {
		id := int64(1000 + i)
		docs = append(docs, model.Sticker{
			DocumentID: id, MimeType: "image/png", Emoji: "😺",
			Location: model.MediaLocation{Kind: model.LocationDocument, PhotoID: id},
		})
		text.WriteString("😺")
		entities = append(entities, model.Entity{Kind: model.EntityCustomEmoji, Offset: i * 2, Length: 2, UserID: id})
	}
	svc := &fakeService{ready: true, self: self, emojiDocs: docs}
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
	msg.Text = text.String()
	msg.Entities = entities
	a.OnHistory(alice.Key, 0, []*model.Message{msg}, true, false)
	tt := ui.NewTester(a.View, 800, 600)
	tt.Frame()
	waitFor(t, func() bool {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
		return len(a.customEmoji) == count
	})
	if len(svc.emojiIDs) != count {
		t.Fatalf("custom emoji batch request size = %d (wanted one batched request of %d)", len(svc.emojiIDs), count)
	}
}
