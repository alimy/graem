package appui

import (
	"time"

	"github.com/alimy/graem/internal/i18n"
	"github.com/alimy/graem/internal/model"
	"github.com/alimy/graem/internal/theme"
	"github.com/egoist/mygo/ui"
)

func (a *App) setTheme(mode string) {
	switch mode {
	case "light", "dark", "system":
	default:
		mode = "system"
	}
	a.cfg.Theme = mode
	a.themeMode.Set(mode)
	a.applyThemeToWindows()
	if a.hooks.SaveConfig != nil {
		_ = a.hooks.SaveConfig()
	}
}

func (a *App) applyThemeToWindows() {
	theme.SetHighContrast(a.cfg != nil && a.cfg.HighContrast)
	for _, c := range []*ui.Context{a.ctx, a.settingsCtx, a.viewerCtx, a.videoCtx} {
		if c != nil {
			theme.ApplyAccent(c, a.cfg.Theme, a.cloudAccent())
			a.applyMotion(c)
		}
	}
}

func (a *App) setThemeAccent(hex string) {
	if hex == "" {
		hex = "#DDFB4C"
	}
	a.cfg.Accent = hex
	a.cfg.CloudAccent = 0
	a.cfg.CloudVariants = nil
	a.accent.Set(hex)
	a.applyThemeToWindows()
	if a.hooks.SaveConfig != nil {
		_ = a.hooks.SaveConfig()
	}
}

func (a *App) setChatBackground(name string) {
	switch name {
	case "default", "blue", "warm", "gray":
	default:
		name = "default"
	}
	a.cfg.ChatBackground = name
	a.chatBackground.Set(name)
	if a.hooks.SaveConfig != nil {
		_ = a.hooks.SaveConfig()
	}
}

func (a *App) setMessageFontScale(scale float64) {
	switch scale {
	case 0.85, 1, 1.15, 1.3:
	default:
		scale = 1
	}
	a.cfg.MessageFontScale = scale
	a.messageFontScale.Set(scale)
	if a.hooks.SaveConfig != nil {
		_ = a.hooks.SaveConfig()
	}
}

func (a *App) setMessageDensity(density string) {
	switch density {
	case "compact", "normal", "relaxed":
	default:
		density = "normal"
	}
	a.cfg.MessageDensity = density
	a.messageDensity.Set(density)
	if a.hooks.SaveConfig != nil {
		_ = a.hooks.SaveConfig()
	}
}

func (a *App) messageDensityScale() float32 {
	switch a.messageDensity.Get() {
	case "compact":
		return 0.75
	case "relaxed":
		return 1.3
	default:
		return 1
	}
}

func (a *App) setUIScale(scale float64) {
	if scale < 0.8 || scale > 1.5 {
		scale = 1
	}
	a.cfg.UIScale = scale
	a.uiScale.Set(scale)
	if a.ctx != nil {
		a.ctx.SetZoom(float32(scale))
	}
	if a.hooks.SaveConfig != nil {
		_ = a.hooks.SaveConfig()
	}
}

func (a *App) setLanguage(lang string) {
	a.cfg.Language = lang
	a.language.Set(lang)
	if a.hooks.SaveConfig != nil {
		_ = a.hooks.SaveConfig()
	}
	a.toast("Language changed. Restart Græm to apply.")
}

func (a *App) setNotifications(on bool) {
	a.cfg.Notifications = on
	a.notifications.Set(on)
	if a.hooks.SaveConfig != nil {
		_ = a.hooks.SaveConfig()
	}
}

func (a *App) setNotificationSound(on bool) {
	a.cfg.NotificationSound = on
	a.notificationSound.Set(on)
	if a.hooks.SaveConfig != nil {
		_ = a.hooks.SaveConfig()
	}
}

func (a *App) setNotificationPreviews(on bool) {
	a.cfg.NotificationPreviews = on
	a.notificationPreviews.Set(on)
	if a.hooks.SaveConfig != nil {
		_ = a.hooks.SaveConfig()
	}
}

func (a *App) setCallVolume(volume float64) {
	if volume < 0 {
		volume = 0
	}
	if volume > 1 {
		volume = 1
	}
	a.callVolume.Set(volume)
	a.cfg.CallVolume = volume
	a.updateCallRing()
	if a.hooks.SaveConfig != nil {
		_ = a.hooks.SaveConfig()
	}
}

