package appui

import (
	"testing"
	"time"

	"github.com/alimy/graem/internal/config"
	"github.com/alimy/graem/internal/model"
	"github.com/egoist/mygo/ui"
)

func TestVideoViewerErrorRetryButton(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	alice := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Alice"}
	svc := &fakeService{ready: true}
	a := newTestApp(&cfg, svc, Hooks{})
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
	a.ready.Set(true)
	a.screen.Set(ScreenMain)
	a.videoMsg.Set(m)
	a.videoOpen.Set(true)
	a.videoLoading.Set(false)
	a.videoErr.Set("Could not play this video.")
	tt := ui.NewTester(a.View, 800, 600)
	tt.Frame()
	if !tt.HasText("Could not play this video.") {
		t.Fatalf("video error not shown: %v", tt.Texts())
	}
	if err := tt.Click("Retry"); err != nil {
		t.Fatalf("video retry button: %v", err)
	}
	tt.Frame()
	if !a.videoOpen.Peek() || a.videoErr.Peek() != "" {
		t.Fatalf("video retry = open %v err=%q", a.videoOpen.Peek(), a.videoErr.Peek())
	}
	a.closeVideo()
}
