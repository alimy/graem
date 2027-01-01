package appui

import (
	"strings"
	"time"

	"github.com/alimy/graem/internal/i18n"
	"github.com/alimy/graem/internal/model"
	"github.com/alimy/graem/internal/theme"
	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (a *App) send() {
	peer := a.selectedPeer()
	if peer == nil {
		return
	}
	if !a.service.IsReady() {
		a.toast(i18n.T("auth.connecting"))
		return
	}
	text := strings.TrimSpace(a.draft.Peek())
	if text == "" {
		return
	}
	if m := a.editing.Peek(); m != nil {
		a.service.EditMessage(peer, m.ID, text)
		m.Text = text
		m.EditDate = time.Now()
		m.Touch()
		if h := a.currentHistory(); h != nil {
			h.Rebuild()
		}
		a.editing.Set(nil)
		a.draft.Set("")
		delete(a.drafts, peer.Key)
		if a.hooks.Store != nil {
			a.hooks.Store.PersistDraft(peer.Key, "", nil, 0)
		}
		return
	}
	reply := 0
	if m := a.replyTo.Peek(); m != nil {
		reply = m.ID
	}
	topicID := a.topicIDFor(peer)
	silent := a.silent.Peek()
	plain, entities := model.ParseMarkdown(text)
	if plain == "" {
		plain = text
	}
	effect := a.effectID.Peek()
	var id int64
	switch {
	case len(entities) > 0 || effect != 0:
		id = a.service.SendTextStyled(peer, plain, entities, reply, topicID, silent, effect)
	case silent:
		id = a.service.SendTextSilent(peer, plain, reply, topicID)
	default:
		id = a.service.SendText(peer, plain, reply, topicID)
	}
	pending := model.NewMessage()
	pending.ID = -int(id)
	pending.RandomID = id
	pending.Peer = peer.Key
	pending.TopicID = topicID
	if self := a.self(); self != nil {
		pending.From = self.Key
	}
	pending.Date = time.Now()
	pending.Text = plain
	pending.Entities = entities
	pending.Out = true
	pending.ReplyToID = reply
	pending.State = model.StatePending
	a.reg.AddMessage(pending, true)
	a.msgPeer[pending.ID] = peer.Key
	a.draft.Set("")
	a.replyTo.Set(nil)
	a.silent.Set(false)
	a.effectID.Set(0)
	a.effectEmoji.Set("")
	delete(a.drafts, peer.Key)
	if d := a.reg.Dialog(peer.Key); d != nil {
		d.Draft = ""
		d.Touch()
		a.saveDialog(d)
	}
	if a.hooks.Store != nil {
		a.hooks.Store.PersistDraft(peer.Key, "", nil, 0)
	}
	a.scrollToEnd()
	a.updateBadge()
}

func (a *App) retryMessage(m *model.Message) {
	if m == nil || !m.Out || m.State != model.StateFailed || a.service == nil {
		return
	}
	peer := a.reg.Peer(m.Peer)
	if peer == nil {
		return
	}
	if m.Media.Kind != model.MediaNone && m.Media.Location.Kind != model.LocationNone {
		return
	}
	var id int64
	if len(m.Entities) > 0 {
		id = a.service.SendTextStyled(peer, m.Text, m.Entities, m.ReplyToID, m.TopicID, false, 0)
	} else {
		id = a.service.SendText(peer, m.Text, m.ReplyToID, m.TopicID)
	}
	delete(a.msgPeer, m.ID)
	m.RandomID = id
	m.ID = -int(id)
	m.Date = time.Now()
	m.State = model.StatePending
	m.Touch()
	a.msgPeer[m.ID] = peer.Key
	if h := a.currentHistory(); h != nil {
		h.Rebuild()
	}
	a.scrollToEnd()
}

func (a *App) lastEditableOutgoing() *model.Message {
	h := a.currentHistory()
	if h == nil {
		return nil
	}
	for i := len(h.Messages) - 1; i >= 0; i-- {
		m := h.Messages[i]
		if m == nil || !m.Out || m.Service || m.ID <= 0 || m.Text == "" {
			continue
		}
		if m.State == model.StatePending || m.State == model.StateFailed {
			continue
		}
		return m
	}
	return nil
}

func (a *App) self() *model.Peer {
	if a.reg.Self != nil {
		return a.reg.Self
	}
	return a.service.Self()
}

func (a *App) replyToMessage(m *model.Message) {
	if m == nil {
		return
	}
	a.replyTo.Set(m)
	a.editing.Set(nil)
	a.focusComposer()
}

func (a *App) editMessage(m *model.Message) {
	if m == nil || !m.Out || m.State == model.StatePending || m.State == model.StateFailed {
		return
	}
	a.editing.Set(m)
	a.replyTo.Set(nil)
	a.draft.Set(m.Text)
	a.focusComposer()
}

func (a *App) cancelComposerMode() {
	a.replyTo.Set(nil)
	a.editing.Set(nil)
	a.silent.Set(false)
	a.effectID.Set(0)
	a.effectEmoji.Set("")
}

func (a *App) copyMessage(m *model.Message) {
	if m == nil {
		return
	}
	text := m.Text
	if m.Service && text == "" {
		text = a.serviceText(m)
	}
	if text == "" {
		return
	}
	a.ctx.WriteClipboard(text)
	a.toast(i18n.T("chat.copied"))
}

func (a *App) copyMessageLink(m *model.Message) {
	if m == nil {
		return
	}
	peer := a.reg.Peer(m.Peer)
	link := model.MessageLink(peer, m.ID)
	if link == "" {
		return
	}
	a.ctx.WriteClipboard(link)
	a.toast(i18n.T("chat.linkCopied"))
}

func (a *App) deleteMessage(m *model.Message) {
	peer := a.selectedPeer()
	if peer == nil || m == nil {
		return
	}
	if m.ID < 0 {
		a.reg.RemoveMessages(peer.Key, []int{m.ID})
		delete(a.msgPeer, m.ID)
		a.updateBadge()
		return
	}
	a.confirm(i18n.T("chat.confirmDelete"), i18n.T("chat.confirmDeleteDetail"), func() {
		a.service.DeleteMessages(peer, []int{m.ID})
		a.reg.RemoveMessages(peer.Key, []int{m.ID})
		delete(a.msgPeer, m.ID)
		a.updateBadge()
	})
}

func (a *App) pinMessage(m *model.Message) {
	peer := a.selectedPeer()
	if peer == nil || m == nil || m.ID <= 0 {
		return
	}
	unpin := m.Pinned
	a.service.PinMessage(peer, m.ID, unpin)
	m.Pinned = !unpin
	m.Touch()
	if h := a.reg.Histories[m.Peer]; h != nil {
		h.Rebuild()
	}
	if a.hooks.Store != nil && a.cacheableMessage(m) {
		a.hooks.Store.PersistMessages(m.Peer, []*model.Message{m})
	}
}

func (a *App) cacheableMessage(m *model.Message) bool {
	if m == nil {
		return false
	}
	if p := a.reg.Peer(m.Peer); p != nil && p.IsForum {
		return m.TopicID <= 1
	}
	return true
}

func (a *App) attachPanel(panel ui.Element) {
	panel.Label(i18n.T("chat.attach"))
	panel.Style(theme.PopoverPanelStyle(), s.Width(230))
	panel.Children(func() {
		a.attachAction(i18n.T("chat.attach.photoFile"), iconPhoto, a.attachFile)
		a.attachAction(i18n.T("chat.attach.location"), iconPin, a.openLocation)
		a.attachAction(i18n.T("chat.attach.contact"), iconUser, a.openSendContact)
		a.attachAction(i18n.T("chat.attach.music"), iconVolume, a.attachAudio)
		a.attachAction(i18n.T("chat.attach.voice"), iconPhone, func() { a.openRecord("voice") })
		a.attachAction(i18n.T("chat.attach.video"), iconPlay, func() { a.openRecord("video") })
		a.attachAction(i18n.T("chat.attach.aiCompose"), iconSparkles, a.openAICompose)
		a.attachAction(i18n.T("chat.attach.poll"), iconChart, a.openCreatePoll)
		a.attachAction(i18n.T("chat.attach.todo"), iconCheck, a.openCreateTodo)
		a.attachAction(i18n.T("chat.silentSend"), iconMute, a.toggleSilentSend)
		a.attachAction(i18n.T("chat.effect"), iconSparkles, a.openEffects)
	})
}

func (a *App) attachAction(label string, icon *ui.SVG, action func()) {
	ui.Row().Style(
		s.Width(s.Fill), s.MinHeight(34), s.Padding(6, 10), s.Radius(6),
		s.Gap(10), s.Align(s.Center), s.Cursor(s.CursorPointer),
		s.Hover(s.Background(s.Palette.SurfaceHover)),
		ui.Animate(&ui.Transition{Animation: ui.Snappy, Colors: true}),
	).Children(func() {
		ui.Icon(icon).Style(s.Width(18), s.Height(18), s.TextColor(theme.MenuMuted))
		ui.Text(label).Style(s.FontSize(13), s.TextColor(theme.MenuText))
	}).OnClick(func() {
		a.attachOpen.Set(false)
		action()
	})
}

func (a *App) hoverAttach(inside bool) {
	if inside {
		a.attachClose++
		a.emojiOpen.Set(false)
		a.closeInline()
		a.attachOpen.Set(true)
		return
	}
	a.scheduleAttachClose()
}

func (a *App) hoverAttachPanel(inside bool) {
	if inside {
		a.attachClose++
		return
	}
	a.scheduleAttachClose()
}

func (a *App) scheduleAttachClose() {
	a.attachClose++
	seq := a.attachClose
	if a.ctx == nil {
		return
	}
	a.ctx.After(300*time.Millisecond, func() {
		if seq == a.attachClose {
			a.attachOpen.Set(false)
		}
	})
}

func (a *App) hoverEmoji(inside bool) {
	if inside {
		a.emojiClose++
		a.attachOpen.Set(false)
		a.closeInline()
		a.emojiOpen.Set(true)
		return
	}
	a.scheduleEmojiClose()
}

func (a *App) hoverEmojiPanel(inside bool) {
	if inside {
		a.emojiClose++
		return
	}
	a.scheduleEmojiClose()
}

func (a *App) scheduleEmojiClose() {
	a.emojiClose++
	seq := a.emojiClose
	if a.ctx == nil {
		return
	}
	a.ctx.After(300*time.Millisecond, func() {
		if seq == a.emojiClose {
			a.emojiOpen.Set(false)
		}
	})
}

func (a *App) CloseComposerPopovers() {
	a.attachClose++
	a.emojiClose++
	a.attachOpen.Set(false)
	a.emojiOpen.Set(false)
}

func (a *App) attachFile() {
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
			Title:    i18n.T("chat.attach"),
			Multiple: true,
		})
		if err != nil || len(paths) == 0 {
			return
		}
		ctx.Post(func() {
			current := a.selectedPeer()
			if current == nil {
				return
			}
			a.openUploadPreview(current, paths, false, caption, reply, a.topicIDFor(current))
		})
	}()
}

