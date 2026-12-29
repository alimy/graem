package appui

import (
	"context"
	"errors"
	"fmt"
	"image"
	"io"
	"path/filepath"
	"sort"
	"strings"
	"sync/atomic"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/audio"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	xdraw "golang.org/x/image/draw"

	"github.com/alimy/graem/internal/config"
	"github.com/alimy/graem/internal/i18n"
	"github.com/alimy/graem/internal/maps"
	"github.com/alimy/graem/internal/media"
	"github.com/alimy/graem/internal/model"
	graemtg "github.com/alimy/graem/internal/tg"
	"github.com/alimy/graem/internal/theme"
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
	CreateFolder(title, emoticon string, peers []*model.Peer)
	ReorderFolders(ids []int)
	SetFolderColor(folderID, color int)
	LoadHistory(peer *model.Peer, topicID, offsetID, limit int)
	LoadHistoryAt(peer *model.Peer, topicID, targetID int)
	RefreshMessages(peer *model.Peer, ids []int)
	LoadThemes()
	LoadTopics(peer *model.Peer)
	CreateTopic(peer *model.Peer, title string)
	SearchMessages(query string, opts model.SearchOptions)
	SearchMessagesMore(query string, opts model.SearchOptions)
	LoadSharedMedia(peer *model.Peer, filter model.SearchFilter, offsetID int) ([]*model.Message, bool, error)
	SearchChat(peer *model.Peer, query string, opts model.SearchOptions)
	SearchChatMore(peer *model.Peer, query string, opts model.SearchOptions)
	SendText(peer *model.Peer, text string, replyTo, topicID int) int64
	SendTextScheduled(peer *model.Peer, text string, when time.Time, replyTo, topicID, repeat int) int64
	ReplaceScheduledMedia(peer *model.Peer, id int, path, caption string, when time.Time, repeat int)
	EditScheduled(peer *model.Peer, id int, text string, when time.Time, repeat int)
	TranslateMessage(peer *model.Peer, msgID int, toLang string) (string, error)
	LoadPrivacy() ([]model.PrivacySetting, error)
	SetPrivacy(key, value string, allow, disallow []model.PrivacyUser) error
	LoadAuthorizations() ([]model.Authorization, error)
	TerminateAuthorization(hash int64) error
	TerminateOtherAuthorizations() error
	LoadTwoStepState() (model.TwoStepState, error)
	UpdateTwoStepPassword(current, next, hint string) error
	LoadPeerPreview(peer *model.Peer) (*model.PeerPreview, error)
	LoadStory(peer *model.Peer, storyID int) (*model.Message, error)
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
	ForwardMessages(to, from *model.Peer, ids []int)
	DeleteMessages(peer *model.Peer, ids []int)
	PinMessage(peer *model.Peer, id int, unpin bool)
	VotePoll(peer *model.Peer, msgID int, options [][]byte)
	SendReaction(peer *model.Peer, msgID int, emoji string, documentID int64)
	LoadCustomEmoji(ids []int64) ([]model.Sticker, error)
	LoadReactionList(peer *model.Peer, msgID int) ([]model.ReactionUser, error)
	ReadHistory(peer *model.Peer, maxID int)
	ReadReactions(peer *model.Peer, topicID int)
	MarkDialogUnread(peer *model.Peer, unread bool)
	SetTyping(peer *model.Peer, topicID int)
	SetNotifySettings(peer *model.Peer, settings model.NotifySettings)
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
	SendInlineResult(peer *model.Peer, queryID int64, resultID string, replyTo, topicID int) int64
	LoadStickerSets() ([]model.StickerSet, error)
	LoadStickerSet(set model.StickerSet) ([]model.Sticker, error)
	SearchStickers(query string) ([]model.Sticker, error)
	LoadSavedGifs() ([]model.Sticker, error)
	SendSticker(peer *model.Peer, sticker model.Sticker, replyTo, topicID int) int64
	SendGif(peer *model.Peer, gif model.Sticker, replyTo, topicID int) int64
	RemoveSavedGif(gif model.Sticker) error
	UninstallStickerSet(set model.StickerSet) error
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

type WindowSpec struct {
	Title    string
	Width    int
	Height   int
	Modal    bool
	OnClosed func()
}

type Hooks struct {
	Notify       func(peer *model.Peer, text string, opts NotifyOptions)
	OpenWindow   func(opts WindowSpec, view func()) WindowHandle
	SaveFile     func(title, name string) (string, error)
	ResizeMain   func(deltaWidth int)
	Badge        func(unread int)
	ReloadConfig func() error
	SaveConfig   func() error
	IsActive     func() bool
	Heartbeat    func()
	Store        Store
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
	passcodeOpen    *ui.Signal[bool]
	passcodeCurrent *ui.Signal[string]
	passcodeNew     *ui.Signal[string]
	passcodeConfirm *ui.Signal[string]
	passcodeErr     *ui.Signal[string]
	passcodeEnabled *ui.Signal[bool]

	selected           *ui.Signal[string]
	archive            *ui.Signal[bool]
	folders            *ui.Signal[[]model.Folder]
	folderDragging     *ui.Signal[int]
	folderDropTarget   *ui.Signal[int]
	customFolder       *ui.Signal[int]
	customDialogs      *ui.Signal[map[int][]*model.Dialog]
	folderLoading      *ui.Signal[int]
	query              *ui.Signal[string]
	draft              *ui.Signal[string]
	replyTo            *ui.Signal[*model.Message]
	editing            *ui.Signal[*model.Message]
	infoOpen           *ui.Signal[bool]
	infoDialogOpen     *ui.Signal[bool]
	infoAddedWidth     int
	topics             *ui.Signal[[]model.Topic]
	topicsLoading      *ui.Signal[bool]
	activeTopic        *ui.Signal[int]
	topicCreateOpen    *ui.Signal[bool]
	topicCreateTitle   *ui.Signal[string]
	topicCreateErr     *ui.Signal[string]
	settingsOpen       *ui.Signal[bool]
	settingsPage       *ui.Signal[string]
	settingsCtx        *ui.Context
	settingsWin        WindowHandle
	narrowChat         *ui.Signal[bool]
	tick               *ui.Signal[int]
	uploading          *ui.Signal[bool]
	ready              *ui.Signal[bool]
	connected          *ui.Signal[bool]
	emojiOpen          *ui.Signal[bool]
	emojiCategory      *ui.Signal[int]
	emojiTab           *ui.Signal[string]
	stickerSets        *ui.Signal[[]model.StickerSet]
	stickerSetIndex    *ui.Signal[int]
	stickers           *ui.Signal[[]model.Sticker]
	stickerSetsLoading *ui.Signal[bool]
	stickerSetsFetched bool
	stickerSetFetching map[int64]bool
	customEmoji        map[int64]model.Sticker
	customEmojiLoading map[int64]bool
	customEmojiFailed  map[int64]bool
	customEmojiRev     *ui.Signal[int]
	reactionOpen       *ui.Signal[bool]
	reactionUsers      *ui.Signal[[]model.ReactionUser]
	reactionLoading    *ui.Signal[bool]
	reactionErr        *ui.Signal[string]
	reactionPeer       *model.Peer
	reactionMsg        *model.Message
	translationOpen    *ui.Signal[bool]
	translationLoading *ui.Signal[bool]
	translationText    *ui.Signal[string]
	translationErr     *ui.Signal[string]
	translationMsg     *model.Message
	stickersLoading    *ui.Signal[bool]
	stickerErr         *ui.Signal[string]
	savedGifs          *ui.Signal[[]model.Sticker]
	savedGifsLoading   *ui.Signal[bool]
	savedGifsErr       *ui.Signal[string]
	savedGifsFetched   bool
	stickerSearch      *ui.Signal[string]
	stickerSearching   *ui.Signal[bool]
	stickerSearchErr   *ui.Signal[string]
	stickerSearchDocs  *ui.Signal[[]model.Sticker]
	stickerSearchSeq   int
	stickerCache       map[int64][]model.Sticker
	attachOpen         *ui.Signal[bool]
	inlineOpen         *ui.Signal[bool]
	inlineResults      *ui.Signal[*model.InlineResults]
	inlineLoading      *ui.Signal[bool]
	inlineErr          *ui.Signal[string]
	inlineSeq          int
	inlineBot          string
	inlineQuery        string
	attachClose        int
	emojiClose         int
	gifRev             *ui.Signal[int]
	gifPlayers         map[string]*ui.VideoPlayer
	gifOrder           []string
	gifLoading         map[string]bool
	gifFailed          map[string]bool
	stickerSignals     map[string]*ui.Signal[int]
	stickerRuntimes    map[string]*stickerRuntime
	stickerOrder       []string
	stickerLoading     map[string]bool
	stickerFailed      map[string]bool
	dialogsLoading     *ui.Signal[bool]
	connectSlow        *ui.Signal[bool]
	proxyOpen          *ui.Signal[bool]
	proxyMode          *ui.Signal[string]
	proxyChoice        *ui.Signal[string]
	proxyScheme        *ui.Signal[string]
	proxyPACURL        *ui.Signal[string]
	proxyMTHost        *ui.Signal[string]
	proxyMTPort        *ui.Signal[string]
	proxyMTSecret      *ui.Signal[string]
	proxyHost          *ui.Signal[string]
	proxyPort          *ui.Signal[string]
	proxyUser          *ui.Signal[string]
	proxyPass          *ui.Signal[string]
	proxyFormErr       *ui.Signal[string]
	proxyImportOpen    *ui.Signal[bool]
	proxyImportText    *ui.Signal[string]
	proxyImportErr     *ui.Signal[string]
	downloadsOpen      *ui.Signal[bool]
	downloads          *ui.Signal[[]*DownloadTask]
	exportOpen         *ui.Signal[bool]
	exportFormat       *ui.Signal[string]
	exportRange        *ui.Signal[string]
	exportMedia        *ui.Signal[bool]
	exportBusy         *ui.Signal[bool]
	exportProgress     *ui.Signal[int]
	exportStatus       *ui.Signal[string]
	exportErr          *ui.Signal[string]
	downloadsWin       WindowHandle
	filesOpen          *ui.Signal[bool]
	fileArchive        *ui.Signal[[]*FileArchiveEntry]
	filesWin           WindowHandle
	downloadSeq        int
	viewerOpen         *ui.Signal[bool]
	viewerMsg          *ui.Signal[*model.Message]
	viewerCtx          *ui.Context
	photoWin           WindowHandle
	viewerIndex        *ui.Signal[int]
	viewerCount        *ui.Signal[int]
	viewerZoom         *ui.Signal[float32]
	viewerPhotos       []*model.Message
	viewerScroll       *ui.ScrollState
	videoOpen          *ui.Signal[bool]
	videoMsg           *ui.Signal[*model.Message]
	videoCtx           *ui.Context
	videoWin           WindowHandle
	videoLoading       *ui.Signal[bool]
	videoErr           *ui.Signal[string]
	videoPos           *ui.Signal[float64]
	videoDuration      *ui.Signal[float64]
	audioOpen          *ui.Signal[bool]
	audioMsg           *ui.Signal[*model.Message]
	audioLoading       *ui.Signal[bool]
	audioErr           *ui.Signal[string]
	audioPos           *ui.Signal[float64]
	audioDuration      *ui.Signal[float64]
	inlineAudioKey     *ui.Signal[string]
	inlineAudioLoading *ui.Signal[bool]
	inlineAudioPlaying *ui.Signal[bool]
	inlineAudioErr     *ui.Signal[string]
	inlineAudioPos     *ui.Signal[float64]
	inlineAudioDur     *ui.Signal[float64]
	searchOpen         *ui.Signal[bool]
	searchScope        *ui.Signal[string]
	searchFilter       *ui.Signal[model.SearchFilter]
	searchFrom         *ui.Signal[string]
	searchDate         *ui.Signal[string]
	searchSince        *ui.Signal[time.Time]
	searchFolder       *ui.Signal[int]
	searchFromOpen     *ui.Signal[bool]
	searchFromQuery    *ui.Signal[string]
	searchFromList     *ui.Signal[[]*model.Peer]
	searchFromLoading  *ui.Signal[bool]
	searchQuery        *ui.Signal[string]
	recentSearches     *ui.Signal[[]string]
	searchResults      *ui.Signal[[]*model.Message]
	searchLoading      *ui.Signal[bool]
	searchMoreLoading  *ui.Signal[bool]
	searchError        *ui.Signal[string]
	searchDone         *ui.Signal[bool]
	forwardOpen        *ui.Signal[bool]
	forwardQuery       *ui.Signal[string]
	scheduleOpen       *ui.Signal[bool]
	scheduleText       *ui.Signal[string]
	scheduleDate       *ui.Signal[time.Time]
	scheduleRepeat     *ui.Signal[int]
	scheduleErr        *ui.Signal[string]
	scheduledOpen      *ui.Signal[bool]
	scheduledMsgs      *ui.Signal[[]*model.Message]
	scheduledLoading   *ui.Signal[bool]
	locationOpen       *ui.Signal[bool]
	locationLat        *ui.Signal[string]
	locationLon        *ui.Signal[string]
	locationName       *ui.Signal[string]
	locationAddress    *ui.Signal[string]
	locationErr        *ui.Signal[string]
	contactSendOpen    *ui.Signal[bool]
	contactSendQuery   *ui.Signal[string]
	pollOpen           *ui.Signal[bool]
	pollQuestion       *ui.Signal[string]
	pollAnonymous      *ui.Signal[bool]
	pollMultiple       *ui.Signal[bool]
	pollQuiz           *ui.Signal[bool]
	pollSolution       *ui.Signal[string]
	pollErr            *ui.Signal[string]
	pollCount          *ui.Signal[int]
	pollOptions        [maxPollOptions]*ui.Signal[string]
	pollCorrect        [maxPollOptions]*ui.Signal[bool]
	todoOpen           *ui.Signal[bool]
	todoTitle          *ui.Signal[string]
	todoOthersAppend   *ui.Signal[bool]
	todoOthersComplete *ui.Signal[bool]
	todoErr            *ui.Signal[string]
	todoCount          *ui.Signal[int]
	todoItems          [maxTodoItems]*ui.Signal[string]
	profileOpen        *ui.Signal[bool]
	profileFirst       *ui.Signal[string]
	profileLast        *ui.Signal[string]
	profileBio         *ui.Signal[string]
	profileUsername    *ui.Signal[string]
	profileErr         *ui.Signal[string]
	profileChecking    *ui.Signal[bool]
	profileGen         int
	groupEditOpen      *ui.Signal[bool]
	groupTitle         *ui.Signal[string]
	groupAbout         *ui.Signal[string]
	groupErr           *ui.Signal[string]
	membersOpen        *ui.Signal[bool]
	members            *ui.Signal[[]*model.Peer]
	membersCount       *ui.Signal[int]
	membersLoading     *ui.Signal[bool]
	membersQuery       *ui.Signal[string]
	membersCanManage   *ui.Signal[bool]
	promoteOpen        *ui.Signal[bool]
	promoteRank        *ui.Signal[string]
	promoteChange      *ui.Signal[bool]
	promoteDelete      *ui.Signal[bool]
	promoteBan         *ui.Signal[bool]
	promoteInvite      *ui.Signal[bool]
	promotePin         *ui.Signal[bool]
	promoteCall        *ui.Signal[bool]
	joinOpen           *ui.Signal[bool]
	joinRequests       *ui.Signal[[]model.JoinRequest]
	joinCount          *ui.Signal[int]
	joinLoading        *ui.Signal[bool]
	folderEditOpen     *ui.Signal[bool]
	folderEditTitle    *ui.Signal[string]
	folderEditEmoji    *ui.Signal[string]
	folderEditErr      *ui.Signal[string]
	folderCreateOpen   *ui.Signal[bool]
	folderCreateTitle  *ui.Signal[string]
	folderCreateEmoji  *ui.Signal[string]
	folderCreateQuery  *ui.Signal[string]
	folderCreateSel    *ui.Signal[map[model.PeerKey]bool]
	folderCreateErr    *ui.Signal[string]
	contactOpen        *ui.Signal[bool]
	contactPhone       *ui.Signal[string]
	contactFirst       *ui.Signal[string]
	contactLast        *ui.Signal[string]
	contactNote        *ui.Signal[string]
	contactErr         *ui.Signal[string]
	proxyDetail        *ui.Signal[string]
	proxyDetected      *ui.Signal[bool]
	connectionChecking *ui.Signal[bool]
	connectionFailed   *ui.Signal[bool]
	connectionResult   *ui.Signal[string]

	themeMode         *ui.Signal[string]
	chatBackground    *ui.Signal[string]
	uiScale           *ui.Signal[float64]
	messageFontScale  *ui.Signal[float64]
	messageDensity    *ui.Signal[string]
	audioSpeed        *ui.Signal[float64]
	volume            *ui.Signal[float64]
	cloudThemesOpen   *ui.Signal[bool]
	cloudThemes       *ui.Signal[[]model.CloudTheme]
	cloudThemeLoading *ui.Signal[bool]
	chatWallpaper     *ui.Signal[*ui.Bitmap]
	language          *ui.Signal[string]
	translateLang     *ui.Signal[string]
	notifications     *ui.Signal[bool]
	notificationSound *ui.Signal[bool]
	notifyOpen        *ui.Signal[bool]
	notifyPreviews    *ui.Signal[bool]
	notifySound       *ui.Signal[bool]
	autoPrivate       *ui.Signal[bool]
	autoGroups        *ui.Signal[bool]
	autoChannels      *ui.Signal[bool]
	autoPhotos        *ui.Signal[bool]
	autoVideos        *ui.Signal[bool]
	autoFiles         *ui.Signal[bool]
	autoAudio         *ui.Signal[bool]
	autoMaxMB         *ui.Signal[int]
	autoMetered       *ui.Signal[bool]
	cacheMediaBytes   *ui.Signal[int64]
	cacheMediaFiles   *ui.Signal[int]
	cacheDBBytes      *ui.Signal[int64]
	cacheScanning     *ui.Signal[bool]
	cacheStatsLoaded  bool
	privacyValues     map[string]string
	privacyAllow      map[string][]model.PrivacyUser
	privacyDisallow   map[string][]model.PrivacyUser
	privacyLoaded     bool
	privacyExceptions privacyExceptionsState
	privacyLoading    *ui.Signal[bool]
	privacyErr        *ui.Signal[string]
	privacyRev        *ui.Signal[int]
	authorizations    *ui.Signal[[]model.Authorization]
	authsLoading      *ui.Signal[bool]
	authsErr          *ui.Signal[string]
	authsLoaded       bool
	twoStepOpen       *ui.Signal[bool]
	twoStepEnabled    *ui.Signal[bool]
	twoStepHint       *ui.Signal[string]
	twoStepCurrent    *ui.Signal[string]
	twoStepNew        *ui.Signal[string]
	twoStepHintInput  *ui.Signal[string]
	twoStepLoading    *ui.Signal[bool]
	twoStepErr        *ui.Signal[string]
	twoStepStateReady bool
	previewOpen       *ui.Signal[bool]
	previewLoading    *ui.Signal[bool]
	previewErr        *ui.Signal[string]
	preview           *ui.Signal[*model.PeerPreview]
	previewJoining    *ui.Signal[bool]
	previewTarget     *model.Peer
	previewInviteHash string
	inviteLinkOpen    *ui.Signal[bool]
	inviteLinkLoading *ui.Signal[bool]
	inviteLinkErr     *ui.Signal[string]
	inviteLinks       *ui.Signal[[]model.ExportedInvite]
	inviteFormOpen    *ui.Signal[bool]
	inviteEditing     *ui.Signal[string]
	inviteTitle       *ui.Signal[string]
	inviteLimit       *ui.Signal[string]
	inviteDays        *ui.Signal[string]
	inviteBusy        *ui.Signal[bool]
	inviteAllAdmins   *ui.Signal[bool]
	inviteRequest     *ui.Signal[bool]
	inviteLinkPeer    *model.Peer
	sharedOpen        *ui.Signal[bool]
	sharedFilter      *ui.Signal[model.SearchFilter]
	sharedItems       *ui.Signal[[]*model.Message]
	sharedLoading     *ui.Signal[bool]
	sharedDone        *ui.Signal[bool]
	sharedErr         *ui.Signal[string]
	sharedPeer        *model.Peer
	sharedOffset      int
	sharedGen         int
	openedKey         model.PeerKey
	cropOpen          *ui.Signal[bool]
	cropLoading       *ui.Signal[bool]
	cropBusy          *ui.Signal[bool]
	cropErr           *ui.Signal[string]
	cropBitmap        *ui.Signal[*ui.Bitmap]
	cropZoom          *ui.Signal[float64]
	cropPan           *ui.Signal[ui.Point]
	cropInSettings    *ui.Signal[bool]
	cropImage         image.Image
	cropGen           int
	cropPeer          model.PeerKey
	cropProfile       bool
	metered           atomic.Bool
	autoDownloads     map[string]bool
	mapPreviewer      *maps.Previewer
	mapPreviews       map[string]*ui.Signal[*ui.Bitmap]
	mapFailures       map[string]bool
	mapRev            *ui.Signal[int]
	sendOnEnter       *ui.Signal[bool]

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
	contactPeer           model.PeerKey
	contactEdit           bool
	groupPeer             model.PeerKey
	membersPeer           model.PeerKey
	promotePeer           model.PeerKey
	promoteMember         model.PeerKey
	promoteEditing        bool
	joinPeer              model.PeerKey
	notifyPeer            model.PeerKey
	notifyApplying        bool
	folderEditID          int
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

func New(cfg *config.Config, paths config.Paths, service Service, hooks Hooks) *App {
	a := &App{
		cfg:                cfg,
		paths:              paths,
		service:            service,
		hooks:              hooks,
		reg:                model.NewRegistry(),
		screen:             ui.NewSignal(ScreenAuth),
		configured:         ui.NewSignal(cfg.Configured()),
		starting:           ui.NewSignal(false),
		auth:               ui.NewSignal(graemtg.AuthState{Step: graemtg.StepWelcome}),
		qrImage:            ui.NewSignalFunc[*ui.Bitmap](nil, nil),
		qrExpires:          ui.NewSignal(time.Time{}),
		qrError:            ui.NewSignal(""),
		codeResendLeft:     ui.NewSignal(0),
		accounts:           ui.NewSignalFunc[[]model.Account](service.Accounts(), nil),
		locked:             ui.NewSignal(service.SessionLocked()),
		lockPass:           ui.NewSignal(""),
		lockErr:            ui.NewSignal(""),
		passcodeOpen:       ui.NewSignal(false),
		passcodeCurrent:    ui.NewSignal(""),
		passcodeNew:        ui.NewSignal(""),
		passcodeConfirm:    ui.NewSignal(""),
		passcodeErr:        ui.NewSignal(""),
		passcodeEnabled:    ui.NewSignal(service.SessionPasscodeEnabled()),
		selected:           ui.NewSignal(""),
		archive:            ui.NewSignal(false),
		folders:            ui.NewSignalFunc[[]model.Folder](nil, nil),
		folderDragging:     ui.NewSignal(0),
		folderDropTarget:   ui.NewSignal(0),
		customFolder:       ui.NewSignal(0),
		customDialogs:      ui.NewSignalFunc[map[int][]*model.Dialog](nil, nil),
		folderLoading:      ui.NewSignal(0),
		query:              ui.NewSignal(""),
		draft:              ui.NewSignal(""),
		replyTo:            ui.NewSignalFunc[*model.Message](nil, nil),
		editing:            ui.NewSignalFunc[*model.Message](nil, nil),
		infoOpen:           ui.NewSignal(false),
		infoDialogOpen:     ui.NewSignal(false),
		topics:             ui.NewSignalFunc[[]model.Topic](nil, nil),
		topicsLoading:      ui.NewSignal(false),
		activeTopic:        ui.NewSignal(0),
		topicCreateOpen:    ui.NewSignal(false),
		topicCreateTitle:   ui.NewSignal(""),
		topicCreateErr:     ui.NewSignal(""),
		settingsOpen:       ui.NewSignal(false),
		settingsPage:       ui.NewSignal("account"),
		narrowChat:         ui.NewSignal(false),
		tick:               ui.NewSignal(0),
		uploading:          ui.NewSignal(false),
		ready:              ui.NewSignal(false),
		connected:          ui.NewSignal(true),
		emojiOpen:          ui.NewSignal(false),
		emojiCategory:      ui.NewSignal(0),
		emojiTab:           ui.NewSignal("emoji"),
		stickerSets:        ui.NewSignalFunc[[]model.StickerSet](nil, nil),
		stickerSetIndex:    ui.NewSignal(0),
		stickers:           ui.NewSignalFunc[[]model.Sticker](nil, nil),
		stickerSetsLoading: ui.NewSignal(false),
		stickerSetFetching: map[int64]bool{},
		customEmoji:        map[int64]model.Sticker{},
		customEmojiLoading: map[int64]bool{},
		customEmojiFailed:  map[int64]bool{},
		customEmojiRev:     ui.NewSignal(0),
		reactionOpen:       ui.NewSignal(false),
		reactionUsers:      ui.NewSignalFunc[[]model.ReactionUser](nil, nil),
		reactionLoading:    ui.NewSignal(false),
		reactionErr:        ui.NewSignal(""),
		translationOpen:    ui.NewSignal(false),
		translationLoading: ui.NewSignal(false),
		translationText:    ui.NewSignal(""),
		translationErr:     ui.NewSignal(""),
		stickersLoading:    ui.NewSignal(false),
		stickerErr:         ui.NewSignal(""),
		savedGifs:          ui.NewSignalFunc[[]model.Sticker](nil, nil),
		savedGifsLoading:   ui.NewSignal(false),
		savedGifsErr:       ui.NewSignal(""),
		stickerSearch:      ui.NewSignal(""),
		stickerSearching:   ui.NewSignal(false),
		stickerSearchErr:   ui.NewSignal(""),
		stickerSearchDocs:  ui.NewSignalFunc[[]model.Sticker](nil, nil),
		stickerCache:       map[int64][]model.Sticker{},
		attachOpen:         ui.NewSignal(false),
		inlineOpen:         ui.NewSignal(false),
		inlineResults:      ui.NewSignalFunc[*model.InlineResults](nil, nil),
		inlineLoading:      ui.NewSignal(false),
		inlineErr:          ui.NewSignal(""),
		gifRev:             ui.NewSignal(0),
		gifPlayers:         map[string]*ui.VideoPlayer{},
		gifLoading:         map[string]bool{},
		gifFailed:          map[string]bool{},
		stickerSignals:     map[string]*ui.Signal[int]{},
		stickerRuntimes:    map[string]*stickerRuntime{},
		stickerLoading:     map[string]bool{},
		stickerFailed:      map[string]bool{},
		dialogsLoading:     ui.NewSignal(true),
		connectSlow:        ui.NewSignal(false),
		proxyOpen:          ui.NewSignal(false),
		proxyMode:          ui.NewSignal(cfg.ProxyMode),
		proxyChoice:        ui.NewSignal(cfg.ProxyMode),
		proxyScheme:        ui.NewSignal(proxySchemeValue(cfg.ProxyScheme)),
		proxyPACURL:        ui.NewSignal(cfg.ProxyPACURL),
		proxyMTHost:        ui.NewSignal(cfg.ProxyMTProtoHost),
		proxyMTPort:        ui.NewSignal(proxyPortText(cfg.ProxyMTProtoPort)),
		proxyMTSecret:      ui.NewSignal(cfg.ProxyMTProtoSecret),
		proxyHost:          ui.NewSignal(cfg.ProxyHost),
		proxyPort:          ui.NewSignal(proxyPortText(cfg.ProxyPort)),
		proxyUser:          ui.NewSignal(cfg.ProxyUsername),
		proxyPass:          ui.NewSignal(cfg.ProxyPassword),
		proxyFormErr:       ui.NewSignal(""),
		proxyImportOpen:    ui.NewSignal(false),
		proxyImportText:    ui.NewSignal(""),
		proxyImportErr:     ui.NewSignal(""),
		downloadsOpen:      ui.NewSignal(false),
		downloads:          ui.NewSignalFunc[[]*DownloadTask](nil, nil),
		filesOpen:          ui.NewSignal(false),
		fileArchive:        ui.NewSignalFunc[[]*FileArchiveEntry](nil, nil),
		exportOpen:         ui.NewSignal(false),
		exportFormat:       ui.NewSignal("html"),
		exportRange:        ui.NewSignal("all"),
		exportMedia:        ui.NewSignal(true),
		exportBusy:         ui.NewSignal(false),
		exportProgress:     ui.NewSignal(0),
		exportStatus:       ui.NewSignal(""),
		exportErr:          ui.NewSignal(""),
		viewerOpen:         ui.NewSignal(false),
		viewerMsg:          ui.NewSignalFunc[*model.Message](nil, nil),
		viewerIndex:        ui.NewSignal(0),
		viewerCount:        ui.NewSignal(0),
		viewerZoom:         ui.NewSignal(float32(1)),
		viewerScroll:       ui.NewScrollState(),
		videoOpen:          ui.NewSignal(false),
		videoMsg:           ui.NewSignalFunc[*model.Message](nil, nil),
		videoLoading:       ui.NewSignal(false),
		videoErr:           ui.NewSignal(""),
		videoPos:           ui.NewSignal[float64](0),
		videoDuration:      ui.NewSignal[float64](0),
		audioOpen:          ui.NewSignal(false),
		audioMsg:           ui.NewSignalFunc[*model.Message](nil, nil),
		audioLoading:       ui.NewSignal(false),
		audioErr:           ui.NewSignal(""),
		audioPos:           ui.NewSignal[float64](0),
		audioDuration:      ui.NewSignal[float64](0),
		inlineAudioKey:     ui.NewSignal(""),
		inlineAudioLoading: ui.NewSignal(false),
		inlineAudioPlaying: ui.NewSignal(false),
		inlineAudioErr:     ui.NewSignal(""),
		inlineAudioPos:     ui.NewSignal[float64](0),
		inlineAudioDur:     ui.NewSignal[float64](0),
		jumpContext:        ui.NewSignal[model.PeerKey](""),
		highlightPeer:      ui.NewSignal[model.PeerKey](""),
		highlightQuery:     ui.NewSignal(""),
		stickyDate:         ui.NewSignal(""),
		searchOpen:         ui.NewSignal(false),
		searchScope:        ui.NewSignal("global"),
		searchFilter:       ui.NewSignal(model.SearchFilterAll),
		searchFrom:         ui.NewSignal(""),
		searchDate:         ui.NewSignal("any"),
		searchSince:        ui.NewSignal(time.Time{}),
		searchFolder:       ui.NewSignal(-1),
		searchFromOpen:     ui.NewSignal(false),
		searchFromQuery:    ui.NewSignal(""),
		searchFromList:     ui.NewSignalFunc[[]*model.Peer](nil, nil),
		searchFromLoading:  ui.NewSignal(false),
		searchQuery:        ui.NewSignal(""),
		recentSearches:     ui.NewSignalFunc[[]string](nil, nil),
		searchResults:      ui.NewSignalFunc[[]*model.Message](nil, nil),
		searchLoading:      ui.NewSignal(false),
		searchMoreLoading:  ui.NewSignal(false),
		searchError:        ui.NewSignal(""),
		searchDone:         ui.NewSignal(true),
		forwardOpen:        ui.NewSignal(false),
		forwardQuery:       ui.NewSignal(""),
		scheduleOpen:       ui.NewSignal(false),
		scheduleText:       ui.NewSignal(""),
		scheduleDate:       ui.NewSignal(time.Now().Add(time.Hour)),
		scheduleRepeat:     ui.NewSignal(0),
		scheduleErr:        ui.NewSignal(""),
		scheduledOpen:      ui.NewSignal(false),
		scheduledMsgs:      ui.NewSignalFunc[[]*model.Message](nil, nil),
		scheduledLoading:   ui.NewSignal(false),
		locationOpen:       ui.NewSignal(false),
		locationLat:        ui.NewSignal(""),
		locationLon:        ui.NewSignal(""),
		locationName:       ui.NewSignal(""),
		locationAddress:    ui.NewSignal(""),
		locationErr:        ui.NewSignal(""),
		contactSendOpen:    ui.NewSignal(false),
		contactSendQuery:   ui.NewSignal(""),
		pollOpen:           ui.NewSignal(false),
		pollQuestion:       ui.NewSignal(""),
		pollAnonymous:      ui.NewSignal(true),
		pollMultiple:       ui.NewSignal(false),
		pollQuiz:           ui.NewSignal(false),
		pollSolution:       ui.NewSignal(""),
		pollErr:            ui.NewSignal(""),
		pollCount:          ui.NewSignal(2),
		todoOpen:           ui.NewSignal(false),
		todoTitle:          ui.NewSignal(""),
		todoOthersAppend:   ui.NewSignal(false),
		todoOthersComplete: ui.NewSignal(false),
		todoErr:            ui.NewSignal(""),
		todoCount:          ui.NewSignal(1),
		profileOpen:        ui.NewSignal(false),
		profileFirst:       ui.NewSignal(""),
		profileLast:        ui.NewSignal(""),
		profileBio:         ui.NewSignal(""),
		profileUsername:    ui.NewSignal(""),
		profileErr:         ui.NewSignal(""),
		profileChecking:    ui.NewSignal(false),
		groupEditOpen:      ui.NewSignal(false),
		groupTitle:         ui.NewSignal(""),
		groupAbout:         ui.NewSignal(""),
		groupErr:           ui.NewSignal(""),
		membersOpen:        ui.NewSignal(false),
		members:            ui.NewSignalFunc[[]*model.Peer](nil, nil),
		membersCount:       ui.NewSignal(0),
		membersLoading:     ui.NewSignal(false),
		membersQuery:       ui.NewSignal(""),
		membersCanManage:   ui.NewSignal(false),
		promoteOpen:        ui.NewSignal(false),
		promoteRank:        ui.NewSignal(""),
		promoteChange:      ui.NewSignal(true),
		promoteDelete:      ui.NewSignal(true),
		promoteBan:         ui.NewSignal(true),
		promoteInvite:      ui.NewSignal(true),
		promotePin:         ui.NewSignal(true),
		promoteCall:        ui.NewSignal(true),
		joinOpen:           ui.NewSignal(false),
		joinRequests:       ui.NewSignalFunc[[]model.JoinRequest](nil, nil),
		joinCount:          ui.NewSignal(0),
		joinLoading:        ui.NewSignal(false),
		folderEditOpen:     ui.NewSignal(false),
		folderEditTitle:    ui.NewSignal(""),
		folderEditEmoji:    ui.NewSignal(""),
		folderEditErr:      ui.NewSignal(""),
		folderCreateOpen:   ui.NewSignal(false),
		folderCreateTitle:  ui.NewSignal(""),
		folderCreateEmoji:  ui.NewSignal(""),
		folderCreateQuery:  ui.NewSignal(""),
		folderCreateSel:    ui.NewSignalFunc[map[model.PeerKey]bool](nil, nil),
		folderCreateErr:    ui.NewSignal(""),
		contactOpen:        ui.NewSignal(false),
		contactPhone:       ui.NewSignal(""),
		contactFirst:       ui.NewSignal(""),
		contactLast:        ui.NewSignal(""),
		contactNote:        ui.NewSignal(""),
		contactErr:         ui.NewSignal(""),
		proxyDetail:        ui.NewSignal(""),
		proxyDetected:      ui.NewSignal(false),
		connectionChecking: ui.NewSignal(false),
		connectionFailed:   ui.NewSignal(false),
		connectionResult:   ui.NewSignal(""),
		themeMode:          ui.NewSignal(cfg.Theme),
		chatBackground:     ui.NewSignal(cfg.ChatBackground),
		uiScale:            ui.NewSignal(cfg.UIScale),
		messageFontScale:   ui.NewSignal(cfg.MessageFontScale),
		messageDensity:     ui.NewSignal(cfg.MessageDensity),
		audioSpeed:         ui.NewSignal(cfg.AudioSpeed),
		volume:             ui.NewSignal(cfg.Volume),
		cloudThemesOpen:    ui.NewSignal(false),
		cloudThemes:        ui.NewSignalFunc[[]model.CloudTheme](nil, nil),
		cloudThemeLoading:  ui.NewSignal(false),
		chatWallpaper:      ui.NewSignalFunc[*ui.Bitmap](nil, nil),
		language:           ui.NewSignal(string(i18n.Resolve(cfg.Language))),
		translateLang:      ui.NewSignal(cfg.TranslateLanguage),
		notifications:      ui.NewSignal(cfg.Notifications),
		notificationSound:  ui.NewSignal(cfg.NotificationSound),
		notifyOpen:         ui.NewSignal(false),
		notifyPreviews:     ui.NewSignal(true),
		notifySound:        ui.NewSignal(true),
		autoPrivate:        ui.NewSignal(cfg.AutoDownloadPrivate),
		autoGroups:         ui.NewSignal(cfg.AutoDownloadGroups),
		autoChannels:       ui.NewSignal(cfg.AutoDownloadChannels),
		autoPhotos:         ui.NewSignal(cfg.AutoDownloadPhotos),
		autoVideos:         ui.NewSignal(cfg.AutoDownloadVideos),
		autoFiles:          ui.NewSignal(cfg.AutoDownloadFiles),
		autoAudio:          ui.NewSignal(cfg.AutoDownloadAudio),
		autoMaxMB:          ui.NewSignal(cfg.AutoDownloadMaxMB),
		autoMetered:        ui.NewSignal(cfg.AutoDownloadMetered),
		cacheMediaBytes:    ui.NewSignal(int64(0)),
		cacheMediaFiles:    ui.NewSignal(0),
		cacheDBBytes:       ui.NewSignal(int64(0)),
		cacheScanning:      ui.NewSignal(false),
		privacyValues:      map[string]string{},
		privacyAllow:       map[string][]model.PrivacyUser{},
		privacyDisallow:    map[string][]model.PrivacyUser{},
		privacyLoading:     ui.NewSignal(false),
		privacyErr:         ui.NewSignal(""),
		privacyRev:         ui.NewSignal(0),
		privacyExceptions:  newPrivacyExceptionsState(),
		authorizations:     ui.NewSignalFunc[[]model.Authorization](nil, nil),
		authsLoading:       ui.NewSignal(false),
		authsErr:           ui.NewSignal(""),
		twoStepOpen:        ui.NewSignal(false),
		twoStepEnabled:     ui.NewSignal(false),
		twoStepHint:        ui.NewSignal(""),
		twoStepCurrent:     ui.NewSignal(""),
		twoStepNew:         ui.NewSignal(""),
		twoStepHintInput:   ui.NewSignal(""),
		twoStepLoading:     ui.NewSignal(false),
		twoStepErr:         ui.NewSignal(""),
		previewOpen:        ui.NewSignal(false),
		previewLoading:     ui.NewSignal(false),
		previewErr:         ui.NewSignal(""),
		preview:            ui.NewSignalFunc[*model.PeerPreview](nil, nil),
		previewJoining:     ui.NewSignal(false),
		inviteLinkOpen:     ui.NewSignal(false),
		inviteLinkLoading:  ui.NewSignal(false),
		inviteLinkErr:      ui.NewSignal(""),
		inviteLinks:        ui.NewSignalFunc[[]model.ExportedInvite](nil, nil),
		inviteFormOpen:     ui.NewSignal(false),
		inviteEditing:      ui.NewSignal(""),
		inviteTitle:        ui.NewSignal(""),
		inviteLimit:        ui.NewSignal(""),
		inviteDays:         ui.NewSignal(""),
		inviteBusy:         ui.NewSignal(false),
		inviteAllAdmins:    ui.NewSignal(false),
		inviteRequest:      ui.NewSignal(false),
		sharedOpen:         ui.NewSignal(false),
		sharedFilter:       ui.NewSignal(model.SearchFilterMedia),
		sharedItems:        ui.NewSignalFunc[[]*model.Message](nil, nil),
		sharedLoading:      ui.NewSignal(false),
		sharedDone:         ui.NewSignal(false),
		sharedErr:          ui.NewSignal(""),
		cropOpen:           ui.NewSignal(false),
		cropLoading:        ui.NewSignal(false),
		cropBusy:           ui.NewSignal(false),
		cropErr:            ui.NewSignal(""),
		cropBitmap:         ui.NewSignalFunc[*ui.Bitmap](nil, nil),
		cropZoom:           ui.NewSignal(1.0),
		cropPan:            ui.NewSignal(ui.Point{}),
		cropInSettings:     ui.NewSignal(false),
		autoDownloads:      map[string]bool{},
		mapPreviews:        map[string]*ui.Signal[*ui.Bitmap]{},
		mapFailures:        map[string]bool{},
		mapRev:             ui.NewSignal(0),
		sendOnEnter:        ui.NewSignal(cfg.SendOnEnter),
		drafts:             map[model.PeerKey]string{},
		topicByPeer:        map[model.PeerKey]int{},
		msgPeer:            map[int]model.PeerKey{},
		pollSelected:       map[string]map[string]bool{},
		authForm:           newAuthForm(),
	}
	for i := range a.pollOptions {
		a.pollOptions[i] = ui.NewSignal("")
		a.pollCorrect[i] = ui.NewSignal(false)
	}
	for i := range a.todoItems {
		a.todoItems[i] = ui.NewSignal("")
	}
	a.recentSearches.Set(append([]string(nil), cfg.RecentSearches...))
	return a
}

func (a *App) SetStarting(on bool) {
	a.starting.Set(on)
}

func (a *App) View() {
	c := ui.Current()
	a.ctx = c
	i18n.SetLang(i18n.Resolve(a.cfg.Language))
	theme.ApplyAccent(c, a.cfg.Theme, a.cloudAccent())
	c.SetZoom(float32(a.cfg.UIScale))
	if a.media == nil {
		a.media = media.New(a.paths.MediaDir, a.service, c.Post)
	}
	if a.mapPreviewer == nil {
		a.mapPreviewer = maps.New(filepath.Join(a.paths.CacheDir, "maps"))
	}
	a.loadCloudWallpaper()
	c.Root().Style(s.Background(theme.WindowBG))
	a.bar = c.TitleBar()
	a.refreshProxyInfo()
	a.startTicker()
	a.startHeartbeat()
	a.startStickyTicker()
	a.registerShortcuts()
	active := c.WindowActive()
	ui.Watch(func() bool { return active.Get() }, func(on, prev bool) {
		if on && !prev {
			a.markActiveChatRead()
		}
	})
	c.After(12*time.Second, func() {
		if !a.ready.Get() {
			a.connectSlow.Set(true)
		}
	})

	ui.Show(func() bool { return a.locked.Get() }, a.lockView, func() {
		ui.ZStack().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			ui.Show(func() bool { return !a.configured.Get() }, a.configView, func() {
				ui.Show(func() bool { return a.screen.Get() == ScreenMain }, a.mainView, func() {
					ui.Show(func() bool { return a.starting.Get() }, a.startupView, a.authView)
				})
			})
			a.titleBar()
		})
	})
	if a.hooks.OpenWindow == nil {
		a.proxyDialog()
		a.proxyImportDialog()
	}
	a.viewer()
	a.videoViewer()
	a.downloadsDialog()
	a.filesDialog()
	a.audioViewer()
	a.searchDialog()
	a.searchFromDialog()
	a.forwardDialog()
	a.scheduleDialog()
	a.scheduledDialog()
	a.locationDialog()
	a.sendContactDialog()
	a.createPollDialog()
	a.createTodoDialog()
	a.exportDialog()
	if a.hooks.OpenWindow == nil {
		a.profileDialog()
	}
	ui.Show(func() bool { return !a.cropInSettings.Get() }, func() { a.cropDialog() })
	a.groupEditDialog()
	a.membersDialog()
	a.promoteDialog()
	a.joinDialog()
	a.folderEditDialog()
	a.folderCreateDialog()
	a.notifyDialog()
	a.topicCreateDialog()
	a.contactDialog()
	a.chatInfoDialog()
	a.chatPreviewDialog()
	a.inviteLinkDialog()
	a.sharedMediaDialog()
	a.reactionUsersDialog()
	a.translationDialog()
	if a.hooks.OpenWindow == nil {
		a.passcodeDialog()
		a.twoStepDialog()
		a.privacyExceptionsDialog()
		a.cloudThemesDialog()
	}
}

