package model

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func newSignal() *ui.Signal[int] { return ui.NewSignal(0) }

func msg(id int, from PeerKey, at time.Time, out bool) *Message {
	m := NewMessage()
	m.ID = id
	m.Peer = ChannelKey(42)
	m.From = from
	m.Date = at
	m.Out = out
	m.Text = "hello"
	return m
}

func TestBuildRowsGroupsAndDays(t *testing.T) {
	peer := &Peer{
		Key: ChannelKey(42), Kind: PeerChannel, ID: 42, Title: "Group", IsGroup: true,
		Sig: ui.NewSignal(0),
	}
	h := NewHistory(peer)
	day := time.Date(2026, 12, 15, 12, 0, 0, 0, time.Local)
	h.Messages = []*Message{
		msg(1, UserKey(7), day, false),
		msg(2, UserKey(7), day.Add(5*time.Minute), false),
		msg(3, UserKey(8), day.Add(6*time.Minute), false),
		msg(4, UserKey(8), day.Add(20*time.Minute), false),
		msg(5, UserKey(8), day.AddDate(0, 0, 1), false),
	}
	h.ReadInboxMaxID = 0
	rows := BuildRows(h)

	if rows[0].Kind != RowTop {
		t.Fatalf("first row = %v, want top", rows[0].Kind)
	}
	var groups []GroupPosition
	var dates int
	for _, row := range rows {
		switch row.Kind {
		case RowDate:
			dates++
		case RowMessage:
			groups = append(groups, row.Group)
		}
	}
	if dates != 2 {
		t.Fatalf("date rows = %d, want 2", dates)
	}
	want := []GroupPosition{GroupFirst, GroupLast, GroupFirst, GroupLast, GroupSingle}
	if len(groups) != len(want) {
		t.Fatalf("groups = %v, want %v", groups, want)
	}
	for i := range want {
		if groups[i] != want[i] {
			t.Fatalf("group %d = %v, want %v", i, groups[i], want[i])
		}
	}
}

func TestBuildRowsUnreadDivider(t *testing.T) {
	peer := &Peer{Key: UserKey(7), Kind: PeerUser, ID: 7, Title: "Alice", Sig: ui.NewSignal(0)}
	h := NewHistory(peer)
	now := time.Date(2026, 12, 15, 12, 0, 0, 0, time.Local)
	h.Messages = []*Message{msg(1, UserKey(7), now, false), msg(2, UserKey(7), now.Add(time.Minute), false)}
	h.ReadInboxMaxID = 1
	rows := BuildRows(h)
	seenUnread := false
	var afterUnread *Message
	for i, row := range rows {
		if row.Kind == RowUnread {
			seenUnread = true
			if i+1 < len(rows) && rows[i+1].Msg != nil {
				afterUnread = rows[i+1].Msg
			}
		}
	}
	if !seenUnread {
		t.Fatal("no unread divider")
	}
	if afterUnread == nil || afterUnread.ID != 2 {
		t.Fatalf("unread divider before %v, want message 2", afterUnread)
	}
}

func TestDialogSortAndLessMessage(t *testing.T) {
	now := time.Now()
	a := &Dialog{Peer: &Peer{Key: UserKey(1), Title: "A"}, LastDate: now.Add(-time.Hour), Sig: ui.NewSignal(0)}
	b := &Dialog{Peer: &Peer{Key: UserKey(2), Title: "B"}, LastDate: now, Sig: ui.NewSignal(0)}
	c := &Dialog{Peer: &Peer{Key: UserKey(3), Title: "C"}, Pinned: true, LastDate: now.Add(-2 * time.Hour), Sig: ui.NewSignal(0)}
	r := NewRegistry()
	r.Dialogs = []*Dialog{a, b, c}
	r.SortDialogs()
	if r.Dialogs[0] != c || r.Dialogs[1] != b || r.Dialogs[2] != a {
		t.Fatalf("dialog order = %v %v %v", r.Dialogs[0].Peer.Title, r.Dialogs[1].Peer.Title, r.Dialogs[2].Peer.Title)
	}
	pending := &Message{ID: -1, Date: now}
	real := &Message{ID: 10, Date: now.Add(-time.Minute)}
	if LessMessage(pending, real) {
		t.Fatal("pending message sorted before a real one")
	}
	if !LessMessage(real, pending) {
		t.Fatal("real message sorted after a pending one")
	}
}