func (a *App) setCallRingtone(on bool) {
	a.callRingtone.Set(on)
	a.cfg.CallRingtone = on
	if a.hooks.SaveConfig != nil {
		_ = a.hooks.SaveConfig()
	}
}

func (a *App) setCallNoiseSuppression(on bool) {
	a.callNoiseSuppression.Set(on)
	a.cfg.CallNoiseSuppression = on
	if a.hooks.SaveConfig != nil {
		_ = a.hooks.SaveConfig()
	}
}

func (a *App) setSendOnEnter(on bool) {
	a.cfg.SendOnEnter = on
	a.sendOnEnter.Set(on)
	if a.hooks.SaveConfig != nil {
		_ = a.hooks.SaveConfig()
	}
}

func (a *App) logout() {
	a.confirmAction(i18n.T("settings.logoutConfirm"), i18n.T("settings.logoutDetail"), i18n.T("settings.logout"), func() {
		a.service.Logout()
	})
}

func (a *App) retryConfig() {
	if a.hooks.ReloadConfig == nil {
		return
	}
	if err := a.hooks.ReloadConfig(); err != nil {
		a.toast(err.Error())
		return
	}
	a.configured.Set(a.cfg.Configured())
	a.themeMode.Set(a.cfg.Theme)
	if a.cfg.Configured() {
		a.screen.Set(ScreenAuth)
	}
}

func (a *App) pinDialog(d *model.Dialog) {
	if d == nil || d.Peer == nil {
		return
	}
	pinned := !d.Pinned
	a.service.PinDialog(d.Peer, pinned)
	a.reg.SetPinned(d.Peer.Key, pinned)
	a.saveDialog(d)
}

func (a *App) markActiveChatRead() {
	d := a.selectedDialog()
	if d == nil || d.Peer == nil || d.TopMessageID == 0 {
		return
	}
	if a.msgList != nil && a.msgList.Valid() && !a.msgList.AtEnd() {
		return
	}
	changed := false
	if d.Unread > 0 {
		a.service.ReadHistory(d.Peer, d.TopMessageID)
		a.reg.MarkReadInbox(d.Peer.Key, d.TopMessageID, 0)
		changed = true
	}
	if d.UnreadReactions > 0 {
		a.service.ReadReactions(d.Peer, a.topicIDFor(d.Peer))
		d.UnreadReactions = 0
		d.Touch()
		changed = true
	}
	if changed {
		a.saveDialog(d)
		a.updateBadge()
	}
}

func (a *App) markDialogRead(d *model.Dialog) {
	if d == nil || d.Peer == nil {
		return
	}
	maxID := d.TopMessageID
	if maxID <= 0 {
		return
	}
	a.service.ReadHistory(d.Peer, maxID)
	a.reg.MarkReadInbox(d.Peer.Key, maxID, 0)
	if d.UnreadReactions > 0 {
		a.service.ReadReactions(d.Peer, a.topicIDFor(d.Peer))
		d.UnreadReactions = 0
		d.Touch()
	}
	a.updateBadge()
}

func (a *App) markDialogUnread(d *model.Dialog) {
	if d == nil || d.Peer == nil {
		return
	}
	a.service.MarkDialogUnread(d.Peer, true)
	a.reg.MarkUnreadInbox(d.Peer.Key)
	a.updateBadge()
}

func (a *App) clearHistory(d *model.Dialog) {
	if d == nil || d.Peer == nil {
		return
	}
	peer := d.Peer
	a.confirmAction(i18n.T("chats.clearConfirm"), i18n.T("chats.clearDetail"), i18n.T("common.clear"), func() {
		a.service.ClearHistory(peer)
		if a.hooks.Store != nil {
			a.hooks.Store.PersistClearHistory(peer.Key)
		}
		if h := a.reg.Histories[peer.Key]; h != nil {
			h.Messages = nil
			h.LoadedAll = false
			h.Rebuild()
		}
		if dialog := a.reg.Dialog(peer.Key); dialog != nil {
			dialog.Unread = 0
			dialog.TopMessageID = 0
			dialog.LastText = ""
			dialog.LastDate = time.Time{}
			dialog.LastKind = ""
			dialog.Touch()
		}
		a.updateBadge()
	})
}

func (a *App) deleteChat(d *model.Dialog) {
	if d == nil || d.Peer == nil {
		return
	}
	peer := d.Peer
	a.confirm(i18n.T("chats.deleteConfirm"), i18n.T("chats.deleteDetail"), func() {
		a.service.DeleteChat(peer, false)
	})
}