func (a *App) auxWindowTitleBar(title string, closeFn func()) {
	ui.Row().Style(
		s.Width(s.Fill), s.Height(theme.HeaderHeight), s.PaddingX(12), s.Gap(8),
		s.Direction(s.Horizontal), s.Align(s.Center),
		s.Background(s.Transparent),
	).DragWindow().Children(func() {
		ui.Text(title).Style(
			s.FontSize(16), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text), s.Grow(1),
		)
		a.iconButton(iconClose, 32, closeFn)
	})
}

func (a *App) titleBarBottom() float32 {
	if a.bar == nil {
		return 38
	}
	if b := a.bar.Get(); b.Bottom > 0 {
		return b.Bottom
	}
	return 38
}

func (a *App) titleBar() {
	bar := a.bar
	ui.Row().DragWindow().Style(s.Dynamic(func() s.Attr {
		b := bar.Get()
		h := b.Height
		if h <= 0 {
			h = 38
		}
		right := b.Right
		if b.ControlsRight > right {
			right = b.ControlsRight
		}
		return s.Of(
			s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(0),
			s.Height(h),
			s.Padding(0, right+8, 0, b.Left+12),
			s.Align(s.Center), s.Gap(6),
			s.Background(s.Transparent),
		)
	})).Children(func() {
		a.menuIconButton(iconMenu, 28, func(m *ui.Menu) {
			a.buildMainMenu(m)
		}).Label(i18n.T("menu.main"))
		ui.Text("Græm").Style(
			s.FontSize(12),
			s.FontWeight(s.Semibold),
			s.TextColor(theme.TextMuted),
		)
		ui.Box().Style(s.Grow(1))
	})
}

