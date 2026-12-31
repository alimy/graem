package model

import (
	"fmt"
	"strings"
	"time"
)

const groupWindow = 15 * time.Minute

func sameDay(a, b time.Time) bool {
	ay, am, ad := a.Date()
	by, bm, bd := b.Date()
	return ay == by && am == bm && ad == bd
}

func attached(prev, cur *Message) bool {
	if prev == nil || cur == nil {
		return false
	}
	if prev.Service || cur.Service {
		return false
	}
	if prev.From != cur.From {
		return false
	}
	if !sameDay(prev.Date, cur.Date) {
		return false
	}
	delta := cur.Date.Sub(prev.Date)
	if delta < 0 {
		delta = -delta
	}
	return delta < groupWindow
}

func BuildRows(h *History) []ChatRow {
	if h == nil {
		return nil
	}
	rows := make([]ChatRow, 0, len(h.Messages)+4)
	if !h.LoadedAll || len(h.Messages) == 0 {
		rows = append(rows, ChatRow{Kind: RowTop, Key: "top", Peer: h.Peer})
	}
	units := buildUnits(h.Messages)
	unreadShown := false
	for i, unit := range units {
		if len(unit) == 0 {
			continue
		}
		m := unit[0]
		lastMsg := unit[len(unit)-1]
		if i == 0 || !sameDay(units[i-1][len(units[i-1])-1].Date, m.Date) {
			day := time.Date(m.Date.Year(), m.Date.Month(), m.Date.Day(), 0, 0, 0, 0, m.Date.Location())
			rows = append(rows, ChatRow{
				Kind: RowDate,
				Key:  "date:" + day.Format("2006-01-02"),
				Date: day,
				Peer: h.Peer,
			})
		}
		if !unreadShown {
			for _, candidate := range unit {
				if candidate != nil && !candidate.Out && !candidate.Service && candidate.ID > h.ReadInboxMaxID && candidate.ID > 0 {
					rows = append(rows, ChatRow{Kind: RowUnread, Key: "unread", Peer: h.Peer})
					unreadShown = true
					break
				}
			}
		}

		var prev, next *Message
		if i > 0 && len(units[i-1]) > 0 {
			prev = units[i-1][len(units[i-1])-1]
		}
		if i+1 < len(units) && len(units[i+1]) > 0 {
			next = units[i+1][0]
		}
		first := !attached(prev, m)
		last := !attached(lastMsg, next)
		group := GroupSingle
		switch {
		case first && last:
			group = GroupSingle
		case first:
			group = GroupFirst
		case last:
			group = GroupLast
		default:
			group = GroupMiddle
		}
		showAvatar := !lastMsg.Out && last && !lastMsg.Service
		showSender := !m.Out && first && !m.Service && h.Peer != nil && h.Peer.IsGroup
		selected := h.Selecting
		if selected {
			for _, candidate := range unit {
				if candidate == nil || !h.Selected[candidate.ID] {
					selected = false
					break
				}
			}
		}
		key := "msg:" + fmt.Sprint(m.ID)
		var album []*Message
		if len(unit) > 1 {
			key = "album:" + fmt.Sprint(m.ID)
			album = unit
		}
		rows = append(rows, ChatRow{
			Kind:       RowMessage,
			Key:        key,
			Msg:        m,
			Album:      album,
			Group:      group,
			ShowAvatar: showAvatar,
			ShowSender: showSender,
			Selecting:  h.Selecting,
			Selected:   selected,
			Peer:       h.Peer,
		})
	}
	if h.Sponsored != nil {
		rows = append(rows, ChatRow{
			Kind:       RowMessage,
			Key:        "sponsored",
			Msg:        h.Sponsored,
			Group:      GroupSingle,
			ShowAvatar: true,
			Peer:       h.Peer,
		})
	}
	return rows
}

func buildUnits(messages []*Message) [][]*Message {
	units := make([][]*Message, 0, len(messages))
	for i := 0; i < len(messages); {
		m := messages[i]
		if m == nil {
			i++
			continue
		}
		if albumable(m) {
			end := i + 1
			for end < len(messages) {
				next := messages[end]
				if next == nil || !albumable(next) || next.GroupedID != m.GroupedID {
					break
				}
				end++
			}
			if end-i > 1 {
				units = append(units, append([]*Message(nil), messages[i:end]...))
				i = end
				continue
			}
		}
		units = append(units, []*Message{m})
		i++
	}
	return units
}

func albumable(m *Message) bool {
	if m == nil || m.Service || m.GroupedID == 0 {
		return false
	}
	switch m.Media.Kind {
	case MediaPhoto:
		return m.Media.Location.Kind != LocationNone
	case MediaVideo:
		return m.Media.Thumb.Kind != LocationNone || m.Media.Location.Kind != LocationNone
	default:
		return false
	}
}

