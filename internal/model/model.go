package model

import (
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
)

type SearchFilter string

const (
	SearchFilterAll    SearchFilter = "all"
	SearchFilterPhotos SearchFilter = "photos"
	SearchFilterVideos SearchFilter = "videos"
	SearchFilterMedia  SearchFilter = "media"
	SearchFilterFiles  SearchFilter = "files"
	SearchFilterLinks  SearchFilter = "links"
	SearchFilterVoice  SearchFilter = "voice"
	SearchFilterAudio  SearchFilter = "audio"
)

// ForwardOptions are the choices made in a forward dialog.
type ForwardOptions struct {
	DropAuthor   bool
	DropCaptions bool
	Silent       bool
}

type SearchOptions struct {
	Filter   SearchFilter
	From     PeerKey
	MinDate  time.Time
	MaxDate  time.Time
	FolderID int
}

type JoinRequest struct {
	User  *Peer
	About string
	Date  time.Time
}

type ExportedInvite struct {
	Link          string
	Title         string
	Revoked       bool
	Permanent     bool
	RequestNeeded bool
	Usage         int
	UsageLimit    int
	Requested     int
	Date          time.Time
	ExpireDate    time.Time
}

type FolderFilters struct {
	Contacts        bool
	NonContacts     bool
	Groups          bool
	Broadcasts      bool
	Bots            bool
	ExcludeMuted    bool
	ExcludeRead     bool
	ExcludeArchived bool
	IncludePeers    []PeerKey
	ExcludePeers    []PeerKey
}

type Folder struct {
	ID       int
	Title    string
	Emoticon string
	Color    int
	HasColor bool
	Filters  FolderFilters
}

type CloudTheme struct {
	ID            int64
	Title         string
	Base          string
	Mode          string
	Accent        int
	MessageColors []int
	Wallpaper     MediaLocation
	HasWallpaper  bool
	Variants      []CloudThemeVariant
}

type CloudThemeVariant struct {
	Base          string
	Mode          string
	Accent        int
	MessageColors []int
	Wallpaper     MediaLocation
	HasWallpaper  bool
}

type Account struct {
	ID       int64
	Title    string
	Username string
	Active   bool
}

type Topic struct {
	ID          int
	Title       string
	IconColor   int
	IconEmojiID int64
	Closed      bool
	Pinned      bool
	Unread      int
	TopMessage  int
}

type PeerKind uint8

const (
	PeerUser PeerKind = iota + 1
	PeerChat
	PeerChannel
	PeerSelf
)

type PeerKey string

func UserKey(id int64) PeerKey    { return PeerKey("user:" + strconv.FormatInt(id, 10)) }
func ChatKey(id int64) PeerKey    { return PeerKey("chat:" + strconv.FormatInt(id, 10)) }
func ChannelKey(id int64) PeerKey { return PeerKey("channel:" + strconv.FormatInt(id, 10)) }
func SelfKey() PeerKey            { return PeerKey("self") }

func (k PeerKey) Valid() bool { return k != "" }

func (k PeerKey) Kind() PeerKind {
	switch {
	case strings.HasPrefix(string(k), "user:"):
		return PeerUser
	case strings.HasPrefix(string(k), "chat:"):
		return PeerChat
	case strings.HasPrefix(string(k), "channel:"):
		return PeerChannel
	default:
		return PeerSelf
	}
}

func (k PeerKey) ID() int64 {
	i := strings.LastIndexByte(string(k), ':')
	if i < 0 {
		return 0
	}
	id, _ := strconv.ParseInt(string(k)[i+1:], 10, 64)
	return id
}

type AdminRights struct {
	ChangeInfo            bool
	PostMessages          bool
	EditMessages          bool
	DeleteMessages        bool
	BanUsers              bool
	InviteUsers           bool
	PinMessages           bool
	AddAdmins             bool
	Anonymous             bool
	ManageCall            bool
	Other                 bool
	ManageTopics          bool
	PostStories           bool
	EditStories           bool
	DeleteStories         bool
	ManageDirectMessages  bool
	ManageRanks           bool
	ManageLinkedPeers     bool
	ManageWelcomeMessages bool
}

func DefaultAdminRights() AdminRights {
	return AdminRights{
		ChangeInfo:     true,
		DeleteMessages: true,
		BanUsers:       true,
		InviteUsers:    true,
		PinMessages:    true,
		ManageCall:     true,
		Other:          true,
	}
}

type BotCommand struct {
	Command     string
	Description string
}

