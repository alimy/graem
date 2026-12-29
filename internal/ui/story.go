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
