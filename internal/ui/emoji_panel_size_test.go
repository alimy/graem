package appui

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/config"
	"github.com/alimy/graem/internal/model"
)

func TestEmojiPanelFixedSize(t *testing.T) {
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
	a.reg.Dialogs = []*model.Dialog{model.NewDialog(alice)}
	a.reg.DialogsSig.Set(a.reg.Dialogs)
	a.OnReady(self)
	a.selected.Set(string(alice.Key))
	tt := ui.NewTester(a.View, 900, 700)
	if err := tt.Click("Alice"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	a.emojiOpen.Set(true)
	tt.Frame()
	emojiRect, ok := tt.Find("Emoji")
	if !ok {
		t.Fatal("emoji tab not found")
	}
	for _, tab := range []string{"stickers", "gifs", "emoji"} {
		a.emojiTab.Set(tab)
		tt.Frame()
		rect, ok := tt.Find("Emoji")
		if !ok {
			t.Fatalf("%s: emoji tab not found", tab)
		}
		if rect != emojiRect {
			t.Fatalf("%s: emoji tab moved from %+v to %+v", tab, emojiRect, rect)
		}
	}
}
