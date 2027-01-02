package appui

import (
	"context"
	"image"
	"io"
	"time"

	"github.com/alimy/graem/internal/model"
)

type Screen uint8

const (
	ScreenAuth Screen = iota
	ScreenMain
)

type Service interface {
	StartQR()
	UsePhone()
	SendCode(phone string)
	ResendCode()
	SubmitCode(code string)
	SubmitPassword(password string)
	SubmitSignUp(first, last string)
	Logout()

	LoadDialogs()
	LoadFolderDialogs(folderID int)
	DeleteFolder(folderID int)
	RenameFolder(folderID int, title, emoticon string)
	UpdateFolderRules(folderID int, rules model.FolderFilters)
	CreateFolder(title, emoticon string, peers []*model.Peer, filters model.FolderFilters)
	ReorderFolders(ids []int)
	SetFolderColor(folderID, color int)
	ExportFolderInvite(folderID int, peers []*model.Peer, title string) (string, error)
	LoadFolderInvites(folderID int) ([]model.FolderLink, error)
	DeleteFolderInvite(folderID int, slug string) error
	CheckFolderInvite(slug string) (*model.FolderInvite, []*model.Peer, error)
	JoinFolderInvite(slug string, peers []*model.Peer) error
	LoadHistory(peer *model.Peer, topicID, offsetID, limit int)
	LoadHistoryAt(peer *model.Peer, topicID, targetID int)
	RefreshMessages(peer *model.Peer, ids []int)
	LoadThemes()
	LoadTopics(peer *model.Peer)
	CreateTopic(peer *model.Peer, title string, iconColor int)
	RenameTopic(peer *model.Peer, topicID int, title string) error
	SetTopicClosed(peer *model.Peer, topicID int, closed bool) error
	SetTopicPinned(peer *model.Peer, topicID int, pinned bool) error
	SearchMessages(query string, opts model.SearchOptions)
	SearchMessagesMore(query string, opts model.SearchOptions)
	LoadSharedMedia(peer *model.Peer, filter model.SearchFilter, offsetID int) ([]*model.Message, bool, error)
	SearchChat(peer *model.Peer, query string, opts model.SearchOptions)
	SearchChatMore(peer *model.Peer, query string, opts model.SearchOptions)
	SendText(peer *model.Peer, text string, replyTo, topicID int) int64
	SendTextSilent(peer *model.Peer, text string, replyTo, topicID int) int64
	SendTextStyled(peer *model.Peer, text string, entities []model.Entity, replyTo, topicID int, silent bool, effect int64) int64
	SendAudio(peer *model.Peer, path, caption string, replyTo, topicID int)
	LoadAvailableEffects() ([]model.MessageEffect, error)
	TransferChatOwner(peer, member *model.Peer, password string) error
	LoadChannelStats(peer *model.Peer) (*model.ChannelStats, []*model.Peer, error)
	QRCodeImage(text string) (image.Image, error)
	LoadChannelBoosts(peer *model.Peer) (*model.ChannelBoosts, error)
	LoadSponsoredMessages(peer *model.Peer) (*model.SponsoredMessages, error)
	ViewSponsoredMessage(randomID []byte)
	ClickSponsoredMessage(randomID []byte)
	ReportSponsoredMessage(randomID, option []byte) (*model.SponsoredReportResult, error)
	LoadCommonChats(peer *model.Peer) ([]*model.Peer, error)
	LoadSimilarChannels(peer *model.Peer) ([]*model.Peer, error)
	LoadStoryViews(peer *model.Peer, storyID int) (*model.StoryViews, []*model.Peer, error)
	ExportStoryLink(peer *model.Peer, storyID int) (string, error)
	ReportStory(peer *model.Peer, storyID int, reason string) error
	SetPeerStoriesHidden(peer *model.Peer, hidden bool) error
	LoadRestrictedMembers(peer *model.Peer) ([]*model.Peer, error)
	LoadComments(peer *model.Peer, msgID int) (*model.Comments, []*model.Peer, error)
	SetCloseFriends(ids []int64) error
	LoadWebAuthorizations() ([]model.WebAuthorization, error)
	TerminateWebAuthorization(hash int64) error
	TerminateOtherWebAuthorizations() error
	LoadPinnedMessages(peer *model.Peer) ([]*model.Message, []*model.Peer, error)
	UnpinAllMessages(peer *model.Peer) error
	TranscribeVoice(peer *model.Peer, msgID int) (string, error)
	ComposeWithAI(text string, proofread, emojify bool, translateTo string) (string, error)
	LoadAIComposeTones() ([]model.AIComposeTone, error)
	ComposeWithAITone(text string, tone model.AIComposeTone) (string, error)
	ComposeWithAIStyle(text string, style model.AIComposeStyle) (string, error)
	SetAIChatStyle(peer *model.Peer, style *model.AIComposeStyle) error
	CreateAIComposeTone(title, prompt string) (model.AIComposeTone, error)
	DeleteAIComposeTone(tone model.AIComposeTone) error
	SummarizeMessage(peer *model.Peer, msgID int) (string, error)
	InstallStickerPack(shortName string) error
	UnbanMember(peer, member *model.Peer) error
	RestrictMember(peer, member *model.Peer, until time.Time) error
	InviteMemberByUsername(peer *model.Peer, username string) error
	InviteMembers(peer *model.Peer, members []*model.Peer) error
	SendTextScheduled(peer *model.Peer, text string, when time.Time, replyTo, topicID, repeat int) int64
	ReplaceScheduledMedia(peer *model.Peer, id int, path, caption string, when time.Time, repeat int)
	EditScheduled(peer *model.Peer, id int, text string, when time.Time, repeat int)
	TranslateMessage(peer *model.Peer, msgID int, toLang string) (string, error)
	LoadPrivacy() ([]model.PrivacySetting, error)
	LoadContentSettings() (model.ContentSettings, error)
	SetContentSettings(sensitiveEnabled bool) error
	SetPrivacy(key, value string, allow, disallow []model.PrivacyUser) error
	LoadAuthorizations() ([]model.Authorization, error)
	TerminateAuthorization(hash int64) error
	TerminateOtherAuthorizations() error
	LoadTwoStepState() (model.TwoStepState, error)
	UpdateTwoStepPassword(current, next, hint string) error
	DeletePasskey(id string) error
	LoadPeerPreview(peer *model.Peer) (*model.PeerPreview, error)
	LoadStory(peer *model.Peer, storyID int) (*model.Message, error)
	LoadPeerStories(peer *model.Peer) ([]*model.Message, error)
	LoadStoriesArchive(peer *model.Peer, offsetID, limit int) ([]*model.Message, bool, error)
	LoadStars() (model.StarsState, error)
	PressBotButton(peer *model.Peer, msgID int, data []byte) (string, string, error)
	LoadBusinessLinks() ([]model.BusinessLink, error)
	CreateBusinessLink(message, title string) (model.BusinessLink, error)
	DeleteBusinessLink(link string) error
	LoadDefaultHistoryTTL() (int, error)
	SetDefaultHistoryTTL(period int) error
	LoadGroupSettings(peer *model.Peer) (model.GroupPermissions, int, error)
	SaveGroupPermissions(peer *model.Peer, perms model.GroupPermissions) error
	SetSlowMode(peer *model.Peer, seconds int) error
	LoadAdminLog(peer *model.Peer, query string) ([]model.AdminLogEvent, []*model.Peer, error)
	DeleteStories(peer *model.Peer, ids []int) error
	SendStory(peer *model.Peer, path, caption string, pinned bool, privacy string, selected []*model.Peer, areas []model.StoryArea) error
	SendStoryReaction(peer *model.Peer, storyID int, emoji string) error
	ReadStory(peer *model.Peer, storyID int) error
	ToggleStoryPinned(peer *model.Peer, storyID int, pinned bool) error
	PayMessage(peer *model.Peer, msgID int) error
	StartCall(peer *model.Peer)
	AcceptCall()
	RejectCall()
	EndCall()
	SetCallRating(peer *model.Peer, rating int, comment string) error
	JoinPeer(peer *model.Peer) error
	CheckInvite(hash string) (*model.PeerPreview, error)
	JoinInvite(hash string) (*model.Peer, error)
	ExportInviteLink(peer *model.Peer) (string, error)
	LoadInviteLinks(peer *model.Peer, allAdmins bool) ([]model.ExportedInvite, error)
	CreateInviteLink(peer *model.Peer, title string, usageLimit int, expireDate time.Time, requestNeeded bool) (model.ExportedInvite, error)
	EditInviteLink(peer *model.Peer, link, title string, usageLimit int, revoke bool) (model.ExportedInvite, error)
	DeleteInviteLink(peer *model.Peer, link string) error
	LoadScheduled(peer *model.Peer)
	DeleteScheduled(peer *model.Peer, ids []int)
	SendScheduledNow(peer *model.Peer, ids []int)
	SendFile(peer *model.Peer, path, caption string, replyTo, topicID int, spoiler bool)
	SendLocation(peer *model.Peer, lat, lon float64, title, address, caption string, replyTo, topicID int)
	SendContact(peer, contact *model.Peer, caption string, replyTo, topicID int)
	CreatePoll(peer *model.Peer, draft model.PollDraft, replyTo, topicID int)
	ClosePoll(peer *model.Peer, msgID int, poll *model.Poll)
	CreateTodo(peer *model.Peer, draft model.TodoDraft, replyTo, topicID int)
	ToggleTodo(peer *model.Peer, msgID int, ids []int, done bool)
	EditMessage(peer *model.Peer, id int, text string)
	BlockPeer(peer *model.Peer, blocked bool)
	ReportPeer(peer *model.Peer) error
	LoadBlockedPeers()
	UpdateProfile(first, last, bio string)
	CheckUsername(username string) (bool, error)
	UpdateUsername(username string)
	UploadProfilePhoto(path string)
	EditPeerInfo(peer *model.Peer, title, about string)
	UploadPeerPhoto(peer *model.Peer, path string)
	ResolveUsername(username string, messageID int)
	LoadMembers(peer *model.Peer)
	RemoveMember(peer, member *model.Peer)
	PromoteMember(peer, member *model.Peer, rights model.AdminRights, rank string)
	DemoteMember(peer, member *model.Peer)
	LoadJoinRequests(peer *model.Peer)
	ResolveJoinRequest(peer, user *model.Peer, approve bool)
	AddContact(phone, first, last string)
	SaveContact(peer *model.Peer, phone, first, last, note string)
	DeleteContact(peer *model.Peer)
	ForwardMessages(to, from *model.Peer, ids []int, opts model.ForwardOptions)
	DeleteMessages(peer *model.Peer, ids []int)
	PinMessage(peer *model.Peer, id int, unpin bool)
	VotePoll(peer *model.Peer, msgID int, options [][]byte)
	LoadPollVotes(peer *model.Peer, msgID int, option []byte) ([]model.PollVoter, error)
	LoadAvailableReactions() ([]string, error)
	SendReaction(peer *model.Peer, msgID int, emoji string, documentID int64)
	LoadCustomEmoji(ids []int64) ([]model.Sticker, error)
	LoadReactionList(peer *model.Peer, msgID int) ([]model.ReactionUser, error)
	ReadHistory(peer *model.Peer, maxID int)
	ReadReactions(peer *model.Peer, topicID int)
	MarkDialogUnread(peer *model.Peer, unread bool)
	SetTyping(peer *model.Peer, topicID int)
	SetNotifySettings(peer *model.Peer, settings model.NotifySettings)
	LoadNotifyDefaults() (model.NotifyDefaults, error)
	SetNotifyDefault(kind string, settings model.NotifySettings)
	LoadReactionsNotifySettings() (model.ReactionNotifySettings, error)
	SetReactionsNotifySettings(settings model.ReactionNotifySettings)
	PinDialog(peer *model.Peer, pinned bool)
	SetArchived(peer *model.Peer, archived bool)
	DeleteChat(peer *model.Peer, clear bool)
	ClearHistory(peer *model.Peer)
	GetFullPeer(peer *model.Peer)

	Download(ctx context.Context, loc model.MediaLocation) ([]byte, error)
	StreamMedia(ctx context.Context, loc model.MediaLocation, offset int64, w io.Writer) error
	DownloadWithProgress(ctx context.Context, loc model.MediaLocation, progress func(done, total int64)) ([]byte, error)
	ExportHistory(peer *model.Peer, since time.Time) ([]*model.Message, []*model.Peer, error)
	InlineQuery(peer *model.Peer, username, query string) (*model.InlineResults, error)
	InlineQueryPage(peer *model.Peer, username, query, offset string) (*model.InlineResults, error)
	SendInlineResult(peer *model.Peer, queryID int64, resultID string, replyTo, topicID int) int64
	LoadStickerSets() ([]model.StickerSet, error)
	LoadStickerSet(set model.StickerSet) ([]model.Sticker, error)
	SearchStickers(query string) ([]model.Sticker, error)
	SearchStickersPage(query string, offset int) ([]model.Sticker, int, error)
	LoadSavedGifs() ([]model.Sticker, error)
	SendSticker(peer *model.Peer, sticker model.Sticker, replyTo, topicID int) int64
	SendGif(peer *model.Peer, gif model.Sticker, replyTo, topicID int) int64
	RemoveSavedGif(gif model.Sticker) error
	UninstallStickerSet(set model.StickerSet) error
	ReorderStickerSets(ids []int64) error
	AvatarLocation(peer *model.Peer) (model.MediaLocation, bool)
	Accounts() []model.Account
	SwitchAccount(id int64) error
	AddAccount() error
	SessionLocked() bool
	SessionPasscodeEnabled() bool
	UnlockSession(passcode string) error
	SetSessionPasscode(current, next string) error
	TestConnection()
	SetProxyMode(mode string)
	SetManualProxy(scheme, host string, port int, username, password string) error
	SetPACProxy(source string) error
	SetMTProxy(host string, port int, secret string) error
	ProxyStatus() (mode, detail string, detected bool)
	DetectSystemProxy() (detail string, detected bool)
	IsReady() bool
	Self() *model.Peer
}

