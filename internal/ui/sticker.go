package appui

import (
	"context"
	"time"

	native "github.com/egoist/mygo/plugins/lottie"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/i18n"
	"github.com/alimy/graem/internal/model"
	"github.com/alimy/graem/internal/tgs"
)

const stickerCacheSize = 8

type stickerRuntime struct {
	native  *native.Player
	video   *ui.VideoPlayer
	decoder *tgs.Decoder
}

func (r *stickerRuntime) close() {
	if r == nil {
		return
	}
	if r.video != nil {
		r.video.Close()
		r.video = nil
	}
	if r.decoder != nil {
		_ = r.decoder.Close()
		r.decoder = nil
	}
}

func (a *App) stickerView(m *model.Message) {
	if m == nil {
		return
	}
	if !tgs.IsTGS(m.Media.MimeType) || m.Media.Location.Kind == model.LocationNone {
		a.staticStickerView(m.Media)
		return
	}
	key := gifKey(m)
	ui.Box().Style(
		s.Width(180), s.Height(180),
		s.Align(s.Center), s.Justify(s.Center),
	).Children(func() {
		ui.Dynamic(func() {
			a.stickerRev.Get()
			if runtime := a.stickerRuntimes[key]; runtime != nil {
				switch {
				case runtime.native != nil:
					native.View(runtime.native).
						Label(i18n.T("chat.sticker")).
						Style(s.Width(s.Fill), s.Height(s.Fill))
				case runtime.video != nil:
					ui.Video(runtime.video).
						Label(i18n.T("chat.sticker")).
						Style(s.Width(s.Fill), s.Height(s.Fill))
				}
				return
			}
			if !a.stickerFailed[key] {
				a.loadSticker(m)
			}
			a.staticStickerView(m.Media)
		})
	})
}

func (a *App) loadSticker(m *model.Message) {
	if m == nil || m.Media.Location.Kind == model.LocationNone {
		return
	}
	key := gifKey(m)
	if a.stickerRuntimes[key] != nil || a.stickerLoading[key] || a.stickerFailed[key] {
		return
	}
	a.stickerLoading[key] = true
	a.stickerRev.Update(func(v int) int { return v + 1 })
	loc := m.Media.Location
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		data, err := a.service.Download(ctx, loc)
		cancel()
		if err != nil || len(data) == 0 {
			if a.ctx != nil {
				a.ctx.Post(func() { a.failSticker(key) })
			}
			return
		}
		jsonData, err := tgs.Decode(data)
		if err != nil {
			if a.ctx != nil {
				a.ctx.Post(func() { a.failSticker(key) })
			}
			return
		}
		var (
			animation *native.Animation
			decoder   *tgs.Decoder
		)
		if loaded, nativeErr := tgs.LoadNative(jsonData); nativeErr == nil {
			animation = loaded
		} else {
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			decoder, _ = tgs.NewDecoder(ctx, jsonData, tgs.DefaultSize)
			cancel()
		}
		if a.ctx == nil {
			if decoder != nil {
				_ = decoder.Close()
			}
			return
		}
		a.ctx.Post(func() {
			delete(a.stickerLoading, key)
			switch {
			case animation != nil:
				player := animation.NewPlayer(native.PlayerOptions{Loop: true})
				a.stickerRuntimes[key] = &stickerRuntime{native: player}
			case decoder != nil:
				video, playerErr := ui.NewVideoPlayer(decoder)
				if playerErr != nil {
					_ = decoder.Close()
					a.stickerFailed[key] = true
					a.stickerRev.Update(func(v int) int { return v + 1 })
					return
				}
				video.SetLoop(true)
				video.Play()
				a.stickerRuntimes[key] = &stickerRuntime{video: video, decoder: decoder}
			default:
				a.stickerFailed[key] = true
				a.stickerRev.Update(func(v int) int { return v + 1 })
				return
			}
			a.stickerOrder = append(a.stickerOrder, key)
			a.evictStickers()
			a.stickerRev.Update(func(v int) int { return v + 1 })
		})
	}()
}

func (a *App) failSticker(key string) {
	delete(a.stickerLoading, key)
	a.stickerFailed[key] = true
	a.stickerRev.Update(func(v int) int { return v + 1 })
}

func (a *App) evictStickers() {
	for len(a.stickerOrder) > stickerCacheSize {
		key := a.stickerOrder[0]
		a.stickerOrder = a.stickerOrder[1:]
		if runtime := a.stickerRuntimes[key]; runtime != nil {
			runtime.close()
		}
		delete(a.stickerRuntimes, key)
		delete(a.stickerFailed, key)
	}
}

func (a *App) closeStickers() {
	for _, runtime := range a.stickerRuntimes {
		runtime.close()
	}
	a.stickerRuntimes = map[string]*stickerRuntime{}
	a.stickerOrder = nil
	a.stickerLoading = map[string]bool{}
	a.stickerFailed = map[string]bool{}
}
