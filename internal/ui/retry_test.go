package appui

import (
	"errors"
	"testing"
	"time"

	"github.com/alimy/graem/internal/config"
	"github.com/alimy/graem/internal/model"
)

func TestRetryFailedMessage(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	alice := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Alice"}
	svc := &fakeService{ready: true, self: self}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(alice)
	a.reg.Self = self
	a.OnReady(self)
	a.reg.Dialogs = []*model.Dialog{model.NewDialog(alice)}
	a.selected.Set(string(alice.Key))
	m := model.NewMessage()
	m.ID = -5
	m.RandomID = 5
	m.Peer = alice.Key
	m.From = self.Key
	m.Out = true
	m.State = model.StatePending
	m.Date = time.Now()
	m.Text = "hello"
	m.Entities = []model.Entity{{Kind: model.EntityBold, Offset: 0, Length: 5}}
	a.OnHistory(alice.Key, 0, []*model.Message{m}, true, false)
	a.OnSendFailed(5, errors.New("network"))
	if m.State != model.StateFailed {
		t.Fatal("message not marked failed")
	}
	a.retryMessage(m)
	if len(svc.sent) != 1 || svc.sent[0] != "hello" || m.State != model.StatePending || m.ID >= 0 {
		t.Fatalf("retry = sent=%v state=%v id=%d", svc.sent, m.State, m.ID)
	}
	if len(svc.sentEntities) != 1 || len(svc.sentEntities[0]) != 1 {
		t.Fatalf("retry entities = %+v", svc.sentEntities)
	}
}