type Peer struct {
	Key             PeerKey
	Kind            PeerKind
	ID              int64
	AccessHash      int64
	Title           string
	FirstName       string
	LastName        string
	Username        string
	Phone           string
	Bio             string
	Note            string
	IsAdmin         bool
	IsCreator       bool
	AdminRights     AdminRights
	AdminRank       string
	PhotoID         int64
	PhotoDCID       int
	PhotoStripped   []byte
	Online          bool
	Blocked         bool
	LastSeen        time.Time
	Members         int
	SlowModeSeconds int
	IsBot           bool
	IsSelf          bool
	IsVerified      bool
	IsDeleted       bool
	IsChannel       bool
	IsGroup         bool
	Left            bool
	WriteKnown      bool
	CanPostMessages bool
	AllowTexts      bool
	AllowMedia      bool
	AllowStickers   bool
	AllowGifs       bool
	AllowInline     bool
	AllowPolls      bool
	IsContact       bool
	MutualContact   bool
	IsCloseFriend   bool
	IsForum         bool
	IsSupport       bool
	IsPremium       bool
	IsScam          bool
	IsFake          bool
	PhotoHasVideo   bool
	LangCode        string
	InviteLink      string
	LinkedChatID    int64
	Date            int
	Version         int
	Usernames       []string
	BotCommands     []BotCommand
	BotMenuText     string
	BotMenuURL      string
	BotMenuCommands bool
	BotPrivacyURL   string
	Sig             *ui.Signal[int]
}

func (p *Peer) Touch() {
	if p != nil && p.Sig != nil {
		p.Sig.Update(func(v int) int { return v + 1 })
	}
}

func (p *Peer) canPostBroadcast() bool {
	if p == nil {
		return false
	}
	if p.CanPostMessages || p.IsCreator {
		return true
	}
	return p.IsAdmin && p.AdminRights.PostMessages
}

func (p *Peer) CanSendAnyMessage() bool {
	if p == nil || p.Left {
		return false
	}
	if p.Kind == PeerChannel && p.IsChannel {
		return p.canPostBroadcast()
	}
	if p.Kind == PeerUser {
		return !p.Blocked
	}
	if !p.WriteKnown {
		return true
	}
	return p.AllowTexts || p.AllowMedia || p.AllowStickers || p.AllowGifs || p.AllowInline || p.AllowPolls
}

func (p *Peer) CanSendText() bool {
	if p == nil || p.Left {
		return false
	}
	if p.Kind == PeerChannel && p.IsChannel {
		return p.canPostBroadcast()
	}
	if p.Kind == PeerUser {
		return !p.Blocked
	}
	if !p.WriteKnown {
		return true
	}
	return p.AllowTexts
}

func (p *Peer) CanSendMedia() bool {
	if p == nil || p.Left {
		return false
	}
	if p.Kind == PeerChannel && p.IsChannel {
		return p.canPostBroadcast()
	}
	if p.Kind == PeerUser {
		return !p.Blocked
	}
	if !p.WriteKnown {
		return true
	}
	return p.AllowMedia
}

func (p *Peer) DisplayName() string {
	if p == nil {
		return ""
	}
	if p.Title != "" {
		return p.Title
	}
	if p.Username != "" {
		return "@" + p.Username
	}
	return string(p.Key)
}

func (p *Peer) Initials() string {
	name := p.DisplayName()
	if name == "" {
		return "?"
	}
	fields := strings.Fields(name)
	if len(fields) == 0 {
		return "?"
	}
	if len(fields) == 1 {
		r := []rune(fields[0])
		if len(r) > 0 {
			return strings.ToUpper(string(r[0]))
		}
		return "?"
	}
	return strings.ToUpper(string([]rune(fields[0])[:1]) + string([]rune(fields[1])[:1]))
}

type Dialog struct {
	Peer            *Peer
	Pinned          bool
	Muted           bool
	Unread          int
	Mentions        int
	UnreadReactions int
	UnreadPollVotes int
	ReadInboxMaxID  int
	ReadOutboxMaxID int
	TopMessageID    int
	LastText        string
	LastSender      string
	LastDate        time.Time
	LastOut         bool
	LastKind        string
	FolderID        int
	TTLPeriod       int
	MuteUntil       time.Time
	NotifySilent    bool
	ShowPreviews    bool
	NotifySound     bool
	StoriesMuted    bool
	Draft           string
	DraftReplyTo    int
	DraftEntities   []Entity
	AIStyle         *AIComposeStyle
	Sig             *ui.Signal[int]
}

