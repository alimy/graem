package appui

import (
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
