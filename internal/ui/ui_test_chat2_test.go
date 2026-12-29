package appui

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/alimy/graem/internal/config"
	"github.com/alimy/graem/internal/model"
	"github.com/egoist/mygo/ui"
)

func TestCopyMessageLink(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	alice := &model.Peer{Key: model.UserKey(8), Kind: model.PeerUser, ID: 8, Title: "Alice", Username: "alice"}
	a := newTestApp(&cfg, &fakeService{ready: true}, Hooks{})
	a.reg.UpsertPeer(alice)
	tt := ui.NewTester(a.View, 900, 640)
	m := model.NewMessage()
	m.ID = 5
	m.Peer = alice.Key
	m.From = alice.Key
	m.Date = time.Now()
	a.selected.Set(string(alice.Key))
	a.copyMessageLink(m)
	tt.Frame()
	if got := tt.Clipboard(); got != "https://t.me/alice/5" {
		t.Fatalf("clipboard = %q", got)
	}
}

func TestAlbumSelectionTogglesAllMessages(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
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
		m.Date = time.Now().Add(time.Duration(id) * time.Second)
		m.GroupedID = 55
		m.Media = model.Media{Kind: model.MediaPhoto, Width: 100, Height: 100, Location: model.MediaLocation{Kind: model.LocationPhoto, PhotoID: int64(id), AccessHash: 1}}
		return m
	}
	album := []*model.Message{photo(1), photo(2)}
	a.selected.Set(string(alice.Key))
	a.OnHistory(alice.Key, 0, album, true, false)
	h := a.reg.Histories[alice.Key]
	a.startAlbumSelection(alice.Key, album)
	if !h.Selecting || len(h.SelectedMessages()) != 2 {
		t.Fatalf("album selection = %v", h.Selected)
	}
	tt := ui.NewTester(a.View, 900, 640)
	tt.Frame()
	if !tt.HasText("2 selected") {
		t.Fatalf("selection count missing: %v", tt.Texts())
	}
	a.toggleAlbumSelection(alice.Key, album)
	if h.Selecting {
		t.Fatal("album selection did not clear")
	}
}

