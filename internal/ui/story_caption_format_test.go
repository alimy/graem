package appui

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/config"
	"github.com/alimy/graem/internal/model"
)

func TestStoryCaptionFormattingToolbar(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	svc := &fakeService{ready: true, self: self}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.Self = self
	a.OnReady(self)
	a.openStoryPostDialog()
	tt := ui.NewTester(a.View, 900, 700)
	tt.Frame()
	a.storyPostCaption.Set("hello")
	tt.Frame()
	if a.storyCaptionArea != nil {
		a.storyCaptionArea.SetTextSelection(0, 5)
	}
	if err := tt.Click("Bold"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.storyPostCaption.Peek() != "**hello**" {
		t.Fatalf("story caption = %q", a.storyPostCaption.Peek())
	}
	if err := tt.Click("Link"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.storyPostCaption.Peek() != "**[hello](https://)**" {
		t.Fatalf("story caption link = %q", a.storyPostCaption.Peek())
	}
}