type Store interface {
	PersistPeers(peers []*model.Peer)
	PersistContacts(peers []*model.Peer, replace bool)
	PersistFolders(folders []model.Folder)
	PersistNote(peer model.PeerKey, note string)
	PersistTopics(peer model.PeerKey, topics []model.Topic)
	CachedTopics(peer model.PeerKey) ([]model.Topic, bool)
	PersistDialogs(dialogs []*model.Dialog)
	PersistDialog(dialog *model.Dialog)
	PersistDraft(peer model.PeerKey, text string, entities []model.Entity, replyTo int)
	PersistMessages(peer model.PeerKey, messages []*model.Message)
	PersistDeleteMessages(peer model.PeerKey, ids []int)
	PersistClearHistory(peer model.PeerKey)
	PersistDeleteChat(peer model.PeerKey)
	CachedMessages(peer model.PeerKey, limit int) ([]*model.Message, bool)
	PersistStickerSets(sets []model.StickerSet)
	PersistStickerSet(set model.StickerSet, stickers []model.Sticker)
	CachedStickerSets() ([]model.StickerSet, bool)
	CachedStickerSet(setID int64) ([]model.Sticker, bool)
	PersistCustomEmoji(docs []model.Sticker)
	CachedCustomEmoji(ids []int64) ([]model.Sticker, bool)
	DatabaseSize() int64
	CompactDatabase() error
}

type NotifyOptions struct {
	SoundOff     bool
	ShowPreviews bool
}

type WindowHandle interface {
	Close()
	Focus()
}

type WebWindowSpec struct {
	Title    string
	URL      string
	Width    int
	Height   int
	OnClosed func()
}

type WindowSpec struct {
	Title    string
	Width    int
	Height   int
	Modal    bool
	OnClosed func()
}

type Hooks struct {
	Notify        func(peer *model.Peer, text string, opts NotifyOptions)
	OpenURL       func(string)
	CallRing      func(on bool, volume float64)
	OpenWindow    func(opts WindowSpec, view func()) WindowHandle
	OpenWebWindow func(opts WebWindowSpec) WindowHandle
	SaveFile      func(title, name string) (string, error)
	ResizeMain    func(deltaWidth int)
	Badge         func(unread int)
	ReloadConfig  func() error
	SaveConfig    func() error
	IsActive      func() bool
	Heartbeat     func()
	Store         Store
}