func TestArchiveFolderSwitchesChatList(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	alice := &model.Peer{Key: model.UserKey(8), Kind: model.PeerUser, ID: 8, Title: "Alice"}
	bob := &model.Peer{Key: model.UserKey(9), Kind: model.PeerUser, ID: 9, Title: "Bob"}
	svc := &fakeService{ready: true, self: self}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(alice)
	a.reg.UpsertPeer(bob)
	a.reg.Self = self
	mainDialog := model.NewDialog(alice)
	archiveDialog := model.NewDialog(bob)
	archiveDialog.FolderID = 1
	a.reg.Dialogs = []*model.Dialog{mainDialog, archiveDialog}
	a.reg.DialogsSig.Set(a.reg.Dialogs)
	a.OnReady(self)
	a.selected.Set(string(alice.Key))
	tt := ui.NewTester(a.View, 900, 640)
	tt.Frame()
	if !tt.HasText("Alice") || tt.HasText("Bob") {
		t.Fatalf("main folder = %v", tt.Texts())
	}
	a.archiveDialog(mainDialog)
	if svc.archivedPeer != alice.Key || !svc.archived {
		t.Fatalf("archive action = %q %v", svc.archivedPeer, svc.archived)
	}
	a.OnArchived(alice.Key, true)
	tt.Frame()
	if mainDialog.FolderID != 1 || a.selected.Peek() != "" {
		t.Fatalf("archive result = folder %d selected %q", mainDialog.FolderID, a.selected.Peek())
	}
	a.OnArchived(alice.Key, false)
	if mainDialog.FolderID != 0 {
		t.Fatalf("unarchive folder = %d", mainDialog.FolderID)
	}
	a.selected.Set(string(alice.Key))
	if err := tt.Click("Archive"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.selected.Peek() != "" {
		t.Fatalf("selection survived folder switch: %q", a.selected.Peek())
	}
	if !tt.HasText("Bob") || tt.HasText("Alice") {
		t.Fatalf("archive folder = %v", tt.Texts())
	}
	if err := tt.Click("Chats"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.HasText("Alice") || tt.HasText("Bob") {
		t.Fatalf("main folder after return = %v", tt.Texts())
	}
}

func TestEditContactName(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	alice := &model.Peer{Key: model.UserKey(8), Kind: model.PeerUser, ID: 8, Title: "Alice", FirstName: "Alice", IsContact: true}
	svc := &fakeService{ready: true, self: self}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(alice)
	a.reg.Self = self
	a.OnReady(self)
	tt := ui.NewTester(a.View, 900, 640)
	a.openContactEditor(alice)
	tt.Advance(60 * time.Millisecond)
	if !a.contactEdit || !tt.HasText("Edit contact") {
		t.Fatalf("edit mode = %v texts=%v", a.contactEdit, tt.Texts())
	}
	a.contactPhone.Set("")
	a.contactFirst.Set("Alicia")
	a.contactLast.Set("Cooper")
	a.saveContact()
	tt.Frame()
	if !svc.contactSaved || svc.contactFirst != "Alicia" || svc.contactLast != "Cooper" || a.contactOpen.Peek() {
		t.Fatalf("saved contact = %v %q %q open=%v", svc.contactSaved, svc.contactFirst, svc.contactLast, a.contactOpen.Peek())
	}
}

func TestCustomFolderFiltersDialogs(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	alice := &model.Peer{Key: model.UserKey(8), Kind: model.PeerUser, ID: 8, Title: "Alice"}
	bob := &model.Peer{Key: model.UserKey(9), Kind: model.PeerUser, ID: 9, Title: "Bob"}
	svc := &fakeService{ready: true, self: self}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(alice)
	a.reg.UpsertPeer(bob)
	a.reg.Self = self
	a.reg.Dialogs = []*model.Dialog{model.NewDialog(alice)}
	a.reg.DialogsSig.Set(a.reg.Dialogs)
	a.OnReady(self)
	tt := ui.NewTester(a.View, 900, 640)
	a.OnFolders([]model.Folder{{ID: 2, Title: "Work", Emoticon: "💼"}})
	tt.Frame()
	if !tt.HasText("Work") {
		t.Fatalf("folder tab missing: %v", tt.Texts())
	}
	if err := tt.Click("💼 Work"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if len(svc.folderLoads) != 1 || svc.folderLoads[0] != 2 {
		t.Fatalf("folder loads = %v", svc.folderLoads)
	}
	a.OnFolderDialogs(2, []*model.Dialog{model.NewDialog(bob)}, []*model.Peer{bob})
	tt.Frame()
	if !tt.HasText("Bob") || tt.HasText("Alice") {
		t.Fatalf("custom folder = %v", tt.Texts())
	}
	if err := tt.Click("Chats"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.HasText("Alice") || tt.HasText("Bob") {
		t.Fatalf("main folder after custom = %v", tt.Texts())
	}
}

func TestUploadProfilePhotoCallsService(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	svc := &fakeService{ready: true, self: self}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.Self = self
	a.OnReady(self)
	ui.NewTester(a.View, 900, 640)
	a.uploadProfilePhoto("/tmp/avatar.png")
	if svc.profilePhoto != "/tmp/avatar.png" {
		t.Fatalf("profile photo = %q", svc.profilePhoto)
	}
}

func TestCropSourceRect(t *testing.T) {
	cases := []struct {
		name     string
		w, h     int
		zoom     float64
		pan      ui.Point
		expected image.Rectangle
	}{
		{"wide center", 400, 200, 1, ui.Point{}, image.Rect(100, 0, 300, 200)},
		{"tall center", 200, 400, 1, ui.Point{}, image.Rect(0, 100, 200, 300)},
		{"square full", 200, 200, 1, ui.Point{}, image.Rect(0, 0, 200, 200)},
		{"pan right", 400, 200, 1, ui.Point{X: 1000}, image.Rect(0, 0, 200, 200)},
		{"pan left", 400, 200, 1, ui.Point{X: -1000}, image.Rect(200, 0, 400, 200)},
	}
	for _, tc := range cases {
		got := cropSourceRect(tc.w, tc.h, 320, tc.zoom, tc.pan)
		if got != tc.expected {
			t.Fatalf("%s = %v, want %v", tc.name, got, tc.expected)
		}
	}
}

func TestCropEditorUploadsSquareJPEG(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	src := image.NewRGBA(image.Rect(0, 0, 800, 400))
	for y := 0; y < 400; y++ {
		for x := 0; x < 800; x++ {
			src.Set(x, y, color.RGBA{R: 100, G: 150, B: 200, A: 255})
		}
	}
	path := filepath.Join(t.TempDir(), "avatar.png")
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(file, src); err != nil {
		t.Fatal(err)
	}
	_ = file.Close()
	svc := &fakeService{ready: true}
	a := newTestApp(&cfg, svc, Hooks{})
	tt := ui.NewTester(a.View, 900, 640)
	tt.Frame()
	a.openCropEditor(path, "", true)
	for i := 0; i < 200 && (a.cropLoading.Peek() || a.cropBitmap.Peek() == nil); i++ {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
	}
	if a.cropBitmap.Peek() == nil {
		t.Fatalf("crop preview missing: %q", a.cropErr.Peek())
	}
	a.cropZoom.Set(1.5)
	a.applyCrop()
	for i := 0; i < 200 && svc.profilePhoto == ""; i++ {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
		time.Sleep(time.Millisecond)
	}
	if svc.profilePhoto == "" || a.cropOpen.Peek() {
		t.Fatalf("crop upload path=%q open=%v err=%q busy=%v image=%v", svc.profilePhoto, a.cropOpen.Peek(), a.cropErr.Peek(), a.cropBusy.Peek(), a.cropImage != nil)
	}
	defer os.Remove(svc.profilePhoto)
	uploaded, err := os.Open(svc.profilePhoto)
	if err != nil {
		t.Fatal(err)
	}
	defer uploaded.Close()
	img, _, err := image.Decode(uploaded)
	if err != nil {
		t.Fatal(err)
	}
	if img.Bounds().Dx() != 512 || img.Bounds().Dy() != 512 {
		t.Fatalf("cropped size = %v", img.Bounds())
	}
}

func TestScheduleMessageSendsFutureDate(t *testing.T) {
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
	a.reg.Dialogs = []*model.Dialog{model.NewDialog(alice)}
	a.reg.DialogsSig.Set(a.reg.Dialogs)
	a.OnReady(self)
	a.selected.Set(string(alice.Key))
	tt := ui.NewTester(a.View, 900, 700)
	a.draft.Set("later")
	a.openSchedule()
	tt.Advance(60 * time.Millisecond)
	if !a.scheduleOpen.Peek() || a.scheduleText.Peek() != "later" || !a.scheduleDate.Peek().After(time.Now()) {
		t.Fatalf("schedule dialog = open=%v text=%q date=%v", a.scheduleOpen.Peek(), a.scheduleText.Peek(), a.scheduleDate.Peek())
	}
	if err := tt.Click("Never"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click("Every day"); err != nil {
		t.Fatal(err)
	}
	if a.scheduleRepeat.Peek() != 86400 {
		t.Fatalf("repeat = %d", a.scheduleRepeat.Peek())
	}
	when := time.Now().Add(2 * time.Hour).Truncate(time.Minute)
	a.scheduleText.Set("scheduled text")
	a.scheduleDate.Set(when)
	a.saveSchedule()
	tt.Frame()
	if a.scheduleOpen.Peek() {
		t.Fatal("schedule dialog did not close")
	}
	if svc.scheduledText != "scheduled text" || !svc.scheduledWhen.Equal(when) || svc.scheduledRepeat != 86400 || a.draft.Peek() != "" {
		t.Fatalf("scheduled = %q %v repeat=%d draft=%q", svc.scheduledText, svc.scheduledWhen, svc.scheduledRepeat, a.draft.Peek())
	}
}

func TestScheduledMessagesListActions(t *testing.T) {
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
	a.reg.Dialogs = []*model.Dialog{model.NewDialog(alice)}
	a.reg.DialogsSig.Set(a.reg.Dialogs)
	a.OnReady(self)
	a.selected.Set(string(alice.Key))
	tt := ui.NewTester(a.View, 900, 700)
	a.openScheduledMessages()
	tt.Frame()
	if len(svc.scheduledLoads) != 1 || svc.scheduledLoads[0] != alice.Key {
		t.Fatalf("scheduled loads = %v", svc.scheduledLoads)
	}
	m := model.NewMessage()
	m.ID = 12
	m.Peer = alice.Key
	m.From = self.Key
	m.Out = true
	m.Date = time.Now().Add(2 * time.Hour)
	m.Text = "scheduled later"
	a.OnScheduledMessages(alice.Key, []*model.Message{m})
	tt.Frame()
	if !tt.HasText("scheduled later") {
		t.Fatalf("scheduled message missing: %v", tt.Texts())
	}
	a.sendScheduledNow(m)
	if len(svc.sentScheduled) != 1 || svc.sentScheduled[0] != 12 {
		t.Fatalf("sent scheduled = %v", svc.sentScheduled)
	}
	a.OnScheduledRemoved(alice.Key, []int{12})
	tt.Frame()
	if len(a.scheduledMsgs.Peek()) != 0 {
		t.Fatalf("scheduled after remove = %v", a.scheduledMsgs.Peek())
	}
}

func TestEditGroupInfo(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	group := &model.Peer{Key: model.ChatKey(9), Kind: model.PeerChat, ID: 9, Title: "Old Group", Bio: "old about", IsGroup: true}
	svc := &fakeService{ready: true, self: self}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(group)
	a.reg.Self = self
	a.OnReady(self)
	tt := ui.NewTester(a.View, 900, 700)
	a.openGroupEditor(group)
	tt.Advance(60 * time.Millisecond)
	if !a.groupEditOpen.Peek() || a.groupTitle.Peek() != "Old Group" || a.groupAbout.Peek() != "old about" {
		t.Fatalf("group form = %v %q %q", a.groupEditOpen.Peek(), a.groupTitle.Peek(), a.groupAbout.Peek())
	}
	a.groupTitle.Set("New Group")
	a.groupAbout.Set("new about")
	a.saveGroupInfo()
	tt.Frame()
	if svc.editedPeer != group.Key || svc.editedTitle != "New Group" || svc.editedAbout != "new about" {
		t.Fatalf("edited = %q %q %q", svc.editedPeer, svc.editedTitle, svc.editedAbout)
	}
	a.OnPeerInfo(group.Key, "New Group", "new about")
	if group.Title != "New Group" || group.Bio != "new about" {
		t.Fatalf("peer info = %q %q", group.Title, group.Bio)
	}
}

func TestParseTelegramLink(t *testing.T) {
	cases := []struct {
		raw      string
		username string
		channel  int64
		message  int
		ok       bool
	}{
		{"https://t.me/alice", "alice", 0, 0, true},
		{"https://t.me/alice/42", "alice", 0, 42, true},
		{"t.me/alice/42", "alice", 0, 42, true},
		{"https://www.telegram.me/alice/42", "alice", 0, 42, true},
		{"https://t.me/c/123/7", "", 123, 7, true},
		{"https://t.me/s/channel/8", "channel", 0, 8, true},
		{"tg://resolve?domain=alice&post=9", "alice", 0, 9, true},
		{"https://example.com/alice/42", "", 0, 0, false},
		{"https://t.me/joinchat/abc", "", 0, 0, false},
	}
	for _, tc := range cases {
		username, channel, message, ok := parseTelegramLink(tc.raw)
		if username != tc.username || channel != tc.channel || message != tc.message || ok != tc.ok {
			t.Fatalf("%q = %q %d %d %v", tc.raw, username, channel, message, ok)
		}
	}
}

func TestOpenTelegramLinkResolvesAndJumps(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	alice := &model.Peer{Key: model.UserKey(8), Kind: model.PeerUser, ID: 8, Title: "Alice"}
	channel := &model.Peer{Key: model.ChannelKey(42), Kind: model.PeerChannel, ID: 42, Title: "Channel"}
	svc := &fakeService{ready: true, self: self}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(alice)
	a.reg.UpsertPeer(channel)
	a.reg.Self = self
	a.OnReady(self)
	tt := ui.NewTester(a.View, 900, 640)
	a.openTelegramLink("https://t.me/alice/5")
	if svc.resolvedUsername != "alice" || svc.resolvedMessage != 5 {
		t.Fatalf("resolve = %q %d", svc.resolvedUsername, svc.resolvedMessage)
	}
	a.OnLinkResolved(alice, 5)
	tt.Frame()
	if a.selected.Peek() != string(alice.Key) || len(svc.historyAt) == 0 ||
		svc.historyAt[len(svc.historyAt)-1] != (searchTarget{peer: alice.Key, id: 5}) {
		t.Fatalf("resolved jump = %q %+v", a.selected.Peek(), svc.historyAt)
	}
	a.selected.Set("")
	a.jumpID = 0
	a.openTelegramLink("https://t.me/c/42/7")
	if a.selected.Peek() != string(channel.Key) || len(svc.historyAt) == 0 ||
		svc.historyAt[len(svc.historyAt)-1] != (searchTarget{peer: channel.Key, id: 7}) {
		t.Fatalf("channel jump = %q %+v", a.selected.Peek(), svc.historyAt)
	}
}

func TestMemberListLoadsAndFilters(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	channel := &model.Peer{Key: model.ChannelKey(42), Kind: model.PeerChannel, ID: 42, Title: "Channel", IsChannel: true}
	alice := &model.Peer{Key: model.UserKey(8), Kind: model.PeerUser, ID: 8, Title: "Alice", Username: "alice"}
	bob := &model.Peer{Key: model.UserKey(9), Kind: model.PeerUser, ID: 9, Title: "Bob", Username: "bob"}
	svc := &fakeService{ready: true, self: self}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(channel)
	a.reg.UpsertPeer(alice)
	a.reg.UpsertPeer(bob)
	a.reg.Self = self
	a.OnReady(self)
	tt := ui.NewTester(a.View, 900, 700)
	a.openMembers(channel)
	tt.Frame()
	if len(svc.memberLoads) != 1 || svc.memberLoads[0] != channel.Key {
		t.Fatalf("member loads = %v", svc.memberLoads)
	}
	a.OnMembers(channel.Key, []*model.Peer{alice, bob}, 2, false)
	tt.Frame()
	if !tt.HasText("Alice") || !tt.HasText("Bob") || !tt.HasText("2 members") {
		t.Fatalf("members missing: %v", tt.Texts())
	}
	a.membersQuery.Set("bo")
	tt.Frame()
	if !tt.HasText("Bob") || tt.HasText("Alice") {
		t.Fatalf("member filter: %v", tt.Texts())
	}
	a.openMember(bob)
	tt.Frame()
	if a.selected.Peek() != string(bob.Key) {
		t.Fatalf("selected member = %q", a.selected.Peek())
	}
}

func TestChatBackgroundSetting(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	saved := 0
	a := newTestApp(&cfg, &fakeService{ready: true}, Hooks{SaveConfig: func() error { saved++; return nil }})
	ui.NewTester(a.View, 900, 640)
	a.setChatBackground("blue")
	if cfg.ChatBackground != "blue" || a.chatBackground.Peek() != "blue" || saved == 0 {
		t.Fatalf("background = %q signal=%q saved=%d", cfg.ChatBackground, a.chatBackground.Peek(), saved)
	}
	a.setChatBackground("unknown")
	if cfg.ChatBackground != "default" {
		t.Fatalf("normalized background = %q", cfg.ChatBackground)
	}
}

func TestProxyConnectionDiagnostics(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	svc := &fakeService{ready: true}
	a := newTestApp(&cfg, svc, Hooks{})
	tt := ui.NewTester(a.View, 900, 640)
	a.openProxySettings()
	tt.Frame()
	if err := tt.Click("Test connection"); err != nil {
		t.Fatal(err)
	}
	if svc.connectionTests != 1 || !a.connectionChecking.Peek() {
		t.Fatalf("connection tests = %d checking=%v", svc.connectionTests, a.connectionChecking.Peek())
	}
	a.OnConnectionCheck(120*time.Millisecond, nil)
	tt.Frame()
	if a.connectionChecking.Peek() || !tt.HasText("Connected in 120 ms") {
		t.Fatalf("diagnostics = checking=%v texts=%v", a.connectionChecking.Peek(), tt.Texts())
	}
	a.OnConnectionCheck(0, errors.New("timeout"))
	tt.Frame()
	if !a.connectionFailed.Peek() || !tt.HasText("Connection failed: timeout") {
		t.Fatalf("failure diagnostics = failed=%v texts=%v", a.connectionFailed.Peek(), tt.Texts())
	}
}

func TestNotificationSoundSetting(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	saved := 0
	a := newTestApp(&cfg, &fakeService{ready: true}, Hooks{SaveConfig: func() error { saved++; return nil }})
	ui.NewTester(a.View, 900, 640)
	a.setNotificationSound(false)
	if cfg.NotificationSound || a.notificationSound.Peek() || saved == 0 {
		t.Fatalf("sound = %v signal=%v saved=%d", cfg.NotificationSound, a.notificationSound.Peek(), saved)
	}
}

func TestContactsCSVRoundTrip(t *testing.T) {
	alice := &model.Peer{Key: model.UserKey(8), Kind: model.PeerUser, ID: 8, Title: "Alice", FirstName: "Alice", LastName: "Cooper", Phone: "+15550101234", Username: "alice", IsContact: true}
	bob := &model.Peer{Key: model.UserKey(9), Kind: model.PeerUser, ID: 9, Title: "Bob", FirstName: "Bob", Phone: "+15550109999"}
	data := contactsToCSV([]*model.Peer{alice, bob})
	contacts, err := parseContactsCSV(bytes.NewReader(data))
	if err != nil || len(contacts) != 1 {
		t.Fatalf("contacts = %+v err=%v", contacts, err)
	}
	if contacts[0].First != "Alice" || contacts[0].Last != "Cooper" || contacts[0].Phone != "+15550101234" || contacts[0].Username != "alice" {
		t.Fatalf("contact = %+v", contacts[0])
	}
}

func TestRemoveMemberUpdatesList(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	channel := &model.Peer{Key: model.ChannelKey(42), Kind: model.PeerChannel, ID: 42, Title: "Channel", IsChannel: true}
	bob := &model.Peer{Key: model.UserKey(9), Kind: model.PeerUser, ID: 9, Title: "Bob"}
	svc := &fakeService{ready: true, self: self}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(channel)
	a.reg.UpsertPeer(bob)
	a.reg.Self = self
	a.OnReady(self)
	a.membersPeer = channel.Key
	a.membersCount.Set(1)
	a.members.Set([]*model.Peer{bob})
	a.removeMemberNow(channel, bob)
	if svc.removedFrom != channel.Key || svc.removedMember != bob.Key {
		t.Fatalf("removed = %q %q", svc.removedFrom, svc.removedMember)
	}
	a.OnMemberRemoved(channel.Key, bob.Key)
	if len(a.members.Peek()) != 0 || a.membersCount.Peek() != 0 {
		t.Fatalf("members = %v count=%d", a.members.Peek(), a.membersCount.Peek())
	}
}

func TestInterfaceScaleSetting(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	saved := 0
	a := newTestApp(&cfg, &fakeService{ready: true}, Hooks{SaveConfig: func() error { saved++; return nil }})
	ui.NewTester(a.View, 900, 640)
	a.setUIScale(1.1)
	if cfg.UIScale != 1.1 || a.uiScale.Peek() != 1.1 || saved == 0 {
		t.Fatalf("scale = %v signal=%v saved=%d", cfg.UIScale, a.uiScale.Peek(), saved)
	}
	if a.ctx == nil || a.ctx.Zoom() < 1.09 || a.ctx.Zoom() > 1.11 {
		t.Fatalf("zoom = %v", a.ctx.Zoom())
	}
	a.setUIScale(4)
	if cfg.UIScale != 1 {
		t.Fatalf("normalized scale = %v", cfg.UIScale)
	}
}

func TestRescheduleScheduledMessage(t *testing.T) {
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
	a.reg.Dialogs = []*model.Dialog{model.NewDialog(alice)}
	a.reg.DialogsSig.Set(a.reg.Dialogs)
	a.OnReady(self)
	a.selected.Set(string(alice.Key))
	a.scheduledPeer = alice.Key
	tt := ui.NewTester(a.View, 900, 700)
	m := model.NewMessage()
	m.ID = 14
	m.Peer = alice.Key
	m.From = self.Key
	m.Out = true
	m.Date = time.Now().Add(time.Hour)
	m.Text = "reschedule me"
	a.openReschedule(m)
	tt.Frame()
	if !a.scheduleOpen.Peek() || a.scheduleExistingID != 14 || a.scheduleText.Peek() != "reschedule me" {
		t.Fatalf("reschedule form = open=%v id=%d text=%q", a.scheduleOpen.Peek(), a.scheduleExistingID, a.scheduleText.Peek())
	}
	when := time.Now().Add(5 * time.Hour).Truncate(time.Minute)
	a.scheduleDate.Set(when)
	a.saveSchedule()
	tt.Frame()
	if svc.editedScheduledID != 14 || svc.editedScheduledText != "reschedule me" || !svc.editedScheduledWhen.Equal(when) {
		t.Fatalf("rescheduled = %d %q %v", svc.editedScheduledID, svc.editedScheduledText, svc.editedScheduledWhen)
	}
	if a.scheduleExistingID != 0 {
		t.Fatalf("existing id = %d", a.scheduleExistingID)
	}
}

func TestEditScheduledMediaCaption(t *testing.T) {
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
	a.reg.Dialogs = []*model.Dialog{model.NewDialog(alice)}
	a.reg.DialogsSig.Set(a.reg.Dialogs)
	a.OnReady(self)
	a.selected.Set(string(alice.Key))
	a.scheduledPeer = alice.Key
	tt := ui.NewTester(a.View, 900, 700)
	m := model.NewMessage()
	m.ID = 15
	m.Peer = alice.Key
	m.From = self.Key
	m.Out = true
	m.Date = time.Now().Add(time.Hour)
	m.Text = "old caption"
	m.RepeatPeriod = 86400
	m.Media = model.Media{Kind: model.MediaPhoto, Width: 640, Height: 480}
	a.openReschedule(m)
	tt.Frame()
	if !a.scheduleOpen.Peek() || a.scheduleExistingID != 15 || a.scheduleExistingMedia != model.MediaPhoto {
		t.Fatalf("edit form = open=%v id=%d media=%v", a.scheduleOpen.Peek(), a.scheduleExistingID, a.scheduleExistingMedia)
	}
	if a.scheduleText.Peek() != "old caption" || a.scheduleRepeat.Peek() != 86400 {
		t.Fatalf("edit fields = %q repeat=%d", a.scheduleText.Peek(), a.scheduleRepeat.Peek())
	}
	when := time.Now().Add(5 * time.Hour).Truncate(time.Minute)
	a.scheduleText.Set("new caption")
	a.scheduleDate.Set(when)
	a.saveSchedule()
	tt.Frame()
	if svc.editedScheduledID != 15 || svc.editedScheduledText != "new caption" || !svc.editedScheduledWhen.Equal(when) || svc.editedScheduledRepeat != 86400 {
		t.Fatalf("edited media = %d %q %v repeat=%d", svc.editedScheduledID, svc.editedScheduledText, svc.editedScheduledWhen, svc.editedScheduledRepeat)
	}
}

func TestJoinRequestListActions(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	channel := &model.Peer{Key: model.ChannelKey(42), Kind: model.PeerChannel, ID: 42, Title: "Channel", IsChannel: true}
	alice := &model.Peer{Key: model.UserKey(8), Kind: model.PeerUser, ID: 8, Title: "Alice"}
	svc := &fakeService{ready: true, self: self}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(channel)
	a.reg.UpsertPeer(alice)
	a.reg.Self = self
	a.OnReady(self)
	tt := ui.NewTester(a.View, 900, 700)
	a.openJoinRequests(channel)
	tt.Frame()
	if len(svc.joinLoads) != 1 || svc.joinLoads[0] != channel.Key {
		t.Fatalf("join loads = %v", svc.joinLoads)
	}
	request := model.JoinRequest{User: alice, About: "let me in", Date: time.Now()}
	a.OnJoinRequests(channel.Key, []model.JoinRequest{request}, 1)
	tt.Frame()
	if !tt.HasText("Alice") || !tt.HasText("let me in") || !tt.HasText("1 pending") {
		t.Fatalf("join request missing: %v", tt.Texts())
	}
	a.resolveJoinRequest(request, true)
	if svc.resolvedJoinUser != alice.Key || !svc.resolvedJoinOK {
		t.Fatalf("resolved = %q %v", svc.resolvedJoinUser, svc.resolvedJoinOK)
	}
	a.OnJoinRequestResolved(channel.Key, alice.Key, true)
	tt.Frame()
	if len(a.joinRequests.Peek()) != 0 {
		t.Fatalf("join requests = %v", a.joinRequests.Peek())
	}
}