func (a *App) confirm(title, detail string, action func()) {
	a.confirmAction(title, detail, i18n.T("common.delete"), action)
}

func (a *App) confirmAction(title, detail, label string, action func()) {
	ctx := a.ctx
	go func() {
		res, err := mygo.Dialog.Message(mygo.MessageOptions{
			Type:               mygo.MessageWarning,
			Message:            title,
			Detail:             detail,
			Buttons:            []string{i18n.T("common.cancel"), label},
			DefaultButton:      0,
			CancelButton:       0,
			DestructiveButtons: []int{1},
		})
		if err == nil && res.Button == 1 {
			ctx.Post(action)
		}
	}()
}

func (a *App) toast(msg string) {
	if a.ctx == nil || msg == "" {
		return
	}
	defer func() { _ = recover() }()
	a.ctx.Toast(msg)
}

func (a *App) updateBadge() {
	a.reg.CountUnread()
	if a.hooks.Badge != nil {
		a.hooks.Badge(a.reg.Unread)
	}
}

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

func (a *App) folderID() int {
	if id := a.customFolder.Peek(); id > 0 {
		return id
	}
	if a.archive.Peek() {
		return 1
	}
	return 0
}

func (a *App) folderDialogs() []*model.Dialog {
	if id := a.customFolder.Get(); id > 0 {
		return a.customDialogs.Get()[id]
	}
	dialogs := a.reg.DialogsSig.Get()
	archive := a.archive.Get()
	out := make([]*model.Dialog, 0, len(dialogs))
	for _, d := range dialogs {
		if d == nil || (d.FolderID == 1) != archive {
			continue
		}
		out = append(out, d)
	}
	return out
}