type NotifySettings struct {
	MuteUntil    time.Time
	ShowPreviews bool
	Sound        bool
	SoundSet     bool
	StoriesMuted bool
	StoriesSet   bool
}

func NewDialog(p *Peer) *Dialog {
	return &Dialog{Peer: p, ShowPreviews: true, NotifySound: true, Sig: ui.NewSignal(0)}
}

func (d *Dialog) ApplyNotify(s NotifySettings) {
	if d == nil {
		return
	}
	d.MuteUntil = s.MuteUntil
	d.Muted = !s.MuteUntil.IsZero() && s.MuteUntil.After(time.Now())
	d.ShowPreviews = s.ShowPreviews
	d.NotifySound = s.Sound
	if s.StoriesSet {
		d.StoriesMuted = s.StoriesMuted
	}
	d.Touch()
}

func (d *Dialog) NotifySettings() NotifySettings {
	if d == nil {
		return NotifySettings{ShowPreviews: true, Sound: true}
	}
	until := d.MuteUntil
	if !d.Muted {
		until = time.Time{}
	}
	return NotifySettings{MuteUntil: until, ShowPreviews: d.ShowPreviews, Sound: d.NotifySound, StoriesMuted: d.StoriesMuted, StoriesSet: true}
}

func (d *Dialog) MutedAt(now time.Time) bool {
	if d == nil || !d.Muted {
		return false
	}
	return d.MuteUntil.IsZero() || d.MuteUntil.After(now)
}

func (d *Dialog) Touch() {
	if d != nil && d.Sig != nil {
		d.Sig.Update(func(v int) int { return v + 1 })
	}
	if d != nil && d.Peer != nil {
		d.Peer.Touch()
	}
}

func (d *Dialog) TimeLabel(now time.Time) string {
	return TimeLabel(d.LastDate, now)
}

type CallState string

const (
	CallIdle       CallState = ""
	CallCalling    CallState = "calling"
	CallConnecting CallState = "connecting"
	CallConnected  CallState = "connected"
	CallIncoming   CallState = "incoming"
	CallEnded      CallState = "ended"
)

type MessageButton struct {
	Text     string
	URL      string
	WebApp   bool
	Callback []byte
	CopyText string
	SendText string
}

type MessageState uint8

const (
	StateSent MessageState = iota
	StatePending
	StateRead
	StateFailed
)

type EntityKind uint8

const (
	EntityBold EntityKind = iota + 1
	EntityItalic
	EntityUnderline
	EntityStrike
	EntityCode
	EntityPre
	EntityBlockquote
	EntitySpoiler
	EntityLink
	EntityMention
	EntityHashtag
	EntityEmail
	EntityPhone
	EntityCustomEmoji
)

type Entity struct {
	Kind   EntityKind
	Offset int
	Length int
	URL    string
	UserID int64
}

type MediaKind uint8

const (
	MediaNone MediaKind = iota
	MediaPhoto
	MediaVideo
	MediaVoice
	MediaAudio
	MediaSticker
	MediaFile
	MediaWebPage
	MediaUnsupported
	MediaGif
	MediaPoll
	MediaGeo
	MediaVenue
	MediaContact
	MediaTodo
	MediaDice
	MediaGame
	MediaInvoice
	MediaGiveaway
	MediaGiveawayResults
	MediaStory
	MediaPaidMedia
)

type MediaLocationKind uint8

const (
	LocationNone MediaLocationKind = iota
	LocationPhoto
	LocationDocument
	LocationPeerPhoto
)

type MediaLocation struct {
	Kind          MediaLocationKind
	Peer          PeerKey
	PhotoID       int64
	AccessHash    int64
	FileReference []byte
	ThumbSize     string
	DCID          int
}

type PollAnswer struct {
	Text    string
	Option  []byte
	Voters  int
	Chosen  bool
	Correct bool
}

type StickerSet struct {
	ID         int64
	AccessHash int64
	Title      string
	ShortName  string
	Count      int
}

type Sticker struct {
	DocumentID    int64
	AccessHash    int64
	FileReference []byte
	Emoji         string
	MimeType      string
	Width         int
	Height        int
	Thumb         MediaLocation
	Location      MediaLocation
}

type InlineResult struct {
	ID          string
	Type        string
	Title       string
	Description string
	ThumbURL    string
}

type InlineResults struct {
	QueryID           int64
	NextOffset        string
	SwitchPMText      string
	SwitchPMStart     string
	SwitchWebViewText string
	SwitchWebViewURL  string
	Results           []InlineResult
}

