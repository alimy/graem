package appui

import (
	"context"
	"image"
	"io"
	"sync/atomic"
	"time"

	"github.com/alimy/graem/internal/config"
	"github.com/alimy/graem/internal/maps"
	"github.com/alimy/graem/internal/media"
	"github.com/alimy/graem/internal/model"
	graemtg "github.com/alimy/graem/internal/tg"
	"github.com/egoist/mygo/audio"
	"github.com/egoist/mygo/ui"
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
	LoadHistory(peer *model.Peer, topicID, offsetID, limit int)
	LoadHistoryAt(peer *model.Peer, topicID, targetID int)
	RefreshMessages(peer *model.Peer, ids []int)
	LoadThemes()
	LoadTopics(peer *model.Peer)
	CreateTopic(peer *model.Peer, title string)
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
	SendFile(peer *model.Peer, path, caption string, replyTo, topicID int)
	SendLocation(peer *model.Peer, lat, lon float64, title, address, caption string, replyTo, topicID int)
	SendContact(peer, contact *model.Peer, caption string, replyTo, topicID int)
	CreatePoll(peer *model.Peer, draft model.PollDraft, replyTo, topicID int)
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

type App struct {
	cfg     *config.Config
	paths   config.Paths
	service Service
	hooks   Hooks

	reg   *model.Registry
	media *media.Store
	ctx   *ui.Context
	bar   ui.Reader[ui.TitleBar]

	screen         *ui.Signal[Screen]
	configured     *ui.Signal[bool]
	starting       *ui.Signal[bool]
	auth           *ui.Signal[graemtg.AuthState]
	qrImage        *ui.Signal[*ui.Bitmap]
	qrExpires      *ui.Signal[time.Time]
	qrError        *ui.Signal[string]
	codeResendLeft *ui.Signal[int]

	accounts        *ui.Signal[[]model.Account]
	locked          *ui.Signal[bool]
	lockPass        *ui.Signal[string]
	lockErr         *ui.Signal[string]
	lockBusy        *ui.Signal[bool]
	passcodeOpen    *ui.Signal[bool]
	passcodeCurrent *ui.Signal[string]
	passcodeNew     *ui.Signal[string]
	passcodeConfirm *ui.Signal[string]
	passcodeErr     *ui.Signal[string]
	passcodeEnabled *ui.Signal[bool]
	passcodeBusy    *ui.Signal[bool]
	autoLock        *ui.Signal[int]
	autoLockIdle    time.Time

	selected                  *ui.Signal[string]
	archive                   *ui.Signal[bool]
	folders                   *ui.Signal[[]model.Folder]
	folderDragging            *ui.Signal[int]
	folderDropTarget          *ui.Signal[int]
	customFolder              *ui.Signal[int]
	customDialogs             *ui.Signal[map[int][]*model.Dialog]
	folderLoading             *ui.Signal[int]
	query                     *ui.Signal[string]
	draft                     *ui.Signal[string]
	replyTo                   *ui.Signal[*model.Message]
	editing                   *ui.Signal[*model.Message]
	infoOpen                  *ui.Signal[bool]
	infoDialogOpen            *ui.Signal[bool]
	infoAddedWidth            int
	topics                    *ui.Signal[[]model.Topic]
	topicsLoading             *ui.Signal[bool]
	activeTopic               *ui.Signal[int]
	topicCreateOpen           *ui.Signal[bool]
	topicCreateTitle          *ui.Signal[string]
	topicCreateErr            *ui.Signal[string]
	topicCreateBusy           *ui.Signal[bool]
	settingsOpen              *ui.Signal[bool]
	settingsPage              *ui.Signal[string]
	settingsCtx               *ui.Context
	settingsWin               WindowHandle
	narrowChat                *ui.Signal[bool]
	chatBackCount             *ui.Signal[int]
	tick                      *ui.Signal[int]
	uploading                 *ui.Signal[bool]
	uploadPreviewOpen         *ui.Signal[bool]
	uploadPreviewPaths        []string
	uploadPreviewAudio        bool
	uploadPreviewPeer         model.PeerKey
	uploadPreviewReply        int
	uploadPreviewTopic        int
	uploadPreviewCap          string
	uploadPreviewCaption      *ui.Signal[string]
	uploadPreviewRev          *ui.Signal[int]
	recordOpen                *ui.Signal[bool]
	recordKind                *ui.Signal[string]
	ready                     *ui.Signal[bool]
	connected                 *ui.Signal[bool]
	emojiOpen                 *ui.Signal[bool]
	emojiCategory             *ui.Signal[int]
	recentEmojis              *ui.Signal[[]string]
	recentReactions           *ui.Signal[[]string]
	emojiTab                  *ui.Signal[string]
	stickerSets               *ui.Signal[[]model.StickerSet]
	stickerSetIndex           *ui.Signal[int]
	stickers                  *ui.Signal[[]model.Sticker]
	stickerSetsLoading        *ui.Signal[bool]
	stickerSetsFetched        bool
	stickerSetFetching        map[int64]bool
	customEmoji               map[int64]model.Sticker
	customEmojiLoading        map[int64]bool
	customEmojiFailed         map[int64]bool
	customEmojiSig            map[int64]*ui.Signal[int]
	customEmojiQueued         map[int64]bool
	customEmojiBatch          []int64
	customEmojiBatchScheduled bool
	availableReactions        []string
	availableReactionsSet     bool
	reactionOpen              *ui.Signal[bool]
	reactionUsers             *ui.Signal[[]model.ReactionUser]
	reactionLoading           *ui.Signal[bool]
	reactionErr               *ui.Signal[string]
	reactionPeer              *model.Peer
	reactionMsg               *model.Message
	translationOpen           *ui.Signal[bool]
	translationLoading        *ui.Signal[bool]
	translationText           *ui.Signal[string]
	translationErr            *ui.Signal[string]
	translationMsg            *model.Message
	stickersLoading           *ui.Signal[bool]
	stickerErr                *ui.Signal[string]
	savedGifs                 *ui.Signal[[]model.Sticker]
	savedGifsLoading          *ui.Signal[bool]
	savedGifsErr              *ui.Signal[string]
	savedGifsFetched          bool
	stickerSearch             *ui.Signal[string]
	stickerSearching          *ui.Signal[bool]
	stickerSearchErr          *ui.Signal[string]
	stickerSearchDocs         *ui.Signal[[]model.Sticker]
	stickerSearchNext         *ui.Signal[int]
	stickerSearchMoreBusy     *ui.Signal[bool]
	stickerSearchSeq          int
	stickerCache              map[int64][]model.Sticker
	attachOpen                *ui.Signal[bool]
	commandOpen               *ui.Signal[bool]
	commandIndex              *ui.Signal[int]
	emojiSuggestOpen          *ui.Signal[bool]
	emojiSuggestions          *ui.Signal[[]emojiSuggestion]
	emojiSuggestStart         int
	inlineOpen                *ui.Signal[bool]
	inlineResults             *ui.Signal[*model.InlineResults]
	pendingBotStart           string
	inlineLoading             *ui.Signal[bool]
	inlineMoreLoading         *ui.Signal[bool]
	inlineErr                 *ui.Signal[string]
	inlineSeq                 int
	inlineBot                 string
	inlineQuery               string
	attachClose               int
	emojiClose                int
	gifRev                    *ui.Signal[int]
	gifPlayers                map[string]*ui.VideoPlayer
	gifOrder                  []string
	gifLoading                map[string]bool
	gifFailed                 map[string]bool
	stickerSignals            map[string]*ui.Signal[int]
	stickerRuntimes           map[string]*stickerRuntime
	stickerOrder              []string
	stickerLoading            map[string]bool
	stickerFailed             map[string]bool
	dialogsLoading            *ui.Signal[bool]
	connectSlow               *ui.Signal[bool]
	proxyOpen                 *ui.Signal[bool]
	proxyMode                 *ui.Signal[string]
	proxyChoice               *ui.Signal[string]
	proxyScheme               *ui.Signal[string]
	proxyPACURL               *ui.Signal[string]
	proxyMTHost               *ui.Signal[string]
	proxyMTPort               *ui.Signal[string]
	proxyMTSecret             *ui.Signal[string]
	proxyHost                 *ui.Signal[string]
	proxyPort                 *ui.Signal[string]
	proxyUser                 *ui.Signal[string]
	proxyPass                 *ui.Signal[string]
	proxyFormErr              *ui.Signal[string]
	proxyImportOpen           *ui.Signal[bool]
	proxyImportText           *ui.Signal[string]
	proxyImportErr            *ui.Signal[string]
	downloadsOpen             *ui.Signal[bool]
	downloads                 *ui.Signal[[]*DownloadTask]
	exportOpen                *ui.Signal[bool]
	exportFormat              *ui.Signal[string]
	exportRange               *ui.Signal[string]
	exportFrom                *ui.Signal[string]
	exportTo                  *ui.Signal[string]
	exportMedia               *ui.Signal[bool]
	exportBusy                *ui.Signal[bool]
	exportProgress            *ui.Signal[int]
	exportStatus              *ui.Signal[string]
	exportErr                 *ui.Signal[string]
	downloadsWin              WindowHandle
	filesOpen                 *ui.Signal[bool]
	fileArchive               *ui.Signal[[]*FileArchiveEntry]
	filesWin                  WindowHandle
	downloadSeq               int
	viewerOpen                *ui.Signal[bool]
	viewerMsg                 *ui.Signal[*model.Message]
	viewerCtx                 *ui.Context
	photoWin                  WindowHandle
	viewerGen                 int
	viewerIndex               *ui.Signal[int]
	viewerCount               *ui.Signal[int]
	viewerZoom                *ui.Signal[float32]
	viewerPhotos              []*model.Message
	viewerScroll              *ui.ScrollState
	videoOpen                 *ui.Signal[bool]
	videoMsg                  *ui.Signal[*model.Message]
	videoCtx                  *ui.Context
	videoWin                  WindowHandle
	videoLoading              *ui.Signal[bool]
	videoErr                  *ui.Signal[string]
	videoPos                  *ui.Signal[float64]
	videoDuration             *ui.Signal[float64]
	callOpen                  *ui.Signal[bool]
	callPeer                  *ui.Signal[*model.Peer]
	callState                 *ui.Signal[model.CallState]
	callIncoming              *ui.Signal[bool]
	callVideo                 *ui.Signal[bool]
	callMuted                 *ui.Signal[bool]
	callSeconds               *ui.Signal[int]
	callSince                 time.Time
	callGen                   int
	callWin                   WindowHandle
	callCtx                   *ui.Context
	storyPostOpen             *ui.Signal[bool]
	storyPostPath             *ui.Signal[string]
	storyPostCaption          *ui.Signal[string]
	storyPostPinned           *ui.Signal[bool]
	storyPostPrivacy          *ui.Signal[string]
	storyPostSelected         *ui.Signal[map[model.PeerKey]bool]
	storyPostAreas            *ui.Signal[[]model.StoryArea]
	storyAreaKind             *ui.Signal[string]
	storyAreaURL              *ui.Signal[string]
	storyAreaEmoji            *ui.Signal[string]
	storyAreaTemp             *ui.Signal[string]
	storyAreaLat              *ui.Signal[string]
	storyAreaLon              *ui.Signal[string]
	storyAreaErr              *ui.Signal[string]
	storyAreaReaction         *ui.Signal[string]
	storyAreaAnchor           *ui.Signal[string]
	storyAreaAnchorX          *ui.Signal[string]
	storyPostBitmap           *ui.Signal[*ui.Bitmap]
	storyPostPreviewGen       int
	storyPostPreviewPath      string
	storyCaptionArea          *ui.TextAreaElement
	storyPrivacyOpen          *ui.Signal[bool]
	storyPrivacyQuery         *ui.Signal[string]
	storyPrivacySel           *ui.Signal[map[model.PeerKey]bool]
	stickerAddOpen            *ui.Signal[bool]
	stickerAddName            *ui.Signal[string]
	stickerAddBusy            *ui.Signal[bool]
	stickerAddErr             *ui.Signal[string]
	storyPostBusy             *ui.Signal[bool]
	storyPostErr              *ui.Signal[string]
	storyArchiveOpen          *ui.Signal[bool]
	storyArchiveItems         *ui.Signal[[]*model.Message]
	storyArchiveLoad          *ui.Signal[bool]
	storyArchiveErr           *ui.Signal[string]
	starsLoading              *ui.Signal[bool]
	starsErr                  *ui.Signal[string]
	starsState                *ui.Signal[model.StarsState]
	webWin                    WindowHandle
	businessLoading           *ui.Signal[bool]
	businessErr               *ui.Signal[string]
	businessLinks             *ui.Signal[[]model.BusinessLink]
	businessMessage           *ui.Signal[string]
	businessTitle             *ui.Signal[string]
	businessBusy              *ui.Signal[bool]
	globalTTL                 *ui.Signal[int]
	globalTTLLoading          *ui.Signal[bool]
	globalTTLErr              *ui.Signal[string]
	globalTTLLoaded           bool
	groupPermsLoading         *ui.Signal[bool]
	groupSlowMode             *ui.Signal[int]
	groupPerm                 [11]*ui.Signal[bool]
	groupSlowOrig             int
	adminLogOpen              *ui.Signal[bool]
	adminLogPeer              model.PeerKey
	adminLogItems             *ui.Signal[[]model.AdminLogEvent]
	adminLogLoading           *ui.Signal[bool]
	adminLogErr               *ui.Signal[string]
	adminLogQuery             *ui.Signal[string]
	adminLogGen               int
	adminLogFilter            *ui.Signal[string]
	audioOpen                 *ui.Signal[bool]
	audioMsg                  *ui.Signal[*model.Message]
	audioLoading              *ui.Signal[bool]
	audioErr                  *ui.Signal[string]
	audioPos                  *ui.Signal[float64]
	audioDuration             *ui.Signal[float64]
	inlineAudioKey            *ui.Signal[string]
	inlineAudioLoading        *ui.Signal[bool]
	inlineAudioPlaying        *ui.Signal[bool]
	inlineAudioErr            *ui.Signal[string]
	inlineAudioPos            *ui.Signal[float64]
	inlineAudioDur            *ui.Signal[float64]
	searchOpen                *ui.Signal[bool]
	searchScope               *ui.Signal[string]
	searchFilter              *ui.Signal[model.SearchFilter]
	searchFrom                *ui.Signal[string]
	searchDate                *ui.Signal[string]
	searchSince               *ui.Signal[time.Time]
	searchFolder              *ui.Signal[int]
	searchFromOpen            *ui.Signal[bool]
	searchFromQuery           *ui.Signal[string]
	searchFromList            *ui.Signal[[]*model.Peer]
	searchFromLoading         *ui.Signal[bool]
	searchQuery               *ui.Signal[string]
	recentSearches            *ui.Signal[[]string]
	searchResults             *ui.Signal[[]*model.Message]
	searchLoading             *ui.Signal[bool]
	searchMoreLoading         *ui.Signal[bool]
	searchError               *ui.Signal[string]
	searchDone                *ui.Signal[bool]
	forwardOpen               *ui.Signal[bool]
	forwardQuery              *ui.Signal[string]
	forwardMultiMode          *ui.Signal[bool]
	forwardMultiSel           *ui.Signal[map[model.PeerKey]bool]
	forwardDropAuthor         *ui.Signal[bool]
	forwardDropCaptions       *ui.Signal[bool]
	forwardSilent             *ui.Signal[bool]
	scheduleOpen              *ui.Signal[bool]
	scheduleText              *ui.Signal[string]
	scheduleDate              *ui.Signal[time.Time]
	scheduleRepeat            *ui.Signal[int]
	scheduleErr               *ui.Signal[string]
	scheduledOpen             *ui.Signal[bool]
	scheduledMsgs             *ui.Signal[[]*model.Message]
	scheduledLoading          *ui.Signal[bool]
	locationOpen              *ui.Signal[bool]
	locationLat               *ui.Signal[string]
	locationLon               *ui.Signal[string]
	locationName              *ui.Signal[string]
	locationAddress           *ui.Signal[string]
	locationErr               *ui.Signal[string]
	contactSendOpen           *ui.Signal[bool]
	contactSendQuery          *ui.Signal[string]
	pollOpen                  *ui.Signal[bool]
	pollVotersOpen            *ui.Signal[bool]
	pollVotersPeer            model.PeerKey
	pollVotersMsgID           int
	pollVotersList            *ui.Signal[[]model.PollVoter]
	pollVotersLoading         *ui.Signal[bool]
	pollVotersErr             *ui.Signal[string]
	pollQuestion              *ui.Signal[string]
	pollAnonymous             *ui.Signal[bool]
	pollMultiple              *ui.Signal[bool]
	pollQuiz                  *ui.Signal[bool]
	pollSolution              *ui.Signal[string]
	pollErr                   *ui.Signal[string]
	pollCount                 *ui.Signal[int]
	pollOptions               [maxPollOptions]*ui.Signal[string]
	pollCorrect               [maxPollOptions]*ui.Signal[bool]
	todoOpen                  *ui.Signal[bool]
	todoTitle                 *ui.Signal[string]
	todoOthersAppend          *ui.Signal[bool]
	todoOthersComplete        *ui.Signal[bool]
	todoErr                   *ui.Signal[string]
	todoCount                 *ui.Signal[int]
	todoItems                 [maxTodoItems]*ui.Signal[string]
	profileOpen               *ui.Signal[bool]
	profileFirst              *ui.Signal[string]
	profileLast               *ui.Signal[string]
	profileBio                *ui.Signal[string]
	profileUsername           *ui.Signal[string]
	profileErr                *ui.Signal[string]
	profileChecking           *ui.Signal[bool]
	profileGen                int
	groupEditOpen             *ui.Signal[bool]
	groupTitle                *ui.Signal[string]
	groupAbout                *ui.Signal[string]
	groupErr                  *ui.Signal[string]
	membersOpen               *ui.Signal[bool]
	members                   *ui.Signal[[]*model.Peer]
	membersCount              *ui.Signal[int]
	membersLoading            *ui.Signal[bool]
	membersQuery              *ui.Signal[string]
	membersCanManage          *ui.Signal[bool]
	membersInviteUser         *ui.Signal[string]
	membersInviteBusy         *ui.Signal[bool]
	membersInviteErr          *ui.Signal[string]
	promoteOpen               *ui.Signal[bool]
	promoteRank               *ui.Signal[string]
	promoteChange             *ui.Signal[bool]
	promoteDelete             *ui.Signal[bool]
	promoteBan                *ui.Signal[bool]
	promoteInvite             *ui.Signal[bool]
	promotePin                *ui.Signal[bool]
	promoteCall               *ui.Signal[bool]
	promotePost               *ui.Signal[bool]
	promoteEdit               *ui.Signal[bool]
	promoteAddAdmins          *ui.Signal[bool]
	promoteAnonymous          *ui.Signal[bool]
	promoteTopics             *ui.Signal[bool]
	promotePostStories        *ui.Signal[bool]
	promoteEditStories        *ui.Signal[bool]
	promoteDelStories         *ui.Signal[bool]
	promoteDirect             *ui.Signal[bool]
	promoteRanks              *ui.Signal[bool]
	promoteLinked             *ui.Signal[bool]
	promoteWelcome            *ui.Signal[bool]
	joinOpen                  *ui.Signal[bool]
	joinRequests              *ui.Signal[[]model.JoinRequest]
	joinCount                 *ui.Signal[int]
	joinLoading               *ui.Signal[bool]
	folderEditOpen            *ui.Signal[bool]
	folderEditTitle           *ui.Signal[string]
	folderEditEmoji           *ui.Signal[string]
	folderEditErr             *ui.Signal[string]
	folderEditRules           *ui.Signal[int]
	folderEditRulesValue      model.FolderFilters
	folderPeersOpen           *ui.Signal[bool]
	folderPeersQuery          *ui.Signal[string]
	folderPeersSel            *ui.Signal[map[model.PeerKey]bool]
	folderCreateOpen          *ui.Signal[bool]
	folderCreateTitle         *ui.Signal[string]
	folderCreateEmoji         *ui.Signal[string]
	folderCreateQuery         *ui.Signal[string]
	folderCreateSel           *ui.Signal[map[model.PeerKey]bool]
	folderCreateErr           *ui.Signal[string]
	folderCreateRules         *ui.Signal[int]
	folderCreateFilter        model.FolderFilters
	chatSelecting             *ui.Signal[bool]
	chatSelected              *ui.Signal[map[model.PeerKey]bool]
	contactOpen               *ui.Signal[bool]
	contactPhone              *ui.Signal[string]
	contactFirst              *ui.Signal[string]
	contactLast               *ui.Signal[string]
	contactNote               *ui.Signal[string]
	contactErr                *ui.Signal[string]
	proxyDetail               *ui.Signal[string]
	proxyDetected             *ui.Signal[bool]
	connectionChecking        *ui.Signal[bool]
	connectionFailed          *ui.Signal[bool]
	connectionResult          *ui.Signal[string]

	themeMode             *ui.Signal[string]
	chatBackground        *ui.Signal[string]
	uiScale               *ui.Signal[float64]
	messageFontScale      *ui.Signal[float64]
	messageDensity        *ui.Signal[string]
	audioSpeed            *ui.Signal[float64]
	volume                *ui.Signal[float64]
	videoSpeed            *ui.Signal[float64]
	callVolume            *ui.Signal[float64]
	callRingtone          *ui.Signal[bool]
	callNoiseSuppression  *ui.Signal[bool]
	cloudThemesOpen       *ui.Signal[bool]
	cloudThemes           *ui.Signal[[]model.CloudTheme]
	cloudThemeLoading     *ui.Signal[bool]
	chatWallpaper         *ui.Signal[*ui.Bitmap]
	localWallpaper        *ui.Signal[bool]
	wallpaperGen          int
	language              *ui.Signal[string]
	translateLang         *ui.Signal[string]
	notifications         *ui.Signal[bool]
	notificationSound     *ui.Signal[bool]
	notificationPreviews  *ui.Signal[bool]
	notifyOpen            *ui.Signal[bool]
	notifyPreviews        *ui.Signal[bool]
	notifySound           *ui.Signal[bool]
	notifyStories         *ui.Signal[bool]
	reactionNotify        *ui.Signal[model.ReactionNotifySettings]
	reactionPreviews      *ui.Signal[bool]
	reactionNotifyLoading *ui.Signal[bool]
	reactionNotifyErr     *ui.Signal[string]
	defaultNotifyOpen     *ui.Signal[bool]
	defaultNotifyData     *ui.Signal[*model.NotifyDefaults]
	defaultNotifyPreviews *ui.Signal[bool]
	defaultNotifySound    *ui.Signal[bool]
	defaultNotifyLoading  *ui.Signal[bool]
	defaultNotifyErr      *ui.Signal[string]
	sensitiveContent      *ui.Signal[bool]
	sensitiveCanChange    *ui.Signal[bool]
	sensitiveLoading      *ui.Signal[bool]
	sensitiveErr          *ui.Signal[string]
	accent                *ui.Signal[string]
	accentCustomInput     *ui.Signal[string]
	accentCustomErr       *ui.Signal[string]
	settingsQuery         *ui.Signal[string]
	autoPrivate           *ui.Signal[bool]
	autoGroups            *ui.Signal[bool]
	autoChannels          *ui.Signal[bool]
	autoPhotos            *ui.Signal[bool]
	autoVideos            *ui.Signal[bool]
	autoFiles             *ui.Signal[bool]
	autoAudio             *ui.Signal[bool]
	autoMaxMB             *ui.Signal[int]
	autoMetered           *ui.Signal[bool]
	cacheMediaBytes       *ui.Signal[int64]
	cacheMediaFiles       *ui.Signal[int]
	cacheDBBytes          *ui.Signal[int64]
	cacheScanning         *ui.Signal[bool]
	cacheStatsLoaded      bool
	privacyValues         map[string]string
	privacyAllow          map[string][]model.PrivacyUser
	privacyDisallow       map[string][]model.PrivacyUser
	privacyLoaded         bool
	privacyExceptions     privacyExceptionsState
	privacyLoading        *ui.Signal[bool]
	privacyErr            *ui.Signal[string]
	privacyRev            *ui.Signal[int]
	blockedOpen           *ui.Signal[bool]
	blockedRev            *ui.Signal[int]
	authorizations        *ui.Signal[[]model.Authorization]
	authsLoading          *ui.Signal[bool]
	authsErr              *ui.Signal[string]
	authsLoaded           bool
	twoStepOpen           *ui.Signal[bool]
	twoStepEnabled        *ui.Signal[bool]
	twoStepHint           *ui.Signal[string]
	twoStepCurrent        *ui.Signal[string]
	twoStepNew            *ui.Signal[string]
	twoStepHintInput      *ui.Signal[string]
	twoStepLoading        *ui.Signal[bool]
	twoStepRecovery       *ui.Signal[string]
	twoStepPending        *ui.Signal[string]
	twoStepPasskeys       *ui.Signal[[]model.Passkey]
	twoStepErr            *ui.Signal[string]
	twoStepStateReady     bool
	previewOpen           *ui.Signal[bool]
	previewLoading        *ui.Signal[bool]
	previewErr            *ui.Signal[string]
	preview               *ui.Signal[*model.PeerPreview]
	previewJoining        *ui.Signal[bool]
	previewTarget         *model.Peer
	previewInviteHash     string
	inviteLinkOpen        *ui.Signal[bool]
	inviteLinkLoading     *ui.Signal[bool]
	inviteLinkErr         *ui.Signal[string]
	inviteLinks           *ui.Signal[[]model.ExportedInvite]
	inviteFormOpen        *ui.Signal[bool]
	inviteEditing         *ui.Signal[string]
	inviteTitle           *ui.Signal[string]
	inviteLimit           *ui.Signal[string]
	inviteDays            *ui.Signal[string]
	inviteBusy            *ui.Signal[bool]
	inviteAllAdmins       *ui.Signal[bool]
	inviteRequest         *ui.Signal[bool]
	inviteLinkPeer        *model.Peer
	sharedOpen            *ui.Signal[bool]
	sharedFilter          *ui.Signal[model.SearchFilter]
	sharedItems           *ui.Signal[[]*model.Message]
	sharedLoading         *ui.Signal[bool]
	sharedDone            *ui.Signal[bool]
	sharedErr             *ui.Signal[string]
	sharedPeer            *model.Peer
	sharedOffset          int
	sharedGen             int
	openedKey             model.PeerKey
	cropOpen              *ui.Signal[bool]
	cropLoading           *ui.Signal[bool]
	cropBusy              *ui.Signal[bool]
	cropErr               *ui.Signal[string]
	cropBitmap            *ui.Signal[*ui.Bitmap]
	cropZoom              *ui.Signal[float64]
	cropPan               *ui.Signal[ui.Point]
	cropFilter            *ui.Signal[int]
	cropInSettings        *ui.Signal[bool]
	cropImage             image.Image
	cropGen               int
	cropRev               int
	cropPeer              model.PeerKey
	cropProfile           bool
	cropStory             bool
	cropFree              bool
	cropDone              func(string)
	metered               atomic.Bool
	autoDownloads         map[string]bool
	mapPreviewer          *maps.Previewer
	mapPreviews           map[string]*ui.Signal[*ui.Bitmap]
	mapFailures           map[string]bool
	mapRev                *ui.Signal[int]
	sendOnEnter           *ui.Signal[bool]
	reduceAnimations      *ui.Signal[bool]
	highContrast          *ui.Signal[bool]
	powerSaving           *ui.Signal[bool]
	aiComposeOpen         *ui.Signal[bool]
	aiComposeBusy         *ui.Signal[bool]
	aiComposeErr          *ui.Signal[string]
	aiComposeTones        *ui.Signal[[]model.AIComposeTone]
	aiComposeTonesLoading *ui.Signal[bool]
	aiComposeTonesErr     *ui.Signal[string]
	aiComposeUseChatStyle *ui.Signal[bool]
	aiToneCreateOpen      *ui.Signal[bool]
	aiToneCreateTitle     *ui.Signal[string]
	aiToneCreatePrompt    *ui.Signal[string]
	aiToneCreateErr       *ui.Signal[string]
	aiToneCreateBusy      *ui.Signal[bool]

	lockEl                ui.Element
	passcodeEl            ui.Element
	searchEl              ui.Element
	searchDialogEl        ui.Element
	searchFromEl          ui.Element
	searchFromPeer        model.PeerKey
	searchFromSeq         int
	forwardEl             ui.Element
	scheduleEl            ui.Element
	locationEl            ui.Element
	contactSendEl         ui.Element
	pollEl                ui.Element
	todoEl                ui.Element
	profileEl             ui.Element
	groupEl               ui.Element
	membersEl             ui.Element
	contactEl             ui.Element
	folderEditEl          ui.Element
	folderCreateEl        ui.Element
	topicCreateEl         ui.Element
	topicEditingID        int
	contactPeer           model.PeerKey
	contactEdit           bool
	groupPeer             model.PeerKey
	membersPeer           model.PeerKey
	promotePeer           model.PeerKey
	promoteMember         model.PeerKey
	promoteEditing        bool
	joinPeer              model.PeerKey
	notifyPeer            model.PeerKey
	defaultNotifyKind     string
	defaultNotifyLoaded   bool
	defaultNotifyApplying bool
	sensitiveLoaded       bool
	sensitiveCurrent      bool
	sensitiveApplying     bool
	notifyApplying        bool
	reactionNotifyLoaded  bool
	reactionApplying      bool
	folderEditID          int
	folderPeersMode       string
	forwardMsgs           []*model.Message
	forwardFrom           model.PeerKey
	schedulePeer          model.PeerKey
	scheduleReply         int
	scheduleExistingID    int
	scheduleExistingMedia model.MediaKind
	scheduleExistingName  string
	scheduleMediaPath     string
	scheduleMediaName     string
	scheduledPeer         model.PeerKey
	locationPeer          model.PeerKey
	contactSendPeer       model.PeerKey
	pollPeer              model.PeerKey
	todoPeer              model.PeerKey
	exportPeer            model.PeerKey
	savedDialog           *model.Dialog
	chatBackStack         []model.PeerKey
	chatBackPreserve      bool
	videoPlayer           *ui.VideoPlayer
	videoStream           *videoStreamServer
	videoData             []byte
	videoSync             bool
	audioPlayer           *audio.Player
	audioData             []byte
	audioQueue            []*model.Message
	audioQueueIndex       int
	audioSync             bool
	inlineAudioPlayer     *audio.Player
	inlineAudioData       []byte
	inlineAudioSync       bool
	inlineAudioGen        int
	silent                *ui.Signal[bool]
	effectID              *ui.Signal[int64]
	effectEmoji           *ui.Signal[string]
	effectsOpen           *ui.Signal[bool]
	effects               *ui.Signal[[]model.MessageEffect]
	effectsLoading        *ui.Signal[bool]
	effectsErr            *ui.Signal[string]
	transferOpen          *ui.Signal[bool]
	transferPeer          model.PeerKey
	transferTarget        model.PeerKey
	transferPassword      *ui.Signal[string]
	transferErr           *ui.Signal[string]
	transferBusy          *ui.Signal[bool]
	statsOpen             *ui.Signal[bool]
	statsData             *ui.Signal[*model.ChannelStats]
	statsLoading          *ui.Signal[bool]
	statsErr              *ui.Signal[string]
	statsPeer             model.PeerKey
	statsGen              int
	contactQROpen         *ui.Signal[bool]
	contactQRImage        *ui.Signal[*ui.Bitmap]
	contactQRPeer         model.PeerKey
	contactQRText         string
	contactQRErr          *ui.Signal[string]
	sponsored             *ui.Signal[*model.SponsoredMessage]
	sponsoredList         []model.SponsoredMessage
	sponsoredListPeer     model.PeerKey
	sponsoredHidden       map[model.PeerKey]map[string]bool
	sponsoredViewed       map[string]bool
	boostsOpen            *ui.Signal[bool]
	boostsData            *ui.Signal[*model.ChannelBoosts]
	boostsLoading         *ui.Signal[bool]
	boostsErr             *ui.Signal[string]
	boostsPeer            model.PeerKey
	boostsGen             int
	relatedOpen           *ui.Signal[bool]
	relatedPeers          *ui.Signal[[]*model.Peer]
	relatedLoading        *ui.Signal[bool]
	relatedErr            *ui.Signal[string]
	relatedTitle          string
	relatedPeer           model.PeerKey
	relatedKind           string
	relatedGen            int
	storyViewsOpen        *ui.Signal[bool]
	storyViewsData        *ui.Signal[*model.StoryViews]
	storyViewsLoading     *ui.Signal[bool]
	storyViewsErr         *ui.Signal[string]
	storyViewsPeer        model.PeerKey
	storyViewsID          int
	storyViewsGen         int
	restrictedOpen        *ui.Signal[bool]
	restrictedPeers       *ui.Signal[[]*model.Peer]
	restrictedLoading     *ui.Signal[bool]
	restrictedErr         *ui.Signal[string]
	restrictedPeer        model.PeerKey
	commentsOpen          *ui.Signal[bool]
	commentsPost          *ui.Signal[*model.Message]
	commentsData          *ui.Signal[*model.Comments]
	commentsLoading       *ui.Signal[bool]
	commentsErr           *ui.Signal[string]
	commentsDraft         *ui.Signal[string]
	commentsPeer          model.PeerKey
	commentsMsgID         int
	commentsGen           int
	closeFriendsOpen      *ui.Signal[bool]
	closeFriendsQuery     *ui.Signal[string]
	closeFriendsSel       *ui.Signal[map[model.PeerKey]bool]
	closeFriendsBusy      *ui.Signal[bool]
	closeFriendsErr       *ui.Signal[string]
	websites              *ui.Signal[[]model.WebAuthorization]
	websitesLoading       *ui.Signal[bool]
	websitesErr           *ui.Signal[string]
	websitesLoaded        bool
	pinnedListOpen        *ui.Signal[bool]
	pinnedListItems       *ui.Signal[[]*model.Message]
	pinnedListLoading     *ui.Signal[bool]
	pinnedListErr         *ui.Signal[string]
	pinnedListPeer        model.PeerKey
	pinnedListGen         int
	composer              ui.Element
	composerArea          *ui.TextAreaElement
	msgList               *ui.ListElement[model.ChatRow, string]

	searchSeq      int
	searchPeer     model.PeerKey
	jumpID         int
	jumpPeer       model.PeerKey
	jumpContext    *ui.Signal[model.PeerKey]
	highlightPeer  *ui.Signal[model.PeerKey]
	highlightQuery *ui.Signal[string]
	stickyDate     *ui.Signal[string]
	drafts         map[model.PeerKey]string
	topicByPeer    map[model.PeerKey]int
	msgPeer        map[int]model.PeerKey
	pollSelected   map[string]map[string]bool
	authForm       *authForm
}
