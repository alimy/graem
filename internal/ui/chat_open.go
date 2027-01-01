package appui

import (
	"time"

	"github.com/alimy/graem/internal/model"
)

func (a *App) openChat(key model.PeerKey) {
	if !a.chatBackPreserve {
		a.clearChatBack()
	}
	a.chatBackPreserve = false
	a.stickyDate.Set("")
	if a.highlightPeer.Peek() != key && a.jumpContext.Peek() != key {
		a.highlightPeer.Set("")
		a.highlightQuery.Set("")
	}
	if key == "" {
		return
	}
	peer := a.reg.Peer(key)
	if peer == nil {
		return
	}
	a.openedKey = key
	prev := a.selected.Peek()
	if prev != "" && prev != string(key) {
		a.drafts[model.PeerKey(prev)] = a.draft.Peek()
		a.clearSelection(model.PeerKey(prev))
	}
	if prev != "" && prev != string(key) {
		if oldHistory := a.reg.Histories[model.PeerKey(prev)]; oldHistory != nil && oldHistory.Sponsored != nil {
			oldHistory.Sponsored = nil
			oldHistory.Rebuild()
		}
	}
	if currentHistory := a.reg.Histories[key]; currentHistory != nil && currentHistory.Sponsored != nil {
		currentHistory.Sponsored = nil
		currentHistory.Rebuild()
	}
	a.selected.Set(string(key))
	a.narrowChat.Set(true)
	a.sponsored.Set(nil)
	a.sponsoredList = nil
	a.sponsoredListPeer = key
	if a.service != nil && a.service.IsReady() && (peer.Kind == model.PeerChannel || (peer.Kind == model.PeerUser && peer.IsBot)) {
		a.loadSponsoredMessages(peer)
	}
	a.closeInline()
	a.replyTo.Set(nil)
	a.editing.Set(nil)
	a.draft.Set(a.drafts[key])
	if d := a.reg.Dialog(key); d != nil {
		d.Draft = a.drafts[key]
		d.Touch()
	}
	if peer.IsForum {
		topicID := a.topicByPeer[key]
		if topicID <= 0 {
			topicID = 1
		}
		a.prepareForumTopic(peer, topicID)
		a.topics.Set(nil)
		a.topicsLoading.Set(true)
		if a.hooks.Store != nil {
			key := peer.Key
			go func() {
				cached, ok := a.hooks.Store.CachedTopics(key)
				if !ok || len(cached) == 0 {
					return
				}
				a.postUI(func() {
					if a.selected.Peek() != string(key) || len(a.topics.Peek()) > 0 {
						return
					}
					a.topics.Set(cached)
					a.topicsLoading.Set(false)
				})
			}()
		}
		a.service.LoadTopics(peer)
	} else {
		a.activeTopic.Set(0)
		a.topics.Set(nil)
		a.topicsLoading.Set(false)
	}
	h := a.reg.EnsureHistory(key)
	jumpID := 0
	if a.jumpID > 0 && a.jumpPeer == key {
		jumpID = a.jumpID
		a.jumpID = 0
		a.jumpPeer = ""
	}
	if jumpID > 0 && h != nil {
		a.startHistoryAt(peer, jumpID)
	} else if h != nil && !h.Loading && !h.Primed {
		a.jumpContext.Set("")
		a.highlightPeer.Set("")
		a.highlightQuery.Set("")
		if (!peer.IsForum || a.activeTopic.Peek() == 1) && a.hooks.Store != nil && len(h.Messages) == 0 {
			go func() {
				cached, ok := a.hooks.Store.CachedMessages(key, 50)
				if !ok || len(cached) == 0 {
					return
				}
				a.postUI(func() {
					if a.selected.Peek() != string(key) {
						return
					}
					current := a.reg.Histories[key]
					if current == nil || len(current.Messages) > 0 {
						return
					}
					current.Messages = cached
					if d := a.reg.Dialog(key); d != nil {
						current.ReadInboxMaxID = d.ReadInboxMaxID
					}
					current.Rebuild()
				})
			}()
		}
		h.Loading = true
		h.Rebuild()
		a.service.LoadHistory(peer, a.topicIDFor(peer), 0, 50)
	}
	a.service.GetFullPeer(peer)
	if d := a.reg.Dialog(key); d != nil && d.TopMessageID > 0 {
		a.reg.MarkReadInbox(key, d.TopMessageID, 0)
		a.service.ReadHistory(peer, d.TopMessageID)
		if d.UnreadReactions > 0 {
			a.service.ReadReactions(peer, a.topicIDFor(peer))
			d.UnreadReactions = 0
			d.Touch()
		}
		a.saveDialog(d)
		a.updateBadge()
	}
	if a.ctx != nil {
		a.ctx.After(60*time.Millisecond, a.focusComposer)
	}
}

func (a *App) closeChat() {
	a.narrowChat.Set(false)
}

func (a *App) setChatBackStack(stack []model.PeerKey) {
	a.chatBackStack = stack
	a.chatBackCount.Set(len(stack))
}

func (a *App) clearChatBack() {
	if len(a.chatBackStack) > 0 {
		a.setChatBackStack(nil)
	}
}

func (a *App) rememberChatForBack() {
	current := model.PeerKey(a.selected.Peek())
	if current == "" {
		return
	}
	if last := len(a.chatBackStack) - 1; last >= 0 && a.chatBackStack[last] == current {
		return
	}
	next := append(append([]model.PeerKey(nil), a.chatBackStack...), current)
	a.setChatBackStack(next)
}

func (a *App) backToPreviousChat() {
	if len(a.chatBackStack) == 0 {
		a.closeChat()
		return
	}
	stack := append([]model.PeerKey(nil), a.chatBackStack...)
	target := stack[len(stack)-1]
	a.setChatBackStack(stack[:len(stack)-1])
	for target != "" {
		if peer := a.reg.Peer(target); peer != nil {
			a.chatBackPreserve = true
			a.openChat(target)
			return
		}
		if len(a.chatBackStack) == 0 {
			break
		}
		stack = append([]model.PeerKey(nil), a.chatBackStack...)
		target = stack[len(stack)-1]
		a.setChatBackStack(stack[:len(stack)-1])
	}
	a.closeChat()
}

func (a *App) postUI(fn func()) {
	if a.ctx != nil {
		a.ctx.Post(fn)
		return
	}
	fn()
}

func (a *App) focusComposer() {
	if a.composer.Valid() {
		a.composer.Focus()
	}
}

func (a *App) focusSearch() {
	if a.searchEl.Valid() {
		a.searchEl.Focus()
	}
}