func (a *App) buildMainMenu(m *ui.Menu) {
	styleMenu(m)
	if a.ready.Get() {
		a.menuItem(m, i18n.T("menu.settings"), iconSettings).Shortcut(ui.Ctrl, ui.KeyComma).OnClick(a.openSettings)
		a.menuItem(m, i18n.T("menu.downloads"), iconDownload).OnClick(a.openDownloads)
		a.menuItem(m, i18n.T("menu.files"), iconFile).OnClick(a.openFileArchive)
	}
	if a.ready.Get() || len(a.accounts.Peek()) > 0 {
		a.menuSubmenu(m, i18n.T("accounts.title"), iconUser, a.accountsMenu)
	}
	a.menuSubmenu(m, i18n.T("menu.theme"), iconTheme, func(m *ui.Menu) {
		m.Item(i18n.T("settings.theme.system")).Radio(a.cfg.Theme == "system").OnClick(func() { a.setTheme("system") })
		m.Item(i18n.T("settings.theme.light")).Radio(a.cfg.Theme == "light").OnClick(func() { a.setTheme("light") })
		m.Item(i18n.T("settings.theme.dark")).Radio(a.cfg.Theme == "dark").OnClick(func() { a.setTheme("dark") })
	})
	m.Separator()
	a.menuItem(m, i18n.T("menu.about"), iconInfo).OnClick(func() {
		a.toast("Graem " + config.Version)
	})
	if a.ready.Get() {
		a.menuItem(m, i18n.T("menu.logout"), iconLogout).OnClick(a.logout)
	}
	a.menuItem(m, i18n.T("menu.quit"), iconPower).OnClick(func() { mygo.App.Quit() })
}

