package appui

import (
	"sort"
	"time"

	"github.com/alimy/graem/internal/i18n"
	"github.com/alimy/graem/internal/model"
	"github.com/egoist/mygo/ui"
)

func (a *App) OnPeers(peers []*model.Peer) {
	a.applyPeers(peers, true)
}

func (a *App) applyPeers(peers []*model.Peer, persist bool) {
	saved := make([]*model.Peer, 0, len(peers))
	for _, p := range peers {
		if p == nil {
			continue
		}
		merged := a.reg.UpsertPeer(p)
		if merged == nil {
			continue
		}
		saved = append(saved, merged)
		if merged.IsSelf {
			a.reg.Self = merged
		}
		if d := a.reg.Dialog(merged.Key); d != nil {
			d.Touch()
		}
	}
	if persist {
		a.savePeers(saved)
	}
}

func (a *App) savePeers(peers []*model.Peer) {
	if a.hooks.Store != nil {
		a.hooks.Store.PersistPeers(peers)
	}
}

func (a *App) archiveDialog(d *model.Dialog) {
	if d == nil || d.Peer == nil {
		return
	}
	a.service.SetArchived(d.Peer, d.FolderID != 1)
}

func (a *App) OnArchived(peer model.PeerKey, archived bool) {
	d := a.reg.Dialog(peer)
	if d == nil {
		return
	}
	if archived {
		d.FolderID = 1
	} else {
		d.FolderID = 0
	}
	d.Touch()
	a.reg.DialogsSig.Set(a.reg.Dialogs)
	a.saveDialog(d)
	if a.selected.Peek() == string(peer) {
		a.ensureSelectedInFolder()
	}
}

func (a *App) saveDialog(d *model.Dialog) {
	if a.hooks.Store != nil && d != nil {
		a.hooks.Store.PersistDialog(d)
	}
}

func (a *App) saveMessages(peer model.PeerKey, messages []*model.Message) {
	if a.hooks.Store != nil {
		a.hooks.Store.PersistMessages(peer, messages)
	}
}

func (a *App) OnUsername(username string) {
	self := a.reg.Self
	if self == nil {
		return
	}
	self.Username = username
	self.Touch()
	if a.hooks.Store != nil {
		a.hooks.Store.PersistPeers([]*model.Peer{self})
	}
}

func (a *App) OnContacts(peers []*model.Peer) {
	a.applyPeers(peers, false)
	if a.hooks.Store != nil {
		a.hooks.Store.PersistContacts(peers, true)
	}
}

func (a *App) OnCache(peers []*model.Peer, dialogs []*model.Dialog) {
	a.applyPeers(peers, false)
	if len(dialogs) == 0 {
		return
	}
	out := make([]*model.Dialog, 0, len(dialogs))
	for _, d := range dialogs {
		if d == nil || d.Peer == nil {
			continue
		}
		d.Peer = a.reg.UpsertPeer(d.Peer)
		if d.Peer == nil {
			continue
		}
		if old := a.reg.Dialog(d.Peer.Key); old != nil {
			if old.LastDate.After(d.LastDate) || old.TopMessageID > d.TopMessageID {
				out = append(out, old)
				continue
			}
			if h := a.reg.Histories[d.Peer.Key]; h != nil {
				h.Peer = d.Peer
			}
			sig := old.Sig
			*old = *d
			old.Sig = sig
			old.Touch()
			out = append(out, old)
		} else {
			out = append(out, d)
		}
	}
	if len(out) > 0 {
		a.reg.Dialogs = out
		a.dialogsLoading.Set(false)
		a.reg.SortDialogs()
		a.updateBadge()
	}
}

func (a *App) OnDialogs(dialogs []*model.Dialog, peers []*model.Peer) {
	a.OnPeers(peers)
	out := make([]*model.Dialog, 0, len(dialogs))
	for _, d := range dialogs {
		if d == nil || d.Peer == nil {
			continue
		}
		d.Peer = a.reg.UpsertPeer(d.Peer)
		if d.Peer == nil {
			continue
		}
		if h := a.reg.Histories[d.Peer.Key]; h != nil {
			h.Peer = d.Peer
		}
		if d.Draft != "" {
			if _, ok := a.drafts[d.Peer.Key]; !ok {
				a.drafts[d.Peer.Key] = d.Draft
			}
		}
		if old := a.reg.Dialog(d.Peer.Key); old != nil {
			sig := old.Sig
			*old = *d
			old.Sig = sig
			old.Touch()
			out = append(out, old)
		} else {
			if d.Sig == nil {
				d.Sig = ui.NewSignal(0)
			}
			out = append(out, d)
		}
	}
	a.reg.Dialogs = out
	a.dialogsLoading.Set(false)
	a.reg.SortDialogs()
	if a.hooks.Store != nil {
		a.hooks.Store.PersistDialogs(out)
	}
	if key := a.selected.Peek(); key != "" {
		found := false
		for _, d := range out {
			if string(d.Peer.Key) == key {
				found = true
				break
			}
		}
		if !found {
			a.selected.Set("")
			a.narrowChat.Set(false)
			a.setInfoOpen(false)
		}
	}
	a.updateBadge()
}