func (a *App) folderLabel() string {
	if id := a.customFolder.Get(); id > 0 {
		for _, folder := range a.folders.Get() {
			if folder.ID == id {
				return folder.Title
			}
		}
		return i18n.T("chats.title")
	}
	if a.archive.Get() {
		return i18n.T("chats.archive")
	}
	return i18n.T("chats.title")
}

func (a *App) searchDialogs() []*model.Dialog {
	dialogs := a.folderDialogs()
	query := strings.ToLower(strings.TrimSpace(a.query.Get()))
	if query == "" {
		return dialogs
	}
	out := make([]*model.Dialog, 0, len(dialogs))
	for _, d := range dialogs {
		if d.Peer == nil {
			continue
		}
		if strings.Contains(strings.ToLower(d.Peer.DisplayName()), query) ||
			strings.Contains(strings.ToLower(d.Peer.Username), query) {
			out = append(out, d)
		}
	}
	return out
}

func (a *App) setFolder(archive bool) {
	if archive {
		a.setFolderID(1)
		return
	}
	a.setFolderID(0)
}

func (a *App) setFolderID(id int) {
	if a.folderID() == id {
		return
	}
	if id == 1 {
		a.archive.Set(true)
		a.customFolder.Set(0)
	} else if id > 1 {
		a.archive.Set(false)
		a.customFolder.Set(id)
		a.loadFolder(id)
	} else {
		a.archive.Set(false)
		a.customFolder.Set(0)
	}
	a.ensureSelectedInFolder()
}

