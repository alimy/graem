package appui

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"time"

	"github.com/alimy/graem/internal/i18n"
	"github.com/alimy/graem/internal/model"
	graemtg "github.com/alimy/graem/internal/tg"
)

func (a *App) OnNewMessage(m *model.Message) {
	if m == nil {
		return
	}
	if from := a.reg.Peer(m.From); from == nil && m.From != "" {
		a.reg.UpsertPeer(&model.Peer{Key: m.From, Kind: m.From.Kind(), ID: m.From.ID()})
	}
	if d := a.reg.Dialog(m.Peer); d != nil && m.Out && m.ID <= d.ReadOutboxMaxID {
		m.State = model.StateRead
	}
	a.rememberMessagePeer(m)
	inTopic := a.messageInActiveTopic(m)
	if !inTopic {
		a.reg.BumpDialogFromMessage(m)
	} else {
		h := a.reg.EnsureHistory(m.Peer)
		if m.Out {
			for i, pending := range h.Messages {
				if pending.State == model.StatePending && pending.Text == m.Text && pending.ReplyToID == m.ReplyToID {
					delete(a.msgPeer, pending.ID)
					h.Messages = append(h.Messages[:i], h.Messages[i+1:]...)
					break
				}
			}
		}
		if existing := h.MessageByID(m.ID); existing != nil {
			existing.Date = m.Date
			existing.Out = m.Out
			existing.State = m.State
			existing.Text = m.Text
			existing.Entities = m.Entities
			existing.Media = m.Media
			existing.EditDate = m.EditDate
			existing.Pinned = m.Pinned
			existing.Touch()
			if d := a.reg.Dialog(m.Peer); d != nil && d.TopMessageID == m.ID {
				d.LastText = model.DialogPreviewText(existing)
				d.LastDate = existing.Date
				d.LastKind = messageKind(existing)
				d.Touch()
			}
			h.Rebuild()
		} else {
			a.reg.AddMessage(m, true)
		}
	}
	a.reg.SetTyping(m.Peer, m.From, time.Time{}, "")
	if a.hooks.Store != nil {
		if from := a.reg.Peer(m.From); from != nil {
			a.hooks.Store.PersistPeers([]*model.Peer{from})
		}
		if inTopic && a.cacheableMessage(m) {
			a.hooks.Store.PersistMessages(m.Peer, []*model.Message{m})
		}
		if d := a.reg.Dialog(m.Peer); d != nil {
			a.hooks.Store.PersistDialog(d)
		}
	}
	active := a.hooks.IsActive == nil || a.hooks.IsActive()
	atEnd := a.msgList == nil || !a.msgList.Valid() || a.msgList.AtEnd()
	if inTopic && a.selected.Peek() == string(m.Peer) && !m.Out && !m.Service && active && atEnd {
		a.reg.MarkReadInbox(m.Peer, m.ID, 0)
		if peer := a.reg.Peer(m.Peer); peer != nil {
			a.service.ReadHistory(peer, m.ID)
		}
	}
	a.updateBadge()
	if !m.Out && !m.Service && (a.selected.Peek() != string(m.Peer) || !active) && a.hooks.Notify != nil {
		if d := a.reg.Dialog(m.Peer); d == nil || !d.MutedAt(time.Now()) {
			if peer := a.reg.Peer(m.Peer); peer != nil {
				a.hooks.Notify(peer, a.messagePreview(m), NotifyOptions{
					SoundOff:     d != nil && !d.NotifySound,
					ShowPreviews: d == nil || d.ShowPreviews,
				})
			}
		}
	}
}

func (a *App) OnEditMessage(m *model.Message) {
	if m == nil {
		return
	}
	h := a.reg.Histories[m.Peer]
	if h == nil {
		if d := a.reg.Dialog(m.Peer); d != nil && d.TopMessageID == m.ID {
			d.LastText = model.DialogPreviewText(m)
			d.LastDate = m.Date
			d.LastKind = messageKind(m)
			d.Touch()
		}
		return
	}
	existing := h.MessageByID(m.ID)
	if existing == nil {
		if d := a.reg.Dialog(m.Peer); d != nil && d.TopMessageID == m.ID {
			d.LastText = model.DialogPreviewText(m)
			d.LastDate = m.Date
			d.LastKind = messageKind(m)
			d.Touch()
		}
		return
	}
	existing.Text = m.Text
	existing.Entities = m.Entities
	existing.Media = m.Media
	existing.EditDate = m.EditDate
	existing.Pinned = m.Pinned
	existing.Touch()
	a.resetSticker(m.Peer, m.ID)
	if d := a.reg.Dialog(m.Peer); d != nil && d.TopMessageID == m.ID {
		d.LastText = model.DialogPreviewText(existing)
		d.LastDate = existing.Date
		d.Touch()
	}
	h.Rebuild()
	if a.hooks.Store != nil {
		if a.cacheableMessage(existing) {
			a.hooks.Store.PersistMessages(m.Peer, []*model.Message{existing})
		}
		if d := a.reg.Dialog(m.Peer); d != nil {
			a.hooks.Store.PersistDialog(d)
		}
	}
}

