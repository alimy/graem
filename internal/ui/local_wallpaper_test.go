package appui

import (
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/alimy/graem/internal/config"
)

func TestLocalWallpaper(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	paths := testPaths()
	paths.CacheDir = t.TempDir()
	saved := 0
	a := New(&cfg, paths, &fakeService{ready: true}, Hooks{SaveConfig: func() error { saved++; return nil }})
	src := filepath.Join(t.TempDir(), "wall.png")
	f, err := os.Create(src)
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(f, image.NewRGBA(image.Rect(0, 0, 20, 20))); err != nil {
		t.Fatal(err)
	}
	_ = f.Close()
	a.saveLocalWallpaper(src)
	waitFor(t, func() bool { return cfg.LocalWallpaperFile != "" && a.localWallpaper.Peek() })
	if a.chatWallpaper.Peek() == nil || saved == 0 {
		t.Fatalf("wallpaper = %v saved=%d", a.chatWallpaper.Peek(), saved)
	}
	if _, err := os.Stat(cfg.LocalWallpaperFile); err != nil {
		t.Fatal(err)
	}
	a.clearLocalWallpaper()
	if cfg.LocalWallpaperFile != "" || a.localWallpaper.Peek() {
		t.Fatalf("clear = %q %v", cfg.LocalWallpaperFile, a.localWallpaper.Peek())
	}
}
