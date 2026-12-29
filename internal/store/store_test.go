package store

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/model"
)

func testStore(t *testing.T) *Store {
	t.Helper()
	s, err := Open(filepath.Join(t.TempDir(), "cache.db"), func(err error) { t.Log(err) })
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	return s
}

func TestPeersDialogsDraftsAndContacts(t *testing.T) {
	s := testStore(t)
	now := time.Now().Truncate(time.Second)
	self := &model.Peer{
		Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, AccessHash: 11,
		Title: "Me", FirstName: "Me", Username: "me", IsSelf: true,
		Sig: ui.NewSignal(0),
	}
	alice := &model.Peer{
		Key: model.UserKey(2), Kind: model.PeerUser, ID: 2, AccessHash: 22,
		Title: "Alice", FirstName: "Alice", LastName: "A", Username: "alice",
		Phone: "123", PhotoID: 99, PhotoDCID: 2, IsContact: true, MutualContact: true,
		Blocked: true, LastSeen: now, Usernames: []string{"alice", "alice2"}, Sig: ui.NewSignal(0),
	}
	dialog := model.NewDialog(alice)
	dialog.Pinned = true
	dialog.Unread = 3
	dialog.Mentions = 1
	dialog.ReadInboxMaxID = 10
	dialog.ReadOutboxMaxID = 9
	dialog.TopMessageID = 10
	dialog.LastDate = now
	dialog.LastText = "hello"
	dialog.Muted = true
	dialog.MuteUntil = now.Add(time.Hour)
	dialog.TTLPeriod = 60
	dialog.Draft = "draft"
	dialog.DraftReplyTo = 4
	dialog.DraftEntities = []model.Entity{{Kind: model.EntityBold, Offset: 0, Length: 2}}

	s.SavePeers([]*model.Peer{self, alice})
	s.SaveContacts([]*model.Peer{alice}, true)
	s.SaveDialogs([]*model.Dialog{dialog})
	s.SaveDraft(alice.Key, dialog.Draft, dialog.DraftEntities, dialog.DraftReplyTo)
	s.SaveFolders([]model.Folder{
		{ID: 3, Title: "Friends", Emoticon: "👥", Color: 2, HasColor: true},
		{ID: 2, Title: "Work"},
	})
	s.SaveContactNote(alice.Key, "met at the conference")
	s.SaveTopics(alice.Key, []model.Topic{
		{ID: 5, Title: "News", IconColor: 0x6fb9f0, Unread: 2, TopMessage: 40},
		{ID: 7, Title: "Support", Closed: true, Pinned: true},
	})
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := s.Flush(ctx); err != nil {
		t.Fatal(err)
	}
	snapshot, err := s.LoadSnapshot(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(snapshot.Peers) != 2 || len(snapshot.Dialogs) != 1 {
		t.Fatalf("snapshot = %d peers, %d dialogs", len(snapshot.Peers), len(snapshot.Dialogs))
	}
	if len(snapshot.Folders) != 2 || snapshot.Folders[0].ID != 3 || snapshot.Folders[1].ID != 2 ||
		snapshot.Folders[0].Title != "Friends" || !snapshot.Folders[0].HasColor || snapshot.Folders[0].Color != 2 {
		t.Fatalf("folders = %+v", snapshot.Folders)
	}
	topics, ok := s.LoadTopics(alice.Key)
	if !ok || len(topics) != 2 || topics[0].ID != 5 || topics[0].Unread != 2 || !topics[1].Closed || !topics[1].Pinned {
		t.Fatalf("topics = %+v ok=%v", topics, ok)
	}
	var got *model.Peer
	for _, p := range snapshot.Peers {
		if p.ID == 2 {
			got = p
		}
	}
	if got == nil || !got.IsContact || !got.MutualContact || !got.Blocked || got.Phone != "123" || got.Note != "met at the conference" {
		t.Fatalf("contact peer = %+v", got)
	}
	if len(got.Usernames) != 2 {
		t.Fatalf("usernames = %v", got.Usernames)
	}
	d := snapshot.Dialogs[0]
	if !d.Pinned || d.Unread != 3 || d.LastText != "hello" || !d.Muted || d.TTLPeriod != 60 {
		t.Fatalf("dialog = %+v", d)
	}
	if d.Draft != "draft" || d.DraftReplyTo != 4 || len(d.DraftEntities) != 1 {
		t.Fatalf("draft = %+v", d)
	}
}

func TestMessagesMediaAndDelete(t *testing.T) {
	s := testStore(t)
	now := time.Now().Truncate(time.Second)
	peer := &model.Peer{
		Key: model.ChatKey(5), Kind: model.PeerChat, ID: 5, Title: "Group",
		Sig: ui.NewSignal(0),
	}
	photo := model.NewMessage()
	photo.ID = 10
	photo.Peer = peer.Key
	photo.From = model.UserKey(2)
	photo.Date = now
	photo.Text = "photo 😀"
	photo.Entities = []model.Entity{{Kind: model.EntityBold, Offset: 0, Length: 5}}
	photo.Reactions = []model.MessageReaction{{Emoji: "❤️", Count: 2, Chosen: true}}
	photo.Translation = "hello"
	photo.TranslationLang = "en"
	photo.ShowTranslation = true
	photo.Media = model.Media{
		Kind: model.MediaPhoto, Width: 640, Height: 480, Spoiler: true,
		Location: model.MediaLocation{
			Kind: model.LocationPhoto, PhotoID: 77, AccessHash: 88,
			FileReference: []byte{1, 2, 3}, ThumbSize: "x", DCID: 4,
		},
		Thumb: model.MediaLocation{
			Kind: model.LocationPhoto, PhotoID: 77, AccessHash: 88,
			FileReference: []byte{1, 2, 3}, ThumbSize: "s", DCID: 4,
		},
	}
	doc := model.NewMessage()
	doc.ID = 11
	doc.Peer = peer.Key
	doc.From = model.UserKey(3)
	doc.Date = now.Add(time.Second)
	doc.Out = true
	doc.State = model.StateRead
	doc.ReplyToID = 10
	doc.ServiceAction = model.ServiceAction{
		Kind:  model.ServiceActionChatAddUser,
		Users: []model.PeerKey{model.UserKey(3)},
	}
	doc.Media = model.Media{
		Kind: model.MediaFile, FileName: "report.pdf", MimeType: "application/pdf",
		Size: 4096, Width: 0, Height: 0, Duration: 12, Waveform: []uint8{0, 31, 16, 4},
		URL: "https://example.com/report", WebPageType: "article", Author: "Example",
		DiceValue: 4, DiceEmoticon: "🎲", GameID: 7, GameAccessHash: 8, GameShortName: "2048",
		Currency: "USD", TotalAmount: 1450, ReceiptMsgID: 12, InvoiceTest: true, ShippingRequested: true,
		GiveawayQuantity: 5, GiveawayMonths: 12, GiveawayStars: 100, GiveawayUntil: time.Now(),
		GiveawayWinners: 5, GiveawayUnclaimed: 2, GiveawayRefunded: true, GiveawayOnlyNew: true,
		StoryPeer: model.UserKey(9), StoryID: 4, StoryMention: true,
		PaidStars: 25, PaidCount: 2, PaidUnlocked: true,
		Location: model.MediaLocation{
			Kind: model.LocationDocument, PhotoID: 55, AccessHash: 66,
			FileReference: []byte{4, 5}, DCID: 2,
		},
		Thumb: model.MediaLocation{
			Kind: model.LocationDocument, PhotoID: 55, AccessHash: 66,
			FileReference: []byte{4, 5}, ThumbSize: "m", DCID: 2,
		},
	}
	dialog := model.NewDialog(peer)
	dialog.ReadOutboxMaxID = 11
	dialog.TopMessageID = 11
	dialog.LastDate = doc.Date
	s.SavePeers([]*model.Peer{peer})
	s.SaveDialogs([]*model.Dialog{dialog})
	s.SaveMessages(peer.Key, []*model.Message{photo, doc})
	ctx := context.Background()
	flushCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := s.Flush(flushCtx); err != nil {
		t.Fatal(err)
	}
	msgs, err := s.LoadMessages(ctx, peer.Key, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(msgs) != 2 {
		t.Fatalf("messages = %d", len(msgs))
	}
	if msgs[0].ID != 10 || msgs[0].Media.Kind != model.MediaPhoto ||
		msgs[0].Media.Location.PhotoID != 77 || msgs[0].Media.Thumb.ThumbSize != "s" ||
		!msgs[0].Media.Spoiler || len(msgs[0].Entities) != 1 {
		t.Fatalf("photo = %+v", msgs[0])
	}
	if msgs[1].ID != 11 || msgs[1].Media.Kind != model.MediaFile ||
		msgs[1].Media.FileName != "report.pdf" || msgs[1].Media.Thumb.ThumbSize != "m" ||
		len(msgs[1].Media.Waveform) != 4 || msgs[1].Media.Waveform[1] != 31 ||
		msgs[1].ServiceAction.Kind != model.ServiceActionChatAddUser ||
		len(msgs[1].ServiceAction.Users) != 1 || msgs[1].ServiceAction.Users[0] != model.UserKey(3) ||
		msgs[1].Media.URL != "https://example.com/report" || msgs[1].Media.WebPageType != "article" ||
		msgs[1].Media.Author != "Example" || msgs[1].Media.DiceValue != 4 ||
		msgs[1].Media.DiceEmoticon != "🎲" || msgs[1].Media.GameID != 7 ||
		msgs[1].Media.GameShortName != "2048" || msgs[1].Media.Currency != "USD" ||
		msgs[1].Media.TotalAmount != 1450 || msgs[1].Media.ReceiptMsgID != 12 ||
		!msgs[1].Media.InvoiceTest || !msgs[1].Media.ShippingRequested ||
		msgs[1].Media.GiveawayQuantity != 5 || msgs[1].Media.GiveawayMonths != 12 ||
		msgs[1].Media.GiveawayStars != 100 || !msgs[1].Media.GiveawayRefunded ||
		!msgs[1].Media.GiveawayOnlyNew || msgs[1].Media.StoryPeer != model.UserKey(9) ||
		msgs[1].Media.StoryID != 4 || !msgs[1].Media.StoryMention ||
		msgs[1].Media.PaidStars != 25 || msgs[1].Media.PaidCount != 2 ||
		!msgs[1].Media.PaidUnlocked ||
		msgs[1].State != model.StateRead {
		t.Fatalf("doc = %+v", msgs[1])
	}
	s.DeleteMessages(peer.Key, []int{10})
	if err := s.Flush(flushCtx); err != nil {
		t.Fatal(err)
	}
	msgs, err = s.LoadMessages(ctx, peer.Key, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(msgs) != 1 || msgs[0].ID != 11 {
		t.Fatalf("after delete = %+v", msgs)
	}
	s.DeleteChat(peer.Key)
	if err := s.Flush(flushCtx); err != nil {
		t.Fatal(err)
	}
	snapshot, err := s.LoadSnapshot(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(snapshot.Peers) != 0 || len(snapshot.Dialogs) != 0 {
		t.Fatalf("after delete chat: %+v", snapshot)
	}
}

func TestEncryptedStoreAndPlainMigration(t *testing.T) {
	path := filepath.Join(t.TempDir(), "cache.db")
	key := make([]byte, 32)
	for i := range key {
		key[i] = byte(i + 1)
	}
	plain, err := Open(path, func(err error) { t.Log(err) })
	if err != nil {
		t.Fatal(err)
	}
	peer := &model.Peer{
		Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Alice",
		Sig: ui.NewSignal(0),
	}
	plain.SavePeers([]*model.Peer{peer})
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	if err := plain.Flush(ctx); err != nil {
		t.Fatal(err)
	}
	cancel()
	if err := plain.Close(); err != nil {
		t.Fatal(err)
	}
	encrypted, err := OpenEncrypted(path, key, func(err error) { t.Log(err) })
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel = context.WithTimeout(context.Background(), 5*time.Second)
	snapshot, err := encrypted.LoadSnapshot(ctx)
	cancel()
	if err != nil {
		t.Fatal(err)
	}
	if len(snapshot.Peers) != 1 || snapshot.Peers[0].ID != 7 {
		t.Fatalf("encrypted peers = %+v", snapshot.Peers)
	}
	if err := encrypted.Close(); err != nil {
		t.Fatal(err)
	}
	header, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(header) >= 16 && string(header[:16]) == "SQLite format 3\x00" {
		t.Fatal("cache is still a plain SQLite database")
	}
	reopened, err := OpenEncrypted(path, key, func(err error) { t.Log(err) })
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel = context.WithTimeout(context.Background(), 5*time.Second)
	snapshot, err = reopened.LoadSnapshot(ctx)
	cancel()
	if err != nil || len(snapshot.Peers) != 1 {
		t.Fatalf("reopened = %+v %v", snapshot.Peers, err)
	}
	_ = reopened.Close()
}

func TestCompact(t *testing.T) {
	s := testStore(t)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := s.Compact(ctx); err != nil {
		t.Fatal(err)
	}
	if s.Size() <= 0 {
		t.Fatalf("database size = %d", s.Size())
	}
}

func TestStickerSetsRoundTrip(t *testing.T) {
	s := testStore(t)
	first := model.StickerSet{ID: 1, AccessHash: 11, Title: "Cats", ShortName: "cats", Count: 2}
	second := model.StickerSet{ID: 2, AccessHash: 22, Title: "Dogs", ShortName: "dogs", Count: 1}
	s.SaveStickerSets([]model.StickerSet{first, second})
	stickers := []model.Sticker{
		{
			DocumentID: 101, AccessHash: 111, FileReference: []byte{1, 2}, Emoji: "😺",
			MimeType: "application/x-tgsticker", Width: 512, Height: 512,
			Location: model.MediaLocation{Kind: model.LocationDocument, PhotoID: 101, AccessHash: 111, FileReference: []byte{1, 2}, DCID: 2},
			Thumb:    model.MediaLocation{Kind: model.LocationDocument, PhotoID: 101, AccessHash: 111, FileReference: []byte{1, 2}, ThumbSize: "m", DCID: 2},
		},
		{
			DocumentID: 102, AccessHash: 112, FileReference: []byte{3}, Emoji: "🐱",
			MimeType: "image/webp", Width: 128, Height: 128,
			Location: model.MediaLocation{Kind: model.LocationDocument, PhotoID: 102, AccessHash: 112, FileReference: []byte{3}, DCID: 4},
		},
	}
	s.SaveStickerSet(first, stickers)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := s.Flush(ctx); err != nil {
		t.Fatal(err)
	}
	sets, ok := s.LoadStickerSets()
	if !ok || len(sets) != 2 || sets[0].ID != 1 || sets[1].ID != 2 {
		t.Fatalf("sticker sets = %+v ok=%v", sets, ok)
	}
	got, ok := s.LoadStickerSet(1)
	if !ok || len(got) != 2 || got[0].DocumentID != 101 || got[0].Emoji != "😺" || got[0].Thumb.ThumbSize != "m" || string(got[0].FileReference) != string([]byte{1, 2}) {
		t.Fatalf("stickers = %+v ok=%v", got, ok)
	}
	s.SaveStickerSets([]model.StickerSet{second})
	if err := s.Flush(ctx); err != nil {
		t.Fatal(err)
	}
	if _, ok := s.LoadStickerSet(1); ok {
		t.Fatal("documents of a removed sticker set were not deleted")
	}
}

func TestCustomEmojiRoundTrip(t *testing.T) {
	s := testStore(t)
	docs := []model.Sticker{{
		DocumentID: 501, AccessHash: 502, FileReference: []byte{7},
		MimeType: "application/x-tgsticker", Emoji: "🐱",
		Location: model.MediaLocation{Kind: model.LocationDocument, PhotoID: 501, AccessHash: 502, FileReference: []byte{7}, DCID: 2},
		Thumb:    model.MediaLocation{Kind: model.LocationDocument, PhotoID: 501, AccessHash: 502, FileReference: []byte{7}, ThumbSize: "m", DCID: 2},
	}}
	s.SaveCustomEmoji(docs)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := s.Flush(ctx); err != nil {
		t.Fatal(err)
	}
	got, ok := s.LoadCustomEmoji([]int64{501})
	if !ok || len(got) != 1 || got[0].DocumentID != 501 || got[0].MimeType != "application/x-tgsticker" || got[0].Thumb.ThumbSize != "m" {
		t.Fatalf("custom emoji = %+v ok=%v", got, ok)
	}
}