func (a *App) OnDeleteMessages(peer model.PeerKey, ids []int) {
	if len(ids) == 0 {
		return
	}
	if peer == "" {
		byPeer := map[model.PeerKey][]int{}
		for _, id := range ids {
			if key, ok := a.msgPeer[id]; ok {
				byPeer[key] = append(byPeer[key], id)
			}
		}
		for key, list := range byPeer {
			a.reg.RemoveMessages(key, list)
			a.pruneSelection(key, list)
			if a.hooks.Store != nil {
				a.hooks.Store.PersistDeleteMessages(key, list)
			}
			for _, id := range list {
				delete(a.msgPeer, id)
			}
		}
	} else {
		a.reg.RemoveMessages(peer, ids)
		a.pruneSelection(peer, ids)
		if a.hooks.Store != nil {
			a.hooks.Store.PersistDeleteMessages(peer, ids)
		}
		for _, id := range ids {
			delete(a.msgPeer, id)
		}
	}
	a.updateBadge()
}

func (a *App) OnReadInbox(peer model.PeerKey, maxID, stillUnread int) {
	a.reg.MarkReadInbox(peer, maxID, stillUnread)
	if d := a.reg.Dialog(peer); d != nil {
		a.saveDialog(d)
	}
	a.updateBadge()
}

func (a *App) OnReadOutbox(peer model.PeerKey, maxID int) {
	a.reg.MarkReadOutbox(peer, maxID)
	if d := a.reg.Dialog(peer); d != nil {
		a.saveDialog(d)
	}
}

func (a *App) OnTyping(peer, from model.PeerKey, until time.Time, name string) {
	a.reg.SetTyping(peer, from, until, name)
	a.tick.Update(func(v int) int { return v + 1 })
}

func (a *App) OnUserStatus(peer model.PeerKey, online bool, seen time.Time) {
	a.reg.SetPeerStatus(peer, online, seen)
	if p := a.reg.Peer(peer); p != nil {
		a.savePeers([]*model.Peer{p})
	}
}

func (a *App) OnPinnedMessages(peer model.PeerKey, ids []int, pinned bool) {
	h := a.reg.Histories[peer]
	if h == nil {
		return
	}
	changed := false
	for _, id := range ids {
		if m := h.MessageByID(id); m != nil {
			m.Pinned = pinned
			m.Touch()
			changed = true
		}
	}
	if changed {
		h.Rebuild()
		if a.hooks.Store != nil {
			var pinnedMessages []*model.Message
			for _, id := range ids {
				if m := h.MessageByID(id); m != nil {
					pinnedMessages = append(pinnedMessages, m)
				}
			}
			if h.TopicID <= 1 {
				a.hooks.Store.PersistMessages(peer, pinnedMessages)
			}
		}
	}
}

func (a *App) OnDialogPinned(peer model.PeerKey, pinned bool) {
	a.reg.SetPinned(peer, pinned)
	if d := a.reg.Dialog(peer); d != nil {
		a.saveDialog(d)
	}
	a.updateBadge()
}

func (a *App) OnNotifySettings(peer model.PeerKey, settings model.NotifySettings) {
	dialogs := a.notifyDialogs(peer)
	if len(dialogs) == 0 {
		return
	}
	for _, d := range dialogs {
		d.ApplyNotify(settings)
		a.saveDialog(d)
	}
	if a.notifyOpen.Peek() && a.notifyPeer == peer {
		a.notifyApplying = true
		a.notifyPreviews.Set(settings.ShowPreviews)
		a.notifySound.Set(settings.Sound)
		a.notifyApplying = false
	}
	a.updateBadge()
}

func (a *App) OnChatDeleted(peer model.PeerKey) {
	if a.hooks.Store != nil {
		a.hooks.Store.PersistDeleteChat(peer)
	}
	a.removePeer(peer)
}

