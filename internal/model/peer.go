package model

import (
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
)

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
