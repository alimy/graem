package appui

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/config"
	"github.com/alimy/graem/internal/model"
)

type fakeWindowHandle struct {
	closed     bool
	fullscreen bool
}

func (w *fakeWindowHandle) Close() { w.closed = true }

func (w *fakeWindowHandle) Focus() {}

func (w *fakeWindowHandle) ToggleFullScreen() { w.fullscreen = !w.fullscreen }

func TestPhotoViewerWindow(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	alice := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Alice"}
	win := &fakeWindowHandle{}
	var opts WindowSpec
	var view func()
	a := newTestApp(&cfg, &fakeService{ready: true}, Hooks{
		OpenWindow: func(o WindowSpec, v func()) WindowHandle {
			opts, view = o, v
			return win
		},
	})
	a.reg.UpsertPeer(alice)
	a.reg.Dialogs = []*model.Dialog{model.NewDialog(alice)}
	m := model.NewMessage()
	m.ID = 4
	m.Peer = alice.Key
	m.From = alice.Key
	m.Date = time.Now()
	m.Media = model.Media{
		Kind:     model.MediaPhoto,
		Location: model.MediaLocation{Kind: model.LocationPhoto, PhotoID: 4, AccessHash: 1},
	}
	a.reg.Histories[alice.Key] = model.NewHistory(alice)
	a.reg.Histories[alice.Key].Messages = []*model.Message{m}

	a.openPhoto(m)
	if win.closed || !a.viewerOpen.Peek() || a.photoWin == nil {
		t.Fatalf("photo window = %v %v %v", win.closed, a.viewerOpen.Peek(), a.photoWin)
	}
	if opts.Title == "" || opts.Width <= 0 || opts.Height <= 0 || opts.OnClosed == nil {
		t.Fatalf("options = %+v", opts)
	}
	if view == nil {
		t.Fatal("no viewer view")
	}
	tt := ui.NewTester(view, 800, 600)
	if !tt.HasText("Alice") {
		t.Fatalf("viewer window texts = %v", tt.Texts())
	}
	a.closePhotoViewer()
	if !win.closed || a.viewerOpen.Peek() || a.photoWin != nil {
		t.Fatalf("closed photo window = %v %v %v", win.closed, a.viewerOpen.Peek(), a.photoWin)
	}
}

func TestVideoViewerWindow(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	alice := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Alice"}
	win := &fakeWindowHandle{}
	var opts WindowSpec
	var view func()
	a := newTestApp(&cfg, &fakeService{ready: true}, Hooks{
		OpenWindow: func(o WindowSpec, v func()) WindowHandle {
			opts, view = o, v
			return win
		},
	})
	a.reg.UpsertPeer(alice)
	m := model.NewMessage()
	m.ID = 5
	m.Peer = alice.Key
	m.From = alice.Key
	m.Date = time.Now()
	m.Media = model.Media{
		Kind:     model.MediaVideo,
		Duration: 10,
		Location: model.MediaLocation{Kind: model.LocationDocument, PhotoID: 5, AccessHash: 1},
	}
	a.openVideo(m)
	if win.closed || !a.videoOpen.Peek() || a.videoWin == nil {
		t.Fatalf("video window = %v %v %v", win.closed, a.videoOpen.Peek(), a.videoWin)
	}
	if opts.Title == "" || view == nil || opts.OnClosed == nil {
		t.Fatalf("options = %+v", opts)
	}
	tt := ui.NewTester(view, 800, 520)
	if len(tt.Texts()) == 0 {
		t.Fatal("video window is empty")
	}
	a.closeVideo()
	if !win.closed || a.videoOpen.Peek() || a.videoWin != nil {
		t.Fatalf("closed video window = %v %v %v", win.closed, a.videoOpen.Peek(), a.videoWin)
	}
}

func TestSettingsWindow(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	win := &fakeWindowHandle{}
	var opts WindowSpec
	var view func()
	a := newTestApp(&cfg, &fakeService{ready: true}, Hooks{
		OpenWindow: func(o WindowSpec, v func()) WindowHandle {
			opts, view = o, v
			return win
		},
	})
	a.ready.Set(true)
	a.OpenSettings()
	if win.closed || !a.settingsOpen.Peek() || a.settingsWin == nil {
		t.Fatalf("settings window = %v %v %v", win.closed, a.settingsOpen.Peek(), a.settingsWin)
	}
	if opts.Title == "" || view == nil || opts.OnClosed == nil {
		t.Fatalf("options = %+v", opts)
	}
	tt := ui.NewTester(view, 960, 720)
	if !tt.HasText("Settings") || !tt.HasText("Account") {
		t.Fatalf("settings window texts = %v", tt.Texts())
	}
	a.closeSettings()
	if !win.closed || a.settingsOpen.Peek() || a.settingsWin != nil {
		t.Fatalf("closed settings window = %v %v %v", win.closed, a.settingsOpen.Peek(), a.settingsWin)
	}
}
