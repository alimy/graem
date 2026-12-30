package appui

import (
	"github.com/alimy/graem/internal/i18n"
	"github.com/alimy/graem/internal/model"
)

func (a *App) openStory(peer *model.Peer, storyID int) {
	if peer == nil || storyID <= 0 || a.service == nil {
		return
	}
	a.toast(i18n.T("story.loading"))
	go func() {
		msg, err := a.service.LoadStory(peer, storyID)
		a.postUI(func() {
			if err != nil {
				a.toast(i18n.T("story.unavailable"))
				return
			}
			if msg == nil {
				a.toast(i18n.T("story.unavailable"))
				return
			}
			a.markStoryRead(msg)
			switch msg.Media.Kind {
			case model.MediaPhoto:
				a.showPhotoViewer([]*model.Message{msg}, 0)
			case model.MediaVideo:
				a.openVideo(msg)
			default:
				a.toast(i18n.T("story.unavailable"))
			}
		})
	}()
}

func (a *App) openPeerStories(peer *model.Peer) {
	if peer == nil || a.service == nil {
		return
	}
	go func() {
		msgs, err := a.service.LoadPeerStories(peer)
		a.postUI(func() {
			if err != nil {
				a.toast(i18n.T("story.unavailable"))
				return
			}
			var photos []*model.Message
			for _, msg := range msgs {
				if msg == nil {
					continue
				}
				if msg.Media.Kind == model.MediaVideo {
					a.openVideo(msg)
					return
				}
				if msg.Media.Kind == model.MediaPhoto {
					photos = append(photos, msg)
				}
			}
			if len(photos) == 0 {
				a.toast(i18n.T("story.unavailable"))
				return
			}
			for _, msg := range msgs {
				if msg != nil && msg.StoryID > 0 {
					a.markStoryRead(msg)
				}
			}
			a.showPhotoViewer(photos, 0)
		})
	}()
}

func (a *App) markStoryRead(m *model.Message) {
	if m == nil || m.StoryID <= 0 || a.service == nil {
		return
	}
	peer := a.reg.Peer(m.Peer)
	if peer == nil || (a.reg.Self != nil && peer.Key == a.reg.Self.Key) {
		return
	}
	storyID := m.StoryID
	go func() {
		_ = a.service.ReadStory(peer, storyID)
	}()
}
