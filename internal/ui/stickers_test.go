package appui

import (
	"errors"
	"testing"
	"time"

	"github.com/alimy/graem/internal/config"
	"github.com/alimy/graem/internal/model"
)

func TestStickerPanelFlow(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	alice := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Alice"}
	svc := &fakeService{
		ready:       true,
		stickerSets: []model.StickerSet{{ID: 1, AccessHash: 2, Title: "Cats", Count: 1}},
		stickerSetDocs: map[int64][]model.Sticker{1: {
			{DocumentID: 5, AccessHash: 6, Emoji: "😺", MimeType: "application/x-tgsticker"},
		}},
	}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(alice)
	a.reg.Dialogs = []*model.Dialog{model.NewDialog(alice)}
	a.ready.Set(true)
	a.selected.Set(string(alice.Key))
	a.draft.Set("draft stays")
	a.openStickerTab()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if len(a.stickers.Peek()) > 0 && !a.stickersLoading.Peek() {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	if sets := a.stickerSets.Peek(); len(sets) != 1 || sets[0].Title != "Cats" {
		t.Fatalf("sticker sets = %+v", sets)
	}
	stickers := a.stickers.Peek()
	if len(stickers) != 1 || stickers[0].DocumentID != 5 || stickers[0].Emoji != "😺" {
		t.Fatalf("stickers = %+v", stickers)
	}
	a.emojiOpen.Set(true)
	a.sendSticker(stickers[0])
	if svc.sentSticker.DocumentID != 5 {
		t.Fatalf("sent sticker = %+v", svc.sentSticker)
	}
	if a.emojiOpen.Peek() || a.draft.Peek() != "draft stays" {
		t.Fatalf("after sticker = open %v draft %q", a.emojiOpen.Peek(), a.draft.Peek())
	}
}

func TestAnimatedStickerKinds(t *testing.T) {
	if !animatedSticker(model.Media{MimeType: "application/x-tgsticker"}) {
		t.Fatal("TGS sticker is not animated")
	}
	if !animatedSticker(model.Media{MimeType: "video/webm"}) {
		t.Fatal("WebM sticker is not animated")
	}
	if animatedSticker(model.Media{MimeType: "image/webp"}) {
		t.Fatal("static sticker treated as animated")
	}
}

func TestStickerLocationError(t *testing.T) {
	if !stickerLocationError(errors.New("rpc error code 400: LOCATION_INVALID")) {
		t.Fatal("LOCATION_INVALID not detected")
	}
	if !stickerLocationError(errors.New("FILE_REFERENCE_EXPIRED")) {
		t.Fatal("FILE_REFERENCE_EXPIRED not detected")
	}
	if stickerLocationError(errors.New("network is unreachable")) {
		t.Fatal("network error treated as a stale location")
	}
}

func TestOnEditResetsStickerFailure(t *testing.T) {
	cfg := config.Default()
	alice := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Alice"}
	a := newTestApp(&cfg, &fakeService{ready: true}, Hooks{})
	a.reg.UpsertPeer(alice)
	d := model.NewDialog(alice)
	a.reg.Dialogs = []*model.Dialog{d}
	h := model.NewHistory(alice)
	m := model.NewMessage()
	m.ID = 9
	m.Peer = alice.Key
	m.From = alice.Key
	m.Date = time.Now()
	m.Media = model.Media{
		Kind: model.MediaSticker, MimeType: "application/x-tgsticker",
		Location: model.MediaLocation{Kind: model.LocationDocument, PhotoID: 9, AccessHash: 1},
	}
	h.Messages = []*model.Message{m}
	a.reg.Histories[alice.Key] = h
	key := gifKey(m)
	a.stickerFailed[key] = true
	a.stickerLoading[key] = true
	fresh := *m
	fresh.Media = m.Media
	fresh.Media.Location.FileReference = []byte{9, 9}
	a.OnEditMessage(&fresh)
	if a.stickerFailed[key] || a.stickerLoading[key] {
		t.Fatalf("sticker state after refresh = failed %v loading %v", a.stickerFailed[key], a.stickerLoading[key])
	}
}