func (a *App) startTicker() {
	var tick func()
	tick = func() {
		a.ctx.After(5*time.Second, func() {
			a.tick.Update(func(v int) int { return v + 1 })
			a.expireMutes(time.Now())
			if left := a.codeResendLeft.Peek(); left > 0 {
				if left > 5 {
					a.codeResendLeft.Set(left - 5)
				} else {
					a.codeResendLeft.Set(0)
				}
			}
			tick()
		})
	}
	tick()
}

func (a *App) startHeartbeat() {
	if a.ctx == nil || a.hooks.Heartbeat == nil {
		return
	}
	a.ctx.After(time.Second, func() {
		a.hooks.Heartbeat()
		a.startHeartbeat()
	})
}

func (a *App) registerShortcuts() {
	ui.Shortcut(ui.Ctrl, ui.KeyF, a.chatSearchShortcut)
	ui.Shortcut(ui.Ctrl|ui.Shift, ui.KeyF, a.openGlobalSearch)
	ui.Shortcut(ui.Ctrl, ui.KeyComma, a.openSettings)
	ui.Shortcut(ui.Ctrl, ui.KeyO, a.attachFile)
	ui.Shortcut(ui.Ctrl, ui.KeyE, a.editLastMessage)
	ui.Shortcut(ui.Ctrl|ui.Shift, ui.KeyU, a.markCurrentChatUnread)
	ui.Shortcut(ui.Ctrl, ui.KeyTab, func() { a.switchChat(1) })
	ui.Shortcut(ui.Ctrl|ui.Shift, ui.KeyTab, func() { a.switchChat(-1) })
	ui.Shortcut(ui.Ctrl, ui.KeyQ, func() { mygo.App.Quit() })
	ui.Shortcut(0, ui.KeyEscape, func() {
		key := model.PeerKey(a.selected.Peek())
		switch {
		case key != "" && a.selecting(key):
			a.clearSelection(key)
		case a.attachOpen.Get() || a.emojiOpen.Get():
			a.CloseComposerPopovers()
		case a.infoOpen.Get():
			a.setInfoOpen(false)
		case a.settingsOpen.Get():
			a.closeSettings()
		case a.isNarrow() && a.narrowChat.Get():
			a.closeChat()
		}
	})
}