type Poll struct {
	ID       int64
	Question string
	Closed   bool
	Multiple bool
	Quiz     bool
	Public   bool
	Total    int
	Answers  []PollAnswer
	Solution string
}

type TodoItem struct {
	ID   int
	Text string
	Done bool
}

type TodoList struct {
	Title             string
	Items             []TodoItem
	OthersCanAppend   bool
	OthersCanComplete bool
}

type PollDraft struct {
	Question       string
	Options        []string
	Anonymous      bool
	Multiple       bool
	Quiz           bool
	CorrectAnswers []int
	Solution       string
}

type TodoDraft struct {
	Title             string
	Items             []string
	OthersCanAppend   bool
	OthersCanComplete bool
}

type Media struct {
	Kind              MediaKind
	Poll              *Poll
	Todo              *TodoList
	GeoLat            float64
	GeoLong           float64
	VenueTitle        string
	VenueAddress      string
	ContactName       string
	ContactFirst      string
	ContactLast       string
	ContactPhone      string
	Location          MediaLocation
	Thumb             MediaLocation
	FileName          string
	MimeType          string
	Size              int64
	Width             int
	Height            int
	Duration          int
	Waveform          []uint8
	Title             string
	Description       string
	SiteName          string
	URL               string
	WebPageType       string
	Author            string
	DiceValue         int
	DiceEmoticon      string
	GameID            int64
	GameAccessHash    int64
	GameShortName     string
	Currency          string
	TotalAmount       int64
	ReceiptMsgID      int
	InvoiceTest       bool
	ShippingRequested bool
	GiveawayQuantity  int
	GiveawayMonths    int
	GiveawayStars     int64
	GiveawayUntil     time.Time
	GiveawayWinners   int
	GiveawayUnclaimed int
	GiveawayRefunded  bool
	GiveawayOnlyNew   bool
	StoryPeer         PeerKey
	StoryID           int
	StoryMention      bool
	Spoiler           bool
	PaidStars         int64
	PaidCount         int
	PaidUnlocked      bool
	PaidItems         []Media
	HasLiveVideo      bool
	LiveVideo         MediaLocation
	LiveSize          int64
	LiveDuration      int
}

func (m Media) Label() string {
	switch m.Kind {
	case MediaPhoto:
		return "Photo"
	case MediaVideo:
		return "Video"
	case MediaVoice:
		return "Voice message"
	case MediaAudio:
		return "Audio"
	case MediaSticker:
		return "Sticker"
	case MediaGif:
		return "GIF"
	case MediaPoll:
		return "Poll"
	case MediaGeo:
		return "Location"
	case MediaVenue:
		return "Venue"
	case MediaContact:
		return "Contact"
	case MediaTodo:
		return "To-do list"
	case MediaFile:
		return "File"
	case MediaWebPage:
		return "Web page"
	case MediaDice:
		return "Dice"
	case MediaGame:
		return "Game"
	case MediaInvoice:
		return "Invoice"
	case MediaGiveaway:
		return "Giveaway"
	case MediaGiveawayResults:
		return "Giveaway results"
	case MediaStory:
		return "Story"
	case MediaPaidMedia:
		return "Paid media"
	default:
		return "Message"
	}
}

type ServiceActionKind uint8

const (
	ServiceActionUnknown ServiceActionKind = iota
	ServiceActionChatCreate
	ServiceActionChannelCreate
	ServiceActionChatEditTitle
	ServiceActionChatAddUser
	ServiceActionChatDeleteUser
	ServiceActionChatJoinedByLink
	ServiceActionChatJoinedByRequest
	ServiceActionChatJoinedViaCommunity
	ServiceActionChatMigrateTo
	ServiceActionChannelMigrateFrom
	ServiceActionChatEditPhoto
	ServiceActionChatDeletePhoto
	ServiceActionPinMessage
	ServiceActionHistoryClear
	ServiceActionSetTTL
	ServiceActionPhoneCall
	ServiceActionGroupCall
	ServiceActionGroupCallScheduled
	ServiceActionGiftPremium
	ServiceActionGiftStars
	ServiceActionGiftTon
)

type ServiceAction struct {
	Kind         ServiceActionKind
	Title        string
	Users        []PeerKey
	Target       PeerKey
	Period       int
	CallVideo    bool
	CallDuration int
	CallMissed   bool
	CallBusy     bool
	ScheduleDate time.Time
	GiftDays     int
	GiftStars    int64
	GiftAmount   int64
	GiftCurrency string
}

