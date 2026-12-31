package appui

import (
	"testing"
	"time"

	"github.com/alimy/graem/internal/config"
	"github.com/alimy/graem/internal/model"
)

func TestVoiceTranscription(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	alice := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Alice"}
	msg := model.NewMessage()
	msg.ID = 8
	msg.Peer = alice.Key
	msg.From = alice.Key
	msg.Date = time.Now()
	msg.Media = model.Media{Kind: model.MediaVoice, Duration: 5}
	svc := &fakeService{ready: true, transcribeText: "hello from voice"}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(alice)
	a.OnHistory(alice.Key, 0, []*model.Message{msg}, true, false)
	a.toggleVoiceTranscript(msg)
	waitFor(t, func() bool { return !msg.TranscriptLoading && msg.Transcript == "hello from voice" })
	if svc.transcribePeer != alice.Key || svc.transcribeMsgID != 8 || !msg.ShowTranscript {
		t.Fatalf("transcribe = %q %d show=%v", svc.transcribePeer, svc.transcribeMsgID, msg.ShowTranscript)
	}
	a.toggleVoiceTranscript(msg)
	if msg.ShowTranscript {
		t.Fatal("transcript should hide")
	}
}
