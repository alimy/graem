package model

import (
	"fmt"
	"sort"
	"time"

	"github.com/egoist/mygo/ui"
)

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
	if src.SlowModeSeconds != 0 {
		dst.SlowModeSeconds = src.SlowModeSeconds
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
	if src.IsCloseFriend {
		dst.IsCloseFriend = true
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
	if len(src.BotCommands) > 0 {
		dst.BotCommands = append([]BotCommand(nil), src.BotCommands...)
	}
	if src.BotMenuText != "" {
		dst.BotMenuText = src.BotMenuText
	}
	if src.BotMenuURL != "" {
		dst.BotMenuURL = src.BotMenuURL
	}
	if src.BotMenuCommands {
		dst.BotMenuCommands = true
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
