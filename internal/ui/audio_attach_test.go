package appui

import (
	"testing"

	"github.com/alimy/graem/internal/config"
	"github.com/alimy/graem/internal/model"
)

func TestAudioSendWiring(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	alice := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Alice"}
	svc := &fakeService{ready: true}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(alice)
	a.reg.Dialogs = []*model.Dialog{model.NewDialog(alice)}
	a.ready.Set(true)
	a.selected.Set(string(alice.Key))
	a.draft.Set("listen")
	a.service.SendAudio(alice, "/tmp/song.mp3", a.draft.Peek(), 0, a.topicIDFor(alice))
	if svc.audioPeer != alice.Key || svc.audioPath != "/tmp/song.mp3" || svc.audioCaption != "listen" {
		t.Fatalf("audio = %q %q %q", svc.audioPeer, svc.audioPath, svc.audioCaption)
	}
}