func (a *App) chatSearchShortcut() {
	if a.searchOpen.Peek() && a.searchScope.Peek() == "chat" {
		if a.searchDialogEl.Valid() {
			a.searchDialogEl.Focus()
		}
		return
	}
	if a.selectedPeer() != nil {
		a.openChatSearch()
		return
	}
	a.focusSearch()
}

func (a *App) editLastMessage() {
	if a.editing.Peek() != nil || a.replyTo.Peek() != nil || strings.TrimSpace(a.draft.Peek()) != "" {
		return
	}
	if m := a.lastEditableOutgoing(); m != nil {
		a.editMessage(m)
	}
}

func (a *App) markCurrentChatUnread() {
	if d := a.selectedDialog(); d != nil {
		a.markDialogUnread(d)
	}
}

func (a *App) mainView() {
	ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Stretch)).Children(func() {
		ui.Show(func() bool {
			return !a.inlineSettings() && (!a.isNarrow() || !a.narrowChat.Get())
		}, func() {
			a.sidebar()
		})
		ui.Show(func() bool { return !a.isNarrow() || a.narrowChat.Get() }, func() {
			ui.Box().Style(
				s.Grow(1), s.Height(s.Fill), s.MinWidth(0),
				s.PaddingTop(func() float32 { return a.titleBarBottom() }),
			).Children(func() {
				ui.Show(func() bool { return a.inlineSettings() }, func() {
					a.settingsView()
				}, func() {
					a.chatWithInfo()
				})
			})
		})
	})
}