func (a *App) OnMessageReactions(peer model.PeerKey, msgID int, reactions []model.MessageReaction) {
	h := a.reg.Histories[peer]
	if h == nil {
		return
	}
	m := h.MessageByID(msgID)
	if m == nil {
		return
	}
	m.Reactions = append([]model.MessageReaction(nil), reactions...)
	m.Touch()
	h.Rebuild()
	if a.hooks.Store != nil && a.cacheableMessage(m) {
		a.hooks.Store.PersistMessages(m.Peer, []*model.Message{m})
	}
}

func (a *App) OnPaidMediaUnlocked(peer model.PeerKey, msgID int, items []model.Media) {
	h := a.reg.Histories[peer]
	if h == nil {
		return
	}
	m := h.MessageByID(msgID)
	if m == nil || m.Media.Kind != model.MediaPaidMedia {
		return
	}
	m.Media.PaidUnlocked = true
	m.Media.PaidItems = items
	m.Touch()
	if a.hooks.Store != nil && a.cacheableMessage(m) {
		a.hooks.Store.PersistMessages(peer, []*model.Message{m})
	}
	if d := a.reg.Dialog(peer); d != nil && d.TopMessageID == msgID {
		d.LastText = model.DialogPreviewText(m)
		d.Touch()
	}
}

func (a *App) OnMessageID(randomID int64, id int) {
	for _, h := range a.reg.Histories {
		for i, m := range h.Messages {
			if m.State != model.StatePending || m.RandomID != randomID {
				continue
			}
			delete(a.msgPeer, m.ID)
			if existing := h.MessageByID(id); existing != nil && existing != m {
				h.Messages = append(h.Messages[:i], h.Messages[i+1:]...)
			} else {
				m.ID = id
				m.State = model.StateSent
				a.msgPeer[id] = m.Peer
			}
			sort.SliceStable(h.Messages, func(i, j int) bool {
				return model.LessMessage(h.Messages[i], h.Messages[j])
			})
			h.Rebuild()
			if d := a.reg.Dialog(h.Peer.Key); d != nil {
				d.TopMessageID = maxInt(d.TopMessageID, id)
				d.LastDate = m.Date
				d.LastOut = m.Out
				d.LastText = model.DialogPreviewText(m)
				d.Touch()
				a.saveDialog(d)
			}
			if a.hooks.Store != nil && a.cacheableMessage(m) {
				a.hooks.Store.PersistMessages(h.Peer.Key, []*model.Message{m})
			}
			a.reg.SortDialogs()
			return
		}
	}
}

func (a *App) OnSendFailed(randomID int64, err error) {
	for _, h := range a.reg.Histories {
		for _, m := range h.Messages {
			if m.RandomID == randomID && m.State == model.StatePending {
				m.State = model.StateFailed
				m.Touch()
				h.Rebuild()
				a.toast(fmt.Sprintf("%s: %s", i18n.T("chat.sendFailed"), graemtg.FriendlyError(err)))
				return
			}
		}
	}
}

func (a *App) OnError(err error) {
	if err == nil || errors.Is(err, context.Canceled) {
		return
	}
	if a.dialogsLoading.Get() {
		a.dialogsLoading.Set(false)
	}
	if a.folderLoading.Get() != 0 {
		a.folderLoading.Set(0)
	}
	a.toast(graemtg.FriendlyError(err))
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func (a *App) OpenSettings() { a.openSettings() }

func (a *App) ToggleInfoPanel() { a.toggleInfoPanel() }

func (a *App) OpenSearch() { a.openGlobalSearch() }

func (a *App) Logout() { a.logout() }

func (a *App) SetThemeMode(mode string) { a.setTheme(mode) }

func (a *App) OpenChatKey(key model.PeerKey) {
	a.closeSettings()
	a.openChat(key)
}

func (a *App) ShowToast(msg string) { a.toast(msg) }

func messageKind(m *model.Message) string {
	if m == nil {
		return ""
	}
	switch m.Media.Kind {
	case model.MediaPhoto:
		return "photo"
	case model.MediaVideo:
		return "video"
	case model.MediaVoice:
		return "voice"
	case model.MediaAudio:
		return "audio"
	case model.MediaSticker:
		return "sticker"
	case model.MediaFile:
		return "file"
	case model.MediaWebPage:
		return "webpage"
	}
	return ""
}
