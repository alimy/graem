package appui

import (
	"testing"
	"time"

	"github.com/alimy/graem/internal/config"
	"github.com/alimy/graem/internal/model"
	"github.com/egoist/mygo/ui"
)

func TestStandalonePhotoViewerContainsOnlyMessage(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Kin", IsSelf: true}
	alice := &model.Peer{Key: model.UserKey(8), Kind: model.PeerUser, ID: 8, Title: "Alice"}
	a := newTestApp(&cfg, &fakeService{ready: true, self: self}, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(alice)
	a.reg.Self = self
	a.OnReady(self)
	photo := func(id int) *model.Message {
		m := model.NewMessage()
		m.ID = id
		m.Peer = alice.Key
		m.From = alice.Key
		m.Date = time.Now()
		m.Media = model.Media{
			Kind: model.MediaPhoto, Width: 800, Height: 600,
			Location: model.MediaLocation{Kind: model.LocationPhoto, PhotoID: int64(id), AccessHash: 1},
		}
		return m
	}
	m1, m2 := photo(1), photo(2)
	a.OnHistory(alice.Key, 0, []*model.Message{m1, m2}, true, false)
	a.openPhoto(m2)
	if a.viewerCount.Peek() != 1 || len(a.viewerPhotos) != 1 || a.viewerPhotos[0] != m2 || a.viewerIndex.Peek() != 0 {
		t.Fatalf("standalone viewer = count %d photos %+v index %d", a.viewerCount.Peek(), a.viewerPhotos, a.viewerIndex.Peek())
	}
	a.viewerPrev()
	a.viewerNext()
	if a.viewerMsg.Peek() != m2 {
		t.Fatalf("standalone viewer navigated to %+v", a.viewerMsg.Peek())
	}
	tt := ui.NewTester(a.View, 800, 600)
	tt.Frame()
	if _, ok := tt.Find("Previous photo"); ok {
		t.Fatalf("previous button should be hidden for standalone photo: %v", tt.Texts())
	}
	if _, ok := tt.Find("Next photo"); ok {
		t.Fatalf("next button should be hidden for standalone photo: %v", tt.Texts())
	}
}
