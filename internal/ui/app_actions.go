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