func (a *App) loadFolder(id int) {
	if id <= 1 || a.folderLoading.Peek() == id {
		return
	}
	a.folderLoading.Set(id)
	a.service.LoadFolderDialogs(id)
}

func (a *App) ensureSelectedInFolder() {
	key := model.PeerKey(a.selected.Peek())
	if key == "" {
		return
	}
	for _, d := range a.folderDialogs() {
		if d != nil && d.Peer != nil && d.Peer.Key == key {
			return
		}
	}
	a.selected.Set("")
	a.narrowChat.Set(false)
	a.setInfoOpen(false)
}

func (a *App) OnFolders(folders []model.Folder) {
	a.folders.Set(folders)
	a.persistFolders()
	if id := a.customFolder.Peek(); id > 0 {
		for _, folder := range folders {
			if folder.ID == id {
				return
			}
		}
		a.setFolderID(0)
	}
}

func (a *App) OnFolderDialogs(folderID int, dialogs []*model.Dialog, peers []*model.Peer) {
	a.OnPeers(peers)
	current := a.customDialogs.Peek()
	updated := make(map[int][]*model.Dialog, len(current)+1)
	for id, list := range current {
		updated[id] = list
	}
	updated[folderID] = dialogs
	a.customDialogs.Set(updated)
	if a.folderLoading.Peek() == folderID {
		a.folderLoading.Set(0)
	}
	if a.customFolder.Peek() == folderID {
		a.ensureSelectedInFolder()
	}
}

func (a *App) rememberMessagePeer(m *model.Message) {
	if m == nil || m.ID == 0 {
		return
	}
	a.msgPeer[m.ID] = m.Peer
}

func (a *App) removePeer(peer model.PeerKey) {
	dialogs := a.reg.Dialogs[:0]
	for _, d := range a.reg.Dialogs {
		if d.Peer == nil || d.Peer.Key != peer {
			dialogs = append(dialogs, d)
		}
	}
	a.reg.Dialogs = dialogs
	delete(a.reg.Histories, peer)
	delete(a.reg.Peers, peer)
	delete(a.drafts, peer)
	for id, key := range a.msgPeer {
		if key == peer {
			delete(a.msgPeer, id)
		}
	}
	if a.selected.Peek() == string(peer) {
		a.selected.Set("")
		a.narrowChat.Set(false)
		a.setInfoOpen(false)
	}
	a.reg.SortDialogs()
	a.updateBadge()
}

func (a *App) toggleSilentSend() {
	a.silent.Update(func(on bool) bool { return !on })
}

func (a *App) wrapComposerSelection(prefix, suffix string) {
	text := a.draft.Peek()
	runes := []rune(text)
	start, end := 0, len(runes)
	if a.composerArea != nil && a.composerArea.Valid() {
		start, end = a.composerArea.TextSelection()
	}
	if start < 0 {
		start = 0
	}
	if end < start {
		end = start
	}
	if start > len(runes) {
		start = len(runes)
	}
	if end > len(runes) {
		end = len(runes)
	}
	selected := string(runes[start:end])
	replacement := prefix + selected + suffix
	if a.composerArea != nil && a.composerArea.Valid() {
		a.composerArea.ReplaceText(start, end, replacement)
		before := start + len([]rune(prefix))
		a.composerArea.SetTextSelection(before, before+len([]rune(selected)))
	} else {
		a.draft.Set(string(runes[:start]) + replacement + string(runes[end:]))
	}
	a.focusComposer()
}

func (a *App) boldSelection()      { a.wrapComposerSelection("**", "**") }
func (a *App) italicSelection()    { a.wrapComposerSelection("_", "_") }
func (a *App) underlineSelection() { a.wrapComposerSelection("__", "__") }
func (a *App) strikeSelection()    { a.wrapComposerSelection("~~", "~~") }
func (a *App) spoilerSelection()   { a.wrapComposerSelection("||", "||") }
func (a *App) codeSelection()      { a.wrapComposerSelection("`", "`") }
func (a *App) linkSelection()      { a.wrapComposerSelection("[", "](https://)") }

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
	caption := strings.TrimSpace(a.uploadPreviewCaption.Peek())
	reply, topicID := a.uploadPreviewReply, a.uploadPreviewTopic
	a.closeUploadPreview()
	for _, path := range paths {
		if audio {
			a.service.SendAudio(current, path, caption, reply, topicID)
		} else {
			a.service.SendFile(current, path, caption, reply, topicID)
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