func (a *App) chatWithInfo() {
	ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Stretch)).Children(func() {
		ui.Box().Style(s.Grow(1), s.Height(s.Fill), s.MinWidth(0)).Children(func() {
			a.chatArea()
		})
		ui.Show(func() bool { return a.infoOpen.Get() }, func() {
			ui.Box().Style(s.Width(theme.InfoWidth), s.Height(s.Fill), s.NoShrink(true)).Children(func() {
				a.infoView()
			})
		})
	})
}

func (a *App) setInfoOpen(open bool) {
	if open == a.infoOpen.Peek() {
		return
	}
	if open {
		a.infoOpen.Set(true)
		if a.hooks.ResizeMain != nil && a.ctx != nil && a.ctx.Size().Get().Width < 1000 {
			a.infoAddedWidth = theme.InfoWidth
			a.hooks.ResizeMain(a.infoAddedWidth)
		}
		return
	}
	a.infoOpen.Set(false)
	if a.infoAddedWidth != 0 {
		a.hooks.ResizeMain(-a.infoAddedWidth)
		a.infoAddedWidth = 0
	}
}

func (a *App) isNarrow() bool {
	return a.ctx.Size().Get().Width < 640
}

func (a *App) openChat(key model.PeerKey) {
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
	a.selected.Set(string(key))
	a.narrowChat.Set(true)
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

func (a *App) openSettings() {
	if !a.ready.Get() {
		return
	}
	a.settingsOpen.Set(true)
	if a.hooks.OpenWindow == nil {
		a.setInfoOpen(false)
		a.narrowChat.Set(true)
		return
	}
	if a.settingsWin == nil {
		a.settingsWin = a.hooks.OpenWindow(WindowSpec{
			Title:    config.AppDisplay + " · " + i18n.T("settings.title"),
			Width:    960,
			Height:   720,
			OnClosed: a.settingsWindowClosed,
		}, a.settingsWindowView)
	} else {
		a.settingsWin.Focus()
	}
}

func (a *App) closeSettings() {
	a.settingsOpen.Set(false)
	win := a.settingsWin
	a.settingsWin = nil
	a.settingsCtx = nil
	if win != nil {
		win.Close()
	}
}

func (a *App) settingsWindowClosed() {
	a.settingsWin = nil
	a.settingsCtx = nil
	a.settingsOpen.Set(false)
	a.profileOpen.Set(false)
	a.proxyOpen.Set(false)
	a.passcodeOpen.Set(false)
	a.cloudThemesOpen.Set(false)
}

func (a *App) inlineSettings() bool {
	return a.settingsOpen.Get() && a.hooks.OpenWindow == nil
}

func (a *App) toggleInfoPanel() {
	if a.selected.Peek() == "" {
		return
	}
	a.setInfoOpen(!a.infoOpen.Peek())
}

func (a *App) switchChat(delta int) {
	dialogs := a.folderDialogs()
	if len(dialogs) == 0 {
		return
	}
	cur := -1
	key := a.selected.Peek()
	for i, d := range dialogs {
		if string(d.Peer.Key) == key {
			cur = i
			break
		}
	}
	next := 0
	if cur >= 0 {
		next = (cur + delta + len(dialogs)) % len(dialogs)
	}
	a.openChat(dialogs[next].Peer.Key)
}

func (a *App) selectedPeer() *model.Peer {
	key := a.selected.Peek()
	if key == "" {
		return nil
	}
	return a.reg.Peer(model.PeerKey(key))
}

func (a *App) selectedDialog() *model.Dialog {
	key := a.selected.Peek()
	if key == "" {
		return nil
	}
	return a.reg.Dialog(model.PeerKey(key))
}

func (a *App) currentHistory() *model.History {
	key := a.selected.Peek()
	if key == "" {
		return nil
	}
	return a.reg.Histories[model.PeerKey(key)]
}

func (a *App) scrollToEnd() {
	list := a.msgList
	if list == nil {
		return
	}
	if a.ctx == nil {
		return
	}
	a.ctx.After(30*time.Millisecond, func() {
		if list.Valid() {
			list.ScrollToEnd()
		}
	})
}

func (a *App) loadOlder() {
	peer := a.selectedPeer()
	h := a.currentHistory()
	if peer == nil || h == nil || h.Loading || h.LoadedAll || len(h.Messages) == 0 {
		return
	}
	offset := 0
	for _, m := range h.Messages {
		if m.ID > 0 {
			offset = m.ID
			break
		}
	}
	if offset == 0 {
		return
	}
	h.Loading = true
	h.Rebuild()
	a.service.LoadHistory(peer, a.topicIDFor(peer), offset, 50)
}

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
	id := a.service.SendText(peer, text, reply, topicID)
	pending := model.NewMessage()
	pending.ID = -int(id)
	pending.RandomID = id
	pending.Peer = peer.Key
	pending.TopicID = topicID
	if self := a.self(); self != nil {
		pending.From = self.Key
	}
	pending.Date = time.Now()
	pending.Text = text
	pending.Out = true
	pending.ReplyToID = reply
	pending.State = model.StatePending
	a.reg.AddMessage(pending, true)
	a.msgPeer[pending.ID] = peer.Key
	a.draft.Set("")
	a.replyTo.Set(nil)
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
}

