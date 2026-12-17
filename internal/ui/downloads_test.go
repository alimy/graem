package appui

import (
	"os"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/config"
	"github.com/alimy/graem/internal/model"
)

func downloadTestMessage(peer model.PeerKey) *model.Message {
	m := model.NewMessage()
	m.ID = 33
	m.Peer = peer
	m.From = peer
	m.Date = time.Now()
	m.Media = model.Media{
		Kind:     model.MediaFile,
		FileName: "note.txt",
		Location: model.MediaLocation{Kind: model.LocationDocument, PhotoID: 33, AccessHash: 1},
	}
	return m
}

func waitDownload(t *testing.T, a *App, state DownloadState) *DownloadTask {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		tasks := a.downloads.Peek()
		if len(tasks) > 0 && tasks[0].State == state {
			return tasks[0]
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("download did not reach state %d", state)
	return nil
}

func TestDownloadManagerTask(t *testing.T) {
	cfg := config.Default()
	paths := testPaths()
	paths.DataDir = t.TempDir()
	svc := &fakeService{ready: true, download: []byte("hello")}
	a := New(&cfg, paths, svc, Hooks{})
	peer := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Alice"}
	a.reg.UpsertPeer(peer)
	a.downloadMedia(downloadTestMessage(peer.Key))
	task := waitDownload(t, a, DownloadDone)
	data, err := os.ReadFile(task.Path)
	if err != nil || string(data) != "hello" {
		t.Fatalf("downloaded file = %q %v", data, err)
	}
	if task.Done != 5 || task.Total != 5 {
		t.Fatalf("task size = %d/%d", task.Done, task.Total)
	}
}

func TestDownloadManagerCancel(t *testing.T) {
	cfg := config.Default()
	paths := testPaths()
	paths.DataDir = t.TempDir()
	svc := &fakeService{ready: true, downloadHold: true}
	a := New(&cfg, paths, svc, Hooks{})
	peer := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Alice"}
	a.reg.UpsertPeer(peer)
	a.downloadMedia(downloadTestMessage(peer.Key))
	task := waitDownload(t, a, DownloadRunning)
	a.cancelDownload(task)
	task = waitDownload(t, a, DownloadCanceled)
	if task.Err != "" {
		t.Fatalf("canceled task error = %q", task.Err)
	}
}

func TestDownloadsWindow(t *testing.T) {
	cfg := config.Default()
	paths := testPaths()
	paths.DataDir = t.TempDir()
	win := &fakeWindowHandle{}
	var opts WindowSpec
	var view func()
	a := New(&cfg, paths, &fakeService{ready: true, download: []byte("hello")}, Hooks{
		OpenWindow: func(o WindowSpec, v func()) WindowHandle {
			opts, view = o, v
			return win
		},
	})
	a.ready.Set(true)
	peer := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Alice"}
	a.reg.UpsertPeer(peer)
	a.openDownloads()
	if a.downloadsWin == nil || win.closed || view == nil || opts.Title == "" {
		t.Fatalf("downloads window = %+v closed=%v", opts, win.closed)
	}
	tt := ui.NewTester(view, 760, 620)
	if !tt.HasText("No downloads yet.") {
		t.Fatalf("downloads texts = %v", tt.Texts())
	}
	a.downloadMedia(downloadTestMessage(peer.Key))
	waitDownload(t, a, DownloadDone)
	tt.Frame()
	if !tt.HasText("note.txt") || !tt.HasText("Downloaded") {
		t.Fatalf("download task texts = %v", tt.Texts())
	}
	a.closeDownloads()
	if !win.closed || a.downloadsWin != nil {
		t.Fatalf("downloads window not closed")
	}
}
