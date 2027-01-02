package model

import (
	"time"

	"github.com/egoist/mygo/ui"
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
	ID                    int64
	Question              string
	Closed                bool
	Multiple              bool
	Quiz                  bool
	Public                bool
	Creator               bool
	OpenAnswers           bool
	RevotingDisabled      bool
	ShuffleAnswers        bool
	HideResultsUntilClose bool
	SubscribersOnly       bool
	Total                 int
	Answers               []PollAnswer
	Solution              string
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
	RepliesComments    bool
	Replies            int
	TopicID            int
	RepeatPeriod       int
	EditDate           time.Time
	Pinned             bool
	Views              int
	Forwards           int
	FwdFrom            string
	FwdFromPeer        PeerKey
	FwdFromMsgID       int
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

type ChannelStatPoint struct {
	X float64
	Y float64
}

type ChannelStats struct {
	Broadcast  bool
	PeriodFrom time.Time
	PeriodTo   time.Time
	Metrics    []ChannelStatMetric
	Graph      []ChannelStatPoint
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
