package appui

import (
	"context"
	"fmt"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	myvideo "github.com/egoist/mygo/ui/video"

	"github.com/alimy/graem/internal/i18n"
	"github.com/alimy/graem/internal/model"
	"github.com/alimy/graem/internal/tgs"
)

const stickerCacheSize = 24

type stickerRuntime struct {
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
	if !animatedSticker(m.Media) || m.Media.Location.Kind == model.LocationNone {
		a.staticStickerView(m.Media)
		return
	}
	key := gifKey(m)
	ui.Box().Style(
		s.Width(180), s.Height(180),
		s.Align(s.Center), s.Justify(s.Center),
	).Children(func() {
		ui.DynamicOn(func() int { return a.stickerSignal(key).Get() }, func(_ int) {
			if runtime := a.stickerRuntimes[key]; runtime != nil {
				if runtime.video != nil {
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
	loc := m.Media.Location
	mime := strings.ToLower(m.Media.MimeType)
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		data, err := a.downloadBytes(ctx, loc)
		cancel()
		if err != nil || len(data) == 0 {
			if err != nil && stickerLocationError(err) {
				if peer := a.reg.Peer(m.Peer); peer != nil {
					a.service.RefreshMessages(peer, []int{m.ID})
				}
			}
			if a.ctx != nil {
				a.ctx.Post(func() { a.failSticker(key) })
			}
			return
		}
		var (
			decoder *tgs.Decoder
			player  *ui.VideoPlayer
		)
		if tgs.IsTGS(mime) {
			jsonData, decodeErr := tgs.Decode(data)
			if decodeErr != nil {
				err = decodeErr
			} else {
				decodeCtx, decodeCancel := context.WithTimeout(context.Background(), 30*time.Second)
				decoder, err = tgs.NewDecoder(decodeCtx, jsonData, tgs.DefaultSize)
				decodeCancel()
				if err == nil {
					player, err = ui.NewVideoPlayer(decoder)
					if err != nil {
						_ = decoder.Close()
						decoder = nil
					}
				}
			}
		} else {
			player, err = myvideo.OpenData(data)
		}
		if a.ctx == nil {
			if decoder != nil {
				_ = decoder.Close()
			}
			if player != nil {
				player.Close()
			}
			return
		}
		a.ctx.Post(func() {
			delete(a.stickerLoading, key)
			if err != nil || player == nil {
				if decoder != nil {
					_ = decoder.Close()
				}
				a.stickerFailed[key] = true
				a.setStickerState(key, 2)
				return
			}
			player.SetLoop(true)
			player.Play()
			a.stickerRuntimes[key] = &stickerRuntime{video: player, decoder: decoder}
			a.stickerOrder = append(a.stickerOrder, key)
			a.evictStickers()
			a.setStickerState(key, 1)
		})
	}()
}

func (a *App) resetSticker(peer model.PeerKey, id int) {
	key := fmt.Sprintf("%s:%d", peer, id)
	delete(a.stickerFailed, key)
	a.setStickerState(key, 0)
}

func (a *App) resetStickerFailures(peer model.PeerKey) {
	prefix := string(peer) + ":"
	for key := range a.stickerFailed {
		if strings.HasPrefix(key, prefix) {
			delete(a.stickerFailed, key)
			a.setStickerState(key, 0)
		}
	}
}

func (a *App) stickerSignal(key string) *ui.Signal[int] {
	sig := a.stickerSignals[key]
	if sig == nil {
		sig = ui.NewSignal(0)
		a.stickerSignals[key] = sig
	}
	return sig
}

func (a *App) setStickerState(key string, state int) {
	sig := a.stickerSignal(key)
	if sig.Peek() != state {
		sig.Set(state)
	}
}

func stickerLocationError(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToUpper(err.Error())
	return strings.Contains(msg, "LOCATION_INVALID") || strings.Contains(msg, "FILE_REFERENCE")
}

func animatedSticker(media model.Media) bool {
	mime := strings.ToLower(media.MimeType)
	return tgs.IsTGS(mime) || strings.HasPrefix(mime, "video/webm")
}

func (a *App) failSticker(key string) {
	delete(a.stickerLoading, key)
	a.stickerFailed[key] = true
	a.setStickerState(key, 2)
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
		a.setStickerState(key, 0)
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
	a.stickerSignals = map[string]*ui.Signal[int]{}
}
