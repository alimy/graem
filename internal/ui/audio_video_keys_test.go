package appui

import (
	"testing"
	"time"

	"github.com/alimy/graem/internal/config"
	"github.com/alimy/graem/internal/model"
	"github.com/egoist/mygo/ui"
)

func TestAudioViewerEscapeShortcut(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	a := newTestApp(&cfg, &fakeService{ready: true}, Hooks{})
	a.ready.Set(true)
	a.screen.Set(ScreenMain)
	m := model.NewMessage()
	m.ID = 1
	m.Media = model.Media{Kind: model.MediaAudio, Duration: 60, Title: "Track"}
	a.audioMsg.Set(m)
	a.audioOpen.Set(true)
	tt := ui.NewTester(a.View, 800, 600)
	tt.Frame()
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if a.audioOpen.Peek() {
		t.Fatal("audio dialog did not close on Escape")
	}
}

func TestVideoDoubleClickTogglesFullscreen(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	alice := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Alice"}
	win := &fakeWindowHandle{}
	var view func()
	a := newTestApp(&cfg, &fakeService{ready: true}, Hooks{
		OpenWindow: func(_ WindowSpec, v func()) WindowHandle {
			view = v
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
	tt := ui.NewTester(view, 800, 520)
	tt.Frame()
	rect, ok := tt.Find("Video")
	if !ok {
		t.Fatalf("video canvas not found: %v", tt.Texts())
	}
	tt.ClickCount(rect.Center(), 2)
	tt.Frame()
	if !win.fullscreen {
		t.Fatal("double click did not toggle video fullscreen")
	}
	a.closeVideo()
}
