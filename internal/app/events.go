package app

import (
	"os"
	"time"

	"github.com/alimy/graem/internal/model"
	"github.com/alimy/graem/internal/store"
	graemtg "github.com/alimy/graem/internal/tg"
	"github.com/egoist/mygo"
)

func (a *App) OnAuth(state graemtg.AuthState) {
	if a.cachePreview.Load() && state.Step == graemtg.StepWelcome {
		a.cachePreview.Store(false)
		a.closeStore()
		_ = os.Remove(a.paths.AccountFile)
		a.post(func() {
			a.ui.OnLoggedOut()
		})
		return
	}
	a.post(func() {
		a.ui.OnAuth(state)
	})
}

func (a *App) OnQRToken(token graemtg.QRToken) {
	a.post(func() {
		a.ui.OnQRToken(token)
	})
}

func (a *App) OnReady(self *model.Peer) {
	a.log.Zap.Info("Telegram session ready")
	a.cachePreview.Store(false)
	if self != nil {
		a.saveAccount(self)
		a.registerAccount(self)
	}
	var snapshot *store.Snapshot
	if self != nil {
		snapshot = a.openStore(self.ID)
	}
	a.post(func() {
		a.ui.OnReady(self)
		if snapshot != nil {
			a.ui.OnCache(snapshot.Peers, snapshot.Dialogs)
		}
	})
}

func (a *App) OnLoggedOut() {
	a.log.Zap.Info("Telegram session logged out")
	a.cachePreview.Store(false)
	a.closeStore()
	_ = os.Remove(a.paths.AccountFile)
	if a.sessionStore != nil {
		a.sessionStore.Reset()
	} else {
		_ = os.Remove(a.paths.SessionFile)
	}
	a.sessionMu.Lock()
	a.sessionLocked = false
	a.sessionMu.Unlock()
	accounts := a.removeActiveAccount()
	a.post(func() {
		mygo.App.SetBadgeCount(0)
		a.ui.OnLoggedOut()
		a.ui.OnAccountsChanged(accounts)
	})
}

func (a *App) OnContacts(peers []*model.Peer) {
	a.post(func() {
		a.ui.OnContacts(peers)
	})
}

func (a *App) OnPeers(peers []*model.Peer) {
	a.post(func() {
		a.ui.OnPeers(peers)
	})
}

func (a *App) OnDialogs(dialogs []*model.Dialog, peers []*model.Peer) {
	a.post(func() {
		a.ui.OnDialogs(dialogs, peers)
	})
}

func (a *App) OnFolders(folders []model.Folder) {
	a.post(func() {
		a.ui.OnFolders(folders)
	})
}

func (a *App) OnFolderColor(folderID int, color int) {
	a.post(func() {
		a.ui.OnFolderColor(folderID, color)
	})
}

func (a *App) OnFoldersOrder(ids []int) {
	a.post(func() {
		a.ui.OnFoldersOrder(ids)
	})
}

func (a *App) OnFolderRenamed(folderID int, title, emoticon string) {
	a.post(func() {
		a.ui.OnFolderRenamed(folderID, title, emoticon)
	})
}

func (a *App) OnFolderDeleted(folderID int) {
	a.post(func() {
		a.ui.OnFolderDeleted(folderID)
	})
}

func (a *App) OnFolderDialogs(folderID int, dialogs []*model.Dialog, peers []*model.Peer) {
	a.post(func() {
		a.ui.OnFolderDialogs(folderID, dialogs, peers)
	})
}

func (a *App) OnHistory(peer model.PeerKey, topicID int, messages []*model.Message, done bool, older bool) {
	a.post(func() {
		a.ui.OnHistory(peer, topicID, messages, done, older)
	})
}

func (a *App) OnHistoryFailed(peer model.PeerKey, topicID int, older bool) {
	a.post(func() {
		a.ui.OnHistoryFailed(peer, topicID, older)
	})
}

func (a *App) OnHistoryAt(peer model.PeerKey, topicID int, messages []*model.Message, targetID int) {
	a.post(func() {
		a.ui.OnHistoryAt(peer, topicID, messages, targetID)
	})
}