func (a *App) copyMessage(m *model.Message) {
	if m == nil || m.Text == "" {
		return
	}
	a.ctx.WriteClipboard(m.Text)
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
		a.attachAction(i18n.T("chat.attach.poll"), iconChart, a.openCreatePoll)
		a.attachAction(i18n.T("chat.attach.todo"), iconCheck, a.openCreateTodo)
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
			topicID := a.topicIDFor(current)
			for _, path := range paths {
				a.service.SendFile(current, path, caption, reply, topicID)
			}
			a.uploading.Set(true)
			a.toast(i18n.T("chat.uploading"))
			a.clearComposerAfterSend(current)
			a.ctx.After(2*time.Second, func() { a.uploading.Set(false) })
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
	for _, c := range []*ui.Context{a.ctx, a.settingsCtx, a.viewerCtx, a.videoCtx} {
		if c != nil {
			theme.ApplyAccent(c, a.cfg.Theme, a.cloudAccent())
		}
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

func (a *App) OnAuth(state graemtg.AuthState) {
	a.starting.Set(false)
	if a.authForm != nil && a.auth.Peek().Step != state.Step {
		a.authForm.err.Set("")
	}
	if state.Step == graemtg.StepCode {
		a.codeResendLeft.Set(state.ResendIn)
	} else {
		a.codeResendLeft.Set(0)
	}
	a.auth.Set(state)
	if !a.ready.Get() {
		a.screen.Set(ScreenAuth)
	}
}

func (a *App) OnQRToken(token graemtg.QRToken) {
	a.qrError.Set("")
	if token.Image == nil {
		a.qrImage.Set(nil)
		a.qrError.Set(i18n.T("auth.qr.error"))
		return
	}
	img := token.Image
	side := int(theme.QRSize - 24)
	scaled := image.NewRGBA(image.Rect(0, 0, side, side))
	xdraw.NearestNeighbor.Scale(scaled, scaled.Bounds(), img, img.Bounds(), xdraw.Over, nil)
	bitmap := ui.NewBitmap(scaled).Pixelated()
	a.qrImage.Set(bitmap)
	a.qrExpires.Set(token.Expires)
}

func (a *App) OnCached(self *model.Peer, peers []*model.Peer, dialogs []*model.Dialog) {
	if a.ready.Peek() && a.connected.Peek() {
		return
	}
	if self != nil {
		self = a.reg.UpsertPeer(self)
		a.reg.Self = self
		a.savedDialog = nil
	}
	a.ready.Set(true)
	a.connected.Set(false)
	a.configured.Set(true)
	a.dialogsLoading.Set(true)
	a.screen.Set(ScreenMain)
	a.starting.Set(false)
	a.OnCache(peers, dialogs)
	a.dialogsLoading.Set(false)
	a.updateBadge()
}

func (a *App) OnReady(self *model.Peer) {
	wasOffline := !a.connected.Get()
	if self != nil {
		self = a.reg.UpsertPeer(self)
		a.reg.Self = self
		a.savedDialog = nil
	}
	a.ready.Set(true)
	a.connected.Set(true)
	a.service.LoadBlockedPeers()
	a.connectSlow.Set(false)
	a.configured.Set(true)
	if a.cfg.CloudThemeID != 0 && len(a.cfg.CloudVariants) == 0 {
		a.service.LoadThemes()
	}
	a.dialogsLoading.Set(true)
	a.screen.Set(ScreenMain)
	a.starting.Set(false)
	a.updateBadge()
	if wasOffline {
		a.resumeOfflineHistories()
	}
}

func (a *App) resumeOfflineHistories() {
	for _, h := range a.reg.Histories {
		if h != nil && !h.Primed && h.Loading {
			h.Loading = false
			h.Rebuild()
		}
	}
	key := model.PeerKey(a.selected.Peek())
	if key == "" {
		return
	}
	if h := a.reg.Histories[key]; h != nil && !h.Primed {
		a.openChat(key)
	}
}

func (a *App) OnLoggedOut() {
	a.starting.Set(false)
	a.infoDialogOpen.Set(false)
	a.highlightPeer.Set("")
	a.highlightQuery.Set("")
	a.stickyDate.Set("")
	a.stopInlineAudio()
	a.closeGIFs()
	a.closeStickers()
	a.resetStickerSets()
	a.cacheStatsLoaded = false
	a.privacyValues = map[string]string{}
	a.privacyAllow = map[string][]model.PrivacyUser{}
	a.privacyDisallow = map[string][]model.PrivacyUser{}
	a.privacyLoaded = false
	a.privacyErr.Set("")
	a.privacyExceptions.open.Set(false)
	a.authorizations.Set(nil)
	a.authsLoaded = false
	a.authsErr.Set("")
	a.twoStepOpen.Set(false)
	a.twoStepEnabled.Set(false)
	a.twoStepHint.Set("")
	a.twoStepHintInput.Set("")
	a.twoStepCurrent.Set("")
	a.twoStepNew.Set("")
	a.twoStepErr.Set("")
	a.twoStepStateReady = false
	a.previewOpen.Set(false)
	a.previewTarget = nil
	a.preview.Set(nil)
	a.inviteLinkOpen.Set(false)
	a.inviteLinkPeer = nil
	a.inviteLinks.Set(nil)
	a.inviteFormOpen.Set(false)
	a.inviteEditing.Set("")
	a.inviteBusy.Set(false)
	a.openedKey = ""
	a.inviteAllAdmins.Set(false)
	a.inviteRequest.Set(false)
	a.sharedOpen.Set(false)
	a.sharedPeer = nil
	a.sharedItems.Set(nil)
	a.sharedGen++
	a.cropOpen.Set(false)
	a.cropImage = nil
	a.cropBitmap.Set(nil)
	a.cropInSettings.Set(false)
	a.cacheMediaFiles.Set(0)
	a.cacheMediaBytes.Set(0)
	a.cacheDBBytes.Set(0)
	a.customEmoji = map[int64]model.Sticker{}
	a.customEmojiLoading = map[int64]bool{}
	a.customEmojiFailed = map[int64]bool{}
	a.customEmojiRev.Set(0)
	a.locked.Set(false)
	a.passcodeEnabled.Set(false)
	a.lockPass.Set("")
	a.reg.Peers = map[model.PeerKey]*model.Peer{}
	a.reg.Histories = map[model.PeerKey]*model.History{}
	a.reg.Dialogs = nil
	a.reg.Self = nil
	a.reg.Unread = 0
	a.reg.DialogsSig.Set(nil)
	a.reg.DialogsSig.Set([]*model.Dialog{})
	a.msgPeer = map[int]model.PeerKey{}
	a.drafts = map[model.PeerKey]string{}
	a.autoDownloads = map[string]bool{}
	a.mapPreviews = map[string]*ui.Signal[*ui.Bitmap]{}
	a.mapFailures = map[string]bool{}
	a.mapRev.Set(0)
	a.downloads.Set(nil)
	a.selected.Set("")
	a.archive.Set(false)
	a.folders.Set(nil)
	a.customFolder.Set(0)
	a.customDialogs.Set(nil)
	a.folderLoading.Set(0)
	a.draft.Set("")
	a.replyTo.Set(nil)
	a.editing.Set(nil)
	a.settingsOpen.Set(false)
	a.setInfoOpen(false)
	a.narrowChat.Set(false)
	a.closePhotoViewer()
	a.viewerPhotos = nil
	a.viewerMsg.Set(nil)
	a.closeVideo()
	a.closeDownloads()
	a.cancelDownloads()
	a.closeFileArchive()
	a.fileArchive.Set(nil)
	a.closeAudio()
	a.closeReactionList()
	a.closeTranslation()
	a.searchOpen.Set(false)
	a.searchScope.Set("global")
	a.searchFilter.Set(model.SearchFilterAll)
	a.searchQuery.Set("")
	a.searchPeer = ""
	a.searchResults.Set(nil)
	a.searchLoading.Set(false)
	a.searchMoreLoading.Set(false)
	a.searchError.Set("")
	a.searchSeq++
	a.jumpID = 0
	a.jumpPeer = ""
	a.jumpContext.Set("")
	a.forwardOpen.Set(false)
	a.forwardQuery.Set("")
	a.forwardMsgs = nil
	a.forwardFrom = ""
	a.scheduleOpen.Set(false)
	a.scheduleText.Set("")
	a.scheduleErr.Set("")
	a.schedulePeer = ""
	a.scheduleReply = 0
	a.scheduleExistingID = 0
	a.scheduledOpen.Set(false)
	a.scheduledMsgs.Set(nil)
	a.scheduledLoading.Set(false)
	a.scheduledPeer = ""
	a.savedDialog = nil
	a.profileOpen.Set(false)
	a.profileFirst.Set("")
	a.profileChecking.Set(false)
	a.profileLast.Set("")
	a.profileBio.Set("")
	a.profileUsername.Set("")
	a.profileErr.Set("")
	a.groupEditOpen.Set(false)
	a.groupTitle.Set("")
	a.groupAbout.Set("")
	a.groupErr.Set("")
	a.groupPeer = ""
	a.membersOpen.Set(false)
	a.members.Set(nil)
	a.membersCount.Set(0)
	a.membersLoading.Set(false)
	a.membersQuery.Set("")
	a.membersPeer = ""
	a.joinOpen.Set(false)
	a.joinRequests.Set(nil)
	a.joinCount.Set(0)
	a.joinLoading.Set(false)
	a.joinPeer = ""
	a.folderEditOpen.Set(false)
	a.folderEditTitle.Set("")
	a.folderEditEmoji.Set("")
	a.folderEditErr.Set("")
	a.folderEditID = 0
	a.folderCreateOpen.Set(false)
	a.folderCreateTitle.Set("")
	a.folderCreateEmoji.Set("")
	a.folderCreateQuery.Set("")
	a.folderCreateSel.Set(nil)
	a.folderCreateErr.Set("")
	a.contactOpen.Set(false)
	a.contactPhone.Set("")
	a.contactFirst.Set("")
	a.contactLast.Set("")
	a.contactErr.Set("")
	a.contactPeer = ""
	a.contactEdit = false
	a.qrImage.Set(nil)
	a.ready.Set(false)
	a.connected.Set(true)
	a.auth.Set(graemtg.AuthState{Step: graemtg.StepWelcome})
	a.screen.Set(ScreenAuth)
	a.authForm.reset()
	a.updateBadge()
}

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
			if d := a.reg.Dialog(peer); d != nil && m.Out && m.ID <= d.ReadOutboxMaxID {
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
		if d := a.reg.Dialog(peer); d != nil && m.Out && m.ID <= d.ReadOutboxMaxID {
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

func (a *App) OpenSettings()            { a.openSettings() }
func (a *App) ToggleInfoPanel()         { a.toggleInfoPanel() }
func (a *App) OpenSearch()              { a.openGlobalSearch() }
func (a *App) Logout()                  { a.logout() }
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
