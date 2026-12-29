package model

import (
	"fmt"
	"sort"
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

type Folder struct {
	ID       int
	Title    string
	Emoticon string
	Color    int
	HasColor bool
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

type Peer struct {
	Key           PeerKey
	Kind          PeerKind
	ID            int64
	AccessHash    int64
	Title         string
	FirstName     string
	LastName      string
	Username      string
	Phone         string
	Bio           string
	Note          string
	IsAdmin       bool
	IsCreator     bool
	AdminRights   AdminRights
	AdminRank     string
	PhotoID       int64
	PhotoDCID     int
	PhotoStripped []byte
	Online        bool
	Blocked       bool
	LastSeen      time.Time
	Members       int
	IsBot         bool
	IsSelf        bool
	IsVerified    bool
	IsDeleted     bool
	IsChannel     bool
	IsGroup       bool
	IsContact     bool
	MutualContact bool
	IsForum       bool
	IsSupport     bool
	IsPremium     bool
	IsScam        bool
	IsFake        bool
	PhotoHasVideo bool
	LangCode      string
	InviteLink    string
	LinkedChatID  int64
	Date          int
	Version       int
	Usernames     []string
	Sig           *ui.Signal[int]
}

func (p *Peer) Touch() {
	if p != nil && p.Sig != nil {
		p.Sig.Update(func(v int) int { return v + 1 })
	}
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
	Draft           string
	DraftReplyTo    int
	DraftEntities   []Entity
	Sig             *ui.Signal[int]
}

type NotifySettings struct {
	MuteUntil    time.Time
	ShowPreviews bool
	Sound        bool
	SoundSet     bool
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
	return NotifySettings{MuteUntil: until, ShowPreviews: d.ShowPreviews, Sound: d.NotifySound}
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
	QueryID    int64
	NextOffset string
	Results    []InlineResult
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
	PostAuthor         string
	GroupedID          int64
	Media              Media
	Service            bool
	ServiceKind        string
	ServiceText        string
	ServiceAction      ServiceAction
	TTLPeriod          int
	State              MessageState
	RandomID           int64
	Reactions          []MessageReaction
	Translation        string
	TranslationLang    string
	TranslationErr     string
	TranslationLoading bool
	ShowTranslation    bool
	MediaRevealed      bool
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

type TwoStepState struct {
	Enabled bool
	Hint    string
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

type ChatRowKind uint8

const (
	RowTop ChatRowKind = iota + 1
	RowDate
	RowUnread
	RowMessage
)

type GroupPosition uint8

const (
	GroupSingle GroupPosition = iota
	GroupFirst
	GroupMiddle
	GroupLast
)

type ChatRow struct {
	Kind       ChatRowKind
	Key        string
	Date       time.Time
	Msg        *Message
	Album      []*Message
	Group      GroupPosition
	ShowAvatar bool
	ShowSender bool
	Selecting  bool
	Selected   bool
	Peer       *Peer
	Unread     int
}

type History struct {
	Peer           *Peer
	TopicID        int
	Messages       []*Message
	Rows           []ChatRow
	RowsSig        *ui.Signal[[]ChatRow]
	LoadedAll      bool
	Primed         bool
	Loading        bool
	Generation     int
	ReadInboxMaxID int
	Typing         map[PeerKey]time.Time
	TypingNames    map[PeerKey]string
	TopID          int
	Selecting      bool
	Selected       map[int]bool
}

func NewHistory(p *Peer) *History {
	h := &History{
		Peer:        p,
		RowsSig:     ui.NewSignalFunc[[]ChatRow](nil, rowsEqual),
		Typing:      map[PeerKey]time.Time{},
		TypingNames: map[PeerKey]string{},
		Selected:    map[int]bool{},
	}
	return h
}

func (h *History) MessageByID(id int) *Message {
	for _, m := range h.Messages {
		if m.ID == id {
			return m
		}
	}
	return nil
}

func (h *History) Rebuild() {
	h.Rows = BuildRows(h)
	h.RowsSig.Set(h.Rows)
}

func (h *History) TouchMessage(id int) {
	if m := h.MessageByID(id); m != nil {
		m.Touch()
	}
}

func (h *History) StartSelection(id int) {
	h.StartSelectionIDs([]int{id})
}

func (h *History) StartSelectionIDs(ids []int) {
	if h == nil {
		return
	}
	h.Selecting = true
	if h.Selected == nil {
		h.Selected = map[int]bool{}
	}
	for _, id := range ids {
		if id > 0 {
			h.Selected[id] = true
		}
	}
	h.Rebuild()
}

func (h *History) ToggleSelectionIDs(ids []int) {
	if h == nil || !h.Selecting {
		return
	}
	if h.Selected == nil {
		h.Selected = map[int]bool{}
	}
	all := len(ids) > 0
	for _, id := range ids {
		if id <= 0 || !h.Selected[id] {
			all = false
			break
		}
	}
	for _, id := range ids {
		if id <= 0 {
			continue
		}
		if all {
			delete(h.Selected, id)
		} else {
			h.Selected[id] = true
		}
	}
	h.Rebuild()
}

func (h *History) ToggleSelection(id int) {
	if h == nil || id <= 0 || !h.Selecting {
		return
	}
	if h.Selected == nil {
		h.Selected = map[int]bool{}
	}
	if h.Selected[id] {
		delete(h.Selected, id)
	} else {
		h.Selected[id] = true
	}
	h.Rebuild()
}

func (h *History) ClearSelection() {
	if h == nil {
		return
	}
	h.Selecting = false
	h.Selected = map[int]bool{}
	h.Rebuild()
}

func (h *History) SelectedMessages() []*Message {
	if h == nil || len(h.Selected) == 0 {
		return nil
	}
	out := make([]*Message, 0, len(h.Selected))
	for _, m := range h.Messages {
		if m != nil && h.Selected[m.ID] {
			out = append(out, m)
		}
	}
	return out
}

type Registry struct {
	Peers      map[PeerKey]*Peer
	Dialogs    []*Dialog
	DialogsSig *ui.Signal[[]*Dialog]
	Histories  map[PeerKey]*History
	Self       *Peer
	Unread     int
}

func NewRegistry() *Registry {
	return &Registry{
		Peers:      map[PeerKey]*Peer{},
		Histories:  map[PeerKey]*History{},
		DialogsSig: ui.NewSignalFunc[[]*Dialog](nil, dialogsEqual),
	}
}

func (r *Registry) UpsertPeer(p *Peer) *Peer {
	if p == nil {
		return nil
	}
	if p.Key == "" {
		return nil
	}
	cur, ok := r.Peers[p.Key]
	if !ok {
		if p.Sig == nil {
			p.Sig = ui.NewSignal(0)
		}
		r.Peers[p.Key] = p
		return p
	}
	mergePeer(cur, p)
	cur.Touch()
	return cur
}

func mergePeer(dst, src *Peer) {
	if src.Kind != 0 {
		dst.Kind = src.Kind
	}
	if src.ID != 0 {
		dst.ID = src.ID
	}
	if src.AccessHash != 0 {
		dst.AccessHash = src.AccessHash
	}
	if src.Title != "" {
		dst.Title = src.Title
	}
	if src.FirstName != "" {
		dst.FirstName = src.FirstName
	}
	if src.LastName != "" {
		dst.LastName = src.LastName
	}
	if src.Username != "" {
		dst.Username = src.Username
	}
	if src.Phone != "" {
		dst.Phone = src.Phone
	}
	if src.Bio != "" {
		dst.Bio = src.Bio
	}
	if src.Note != "" {
		dst.Note = src.Note
	}
	if src.PhotoID != 0 {
		dst.PhotoID = src.PhotoID
	}
	if src.PhotoDCID != 0 {
		dst.PhotoDCID = src.PhotoDCID
	}
	if len(src.PhotoStripped) > 0 {
		dst.PhotoStripped = append([]byte(nil), src.PhotoStripped...)
	}
	if src.Members != 0 {
		dst.Members = src.Members
	}
	if src.LastSeen.After(dst.LastSeen) {
		dst.LastSeen = src.LastSeen
	}
	if src.Online {
		dst.Online = true
	}
	if src.Blocked {
		dst.Blocked = true
	}
	if src.IsBot {
		dst.IsBot = true
	}
	if src.IsSelf {
		dst.IsSelf = true
	}
	if src.IsVerified {
		dst.IsVerified = true
	}
	if src.IsDeleted {
		dst.IsDeleted = true
	}
	if src.IsChannel {
		dst.IsChannel = true
	}
	if src.IsGroup {
		dst.IsGroup = true
	}
	if src.IsContact {
		dst.IsContact = true
	}
	if src.MutualContact {
		dst.MutualContact = true
	}
	if src.IsForum {
		dst.IsForum = true
	}
	if src.IsSupport {
		dst.IsSupport = true
	}
	if src.IsPremium {
		dst.IsPremium = true
	}
	if src.IsScam {
		dst.IsScam = true
	}
	if src.IsFake {
		dst.IsFake = true
	}
	if src.PhotoHasVideo {
		dst.PhotoHasVideo = true
	}
	if src.LangCode != "" {
		dst.LangCode = src.LangCode
	}
	if src.InviteLink != "" {
		dst.InviteLink = src.InviteLink
	}
	if src.LinkedChatID != 0 {
		dst.LinkedChatID = src.LinkedChatID
	}
	if src.Date != 0 {
		dst.Date = src.Date
	}
	if src.Version != 0 {
		dst.Version = src.Version
	}
	if len(src.Usernames) > 0 {
		dst.Usernames = append([]string(nil), src.Usernames...)
	}
}

func (r *Registry) Peer(key PeerKey) *Peer {
	if key == "" {
		return nil
	}
	return r.Peers[key]
}

func (r *Registry) Dialog(key PeerKey) *Dialog {
	for _, d := range r.Dialogs {
		if d.Peer != nil && d.Peer.Key == key {
			return d
		}
	}
	return nil
}

func (r *Registry) History(key PeerKey) *History {
	if h, ok := r.Histories[key]; ok {
		return h
	}
	p := r.Peer(key)
	if p == nil {
		return nil
	}
	h := NewHistory(p)
	r.Histories[key] = h
	return h
}

func (r *Registry) EnsureHistory(key PeerKey) *History {
	if h := r.History(key); h != nil {
		return h
	}
	p := r.Peer(key)
	if p == nil {
		p = &Peer{Key: key, Kind: key.Kind(), ID: key.ID(), Sig: ui.NewSignal(0)}
		r.Peers[key] = p
	}
	h := NewHistory(p)
	r.Histories[key] = h
	return h
}

func (r *Registry) SetDialogs(dialogs []*Dialog) {
	r.Dialogs = dialogs
	r.SortDialogs()
	r.DialogsSig.Set(r.Dialogs)
}

func LessMessage(a, b *Message) bool {
	if a == nil || b == nil {
		return a != nil
	}
	if (a.ID < 0) != (b.ID < 0) {
		return a.ID >= 0
	}
	if a.ID != b.ID {
		return a.ID < b.ID
	}
	return a.Date.Before(b.Date)
}

func (r *Registry) SortDialogs() {
	sort.SliceStable(r.Dialogs, func(i, j int) bool {
		a, b := r.Dialogs[i], r.Dialogs[j]
		if a.Pinned != b.Pinned {
			return a.Pinned
		}
		if !a.LastDate.Equal(b.LastDate) {
			return a.LastDate.After(b.LastDate)
		}
		return a.TopMessageID > b.TopMessageID
	})
	r.CountUnread()
	r.DialogsSig.Set(r.Dialogs)
}

func (r *Registry) CountUnread() {
	r.Unread = 0
	for _, d := range r.Dialogs {
		if d != nil && !d.Muted {
			r.Unread += d.Unread
		}
	}
}

func (r *Registry) BumpDialogs() {
	r.SortDialogs()
}

func (r *Registry) BumpDialogFromMessage(m *Message) {
	if m == nil || m.Peer == "" {
		return
	}
	h := r.EnsureHistory(m.Peer)
	if h == nil {
		return
	}
	r.updateDialogFromMessage(h, m)
}

func (r *Registry) AddMessage(m *Message, bump bool) {
	if m == nil || m.Peer == "" {
		return
	}
	h := r.EnsureHistory(m.Peer)
	if existing := h.MessageByID(m.ID); existing != nil {
		rev := existing.Rev
		*existing = *m
		if rev != nil {
			existing.Rev = rev
		}
		existing.Touch()
		if bump {
			r.updateDialogFromMessage(h, m)
		}
		h.Rebuild()
		return
	}
	idx := len(h.Messages)
	for i, old := range h.Messages {
		if old.ID > m.ID && m.ID > 0 {
			idx = i
			break
		}
	}
	h.Messages = append(h.Messages, nil)
	copy(h.Messages[idx+1:], h.Messages[idx:])
	h.Messages[idx] = m
	if m.ID > h.TopID {
		h.TopID = m.ID
	}
	if bump {
		r.updateDialogFromMessage(h, m)
	}
	h.Rebuild()
}

func (r *Registry) updateDialogFromMessage(h *History, m *Message) {
	d := r.Dialog(m.Peer)
	if d == nil {
		d = NewDialog(h.Peer)
		d.Peer = h.Peer
		r.Dialogs = append(r.Dialogs, d)
	}
	if m.ID < 0 {
		d.LastDate = m.Date
		d.LastOut = m.Out
		d.LastKind = lastKind(m)
		d.LastText = DialogPreviewText(m)
		d.LastSender = ""
		d.Touch()
		r.SortDialogs()
		return
	}
	if m.ID >= d.TopMessageID {
		d.TopMessageID = m.ID
		d.LastDate = m.Date
		d.LastOut = m.Out
		d.LastKind = lastKind(m)
		d.LastText = DialogPreviewText(m)
		d.LastSender = ""
		if !m.Out && h.Peer != nil && h.Peer.IsGroup {
			if from := r.Peer(m.From); from != nil {
				d.LastSender = from.DisplayName()
			}
		}
		if !m.Out && !m.Service && m.ID > d.ReadInboxMaxID {
			d.Unread++
		}
	}
	d.Touch()
	r.SortDialogs()
}

func lastKind(m *Message) string {
	if m == nil {
		return ""
	}
	if m.Service {
		return "service"
	}
	switch m.Media.Kind {
	case MediaPhoto:
		return "photo"
	case MediaVideo:
		return "video"
	case MediaVoice:
		return "voice"
	case MediaAudio:
		return "audio"
	case MediaSticker:
		return "sticker"
	case MediaGif:
		return "gif"
	case MediaPoll:
		return "poll"
	case MediaGeo:
		return "location"
	case MediaVenue:
		return "venue"
	case MediaContact:
		return "contact"
	case MediaTodo:
		return "todo"
	case MediaFile:
		return "file"
	case MediaWebPage:
		return "webpage"
	}
	return ""
}

func (r *Registry) RemoveMessages(peer PeerKey, ids []int) {
	h := r.Histories[peer]
	if h == nil {
		return
	}
	if len(ids) == 0 {
		h.Messages = nil
		h.LoadedAll = false
	} else {
		rm := make(map[int]bool, len(ids))
		for _, id := range ids {
			rm[id] = true
		}
		out := h.Messages[:0]
		for _, m := range h.Messages {
			if !rm[m.ID] {
				out = append(out, m)
			}
		}
		h.Messages = out
	}
	if d := r.Dialog(peer); d != nil {
		if len(h.Messages) > 0 {
			last := h.Messages[len(h.Messages)-1]
			d.TopMessageID = last.ID
			d.LastDate = last.Date
			d.LastText = DialogPreviewText(last)
			d.LastKind = lastKind(last)
		} else {
			d.TopMessageID = 0
			d.LastDate = time.Time{}
			d.LastText = ""
			d.LastKind = ""
		}
		d.Touch()
	}
	h.Rebuild()
	r.SortDialogs()
}

func (r *Registry) MarkReadInbox(peer PeerKey, maxID, stillUnread int) {
	if d := r.Dialog(peer); d != nil {
		if maxID > d.ReadInboxMaxID {
			d.ReadInboxMaxID = maxID
		}
		d.Unread = stillUnread
		d.Touch()
	}
	if h := r.Histories[peer]; h != nil {
		if maxID > h.ReadInboxMaxID {
			h.ReadInboxMaxID = maxID
		}
		h.Rebuild()
	}
	r.CountUnread()
}

func (r *Registry) MarkUnreadInbox(peer PeerKey) {
	if d := r.Dialog(peer); d != nil && d.TopMessageID > 0 {
		if d.Unread < 1 {
			d.Unread = 1
		}
		if d.ReadInboxMaxID >= d.TopMessageID {
			d.ReadInboxMaxID = d.TopMessageID - 1
		}
		d.Touch()
		if h := r.Histories[peer]; h != nil {
			if h.ReadInboxMaxID >= d.TopMessageID {
				h.ReadInboxMaxID = d.TopMessageID - 1
			}
			h.Rebuild()
		}
	}
	r.CountUnread()
}

func (r *Registry) MarkReadOutbox(peer PeerKey, maxID int) {
	if d := r.Dialog(peer); d != nil && maxID > d.ReadOutboxMaxID {
		d.ReadOutboxMaxID = maxID
		d.Touch()
	}
	if h := r.Histories[peer]; h != nil {
		for _, m := range h.Messages {
			if m.Out && m.ID <= maxID && m.State != StateRead {
				m.State = StateRead
				m.Touch()
			}
		}
	}
}

func (r *Registry) SetTyping(peer, from PeerKey, until time.Time, name string) {
	h := r.EnsureHistory(peer)
	if until.IsZero() || time.Now().After(until) {
		delete(h.Typing, from)
		delete(h.TypingNames, from)
	} else {
		h.Typing[from] = until
		h.TypingNames[from] = name
	}
	if p := r.Peer(peer); p != nil {
		p.Touch()
	}
	if d := r.Dialog(peer); d != nil {
		if until.IsZero() {
			d.LastSender = ""
		} else {
			d.LastSender = name
		}
		d.Touch()
	}
}

func (r *Registry) TypingText(peer PeerKey, now time.Time) string {
	h := r.Histories[peer]
	if h == nil {
		return ""
	}
	var names []string
	for from, until := range h.Typing {
		if now.Before(until) {
			names = append(names, h.TypingNames[from])
		} else {
			delete(h.Typing, from)
			delete(h.TypingNames, from)
		}
	}
	if len(names) == 0 {
		return ""
	}
	sort.Strings(names)
	if len(names) == 1 {
		return names[0]
	}
	return fmt.Sprintf("%s, %s", names[0], names[1])
}

func (r *Registry) SetPeerStatus(peer PeerKey, online bool, seen time.Time) {
	p := r.Peer(peer)
	if p == nil {
		return
	}
	p.Online = online
	if !seen.IsZero() {
		p.LastSeen = seen
	}
	p.Touch()
	if d := r.Dialog(peer); d != nil {
		d.Touch()
	}
}

func (r *Registry) SetPinned(peer PeerKey, pinned bool) {
	if d := r.Dialog(peer); d != nil {
		d.Pinned = pinned
		d.Touch()
	}
	r.SortDialogs()
}

func (r *Registry) SetMuted(peer PeerKey, muted bool) {
	if d := r.Dialog(peer); d != nil {
		d.Muted = muted
		d.Touch()
	}
	r.SortDialogs()
}

func dialogsEqual(a, b []*Dialog) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func sameAlbum(a, b []*Message) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func rowsEqual(a, b []ChatRow) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].Key != b[i].Key || a[i].Kind != b[i].Kind ||
			a[i].Group != b[i].Group || a[i].ShowAvatar != b[i].ShowAvatar ||
			a[i].ShowSender != b[i].ShowSender || a[i].Selecting != b[i].Selecting ||
			a[i].Selected != b[i].Selected || a[i].Msg != b[i].Msg ||
			a[i].Date != b[i].Date || !sameAlbum(a[i].Album, b[i].Album) {
			return false
		}
	}
	return true
}
