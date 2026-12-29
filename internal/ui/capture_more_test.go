package appui

import (
	"os"
	"testing"
	"time"

	"github.com/alimy/graem/internal/config"
	"github.com/alimy/graem/internal/model"
	graemtg "github.com/alimy/graem/internal/tg"
	"github.com/egoist/mygo/ui"
)

func TestCaptureAuthScreens(t *testing.T) {
	dir := os.Getenv("GRAEM_SHOT_DIR")
	if dir == "" {
		t.Skip("set GRAEM_SHOT_DIR to capture screens")
	}
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	app := newTestApp(&cfg, &fakeService{ready: true}, Hooks{})
	app.authForm.phone.Set("+15551234567")
	app.authForm.code.Set("12345")
	app.OnAuth(graemtg.AuthState{Step: graemtg.StepPhone})
	tt := ui.NewTester(app.View, 900, 640)
	saveImage(t, dir, "phone.png", tt)
	narrow := ui.NewTester(app.View, 380, 640)
	saveImage(t, dir, "phone-narrow.png", narrow)
	app.OnAuth(graemtg.AuthState{Step: graemtg.StepCode, Phone: "+15551234567"})
	tt.Frame()
	saveImage(t, dir, "code.png", tt)
	app.OnAuth(graemtg.AuthState{Step: graemtg.StepPassword})
	tt.Frame()
	saveImage(t, dir, "password.png", tt)
	app.OnAuth(graemtg.AuthState{Step: graemtg.StepSignUp})
	tt.Frame()
	saveImage(t, dir, "signup.png", tt)
}

