package tg

import (
	"image"
	"time"

	"github.com/gotd/td/tg"

	"github.com/alimy/graem/internal/model"
)

type AuthStep uint8

const (
	StepWelcome AuthStep = iota
	StepQR
	StepPhone
	StepCode
	StepPassword
	StepSignUp
	StepConnecting
)

type AuthState struct {
	Step            AuthStep
	Phone           string
	Error           string
	PasswordAfterQR bool
	CodeType        string
	CodeLength      int
	EmailPattern    string
	ResendIn        int
}

type QRToken struct {
	Image   image.Image
	Expires time.Time
	URL     string
}

type Handler interface {
	OnAuth(AuthState)
	OnQRToken(QRToken)
	OnReady(self *model.Peer)
	OnLoggedOut()
	OnPeers(peers []*model.Peer)
	OnContacts(peers []*model.Peer)
	OnContact(peer model.PeerKey, contact bool)
	OnContactFailed(err error)
	OnContactNote(peer model.PeerKey, note string)
	OnPeerBlocked(peer model.PeerKey, blocked bool)
	OnUsername(username string)
	OnPeerInfo(peer model.PeerKey, title, about string)
	OnLinkResolved(peer *model.Peer, messageID int)
	OnThemes(themes []model.CloudTheme)
	OnTopics(peer model.PeerKey, topics []*model.Topic)
	OnTopicsFailed(peer model.PeerKey)
	OnTopicCreated(peer model.PeerKey, topic *model.Topic)
	OnMembers(peer model.PeerKey, members []*model.Peer, count int, canManage bool)
	OnMemberRemoved(peer, member model.PeerKey)
	OnMemberPromoted(peer, member model.PeerKey, rights model.AdminRights, rank string)
	OnMemberDemoted(peer, member model.PeerKey)
	OnJoinRequests(peer model.PeerKey, requests []model.JoinRequest, count int)
	OnJoinRequestResolved(peer, user model.PeerKey, approved bool)
	OnDialogs(dialogs []*model.Dialog, peers []*model.Peer)
	OnFolders(folders []model.Folder)
	OnFolderDialogs(folderID int, dialogs []*model.Dialog, peers []*model.Peer)
	OnFolderDeleted(folderID int)
	OnFolderRenamed(folderID int, title, emoticon string)
	OnFoldersOrder(ids []int)
	OnFolderColor(folderID int, color int)
	OnHistory(peer model.PeerKey, topicID int, messages []*model.Message, done bool, older bool)
	OnHistoryFailed(peer model.PeerKey, topicID int, older bool)
	OnHistoryAt(peer model.PeerKey, topicID int, messages []*model.Message, targetID int)
	OnSearchResults(query string, opts model.SearchOptions, messages []*model.Message, done bool, more bool)
	OnSearchFailed(query string, opts model.SearchOptions, err error, more bool)
	OnChatSearchResults(peer model.PeerKey, query string, opts model.SearchOptions, messages []*model.Message, done bool, more bool)
	OnChatSearchFailed(peer model.PeerKey, query string, opts model.SearchOptions, err error, more bool)
	OnNewMessage(msg *model.Message)
	OnEditMessage(msg *model.Message)
	OnDeleteMessages(peer model.PeerKey, ids []int)
	OnReadInbox(peer model.PeerKey, maxID, stillUnread int)
	OnReadOutbox(peer model.PeerKey, maxID int)
	OnTyping(peer, from model.PeerKey, until time.Time, name string)
	OnUserStatus(peer model.PeerKey, online bool, seen time.Time)
	OnDialogPinned(peer model.PeerKey, pinned bool)
	OnNotifySettings(peer model.PeerKey, settings model.NotifySettings)
	OnArchived(peer model.PeerKey, archived bool)
	OnPinnedMessages(peer model.PeerKey, ids []int, pinned bool)
	OnPollUpdate(peer model.PeerKey, msgID int, poll *model.Poll)
	OnPaidMediaUnlocked(peer model.PeerKey, msgID int, items []model.Media)
	OnChatDeleted(peer model.PeerKey)
	OnMessageID(randomID int64, id int)
	OnMessageReactions(peer model.PeerKey, msgID int, reactions []model.MessageReaction)
	OnSendFailed(randomID int64, err error)
	OnForwarded(peer model.PeerKey)
	OnScheduled(peer model.PeerKey)
	OnScheduledMessages(peer model.PeerKey, messages []*model.Message)
	OnScheduledRemoved(peer model.PeerKey, ids []int)
	OnError(err error)
	OnConnectionCheck(latency time.Duration, err error)
	OnIncomingCall(peer *model.Peer, video bool)
	OnCallState(peer *model.Peer, state model.CallState, err error)
}

type authCmdKind uint8

const (
	cmdStartQR authCmdKind = iota
	cmdUsePhone
	cmdSendCode
	cmdSubmitCode
	cmdSubmitPassword
	cmdSignUp
	cmdResendCode
)

type authCommand struct {
	kind     authCmdKind
	phone    string
	code     string
	password string
	first    string
	last     string
}

type qrEventKind uint8

const (
	qrTokenEvent qrEventKind = iota
	qrResultEvent
)

type qrEvent struct {
	kind  qrEventKind
	token QRToken
	auth  *tg.AuthAuthorization
	err   error
}

var errLoggedOut = errString("logged out")

type errString string

func (e errString) Error() string { return string(e) }
