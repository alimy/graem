package appui

import (
	"os"
	"testing"
	"time"

	"github.com/alimy/graem/internal/config"
	"github.com/alimy/graem/internal/model"
	"github.com/egoist/mygo/ui"
)

func TestSaveAlbumMediaToDir(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	svc := &fakeService{ready: true, self: self, download: []byte("media-data")}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.Self = self
	a.OnReady(self)
	photo := func(id int) *model.Message {
		m := model.NewMessage()
		m.ID = id
		m.Peer = self.Key
		m.From = self.Key
		m.Date = time.Now()
		m.Media = model.Media{Kind: model.MediaPhoto, Location: model.MediaLocation{Kind: model.LocationPhoto, PhotoID: int64(id), AccessHash: 1}, FileName: "pic"}
		return m
	}
	text := model.NewMessage()
	text.ID = 3
	text.Peer = self.Key
	text.From = self.Key
	text.Date = time.Now()
	text.Text = "caption"
	album := []*model.Message{photo(1), photo(2), text}
	if got := mediaMessagesOf(album); len(got) != 2 {
		t.Fatalf("album media = %d", len(got))
	}
	dir := t.TempDir()
	a.saveMediaMessagesToDir(mediaMessagesOf(album), dir, nil)
	waitFor(t, func() bool {
		entries, _ := os.ReadDir(dir)
		return len(entries) == 2
	})
}

func TestAlbumBubbleShowsForwardAndViaBotHeaders(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	alice := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Alice"}
	bot := &model.Peer{Key: model.UserKey(9), Kind: model.PeerUser, ID: 9, Title: "Helper", Username: "helperbot", IsBot: true}
	svc := &fakeService{ready: true, self: self}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(alice)
	a.reg.UpsertPeer(bot)
	a.reg.Self = self
	a.OnReady(self)
	a.selected.Set(string(alice.Key))
	photo := func(id int) *model.Message {
		m := model.NewMessage()
		m.ID = id
		m.Peer = alice.Key
		m.From = alice.Key
		m.Date = time.Now()
		m.GroupedID = 99
		m.Media = model.Media{Kind: model.MediaPhoto, Width: 640, Height: 480, Location: model.MediaLocation{Kind: model.LocationPhoto, PhotoID: int64(id), AccessHash: 1}}
		return m
	}
	m1, m2 := photo(1), photo(2)
	m1.FwdFrom = "News"
	m1.FwdFromPeer = model.ChannelKey(42)
	m1.ViaBot = bot.Key
	a.OnHistory(alice.Key, 0, []*model.Message{m1, m2}, true, false)
	tt := ui.NewTester(a.View, 900, 640)
	tt.Frame()
	if !tt.HasText("Forwarded from News") || !tt.HasText("via @helperbot") {
		t.Fatalf("album headers missing: %v", tt.Texts())
	}
}
