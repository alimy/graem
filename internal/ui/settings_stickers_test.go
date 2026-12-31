package appui

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/config"
	"github.com/alimy/graem/internal/model"
)

func TestSettingsStickersPage(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	svc := &fakeService{ready: true}
	a := newTestApp(&cfg, svc, Hooks{})
	a.stickerSetsFetched = true
	a.stickerSets.Set([]model.StickerSet{{ID: 5, Title: "Cats", Count: 12}})
	a.screen.Set(ScreenMain)
	a.ready.Set(true)
	a.OpenSettings()
	a.settingsPage.Set("stickers")
	tt := ui.NewTester(a.View, 1000, 700)
	tt.Frame()
	if !tt.HasText("Stickers & Emoji") || !tt.HasText("Cats") || !tt.HasText("12 stickers") {
		t.Fatalf("stickers settings texts = %v", tt.Texts())
	}
	if err := tt.Click("Remove"); err != nil {
		t.Fatalf("remove sticker set: %v", err)
	}
	waitFor(t, func() bool { return svc.uninstalledSet.ID == 5 })
	if len(a.stickerSets.Peek()) != 0 {
		t.Fatalf("sticker sets = %+v", a.stickerSets.Peek())
	}
}

func TestReorderStickerSets(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	svc := &fakeService{ready: true}
	a := newTestApp(&cfg, svc, Hooks{})
	a.stickerSetsFetched = true
	a.stickerSets.Set([]model.StickerSet{
		{ID: 5, Title: "Cats", Count: 12},
		{ID: 9, Title: "Dogs", Count: 8},
	})
	a.screen.Set(ScreenMain)
	a.ready.Set(true)
	a.OpenSettings()
	a.settingsPage.Set("stickers")
	tt := ui.NewTester(a.View, 1000, 700)
	tt.Frame()
	if err := tt.Click("Move down"); err != nil {
		t.Fatalf("move down: %v", err)
	}
	waitFor(t, func() bool { return len(svc.reorderedStickerIDs) == 2 })
	if svc.reorderedStickerIDs[0] != 9 || svc.reorderedStickerIDs[1] != 5 {
		t.Fatalf("reordered = %v", svc.reorderedStickerIDs)
	}
	if sets := a.stickerSets.Peek(); len(sets) != 2 || sets[0].ID != 9 || sets[1].ID != 5 {
		t.Fatalf("local sets = %+v", sets)
	}
}

func TestCopyStickerSetLink(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	a := newTestApp(&cfg, &fakeService{ready: true}, Hooks{})
	a.stickerSetsFetched = true
	a.stickerSets.Set([]model.StickerSet{{ID: 5, Title: "Cats", ShortName: "cats", Count: 12}})
	a.screen.Set(ScreenMain)
	a.ready.Set(true)
	a.OpenSettings()
	a.settingsPage.Set("stickers")
	tt := ui.NewTester(a.View, 1000, 700)
	tt.Frame()
	if err := tt.Click("Copy link"); err != nil {
		t.Fatalf("copy link: %v", err)
	}
	if got := tt.Clipboard(); got != "https://t.me/addstickers/cats" {
		t.Fatalf("clipboard = %q", got)
	}
}