func (a *App) OnHistory(peer model.PeerKey, topicID int, messages []*model.Message, done bool, older bool) {
	if !older && a.jumpContext.Get() == peer {
		return
	}
	h := a.reg.Histories[peer]
	if h == nil {
		h = a.reg.EnsureHistory(peer)
	}
	if h == nil {
		return
	}
	if topicID > 0 {
		if h.TopicID == 0 {
			h.TopicID = topicID
		} else if h.TopicID != topicID {
			return
		}
	}
	if p := a.reg.Peer(peer); p != nil {
		h.Peer = p
	}
	if !older && h.Selecting {
		h.Selecting = false
		h.Selected = map[int]bool{}
	}
	if older {
		existing := map[int]bool{}
		for _, m := range h.Messages {
			existing[m.ID] = true
		}
		var add []*model.Message
		for _, m := range messages {
			if m == nil || existing[m.ID] {
				continue
			}
			add = append(add, m)
			a.rememberMessagePeer(m)
		}
		h.Messages = append(add, h.Messages...)
		sort.SliceStable(h.Messages, func(i, j int) bool {
			return model.LessMessage(h.Messages[i], h.Messages[j])
		})
	} else {
		for id, key := range a.msgPeer {
			if key == peer {
				delete(a.msgPeer, id)
			}
		}
		var pending []*model.Message
		for _, m := range h.Messages {
			if m.State == model.StatePending || m.State == model.StateFailed {
				pending = append(pending, m)
				a.rememberMessagePeer(m)
			}
		}
		h.Messages = nil
		for _, m := range messages {
			if m == nil {
				continue
			}
			if d := a.reg.Dialog(peer); d != nil && m.Out && m.ID > 0 && m.ID <= d.ReadOutboxMaxID {
				m.State = model.StateRead
			}
			h.Messages = append(h.Messages, m)
			a.rememberMessagePeer(m)
		}
		h.Messages = append(h.Messages, pending...)
		sort.SliceStable(h.Messages, func(i, j int) bool {
			return h.Messages[i].ID < h.Messages[j].ID
		})
	}
	h.Loading = false
	h.LoadedAll = done
	if !older {
		h.Primed = true
		a.resetStickerFailures(peer)
	}
	if len(h.Messages) > 0 {
		h.TopID = h.Messages[len(h.Messages)-1].ID
	}
	if d := a.reg.Dialog(peer); d != nil {
		h.ReadInboxMaxID = d.ReadInboxMaxID
	}
	h.Rebuild()
	if a.hooks.Store != nil && topicID <= 1 {
		a.hooks.Store.PersistMessages(peer, messages)
	}
	if d := a.reg.Dialog(peer); d != nil {
		a.saveDialog(d)
	}
	if a.selected.Peek() == string(peer) {
		if d := a.reg.Dialog(peer); d != nil && d.TopMessageID > 0 {
			a.reg.MarkReadInbox(peer, d.TopMessageID, 0)
			a.service.ReadHistory(h.Peer, d.TopMessageID)
			a.updateBadge()
		}
		if !older {
			a.scrollToEnd()
		}
	}
}

func (a *App) OnHistoryFailed(peer model.PeerKey, topicID int, older bool) {
	if h := a.reg.Histories[peer]; h != nil {
		if topicID > 0 && h.TopicID != topicID {
			return
		}
		h.Loading = false
		h.Rebuild()
	}
}

func (a *App) OnHistoryAt(peer model.PeerKey, topicID int, messages []*model.Message, targetID int) {
	if a.jumpContext.Get() != peer {
		return
	}
	h := a.reg.EnsureHistory(peer)
	if h == nil {
		return
	}
	if topicID > 0 {
		if h.TopicID == 0 {
			h.TopicID = topicID
		} else if h.TopicID != topicID {
			return
		}
	}
	h.Loading = false
	h.Selecting = false
	h.Selected = map[int]bool{}
	if p := a.reg.Peer(peer); p != nil {
		h.Peer = p
	}
	if len(messages) == 0 {
		h.Rebuild()
		if a.selected.Peek() == string(peer) {
			a.toast(i18n.T("search.loadFailed"))
		}
		return
	}
	for id, key := range a.msgPeer {
		if key == peer {
			delete(a.msgPeer, id)
		}
	}
	h.Messages = nil
	for _, m := range messages {
		if m == nil {
			continue
		}
		if d := a.reg.Dialog(peer); d != nil && m.Out && m.ID > 0 && m.ID <= d.ReadOutboxMaxID {
			m.State = model.StateRead
		}
		h.Messages = append(h.Messages, m)
		a.rememberMessagePeer(m)
	}
	sort.SliceStable(h.Messages, func(i, j int) bool {
		return model.LessMessage(h.Messages[i], h.Messages[j])
	})
	if len(h.Messages) > 0 {
		h.TopID = h.Messages[len(h.Messages)-1].ID
	}
	h.LoadedAll = false
	h.Primed = false
	if d := a.reg.Dialog(peer); d != nil {
		h.ReadInboxMaxID = d.ReadInboxMaxID
	}
	h.Rebuild()
	if a.hooks.Store != nil && topicID <= 1 {
		a.hooks.Store.PersistMessages(peer, messages)
	}
	if d := a.reg.Dialog(peer); d != nil {
		a.saveDialog(d)
	}
	if a.selected.Peek() != string(peer) {
		return
	}
	if h.MessageByID(targetID) == nil {
		a.toast(i18n.T("search.notFound"))
	}
	if a.ctx != nil {
		a.ctx.After(60*time.Millisecond, func() { a.scrollToMessage(targetID) })
	}
}
