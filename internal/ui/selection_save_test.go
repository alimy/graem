package appui

import (
	"os"
	"testing"
	"time"

	"github.com/alimy/graem/internal/config"
	"github.com/alimy/graem/internal/model"
)

func TestSaveSelectedMediaToDir(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	alice := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Alice"}
	msg := model.NewMessage()
	msg.ID = 12
	msg.Peer = alice.Key
	msg.From = alice.Key
	msg.Date = time.Now()
	msg.Text = "pic"
	msg.Media = model.Media{
		Kind:     model.MediaPhoto,
		FileName: "photo.jpg",
		Location: model.MediaLocation{Kind: model.LocationPhoto, PhotoID: 1, AccessHash: 2},
	}
	svc := &fakeService{ready: true, download: []byte("image-data")}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(alice)
	a.OnHistory(alice.Key, 0, []*model.Message{msg}, true, false)
	h := a.reg.Histories[alice.Key]
	h.StartSelection(msg.ID)
	dir := t.TempDir()
	a.saveSelectedMediaToDir(alice.Key, dir)
	deadline := time.Now().Add(2 * time.Second)
	var saved []string
	for time.Now().Before(deadline) {
		entries, _ := os.ReadDir(dir)
		if len(entries) == 1 {
			saved = append(saved, entries[0].Name())
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	if len(saved) != 1 || saved[0] != "12-photo.jpg" {
		t.Fatalf("saved files = %v", saved)
	}
	data, err := os.ReadFile(dir + "/12-photo.jpg")
	if err != nil || string(data) != "image-data" {
		t.Fatalf("saved data = %q err=%v", data, err)
	}
}
