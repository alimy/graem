package appui

import (
	"context"
	"fmt"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/i18n"
	"github.com/alimy/graem/internal/model"
)

const gifCacheSize = 8

func gifKey(m *model.Message) string {
	if m == nil {
		return ""
	}
	return fmt.Sprintf("%s:%d", m.Peer, m.ID)
}

func gifSize(media model.Media) (float32, float32) {
	w, h := media.Width, media.Height
	if w <= 0 || h <= 0 {
		return 240, 180
	}
	fw, fh := float32(w), float32(h)
	if fw > 320 {
		fh = fh * 320 / fw
		fw = 320
	}
	if fh > 320 {
		fw = fw * 320 / fh
		fh = 320
	}
	return fw, fh
}

func (a *App) gifView(m *model.Message) {
	width, height := gifSize(m.Media)
	key := gifKey(m)
	ui.Box().Style(
		s.Width(width), s.Height(height), s.Radius(10), s.Overflow(s.Clip),
		s.Background(s.Palette.Surface),
	).Children(func() {
		ui.Dynamic(func() {
			a.gifRev.Get()
			if player := a.gifPlayers[key]; player != nil {
				ui.Video(player).Style(s.Width(s.Fill), s.Height(s.Fill))
				return
			}
			if a.gifFailed[key] {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
					ui.Text(i18n.T("chat.gifFailed")).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
				})
				return
			}
			a.loadGIF(m)
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
				ui.Spinner()
			})
		})
	})
}

func (a *App) loadGIF(m *model.Message) {
	if m == nil || m.Media.Location.Kind == model.LocationNone {
		return
	}
	key := gifKey(m)
	if a.gifPlayers[key] != nil || a.gifLoading[key] || a.gifFailed[key] {
		return
	}
	a.gifLoading[key] = true
	a.gifRev.Update(func(v int) int { return v + 1 })
	loc := m.Media.Location
	apng := strings.Contains(strings.ToLower(m.Media.MimeType), "apng")
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		defer cancel()
		data, err := a.downloadBytes(ctx, loc)
		if err != nil || len(data) == 0 {
			a.postUI(func() {
				delete(a.gifLoading, key)
				a.gifFailed[key] = true
				a.gifRev.Update(func(v int) int { return v + 1 })
			})
			return
		}
		player, openErr := newGIFPlayer(data, apng)
		if openErr != nil {
			a.postUI(func() {
				delete(a.gifLoading, key)
				a.gifFailed[key] = true
				a.gifRev.Update(func(v int) int { return v + 1 })
			})
			return
		}
		a.postUI(func() {
			delete(a.gifLoading, key)
			player.SetLoop(true)
			player.Play()
			a.gifPlayers[key] = player
			a.gifOrder = append(a.gifOrder, key)
			a.evictGIFs()
			a.gifRev.Update(func(v int) int { return v + 1 })
		})
	}()
}

func newGIFPlayer(data []byte, apng bool) (*ui.VideoPlayer, error) {
	decoder, err := decodeGIF(data, apng)
	if err != nil {
		return nil, err
	}
	return ui.NewVideoPlayer(decoder)
}

func decodeGIF(data []byte, apng bool) (ui.VideoDecoder, error) {
	if apng {
		if decoder, err := ui.NewAPNGDecoder(data); err == nil {
			return decoder, nil
		}
		return ui.NewGIFDecoder(data)
	}
	if decoder, err := ui.NewGIFDecoder(data); err == nil {
		return decoder, nil
	}
	return ui.NewAPNGDecoder(data)
}

func (a *App) evictGIFs() {
	for len(a.gifOrder) > gifCacheSize {
		key := a.gifOrder[0]
		a.gifOrder = a.gifOrder[1:]
		if player := a.gifPlayers[key]; player != nil {
			go player.Close()
		}
		delete(a.gifPlayers, key)
		delete(a.gifFailed, key)
	}
}

func (a *App) closeGIFs() {
	players := a.gifPlayers
	a.gifPlayers = map[string]*ui.VideoPlayer{}
	a.gifOrder = nil
	a.gifLoading = map[string]bool{}
	a.gifFailed = map[string]bool{}
	for _, player := range players {
		go player.Close()
	}
}
