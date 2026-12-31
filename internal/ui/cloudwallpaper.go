package appui

import (
	"bytes"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"os"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/i18n"
)

func (a *App) loadCloudWallpaper() {
	a.wallpaperGen++
	gen := a.wallpaperGen
	path := strings.TrimSpace(a.cfg.CloudWallpaperFile)
	if path == "" {
		path = strings.TrimSpace(a.cfg.LocalWallpaperFile)
	}
	if path == "" {
		if a.chatWallpaper.Peek() != nil {
			a.chatWallpaper.Set(nil)
		}
		return
	}
	go func() {
		data, err := os.ReadFile(path)
		if err != nil {
			a.postUI(func() {
				if gen == a.wallpaperGen {
					a.chatWallpaper.Set(nil)
				}
			})
			return
		}
		img, _, err := image.Decode(bytes.NewReader(data))
		if err != nil {
			a.postUI(func() {
				if gen == a.wallpaperGen {
					a.chatWallpaper.Set(nil)
				}
			})
			return
		}
		bitmap := ui.NewBitmap(img)
		a.postUI(func() {
			if gen == a.wallpaperGen {
				a.chatWallpaper.Set(bitmap)
			}
		})
	}()
}

func (a *App) saveCloudWallpaper(data []byte) {
	a.wallpaperGen++
	gen := a.wallpaperGen
	go func() {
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
		bitmap := ui.NewBitmap(img)
		a.postUI(func() {
			if gen != a.wallpaperGen {
				return
			}
			a.cfg.CloudWallpaperFile = path
			a.chatWallpaper.Set(bitmap)
			if a.hooks.SaveConfig != nil {
				_ = a.hooks.SaveConfig()
			}
		})
	}()
}

func (a *App) clearCloudWallpaper() {
	a.wallpaperGen++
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

func (a *App) saveLocalWallpaper(source string) {
	source = strings.TrimSpace(source)
	if source == "" {
		return
	}
	a.wallpaperGen++
	gen := a.wallpaperGen
	go func() {
		data, err := os.ReadFile(source)
		if err != nil {
			return
		}
		img, _, err := image.Decode(bytes.NewReader(data))
		if err != nil || img == nil {
			return
		}
		path := filepath.Join(a.paths.CacheDir, "local-wallpaper")
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			return
		}
		if err := os.WriteFile(path, data, 0o600); err != nil {
			return
		}
		bitmap := ui.NewBitmap(img)
		a.postUI(func() {
			if gen != a.wallpaperGen {
				return
			}
			a.cfg.LocalWallpaperFile = path
			a.localWallpaper.Set(true)
			a.chatWallpaper.Set(bitmap)
			if a.hooks.SaveConfig != nil {
				_ = a.hooks.SaveConfig()
			}
		})
	}()
}

func (a *App) chooseLocalWallpaper() {
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Title: i18n.T("settings.localWallpaper"),
			Filters: []mygo.FileFilter{{
				Name:       "Images",
				Extensions: []string{"jpg", "jpeg", "png", "webp"},
				MIMETypes:  []string{"image/*"},
			}},
		})
		if err != nil || len(paths) == 0 {
			return
		}
		a.postUI(func() { a.saveLocalWallpaper(paths[0]) })
	}()
}

func (a *App) clearLocalWallpaper() {
	a.wallpaperGen++
	a.cfg.LocalWallpaperFile = ""
	a.localWallpaper.Set(false)
	if a.hooks.SaveConfig != nil {
		_ = a.hooks.SaveConfig()
	}
	a.loadCloudWallpaper()
}
