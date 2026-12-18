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
	set := func(bitmap *ui.Bitmap) {
		if a.ctx == nil {
			a.chatWallpaper.Set(bitmap)
			return
		}
		a.ctx.After(0, func() { a.chatWallpaper.Set(bitmap) })
	}
	path := strings.TrimSpace(a.cfg.CloudWallpaperFile)
	if path == "" {
		set(nil)
		return
	}
	data, err := os.ReadFile(path)
	if err != nil {
		set(nil)
		return
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		set(nil)
		return
	}
	set(ui.NewBitmap(img))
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
	if out {
		if colors, ok := a.cloudMessageColors(); ok {
			return ui.GradientFill(ui.LinearGradient{
				From:  rgb24(colors[0]),
				To:    rgb24(colors[1]),
				Angle: 180,
			})
		}
	}
	return s.Background(fallback)
}

func (a *App) bubbleTailColor(out bool, fallback s.Color) s.Color {
	if out {
		if colors, ok := a.cloudMessageColors(); ok {
			return rgb24(colors[len(colors)-1])
		}
	}
	return fallback
}

func rgb24(value int) s.Color {
	if value < 0 {
		value = 0
	}
	return s.RGB(uint8(value>>16), uint8(value>>8), uint8(value))
}