func TestMessageLink(t *testing.T) {
	username := &Peer{Key: UserKey(7), Kind: PeerUser, ID: 7, Username: "alice"}
	if got := MessageLink(username, 12); got != "https://t.me/alice/12" {
		t.Fatalf("username link = %q", got)
	}
	channel := &Peer{Key: ChannelKey(42), Kind: PeerChannel, ID: 42}
	if got := MessageLink(channel, 9); got != "https://t.me/c/42/9" {
		t.Fatalf("channel link = %q", got)
	}
	chat := &Peer{Key: ChatKey(8), Kind: PeerChat, ID: 8}
	if got := MessageLink(chat, 3); got != "tg://openmessage?chat_id=8&message_id=3" {
		t.Fatalf("chat link = %q", got)
	}
	user := &Peer{Key: UserKey(11), Kind: PeerUser, ID: 11}
	if got := MessageLink(user, 4); got != "tg://openmessage?user_id=11&message_id=4" {
		t.Fatalf("user link = %q", got)
	}
}

func TestBuildRowsGroupsPhotoAlbums(t *testing.T) {
	peer := &Peer{Key: ChannelKey(42), Kind: PeerChannel, ID: 42, IsGroup: true}
	h := NewHistory(peer)
	photo := func(id int, grouped int64) *Message {
		m := NewMessage()
		m.ID = id
		m.Peer = peer.Key
		m.From = UserKey(7)
		m.Date = time.Unix(1700000000+int64(id), 0)
		m.GroupedID = grouped
		m.Media = Media{Kind: MediaPhoto, Location: MediaLocation{Kind: LocationPhoto, PhotoID: int64(id), AccessHash: 1}}
		return m
	}
	album1, album2, solo := photo(1, 99), photo(2, 99), photo(3, 0)
	h.Messages = []*Message{album1, album2, solo}
	h.LoadedAll = true
	rows := BuildRows(h)
	var messages []ChatRow
	for _, row := range rows {
		if row.Kind == RowMessage {
			messages = append(messages, row)
		}
	}
	if len(messages) != 2 {
		t.Fatalf("message rows = %d", len(messages))
	}
	if len(messages[0].Album) != 2 || messages[0].Album[0] != album1 || messages[0].Album[1] != album2 {
		t.Fatalf("album row = %+v", messages[0])
	}
	if len(messages[1].Album) != 0 || messages[1].Msg != solo {
		t.Fatalf("solo row = %+v", messages[1])
	}
	h.Selecting = true
	h.Selected = map[int]bool{1: true, 2: true}
	rows = BuildRows(h)
	if !rows[len(rows)-2].Selected {
		t.Fatal("album is not selected when all its messages are")
	}
}

func TestBuildRowsGroupsMixedPhotoVideoAlbums(t *testing.T) {
	peer := &Peer{Key: ChannelKey(42), Kind: PeerChannel, ID: 42, IsGroup: true}
	h := NewHistory(peer)
	photo := NewMessage()
	photo.ID = 1
	photo.Peer = peer.Key
	photo.From = UserKey(7)
	photo.Date = time.Unix(1700000000, 0)
	photo.GroupedID = 77
	photo.Media = Media{Kind: MediaPhoto, Location: MediaLocation{Kind: LocationPhoto, PhotoID: 1, AccessHash: 1}}
	video := NewMessage()
	video.ID = 2
	video.Peer = peer.Key
	video.From = UserKey(7)
	video.Date = time.Unix(1700000001, 0)
	video.GroupedID = 77
	video.Media = Media{
		Kind:     MediaVideo,
		Location: MediaLocation{Kind: LocationDocument, PhotoID: 2, AccessHash: 1},
		Thumb:    MediaLocation{Kind: LocationDocument, PhotoID: 2, AccessHash: 1, ThumbSize: "m"},
	}
	h.Messages = []*Message{photo, video}
	h.LoadedAll = true
	rows := BuildRows(h)
	var albums []ChatRow
	for _, row := range rows {
		if row.Kind == RowMessage {
			albums = append(albums, row)
		}
	}
	if len(albums) != 1 || len(albums[0].Album) != 2 || albums[0].Album[0] != photo || albums[0].Album[1] != video {
		t.Fatalf("mixed album rows = %+v", albums)
	}
}
