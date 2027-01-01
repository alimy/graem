package appui

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/config"
	"github.com/alimy/graem/internal/model"
)

func TestPollVotersDialog(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	alice := &model.Peer{Key: model.UserKey(8), Kind: model.PeerUser, ID: 8, Title: "Alice"}
	svc := &fakeService{ready: true, self: self, pollVoters: []model.PollVoter{
		{Peer: alice, Option: []byte("a"), Date: time.Now()},
	}}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(alice)
	a.reg.Self = self
	a.OnReady(self)
	m := model.NewMessage()
	m.ID = 5
	m.Peer = alice.Key
	m.From = alice.Key
	m.Date = time.Now()
	answers := []model.PollAnswer{
		{Text: "Yes", Option: []byte("a"), Voters: 1},
		{Text: "No", Option: []byte("b")},
	}
	m.Media = model.Media{Kind: model.MediaPoll, Poll: &model.Poll{
		Question: "Lunch?", Public: true, Total: 1, Answers: answers,
	}}
	a.OnHistory(alice.Key, 0, []*model.Message{m}, true, false)
	a.selected.Set(string(alice.Key))
	tt := ui.NewTester(a.View, 900, 640)
	tt.Frame()
	if err := tt.Click("View voters"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, func() bool {
		tt.Frame()
		return len(a.pollVotersList.Peek()) == 1 && !a.pollVotersLoading.Peek()
	})
	tt.Frame()
	if svc.pollVotersPeer != alice.Key || svc.pollVotersMsgID != 5 || !a.pollVotersOpen.Peek() {
		t.Fatalf("poll voters = peer %q msg %d open %v", svc.pollVotersPeer, svc.pollVotersMsgID, a.pollVotersOpen.Peek())
	}
	if !tt.HasText("Voters") || !tt.HasText("Alice") || !tt.HasText("Yes") {
		t.Fatalf("poll voters dialog texts = %v", tt.Texts())
	}
}

func TestPollContextMenuViewVoters(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	alice := &model.Peer{Key: model.UserKey(8), Kind: model.PeerUser, ID: 8, Title: "Alice"}
	svc := &fakeService{ready: true, self: self}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(alice)
	a.reg.Self = self
	a.OnReady(self)
	m := model.NewMessage()
	m.ID = 5
	m.Peer = alice.Key
	m.From = alice.Key
	m.Date = time.Now()
	m.Media = model.Media{Kind: model.MediaPoll, Poll: &model.Poll{
		Question: "Lunch?", Public: true, Total: 1,
		Answers: []model.PollAnswer{{Text: "Yes", Option: []byte("a"), Voters: 1}},
	}}
	a.OnHistory(alice.Key, 0, []*model.Message{m}, true, false)
	a.selected.Set(string(alice.Key))
	tt := ui.NewTester(a.View, 900, 640)
	tt.Frame()
	if err := tt.RightClick("Lunch?"); err != nil {
		t.Fatalf("right click poll: %v", err)
	}
	tt.Frame()
	if err := tt.Click("View voters"); err != nil {
		t.Fatalf("menu view voters: %v", err)
	}
	if !a.pollVotersOpen.Peek() {
		t.Fatal("poll voters dialog did not open from context menu")
	}
}
