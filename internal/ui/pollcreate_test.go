package appui

import (
	"testing"
	"time"

	"github.com/alimy/graem/internal/config"
	"github.com/alimy/graem/internal/model"
)

func pollTestApp(t *testing.T) (*App, *fakeService, *model.Peer) {
	t.Helper()
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	svc := &fakeService{ready: true}
	alice := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Alice"}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(alice)
	a.reg.Dialogs = []*model.Dialog{model.NewDialog(alice)}
	a.ready.Set(true)
	a.selected.Set(string(alice.Key))
	return a, svc, alice
}

func TestCreatePoll(t *testing.T) {
	a, svc, alice := pollTestApp(t)
	a.openCreatePoll()
	if !a.pollOpen.Peek() || a.pollPeer != alice.Key {
		t.Fatalf("poll dialog = %v %s", a.pollOpen.Peek(), a.pollPeer)
	}
	a.pollQuestion.Set("Lunch?")
	a.pollOptions[0].Set("Pizza")
	a.pollOptions[1].Set("Soup")
	a.pollMultiple.Set(true)
	a.pollQuiz.Set(true)
	a.pollCorrect[1].Set(true)
	a.pollSolution.Set("Soup is correct")
	a.addPollOption()
	a.pollOptions[2].Set("Salad")
	a.sendPoll()
	if a.pollOpen.Peek() || a.pollErr.Peek() != "" {
		t.Fatalf("poll close = %v %q", a.pollOpen.Peek(), a.pollErr.Peek())
	}
	draft := svc.pollDraft
	if svc.pollPeer != alice.Key || draft.Question != "Lunch?" || len(draft.Options) != 3 {
		t.Fatalf("poll = %s %+v", svc.pollPeer, draft)
	}
	if !draft.Anonymous || !draft.Multiple || !draft.Quiz || draft.Solution != "Soup is correct" {
		t.Fatalf("poll flags = %+v", draft)
	}
	if len(draft.CorrectAnswers) != 1 || draft.CorrectAnswers[0] != 1 {
		t.Fatalf("correct answers = %v", draft.CorrectAnswers)
	}
	if draft.Options[2] != "Salad" {
		t.Fatalf("options = %v", draft.Options)
	}

	a.openCreatePoll()
	a.pollQuestion.Set("Question")
	a.pollOptions[0].Set("Same")
	a.pollOptions[1].Set("same")
	a.sendPoll()
	if a.pollErr.Peek() == "" || !a.pollOpen.Peek() {
		t.Fatal("duplicate options accepted")
	}
}

func TestCreateTodo(t *testing.T) {
	a, svc, alice := pollTestApp(t)
	a.openCreateTodo()
	if !a.todoOpen.Peek() || a.todoPeer != alice.Key {
		t.Fatalf("todo dialog = %v %s", a.todoOpen.Peek(), a.todoPeer)
	}
	a.todoTitle.Set("Groceries")
	a.todoItems[0].Set("Milk")
	a.addTodoItem()
	a.todoItems[1].Set("Bread")
	a.todoOthersComplete.Set(true)
	a.sendTodo()
	if a.todoOpen.Peek() || a.todoErr.Peek() != "" {
		t.Fatalf("todo close = %v %q", a.todoOpen.Peek(), a.todoErr.Peek())
	}
	draft := svc.todoDraft
	if svc.todoPeer != alice.Key || draft.Title != "Groceries" || len(draft.Items) != 2 {
		t.Fatalf("todo = %s %+v", svc.todoPeer, draft)
	}
	if draft.Items[1] != "Bread" || !draft.OthersCanComplete || draft.OthersCanAppend {
		t.Fatalf("todo fields = %+v", draft)
	}

	a.openCreateTodo()
	a.sendTodo()
	if a.todoErr.Peek() == "" || !a.todoOpen.Peek() {
		t.Fatal("empty todo accepted")
	}
}

func TestTodoToggle(t *testing.T) {
	a, svc, alice := pollTestApp(t)
	m := model.NewMessage()
	m.ID = 12
	m.Peer = alice.Key
	m.From = alice.Key
	m.Date = time.Now()
	m.Out = true
	m.Media = model.Media{
		Kind: model.MediaTodo,
		Todo: &model.TodoList{
			Title: "Tasks",
			Items: []model.TodoItem{{ID: 1, Text: "One"}, {ID: 2, Text: "Two"}},
		},
	}
	a.toggleTodoItem(m, m.Media.Todo.Items[0])
	if !m.Media.Todo.Items[0].Done || svc.todoToggleMsg != 12 || !svc.todoToggleDone {
		t.Fatalf("toggle = %+v %d %v", m.Media.Todo.Items, svc.todoToggleMsg, svc.todoToggleDone)
	}
	if len(svc.todoToggleIDs) != 1 || svc.todoToggleIDs[0] != 1 {
		t.Fatalf("toggle ids = %v", svc.todoToggleIDs)
	}
	a.toggleTodoItem(m, m.Media.Todo.Items[0])
	if m.Media.Todo.Items[0].Done || svc.todoToggleDone {
		t.Fatal("item did not uncomplete")
	}
}

func TestCloseCreatorPoll(t *testing.T) {
	a, svc, alice := pollTestApp(t)
	m := model.NewMessage()
	m.ID = 15
	m.Peer = alice.Key
	m.From = alice.Key
	m.Date = time.Now()
	m.Out = true
	m.Media = model.Media{
		Kind: model.MediaPoll,
		Poll: &model.Poll{
			ID:       99,
			Question: "Lunch?",
			Creator:  true,
			Answers:  []model.PollAnswer{{Text: "Yes", Option: []byte("a")}, {Text: "No", Option: []byte("b")}},
		},
	}
	a.closePollMessage(m)
	if svc.pollClosed == nil || svc.pollClosed.ID != 99 || svc.pollClosedID != 15 || svc.pollClosedPeer != alice.Key || !m.Media.Poll.Closed {
		t.Fatalf("close poll = peer %s id %d poll %+v closed %v", svc.pollClosedPeer, svc.pollClosedID, svc.pollClosed, m.Media.Poll.Closed)
	}
	a.closePollMessage(m)
	if svc.pollClosedID != 15 {
		t.Fatal("closed poll called twice")
	}
}
