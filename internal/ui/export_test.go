package appui

import (
	"archive/zip"
	"io"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/alimy/graem/internal/config"
	"github.com/alimy/graem/internal/model"
)

func TestExportChat(t *testing.T) {
	cfg := config.Default()
	paths := testPaths()
	paths.DataDir = t.TempDir()
	target := paths.DataDir + "/export.zip"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	alice := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Alice", Username: "alice", Phone: "+1 555 0100"}
	msg := model.NewMessage()
	msg.ID = 1
	msg.Peer = alice.Key
	msg.From = alice.Key
	msg.Date = time.Now().Add(-time.Hour)
	msg.Text = "hello export"
	msg.Media = model.Media{
		Kind:     model.MediaPhoto,
		Location: model.MediaLocation{Kind: model.LocationPhoto, PhotoID: 1, AccessHash: 1},
	}
	svc := &fakeService{
		ready:          true,
		download:       []byte("image-bytes"),
		exportMessages: []*model.Message{msg},
		exportPeers:    []*model.Peer{self, alice},
	}
	a := New(&cfg, paths, svc, Hooks{
		SaveFile: func(title, name string) (string, error) { return target, nil },
	})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(alice)
	a.ready.Set(true)
	a.selected.Set(string(alice.Key))
	a.openExportChat()
	if !a.exportOpen.Peek() {
		t.Fatal("export dialog did not open")
	}
	a.exportMedia.Set(true)
	a.exportChat()
	deadline := time.Now().Add(3 * time.Second)
	for a.exportBusy.Peek() && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	if a.exportBusy.Peek() || a.exportErr.Peek() != "" {
		t.Fatalf("export = busy %v err %q", a.exportBusy.Peek(), a.exportErr.Peek())
	}
	if a.exportOpen.Peek() {
		t.Fatal("export dialog stayed open")
	}
	file, err := zip.OpenReader(target)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	entries := map[string]string{}
	for _, entry := range file.File {
		reader, err := entry.Open()
		if err != nil {
			t.Fatal(err)
		}
		data, err := io.ReadAll(reader)
		if err != nil {
			t.Fatal(err)
		}
		_ = reader.Close()
		entries[entry.Name] = string(data)
	}
	if !strings.Contains(entries["messages.html"], "hello export") || !strings.Contains(entries["messages.html"], "Alice") {
		t.Fatalf("html = %q", entries["messages.html"])
	}
	if !strings.Contains(entries["contacts.csv"], "Alice") {
		t.Fatalf("contacts = %q", entries["contacts.csv"])
	}
	if !strings.Contains(entries["media/1-photo-1.jpg"], "image-bytes") {
		t.Fatalf("media = %q", entries["media/1-photo-1.jpg"])
	}
	data, err := os.Stat(target)
	if err != nil || data.Size() == 0 {
		t.Fatalf("export file = %v %v", data, err)
	}
}