func PreviewText(m *Message) string {
	if m == nil {
		return ""
	}
	if m.Service {
		if m.ServiceText != "" {
			return m.ServiceText
		}
		return "Service message"
	}
	if m.Text != "" {
		return strings.Join(strings.Fields(m.Text), " ")
	}
	switch m.Media.Kind {
	case MediaPhoto:
		return "Photo"
	case MediaVideo:
		return "Video"
	case MediaVoice:
		return "Voice message"
	case MediaAudio:
		if m.Media.Title != "" {
			return m.Media.Title
		}
		return "Audio"
	case MediaSticker:
		return "Sticker"
	case MediaGif:
		return "GIF"
	case MediaPoll:
		if m.Media.Poll != nil {
			return m.Media.Poll.Question
		}
		return "Poll"
	case MediaGeo:
		return "Location"
	case MediaVenue:
		if m.Media.VenueTitle != "" {
			return m.Media.VenueTitle
		}
		return "Venue"
	case MediaContact:
		if m.Media.ContactName != "" {
			return m.Media.ContactName
		}
		return "Contact"
	case MediaTodo:
		if m.Media.Todo != nil && m.Media.Todo.Title != "" {
			return m.Media.Todo.Title
		}
		return "To-do list"
	case MediaFile:
		if m.Media.FileName != "" {
			return m.Media.FileName
		}
		return "File"
	case MediaWebPage:
		if m.Media.Title != "" {
			return m.Media.Title
		}
		return "Web page"
	default:
		return "Message"
	}
}

func DialogPreviewText(m *Message) string {
	if m == nil {
		return ""
	}
	if m.Service {
		return ""
	}
	if m.Text != "" {
		return PreviewText(m)
	}
	switch m.Media.Kind {
	case MediaPhoto, MediaVideo, MediaVoice, MediaSticker, MediaGif:
		return ""
	case MediaAudio:
		return m.Media.Title
	case MediaFile:
		return m.Media.FileName
	case MediaWebPage:
		return m.Media.Title
	case MediaPoll:
		if m.Media.Poll != nil {
			return m.Media.Poll.Question
		}
		return "Poll"
	case MediaGeo:
		return "Location"
	case MediaVenue:
		return m.Media.VenueTitle
	case MediaContact:
		return m.Media.ContactName
	case MediaTodo:
		if m.Media.Todo != nil {
			return m.Media.Todo.Title
		}
		return "To-do list"
	default:
		return ""
	}
}

func FirstLine(s string, max int) string {
	s = strings.Join(strings.Fields(s), " ")
	if max > 0 && len([]rune(s)) > max {
		r := []rune(s)
		return string(r[:max-1]) + "…"
	}
	return s
}

func TimeLabel(t, now time.Time) string {
	if t.IsZero() {
		return ""
	}
	if sameDay(t, now) {
		return t.Format("15:04")
	}
	y, m, d := now.Date()
	yesterday := time.Date(y, m, d, 0, 0, 0, 0, now.Location()).AddDate(0, 0, -1)
	if sameDay(t, yesterday) {
		return "Yesterday"
	}
	if now.Sub(t) < 7*24*time.Hour {
		return t.Format("Mon")
	}
	if t.Year() == now.Year() {
		return t.Format("2 Jan")
	}
	return t.Format("02.01.06")
}

func DateLabel(t, now time.Time) string {
	if t.IsZero() {
		return ""
	}
	if sameDay(t, now) {
		return "Today"
	}
	y, m, d := now.Date()
	yesterday := time.Date(y, m, d, 0, 0, 0, 0, now.Location()).AddDate(0, 0, -1)
	if sameDay(t, yesterday) {
		return "Yesterday"
	}
	if t.Year() == now.Year() {
		return t.Format("2 January")
	}
	return t.Format("2 January 2006")
}

func ClockLabel(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.Format("15:04")
}

func DurationLabel(seconds int) string {
	if seconds <= 0 {
		return "0:00"
	}
	h := seconds / 3600
	m := (seconds % 3600) / 60
	s := seconds % 60
	if h > 0 {
		return fmt.Sprintf("%d:%02d:%02d", h, m, s)
	}
	return fmt.Sprintf("%d:%02d", m, s)
}

func SizeLabel(bytes int64) string {
	const (
		KB = 1024
		MB = 1024 * KB
		GB = 1024 * MB
	)
	switch {
	case bytes >= GB:
		return fmt.Sprintf("%.1f GB", float64(bytes)/GB)
	case bytes >= MB:
		return fmt.Sprintf("%.1f MB", float64(bytes)/MB)
	case bytes >= KB:
		return fmt.Sprintf("%.1f KB", float64(bytes)/KB)
	default:
		return fmt.Sprintf("%d B", bytes)
	}
}

func MessageLink(p *Peer, id int) string {
	if p == nil || id <= 0 {
		return ""
	}
	if p.Username != "" {
		return fmt.Sprintf("https://t.me/%s/%d", p.Username, id)
	}
	switch p.Kind {
	case PeerChannel:
		return fmt.Sprintf("https://t.me/c/%d/%d", p.ID, id)
	case PeerChat:
		return fmt.Sprintf("tg://openmessage?chat_id=%d&message_id=%d", p.ID, id)
	case PeerUser, PeerSelf:
		return fmt.Sprintf("tg://openmessage?user_id=%d&message_id=%d", p.ID, id)
	default:
		return ""
	}
}