func (a *App) OnTopics(peer model.PeerKey, topics []*model.Topic) {
	a.post(func() {
		a.ui.OnTopics(peer, topics)
	})
}

func (a *App) OnTopicsFailed(peer model.PeerKey) {
	a.post(func() {
		a.ui.OnTopicsFailed(peer)
	})
}

func (a *App) OnTopicCreated(peer model.PeerKey, topic *model.Topic) {
	a.post(func() {
		a.ui.OnTopicCreated(peer, topic)
	})
}

func (a *App) OnSearchResults(query string, opts model.SearchOptions, messages []*model.Message, done bool, more bool) {
	a.post(func() {
		a.ui.OnSearchResults(query, opts, messages, done, more)
	})
}

func (a *App) OnArchived(peer model.PeerKey, archived bool) {
	a.post(func() {
		a.ui.OnArchived(peer, archived)
	})
}

func (a *App) OnMembers(peer model.PeerKey, members []*model.Peer, count int, canManage bool) {
	a.post(func() {
		a.ui.OnMembers(peer, members, count, canManage)
	})
}

func (a *App) OnMemberPromoted(peer, member model.PeerKey, rights model.AdminRights, rank string) {
	a.post(func() {
		a.ui.OnMemberPromoted(peer, member, rights, rank)
	})
}

func (a *App) OnMemberDemoted(peer, member model.PeerKey) {
	a.post(func() {
		a.ui.OnMemberDemoted(peer, member)
	})
}

func (a *App) OnMemberRemoved(peer, member model.PeerKey) {
	a.post(func() {
		a.ui.OnMemberRemoved(peer, member)
	})
}

func (a *App) OnJoinRequests(peer model.PeerKey, requests []model.JoinRequest, count int) {
	a.post(func() {
		a.ui.OnJoinRequests(peer, requests, count)
	})
}

func (a *App) OnJoinRequestResolved(peer, user model.PeerKey, approved bool) {
	a.post(func() {
		a.ui.OnJoinRequestResolved(peer, user, approved)
	})
}

func (a *App) OnLinkResolved(peer *model.Peer, messageID int) {
	a.post(func() {
		a.ui.OnLinkResolved(peer, messageID)
	})
}

func (a *App) OnPeerInfo(peer model.PeerKey, title, about string) {
	a.post(func() {
		a.ui.OnPeerInfo(peer, title, about)
	})
}

func (a *App) OnUsername(username string) {
	a.post(func() {
		a.ui.OnUsername(username)
	})
}

func (a *App) OnContact(peer model.PeerKey, contact bool) {
	a.post(func() {
		a.ui.OnContact(peer, contact)
	})
}

func (a *App) OnContactFailed(err error) {
	a.post(func() {
		a.ui.OnContactFailed(err)
	})
}

func (a *App) OnContactNote(peer model.PeerKey, note string) {
	a.post(func() {
		a.ui.OnContactNote(peer, note)
	})
}

func (a *App) OnPeerBlocked(peer model.PeerKey, blocked bool) {
	a.post(func() {
		a.ui.OnPeerBlocked(peer, blocked)
	})
}

func (a *App) OnScheduledMessages(peer model.PeerKey, messages []*model.Message) {
	a.post(func() {
		a.ui.OnScheduledMessages(peer, messages)
	})
}

func (a *App) OnScheduledRemoved(peer model.PeerKey, ids []int) {
	a.post(func() {
		a.ui.OnScheduledRemoved(peer, ids)
	})
}

func (a *App) OnScheduled(peer model.PeerKey) {
	a.post(func() {
		a.ui.OnScheduled(peer)
	})
}

func (a *App) OnForwarded(peer model.PeerKey) {
	a.post(func() {
		a.ui.OnForwarded(peer)
	})
}

func (a *App) OnSearchFailed(query string, opts model.SearchOptions, err error, more bool) {
	a.post(func() {
		a.ui.OnSearchFailed(query, opts, err, more)
	})
}