type Message struct {
	ID                 int
	Peer               PeerKey
	From               PeerKey
	Date               time.Time
	Text               string
	Entities           []Entity
	Out                bool
	ReplyToID          int
	TopicID            int
	RepeatPeriod       int
	EditDate           time.Time
	Pinned             bool
	Views              int
	Forwards           int
	FwdFrom            string
	ViaBot             PeerKey
	PostAuthor         string
	GroupedID          int64
	Media              Media
	Service            bool
	ServiceKind        string
	ServiceText        string
	ServiceAction      ServiceAction
	TTLPeriod          int
	StoryID            int
	StoryAreas         []StoryArea
	State              MessageState
	RandomID           int64
	Reactions          []MessageReaction
	Translation        string
	TranslationLang    string
	TranslationErr     string
	TranslationLoading bool
	ShowTranslation    bool
	MediaRevealed      bool
	SpoilersRevealed   bool
	Transcript         string
	TranscriptLoading  bool
	TranscriptErr      string
	ShowTranscript     bool
	Summary            string
	SummaryLoading     bool
	SummaryErr         string
	ShowSummary        bool
	Sponsored          bool
	SponsoredData      *SponsoredMessage
	Buttons            [][]MessageButton
	Rev                *ui.Signal[int]
}

type PrivacyUser struct {
	ID         int64
	AccessHash int64
	Title      string
}

type PrivacySetting struct {
	Key      string
	Value    string
	Allow    []PrivacyUser
	Disallow []PrivacyUser
}

type PeerPreview struct {
	Peer          *Peer
	Title         string
	About         string
	Members       int
	Photo         Media
	InviteHash    string
	RequestNeeded bool
	Unavailable   bool
	Messages      []*Message
}

type Passkey struct {
	ID   string
	Name string
	Date time.Time
}

type TwoStepState struct {
	Enabled      bool
	Hint         string
	HasRecovery  bool
	LoginEmail   string
	PendingEmail string
	Passkeys     []Passkey
}

type Authorization struct {
	Hash            int64
	Current         bool
	DeviceModel     string
	Platform        string
	SystemVersion   string
	AppName         string
	AppVersion      string
	IP              string
	Country         string
	PasswordPending bool
	DateCreated     time.Time
	DateActive      time.Time
}

type MessageReaction struct {
	Emoji      string
	DocumentID int64
	Count      int
	Chosen     bool
}

type ReactionUser struct {
	Peer       *Peer
	Emoji      string
	DocumentID int64
	Date       time.Time
}

func NewMessage() *Message {
	return &Message{Rev: ui.NewSignal(0)}
}

func (m *Message) Touch() {
	if m != nil && m.Rev != nil {
		m.Rev.Update(func(v int) int { return v + 1 })
	}
}

func (m *Message) Copy() *Message {
	if m == nil {
		return nil
	}
	cp := *m
	cp.Entities = append([]Entity(nil), m.Entities...)
	cp.Reactions = append([]MessageReaction(nil), m.Reactions...)
	return &cp
}

func (m *Message) IsService() bool { return m != nil && m.Service }

type MessageEffect struct {
	ID      int64
	Emoji   string
	Premium bool
}

type ChannelStatMetric struct {
	Key      string
	Current  float64
	Previous float64
	Percent  bool
}

type ChannelTopMember struct {
	Peer  PeerKey
	Value int64
}

type ChannelStats struct {
	Broadcast  bool
	PeriodFrom time.Time
	PeriodTo   time.Time
	Metrics    []ChannelStatMetric
	TopMembers []ChannelTopMember
}

type ChannelBoosts struct {
	Level              int
	Boosts             int
	CurrentLevelBoosts int
	NextLevelBoosts    int
	MyBoost            bool
	GiftBoosts         int
	BoostURL           string
}

type StoryViewer struct {
	Peer  PeerKey
	Date  time.Time
	Emoji string
}

type StoryViews struct {
	ViewsCount     int
	ForwardsCount  int
	ReactionsCount int
	Viewers        []StoryViewer
}

type Comments struct {
	DiscussionPeer *Peer
	RootID         int
	Messages       []*Message
	Total          int
}

type WebAuthorization struct {
	Hash        int64
	BotID       int64
	BotTitle    string
	Domain      string
	Browser     string
	Platform    string
	DateCreated time.Time
	DateActive  time.Time
	IP          string
	Region      string
}
