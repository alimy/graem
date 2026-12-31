package appui

import (
	"testing"
	"time"

	"github.com/alimy/graem/internal/config"
	"github.com/alimy/graem/internal/model"
)

func TestTTLExpiredMediaBlocked(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	alice := &model.Peer{Key: model.UserKey(8), Kind: model.PeerUser, ID: 8, Title: "Alice"}
	svc := &fakeService{ready: true}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(alice)
	a.OnReady(nil)
	m := model.NewMessage()
	m.ID = 5
	m.Peer = alice.Key
	m.From = alice.Key
	m.Date = time.Now().Add(-2 * time.Hour)
	m.TTLPeriod = 3600
	m.Media = model.Media{
		Kind: model.MediaPhoto, Width: 800, Height: 600,
		Location: model.MediaLocation{Kind: model.LocationPhoto, PhotoID: 5, AccessHash: 1},
	}
	a.openPhoto(m)
	if a.viewerOpen.Peek() {
		t.Fatal("expired TTL photo opened")
	}
	a.openForward(m)
	if a.forwardOpen.Peek() {
		t.Fatal("TTL message forwarded")
	}
	if !messageTTLExpired(m) {
		t.Fatal("message should be expired")
	}
	m.TTLPeriod = 0
	if messageTTLExpired(m) {
		t.Fatal("non-TTL message expired")
	}
}