func (a *App) OnChatSearchResults(peer model.PeerKey, query string, opts model.SearchOptions, messages []*model.Message, done bool, more bool) {
	a.post(func() {
		a.ui.OnChatSearchResults(peer, query, opts, messages, done, more)
	})
}

func (a *App) OnChatSearchFailed(peer model.PeerKey, query string, opts model.SearchOptions, err error, more bool) {
	a.post(func() {
		a.ui.OnChatSearchFailed(peer, query, opts, err, more)
	})
}

func (a *App) OnNewMessage(msg *model.Message) {
	a.post(func() {
		a.ui.OnNewMessage(msg)
	})
}

func (a *App) OnEditMessage(msg *model.Message) {
	a.post(func() {
		a.ui.OnEditMessage(msg)
	})
}

func (a *App) OnDeleteMessages(peer model.PeerKey, ids []int) {
	a.post(func() {
		a.ui.OnDeleteMessages(peer, ids)
	})
}

func (a *App) OnReadInbox(peer model.PeerKey, maxID, stillUnread int) {
	a.post(func() {
		a.ui.OnReadInbox(peer, maxID, stillUnread)
	})
}

func (a *App) OnReadOutbox(peer model.PeerKey, maxID int) {
	a.post(func() {
		a.ui.OnReadOutbox(peer, maxID)
	})
}

func (a *App) OnTyping(peer, from model.PeerKey, until time.Time, name string) {
	a.post(func() {
		a.ui.OnTyping(peer, from, until, name)
	})
}

func (a *App) OnUserStatus(peer model.PeerKey, online bool, seen time.Time) {
	a.post(func() {
		a.ui.OnUserStatus(peer, online, seen)
	})
}

func (a *App) OnPinnedMessages(peer model.PeerKey, ids []int, pinned bool) {
	a.post(func() {
		a.ui.OnPinnedMessages(peer, ids, pinned)
	})
}

func (a *App) OnDialogPinned(peer model.PeerKey, pinned bool) {
	a.post(func() {
		a.ui.OnDialogPinned(peer, pinned)
	})
}

func (a *App) OnNotifySettings(peer model.PeerKey, settings model.NotifySettings) {
	a.post(func() {
		a.ui.OnNotifySettings(peer, settings)
	})
}

func (a *App) OnChatDeleted(peer model.PeerKey) {
	a.post(func() {
		a.ui.OnChatDeleted(peer)
	})
}

func (a *App) OnPollUpdate(peer model.PeerKey, msgID int, poll *model.Poll) {
	a.post(func() {
		a.ui.OnPollUpdate(peer, msgID, poll)
	})
}

func (a *App) OnIncomingCall(peer *model.Peer, video bool) {
	a.post(func() {
		a.ui.OnIncomingCall(peer, video)
	})
}

func (a *App) OnCallState(peer *model.Peer, state model.CallState, err error) {
	a.post(func() {
		a.ui.OnCallState(peer, state, err)
	})
}

func (a *App) OnPaidMediaUnlocked(peer model.PeerKey, msgID int, items []model.Media) {
	a.post(func() {
		a.ui.OnPaidMediaUnlocked(peer, msgID, items)
	})
}

func (a *App) OnMessageID(randomID int64, id int) {
	a.post(func() {
		a.ui.OnMessageID(randomID, id)
	})
}

func (a *App) OnMessageReactions(peer model.PeerKey, msgID int, reactions []model.MessageReaction) {
	a.post(func() {
		a.ui.OnMessageReactions(peer, msgID, reactions)
	})
}

func (a *App) OnSendFailed(randomID int64, err error) {
	a.log.Zap.Warn("send failed", zapErr(err))
	a.post(func() {
		a.ui.OnSendFailed(randomID, err)
	})
}

func (a *App) OnError(err error) {
	if err == nil {
		return
	}
	a.log.Zap.Warn("telegram error", zapErr(err))
	a.post(func() {
		a.ui.OnError(err)
	})
}
