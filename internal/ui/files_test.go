package appui

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/config"
	"github.com/alimy/graem/internal/model"
)

func TestFileArchive(t *testing.T) {
	cfg := config.Default()
	paths := testPaths()
	paths.DataDir = t.TempDir()
	win := &fakeWindowHandle{}
	var view func()
	a := New(&cfg, paths, &fakeService{ready: true, download: []byte("hello")}, Hooks{
		OpenWindow: func(o WindowSpec, v func()) WindowHandle {
			view = v
			return win
		},
	})
	alice := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Alice"}
	a.reg.UpsertPeer(alice)
	a.downloadMedia(downloadTestMessage(alice.Key))
	task := waitDownload(t, a, DownloadDone)
	metaData, err := os.ReadFile(task.Path + fileArchiveSuffix)
	if err != nil {
		t.Fatal(err)
	}
	var meta FileArchiveEntry
	if err := json.Unmarshal(metaData, &meta); err != nil {
		t.Fatal(err)
	}
	if meta.Name != "note.txt" || meta.Peer != alice.Key || meta.PeerName != "Alice" || meta.Size != 5 {
		t.Fatalf("archive meta = %+v", meta)
	}

	a.openFileArchive()
	if view == nil {
		t.Fatal("no files window view")
	}
	deadline := time.Now().Add(2 * time.Second)
	for len(a.fileArchive.Peek()) == 0 && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	tt := ui.NewTester(view, 820, 640)
	tt.Frame()
	if !tt.HasText("note.txt") || !tt.HasText("Alice") {
		t.Fatalf("files texts = %v", tt.Texts())
	}
	if !tt.HasText("1 files") {
		t.Fatalf("files summary = %v", tt.Texts())
	}
	entries := a.fileArchive.Peek()
	a.deleteArchiveEntry(entries[0])
	deadline = time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if _, err := os.Stat(task.Path); os.IsNotExist(err) {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	if _, err := os.Stat(task.Path); !os.IsNotExist(err) {
		t.Fatalf("file was not removed: %v", err)
	}
	if len(a.fileArchive.Peek()) != 0 {
		t.Fatalf("archive after delete = %v", a.fileArchive.Peek())
	}
	a.closeFileArchive()
	if !win.closed {
		t.Fatal("files window not closed")
	}
}

func TestScanFileArchiveOrphans(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(dir+"/manual.txt", []byte("abc"), 0o600); err != nil {
		t.Fatal(err)
	}
	entries := scanFileArchive(dir)
	if len(entries) != 1 || entries[0].Name != "manual.txt" || entries[0].Size != 3 {
		t.Fatalf("entries = %+v", entries)
	}
	if !strings.HasSuffix(entries[0].Path, "manual.txt") {
		t.Fatalf("path = %q", entries[0].Path)
	}
}
