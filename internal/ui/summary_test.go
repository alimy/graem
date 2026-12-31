package appui

import (
	"testing"
	"time"

	"github.com/alimy/graem/internal/config"
	"github.com/alimy/graem/internal/model"
)

func TestMessageAISummary(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	alice := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Alice"}
	msg := model.NewMessage()
	msg.ID = 9
	msg.Peer = alice.Key
	msg.From = alice.Key
	msg.Date = time.Now()
	msg.Text = "A long message to summarize"
	svc := &fakeService{ready: true, summaryText: "Short summary"}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(alice)
	a.OnHistory(alice.Key, 0, []*model.Message{msg}, true, false)
	a.toggleMessageSummary(msg)
	waitFor(t, func() bool { return !msg.SummaryLoading && msg.Summary == "Short summary" })
	if svc.summaryPeer != alice.Key || svc.summaryMsgID != 9 || !msg.ShowSummary {
		t.Fatalf("summary = %q %d show=%v", svc.summaryPeer, svc.summaryMsgID, msg.ShowSummary)
	}
	a.toggleMessageSummary(msg)
	if msg.ShowSummary {
		t.Fatal("summary should hide")
	}
}
