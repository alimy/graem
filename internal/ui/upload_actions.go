package appui

import (
	"strings"
	"time"

	"github.com/alimy/graem/internal/i18n"
	"github.com/alimy/graem/internal/model"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func (a *App) attachAudio() {
	peer := a.selectedPeer()
	if peer == nil {
		return
	}
	if !a.service.IsReady() {
		a.toast(i18n.T("auth.connecting"))
		return
	}
	ctx := a.ctx
	caption := strings.TrimSpace(a.draft.Peek())
	reply := 0
	if m := a.replyTo.Peek(); m != nil {
		reply = m.ID
	}
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Title:    i18n.T("chat.attach.music"),
			Multiple: false,
		})
		if err != nil || len(paths) == 0 {
			return
		}
		ctx.Post(func() {
			current := a.selectedPeer()
			if current == nil {
				return
			}
			a.openUploadPreview(current, []string{paths[0]}, true, caption, reply, a.topicIDFor(current))
		})
	}()
}

func (a *App) openUploadPreview(peer *model.Peer, paths []string, audio bool, caption string, reply, topicID int) {
	if peer == nil || len(paths) == 0 {
		return
	}
	a.uploadPreviewPeer = peer.Key
	a.uploadPreviewPaths = append([]string(nil), paths...)
	a.uploadPreviewAudio = audio
	a.uploadPreviewReply = reply
	a.uploadPreviewTopic = topicID
	a.uploadPreviewCap = caption
	a.uploadPreviewCaption.Set(caption)
	a.uploadPreviewSpoiler.Set(false)
	a.uploadPreviewOpen.Set(true)
}

func (a *App) openUploadPreviewEditor(index int) {
	if index < 0 || index >= len(a.uploadPreviewPaths) {
		return
	}
	path := a.uploadPreviewPaths[index]
	if path == "" || a.uploadPreviewAudio {
		return
	}
	a.openFreeCropEditor(path, func(newPath string) {
		if index < 0 || index >= len(a.uploadPreviewPaths) {
			return
		}
		a.uploadPreviewPaths[index] = newPath
		a.uploadPreviewRev.Update(func(v int) int { return v + 1 })
	})
}

func (a *App) closeUploadPreview() {
	a.uploadPreviewOpen.Set(false)
	a.uploadPreviewPaths = nil
	a.uploadPreviewCap = ""
	a.uploadPreviewCaption.Set("")
	a.uploadPreviewSpoiler.Set(false)
}

func (a *App) confirmUploadPreview() {
	current := a.reg.Peer(a.uploadPreviewPeer)
	if current == nil && a.selected.Peek() != "" {
		current = a.selectedPeer()
	}
	if current == nil || len(a.uploadPreviewPaths) == 0 {
		a.closeUploadPreview()
		return
	}
	paths := append([]string(nil), a.uploadPreviewPaths...)
	audio := a.uploadPreviewAudio
	spoiler := a.uploadPreviewSpoiler.Peek() && !audio
	caption := strings.TrimSpace(a.uploadPreviewCaption.Peek())
	reply, topicID := a.uploadPreviewReply, a.uploadPreviewTopic
	a.closeUploadPreview()
	for _, path := range paths {
		if audio {
			a.service.SendAudio(current, path, caption, reply, topicID)
		} else {
			a.service.SendFile(current, path, caption, reply, topicID, spoiler)
		}
	}
	a.uploading.Set(true)
	a.toast(i18n.T("chat.uploading"))
	a.clearComposerAfterSend(current)
	if a.ctx != nil {
		a.ctx.After(2*time.Second, func() { a.uploading.Set(false) })
	}
}

func (a *App) applyMotion(c *ui.Context) {
	if c == nil {
		return
	}
	if a.cfg != nil && (a.cfg.ReduceAnimations || a.cfg.PowerSaving) {
		c.SetMotion(ui.MotionReduced)
		return
	}
	c.SetMotion(ui.MotionSystem)
}

func (a *App) setReduceAnimations(on bool) {
	if a.cfg == nil {
		return
	}
	a.cfg.ReduceAnimations = on
	a.reduceAnimations.Set(on)
	a.applyThemeToWindows()
	if a.hooks.SaveConfig != nil {
		_ = a.hooks.SaveConfig()
	}
}

func (a *App) setHighContrast(on bool) {
	if a.cfg == nil {
		return
	}
	a.cfg.HighContrast = on
	a.highContrast.Set(on)
	a.applyThemeToWindows()
	if a.hooks.SaveConfig != nil {
		_ = a.hooks.SaveConfig()
	}
}

func (a *App) setPowerSaving(on bool) {
	if a.cfg == nil {
		return
	}
	a.cfg.PowerSaving = on
	a.powerSaving.Set(on)
	a.applyThemeToWindows()
	if a.hooks.SaveConfig != nil {
		_ = a.hooks.SaveConfig()
	}
}
