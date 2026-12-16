package appui

import (
	"bytes"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"os"
	"path/filepath"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (a *App) loadCloudWallpaper() {
	path := strings.TrimSpace(a.cfg.CloudWallpaperFile)
	if path == "" {
		a.chatWallpaper.Set(nil)
		return
	}
	data, err := os.ReadFile(path)
	if err != nil {
		a.chatWallpaper.Set(nil)
		return
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		a.chatWallpaper.Set(nil)
		return
	}
	a.chatWallpaper.Set(ui.NewBitmap(img))
}

func (a *App) saveCloudWallpaper(data []byte) {
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil || img == nil {
		return
	}
	path := filepath.Join(a.paths.CacheDir, "cloud-wallpaper")
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return
	}
	if err := os.WriteFile(path, data, 0o600); err != nil {
		return
	}
	a.cfg.CloudWallpaperFile = path
	a.chatWallpaper.Set(ui.NewBitmap(img))
	if a.hooks.SaveConfig != nil {
		_ = a.hooks.SaveConfig()
	}
}

func (a *App) clearCloudWallpaper() {
	a.cfg.CloudWallpaperFile = ""
	a.chatWallpaper.Set(nil)
	if a.hooks.SaveConfig != nil {
		_ = a.hooks.SaveConfig()
	}
}

func (a *App) bubbleFill(out bool, fallback s.Color) s.Attr {
	if out && len(a.cfg.CloudMessageColors) >= 2 {
		return ui.GradientFill(ui.LinearGradient{
			From:  rgb24(a.cfg.CloudMessageColors[0]),
			To:    rgb24(a.cfg.CloudMessageColors[1]),
			Angle: 180,
		})
	}
	return s.Background(fallback)
}

func rgb24(value int) s.Color {
	if value < 0 {
		value = 0
	}
	return s.RGB(uint8(value>>16), uint8(value>>8), uint8(value))
}
