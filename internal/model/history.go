package model

import (
	"time"

	"github.com/egoist/mygo/ui"
)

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
	Sponsored      *Message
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
