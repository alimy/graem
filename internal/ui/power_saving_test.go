package appui

import (
	"testing"

	"github.com/alimy/graem/internal/config"
	"github.com/alimy/graem/internal/model"
)

func TestPowerSavingMode(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	saved := 0
	a := newTestApp(&cfg, &fakeService{ready: true}, Hooks{SaveConfig: func() error { saved++; return nil }})
	peer := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7}
	media := model.Media{Kind: model.MediaPhoto, Size: 1}
	if !a.autoDownloadAllowed(peer, media) {
		t.Fatal("auto-download should be allowed before power saving")
	}
	a.setPowerSaving(true)
	if !cfg.PowerSaving || !a.powerSaving.Peek() || saved == 0 {
		t.Fatalf("power saving = cfg=%v sig=%v saved=%d", cfg.PowerSaving, a.powerSaving.Peek(), saved)
	}
	if a.autoDownloadAllowed(peer, media) {
		t.Fatal("auto-download should be disabled in power saving")
	}
	a.setPowerSaving(false)
	if cfg.PowerSaving || !a.autoDownloadAllowed(peer, media) {
		t.Fatalf("power saving off = cfg=%v sig=%v allowed=%v", cfg.PowerSaving, a.powerSaving.Peek(), a.autoDownloadAllowed(peer, media))
	}
}
