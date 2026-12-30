package appui

import (
	"context"
	"fmt"
	"time"

	"github.com/alimy/graem/internal/i18n"
	"github.com/alimy/graem/internal/model"
)

var autoDownloadSizes = []int{0, 10, 50, 100, 500}

func (a *App) SetNetworkMetered(metered bool) {
	a.metered.Store(metered)
}

func (a *App) autoDownloadAllowed(peer *model.Peer, media model.Media) bool {
	if a.powerSaving.Peek() {
		return false
	}
	if a.metered.Load() && !a.autoMetered.Peek() {
		return false
	}
	if peer != nil {
		switch {
		case peer.IsGroup || peer.Kind == model.PeerChat:
			if !a.autoGroups.Peek() {
				return false
			}
		case peer.Kind == model.PeerChannel:
			if !a.autoChannels.Peek() {
				return false
			}
		default:
			if !a.autoPrivate.Peek() {
				return false
			}
		}
	}
	switch media.Kind {
	case model.MediaPhoto:
		if !a.autoPhotos.Peek() {
			return false
		}
	case model.MediaVideo:
		if !a.autoVideos.Peek() {
			return false
		}
	case model.MediaAudio, model.MediaVoice:
		if !a.autoAudio.Peek() {
			return false
		}
	case model.MediaFile:
		if !a.autoFiles.Peek() {
			return false
		}
	default:
		return false
	}
	if limit := a.autoMaxMB.Peek(); limit > 0 && media.Size > int64(limit)<<20 {
		return false
	}
	return true
}

func (a *App) maybeAutoDownload(m *model.Message) {
	if m == nil || a.media == nil || m.Media.Location.Kind == model.LocationNone {
		return
	}
	if m.Media.Spoiler && !m.MediaRevealed {
		return
	}
	switch m.Media.Kind {
	case model.MediaVideo, model.MediaAudio, model.MediaVoice, model.MediaFile:
	default:
		return
	}
	peer := a.reg.Peer(m.Peer)
	if peer == nil || !a.autoDownloadAllowed(peer, m.Media) {
		return
	}
	key := gifKey(m)
	if a.autoDownloads[key] {
		return
	}
	a.autoDownloads[key] = true
	loc := m.Media.Location
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
		defer cancel()
		_, _ = a.media.Bytes(ctx, loc)
	}()
}

func (a *App) saveAutoDownload() {
	a.cfg.AutoDownloadPrivate = a.autoPrivate.Peek()
	a.cfg.AutoDownloadGroups = a.autoGroups.Peek()
	a.cfg.AutoDownloadChannels = a.autoChannels.Peek()
	a.cfg.AutoDownloadPhotos = a.autoPhotos.Peek()
	a.cfg.AutoDownloadVideos = a.autoVideos.Peek()
	a.cfg.AutoDownloadFiles = a.autoFiles.Peek()
	a.cfg.AutoDownloadAudio = a.autoAudio.Peek()
	a.cfg.AutoDownloadMaxMB = a.autoMaxMB.Peek()
	a.cfg.AutoDownloadMetered = a.autoMetered.Peek()
	if a.hooks.SaveConfig != nil {
		_ = a.hooks.SaveConfig()
	}
}

func autoDownloadSizeLabel(mb int) string {
	if mb <= 0 {
		return i18n.T("settings.autoDownload.noLimit")
	}
	return fmt.Sprintf("%d MB", mb)
}
