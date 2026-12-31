package appui

import (
	"testing"

	"github.com/alimy/graem/internal/config"
)

func TestInstallStickerPackByName(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	svc := &fakeService{ready: true}
	a := newTestApp(&cfg, svc, Hooks{})
	a.openStickerAdd()
	if !a.stickerAddOpen.Peek() {
		t.Fatal("sticker add dialog not open")
	}
	a.stickerAddName.Set("https://t.me/addstickers/Cats")
	a.saveStickerAdd()
	waitFor(t, func() bool { return svc.installedPack != "" })
	if svc.installedPack != "Cats" {
		t.Fatalf("installed pack = %q", svc.installedPack)
	}
	if got := normalizeStickerPackName("@Dogs"); got != "Dogs" {
		t.Fatalf("normalized = %q", got)
	}
}