func TestCapturePhotoViewer(t *testing.T) {
	dir := os.Getenv("GRAEM_SHOT_DIR")
	if dir == "" {
		t.Skip("set GRAEM_SHOT_DIR to capture screens")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true, Sig: ui.NewSignal(0)}
	alice := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Alice", Sig: ui.NewSignal(0)}
	svc := &fakeService{ready: true, self: self, download: gradientPNG(t, 960, 640)}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(alice)
	a.reg.Self = self
	a.OnReady(self)
	photo := func(id int, w, h int) *model.Message {
		m := model.NewMessage()
		m.ID = id
		m.Peer = alice.Key
		m.From = alice.Key
		m.Date = time.Now()
		m.Media = model.Media{Kind: model.MediaPhoto, Width: w, Height: h, Location: model.MediaLocation{Kind: model.LocationPhoto, PhotoID: int64(id), AccessHash: 1}}
		return m
	}
	m1 := photo(1, 960, 640)
	m2 := photo(2, 640, 960)
	a.OnHistory(alice.Key, 0, []*model.Message{m1, m2}, true, false)
	a.openPhoto(m1)
	tt := ui.NewTester(a.View, 900, 640)
	for i := 0; i < 50; i++ {
		tt.Frame()
		if a.media.Get(m1.Media.Location, 1600).Peek() != nil {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	tt.Frame()
	saveImage(t, dir, "viewer.png", tt)
	a.viewerZoomIn()
	a.viewerZoomIn()
	tt.Frame()
	tt.Advance(100 * time.Millisecond)
	for i := 0; i < 5; i++ {
		tt.Frame()
		time.Sleep(5 * time.Millisecond)
	}
	tt.Frame()
	saveImage(t, dir, "viewer-zoom.png", tt)
}

func TestCaptureGlobalSearch(t *testing.T) {
	dir := os.Getenv("GRAEM_SHOT_DIR")
	if dir == "" {
		t.Skip("set GRAEM_SHOT_DIR to capture screens")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true, Sig: ui.NewSignal(0)}
	alice := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Alice", Sig: ui.NewSignal(0)}
	team := &model.Peer{Key: model.ChannelKey(9), Kind: model.PeerChannel, ID: 9, Title: "Go Team", IsGroup: true, Sig: ui.NewSignal(0)}
	svc := &fakeService{ready: true, self: self}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(alice)
	a.reg.UpsertPeer(team)
	a.reg.Self = self
	a.OnReady(self)
	a.OnFolders([]model.Folder{
		{ID: 2, Title: "Work", Emoticon: "💼"},
		{ID: 3, Title: "Friends", Emoticon: "🎉"},
	})
	msg := func(id int, peer, from *model.Peer, text string) *model.Message {
		m := model.NewMessage()
		m.ID = id
		m.Peer = peer.Key
		m.From = from.Key
		m.Date = time.Now().Add(-time.Duration(id) * time.Hour)
		m.Text = text
		return m
	}
	results := []*model.Message{
		msg(3, team, alice, "hello from the team channel, this is a longer preview that should stay on one line"),
		msg(2, alice, alice, "hello, are we still on for lunch?"),
		msg(1, team, self, "hello everyone"),
	}
	if got := a.searchResultText(results[2]); got != "hello everyone" {
		t.Fatalf("self preview = %q", got)
	}
	tt := ui.NewTester(a.View, 1000, 700)
	a.searchQuery.Set("hello")
	a.openGlobalSearch()
	tt.Advance(400 * time.Millisecond)
	a.OnSearchResults("hello", searchOptionsAll(), results, false, false)
	tt.Frame()
	saveImage(t, dir, "search.png", tt)

	a.searchOpen.Set(false)
	tt.Frame()
	a.selected.Set(string(alice.Key))
	a.narrowChat.Set(true)
	a.openChatSearch()
	a.searchQuery.Set("hello")
	a.searchChanged("hello")
	tt.Advance(400 * time.Millisecond)
	a.OnChatSearchResults(alice.Key, "hello", searchOptionsAll(), results[1:], true, false)
	tt.Frame()
	saveImage(t, dir, "search-chat.png", tt)
}

func TestCaptureForwardPicker(t *testing.T) {
	dir := os.Getenv("GRAEM_SHOT_DIR")
	if dir == "" {
		t.Skip("set GRAEM_SHOT_DIR to capture screens")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true, Sig: ui.NewSignal(0)}
	alice := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Alice", Sig: ui.NewSignal(0)}
	team := &model.Peer{Key: model.ChannelKey(9), Kind: model.PeerChannel, ID: 9, Title: "Go Team", IsGroup: true, Sig: ui.NewSignal(0)}
	svc := &fakeService{ready: true, self: self}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(alice)
	a.reg.UpsertPeer(team)
	a.reg.Self = self
	a.reg.Dialogs = []*model.Dialog{model.NewDialog(alice), model.NewDialog(team)}
	a.reg.DialogsSig.Set(a.reg.Dialogs)
	a.OnReady(self)
	m := model.NewMessage()
	m.ID = 5
	m.Peer = alice.Key
	m.From = alice.Key
	m.Date = time.Now()
	m.Text = "the design is ready, can you send it to the team?"
	tt := ui.NewTester(a.View, 1000, 700)
	a.openForward(m)
	tt.Advance(100 * time.Millisecond)
	saveImage(t, dir, "forward.png", tt)
}

func TestCaptureSelection(t *testing.T) {
	dir := os.Getenv("GRAEM_SHOT_DIR")
	if dir == "" {
		t.Skip("set GRAEM_SHOT_DIR to capture screens")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true, Sig: ui.NewSignal(0)}
	alice := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Alice", Sig: ui.NewSignal(0)}
	svc := &fakeService{ready: true, self: self}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(alice)
	a.reg.Self = self
	a.reg.Dialogs = []*model.Dialog{model.NewDialog(alice)}
	a.reg.DialogsSig.Set(a.reg.Dialogs)
	a.OnReady(self)
	a.OnFolders([]model.Folder{{ID: 2, Title: "Work", Emoticon: "💼"}, {ID: 3, Title: "Friends", Emoticon: "🎉"}})
	a.selected.Set(string(alice.Key))
	a.narrowChat.Set(true)
	msg := func(id int, out bool, text string) *model.Message {
		m := model.NewMessage()
		m.ID = id
		m.Peer = alice.Key
		m.From = alice.Key
		if out {
			m.From = self.Key
			m.Out = true
			m.State = model.StateRead
		}
		m.Date = time.Now().Add(time.Duration(id-2) * time.Minute)
		m.Text = text
		return m
	}
	m1 := msg(1, false, "the design is ready, can you send it to the team?")
	m2 := msg(2, true, "sure, I will forward it now")
	m3 := msg(3, false, "thanks!")
	a.OnHistory(alice.Key, 0, []*model.Message{m1, m2, m3}, true, false)
	tt := ui.NewTester(a.View, 1000, 700)
	a.startSelection(alice.Key, 1)
	a.toggleSelection(alice.Key, 2)
	tt.Frame()
	saveImage(t, dir, "selection.png", tt)
}

func TestCaptureProfileEditor(t *testing.T) {
	dir := os.Getenv("GRAEM_SHOT_DIR")
	if dir == "" {
		t.Skip("set GRAEM_SHOT_DIR to capture screens")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{
		Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "Kin Lane",
		FirstName: "Kin", LastName: "Lane", Username: "kinlane", Bio: "Go, design and open source.",
		IsSelf: true, Sig: ui.NewSignal(0),
	}
	a := newTestApp(&cfg, &fakeService{ready: true, self: self}, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.Self = self
	a.OnReady(self)
	tt := ui.NewTester(a.View, 1000, 700)
	a.openProfileEditor()
	tt.Advance(100 * time.Millisecond)
	saveImage(t, dir, "profile.png", tt)
}

func TestCaptureContactEditor(t *testing.T) {
	dir := os.Getenv("GRAEM_SHOT_DIR")
	if dir == "" {
		t.Skip("set GRAEM_SHOT_DIR to capture screens")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true, Sig: ui.NewSignal(0)}
	alice := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Alice", FirstName: "Alice", Phone: "+15550101234", Sig: ui.NewSignal(0)}
	a := newTestApp(&cfg, &fakeService{ready: true, self: self}, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(alice)
	a.reg.Self = self
	a.OnReady(self)
	tt := ui.NewTester(a.View, 1000, 700)
	a.openContactEditor(alice)
	tt.Advance(100 * time.Millisecond)
	saveImage(t, dir, "contact.png", tt)
}

func TestCaptureAlbum(t *testing.T) {
	dir := os.Getenv("GRAEM_SHOT_DIR")
	if dir == "" {
		t.Skip("set GRAEM_SHOT_DIR to capture screens")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true, Sig: ui.NewSignal(0)}
	alice := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Alice", Sig: ui.NewSignal(0)}
	svc := &fakeService{ready: true, self: self, download: gradientPNG(t, 960, 640)}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(alice)
	a.reg.Self = self
	a.reg.Dialogs = []*model.Dialog{model.NewDialog(alice)}
	a.reg.DialogsSig.Set(a.reg.Dialogs)
	a.OnReady(self)
	a.selected.Set(string(alice.Key))
	a.narrowChat.Set(true)
	photo := func(id int, w, h int) *model.Message {
		m := model.NewMessage()
		m.ID = id
		m.Peer = alice.Key
		m.From = alice.Key
		m.Date = time.Now().Add(time.Duration(id) * time.Second)
		m.GroupedID = 77
		m.Media = model.Media{Kind: model.MediaPhoto, Width: w, Height: h, Location: model.MediaLocation{Kind: model.LocationPhoto, PhotoID: int64(id), AccessHash: 1}}
		return m
	}
	m1 := photo(1, 960, 640)
	m2 := photo(2, 640, 960)
	m3 := photo(3, 960, 640)
	m4 := photo(4, 640, 480)
	m4.Text = "design review shots"
	a.OnHistory(alice.Key, 0, []*model.Message{m1, m2, m3, m4}, true, false)
	tt := ui.NewTester(a.View, 1000, 700)
	for i := 0; i < 50; i++ {
		tt.Frame()
		if a.media.Get(m1.Media.Location, 900).Peek() != nil {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	tt.Frame()
	saveImage(t, dir, "album.png", tt)
}

func TestCaptureWidePhotoBubble(t *testing.T) {
	dir := os.Getenv("GRAEM_SHOT_DIR")
	if dir == "" {
		t.Skip("set GRAEM_SHOT_DIR to capture screens")
	}
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true, Sig: ui.NewSignal(0)}
	alice := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Alice", Sig: ui.NewSignal(0)}
	svc := &fakeService{ready: true, self: self, download: gradientPNG(t, 1600, 700)}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(alice)
	a.reg.Self = self
	a.reg.Dialogs = []*model.Dialog{model.NewDialog(alice)}
	a.reg.DialogsSig.Set(a.reg.Dialogs)
	a.OnReady(self)
	a.selected.Set(string(alice.Key))
	a.narrowChat.Set(true)
	m := model.NewMessage()
	m.ID = 1
	m.Peer = alice.Key
	m.From = alice.Key
	m.Date = time.Now()
	m.Text = "A wide photo should stay inside the bubble"
	m.Media = model.Media{
		Kind: model.MediaPhoto, Width: 1600, Height: 700,
		Location: model.MediaLocation{Kind: model.LocationPhoto, PhotoID: 991600, AccessHash: 1},
	}
	a.OnHistory(alice.Key, 0, []*model.Message{m}, true, false)
	tt := ui.NewTester(a.View, 1000, 700)
	for i := 0; i < 50; i++ {
		tt.Frame()
		if a.media.Get(m.Media.Location, 900).Peek() != nil {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	tt.Frame()
	saveImage(t, dir, "wide-photo-bubble.png", tt)
}

func TestCaptureAlbumSix(t *testing.T) {
	dir := os.Getenv("GRAEM_SHOT_DIR")
	if dir == "" {
		t.Skip("set GRAEM_SHOT_DIR to capture screens")
	}
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true, Sig: ui.NewSignal(0)}
	alice := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Alice", Sig: ui.NewSignal(0)}
	svc := &fakeService{ready: true, self: self, download: gradientPNG(t, 960, 640)}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(alice)
	a.reg.Self = self
	a.reg.Dialogs = []*model.Dialog{model.NewDialog(alice)}
	a.reg.DialogsSig.Set(a.reg.Dialogs)
	a.OnReady(self)
	a.selected.Set(string(alice.Key))
	a.narrowChat.Set(true)
	messages := make([]*model.Message, 0, 6)
	for i := 1; i <= 6; i++ {
		m := model.NewMessage()
		m.ID = i
		m.Peer = alice.Key
		m.From = alice.Key
		m.Date = time.Now().Add(time.Duration(i) * time.Second)
		m.GroupedID = 88
		w, h := 960, 640
		if i%2 == 0 {
			w, h = 640, 960
		}
		m.Media = model.Media{Kind: model.MediaPhoto, Width: w, Height: h, Location: model.MediaLocation{Kind: model.LocationPhoto, PhotoID: int64(i), AccessHash: 1}}
		messages = append(messages, m)
	}
	a.OnHistory(alice.Key, 0, messages, true, false)
	tt := ui.NewTester(a.View, 1000, 700)
	for i := 0; i < 50; i++ {
		tt.Frame()
		if a.media.Get(messages[0].Media.Location, 900).Peek() != nil {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	tt.Frame()
	saveImage(t, dir, "album-six.png", tt)
}

func TestCaptureScheduleDialog(t *testing.T) {
	dir := os.Getenv("GRAEM_SHOT_DIR")
	if dir == "" {
		t.Skip("set GRAEM_SHOT_DIR to capture screens")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true, Sig: ui.NewSignal(0)}
	alice := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Alice", Sig: ui.NewSignal(0)}
	a := newTestApp(&cfg, &fakeService{ready: true, self: self}, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(alice)
	a.reg.Self = self
	a.reg.Dialogs = []*model.Dialog{model.NewDialog(alice)}
	a.reg.DialogsSig.Set(a.reg.Dialogs)
	a.OnReady(self)
	a.selected.Set(string(alice.Key))
	a.narrowChat.Set(true)
	tt := ui.NewTester(a.View, 1000, 700)
	tt.Frame()
	a.draft.Set("send this tomorrow morning")
	a.openSchedule()
	tt.Advance(100 * time.Millisecond)
	saveImage(t, dir, "schedule.png", tt)
}

func TestCaptureScheduledList(t *testing.T) {
	dir := os.Getenv("GRAEM_SHOT_DIR")
	if dir == "" {
		t.Skip("set GRAEM_SHOT_DIR to capture screens")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true, Sig: ui.NewSignal(0)}
	alice := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Alice", Sig: ui.NewSignal(0)}
	a := newTestApp(&cfg, &fakeService{ready: true, self: self}, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(alice)
	a.reg.Self = self
	a.reg.Dialogs = []*model.Dialog{model.NewDialog(alice)}
	a.reg.DialogsSig.Set(a.reg.Dialogs)
	a.OnReady(self)
	a.selected.Set(string(alice.Key))
	a.narrowChat.Set(true)
	tt := ui.NewTester(a.View, 1000, 700)
	tt.Frame()
	a.openScheduledMessages()
	m1 := model.NewMessage()
	m1.ID = 1
	m1.Peer = alice.Key
	m1.From = self.Key
	m1.Out = true
	m1.Date = time.Now().Add(3 * time.Hour)
	m1.Text = "send the report before lunch"
	m2 := model.NewMessage()
	m2.ID = 2
	m2.Peer = alice.Key
	m2.From = self.Key
	m2.Out = true
	m2.Date = time.Now().Add(26 * time.Hour)
	m2.Text = "follow up tomorrow"
	a.OnScheduledMessages(alice.Key, []*model.Message{m1, m2})
	tt.Frame()
	saveImage(t, dir, "scheduled-list.png", tt)
	m1.Media = model.Media{Kind: model.MediaPhoto, FileName: "report.jpg"}
	a.openReschedule(m1)
	tt.Advance(100 * time.Millisecond)
	saveImage(t, dir, "schedule-edit.png", tt)
}
