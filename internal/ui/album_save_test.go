package appui

import (
	"os"
	"testing"
	"time"

	"github.com/alimy/graem/internal/config"
	"github.com/alimy/graem/internal/model"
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
