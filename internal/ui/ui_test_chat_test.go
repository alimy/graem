package appui

import (
	"testing"
	"time"

	"github.com/alimy/graem/internal/config"
	"github.com/alimy/graem/internal/i18n"
	"github.com/alimy/graem/internal/model"
	"github.com/egoist/mygo/ui"
)

func TestMessageTTLBadge(t *testing.T) {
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
	m := model.NewMessage()
	m.ID = 5
	m.Peer = alice.Key
	m.From = alice.Key
	m.Date = time.Now()
	m.Text = "ephemeral message"
	m.TTLPeriod = 3600
	a.selected.Set(string(alice.Key))
	a.OnHistory(alice.Key, 0, []*model.Message{m}, true, false)
	tt := ui.NewTester(a.View, 800, 600)
	tt.Frame()
	if _, ok := tt.Find("Auto-delete timer"); !ok {
		t.Fatalf("ttl badge missing: %v", tt.Texts())
	}
}

func TestSpoilerPhotoRevealsBeforeOpeningViewer(t *testing.T) {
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
	m := model.NewMessage()
	m.ID = 5
	m.Peer = alice.Key
	m.From = alice.Key
	m.Date = time.Now()
	m.Media = model.Media{
		Kind: model.MediaPhoto, Width: 800, Height: 600, Spoiler: true,
		Location: model.MediaLocation{Kind: model.LocationPhoto, PhotoID: 5, AccessHash: 1},
	}
	a.selected.Set(string(alice.Key))
	a.OnHistory(alice.Key, 0, []*model.Message{m}, true, false)
	tt := ui.NewTester(a.View, 800, 600)
	tt.Frame()
	if _, ok := tt.Find("Spoiler"); !ok {
		t.Fatalf("spoiler label missing: %v", tt.Texts())
	}
	if err := tt.Click("Spoiler"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !m.MediaRevealed || a.viewerOpen.Peek() {
		t.Fatalf("after reveal: revealed=%v viewer=%v", m.MediaRevealed, a.viewerOpen.Peek())
	}
	if err := tt.Click("Photo"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !a.viewerOpen.Peek() {
		t.Fatal("revealed photo click did not open viewer")
	}
}

func TestAlbumSpoilerRevealsSingleCell(t *testing.T) {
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
	photo := func(id int, spoiler bool) *model.Message {
		m := model.NewMessage()
		m.ID = id
		m.Peer = alice.Key
		m.From = alice.Key
		m.Date = time.Now().Add(time.Duration(id) * time.Second)
		m.GroupedID = 66
		m.Media = model.Media{
			Kind: model.MediaPhoto, Width: 320, Height: 240, Spoiler: spoiler,
			Location: model.MediaLocation{Kind: model.LocationPhoto, PhotoID: int64(id), AccessHash: 1},
		}
		return m
	}
	first, second := photo(1, true), photo(2, false)
	a.selected.Set(string(alice.Key))
	a.OnHistory(alice.Key, 0, []*model.Message{first, second}, true, false)
	tt := ui.NewTester(a.View, 800, 600)
	tt.Frame()
	if err := tt.Click("Spoiler"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !first.MediaRevealed || second.MediaRevealed || a.viewerOpen.Peek() {
		t.Fatalf("album reveal: first=%v second=%v viewer=%v", first.MediaRevealed, second.MediaRevealed, a.viewerOpen.Peek())
	}
}

func TestPhotoViewerStaysWithinAlbum(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	alice := &model.Peer{Key: model.UserKey(8), Kind: model.PeerUser, ID: 8, Title: "Alice"}
	a := newTestApp(&cfg, &fakeService{ready: true}, Hooks{})
	a.reg.UpsertPeer(alice)
	photo := func(id int, grouped int64) *model.Message {
		m := model.NewMessage()
		m.ID = id
		m.Peer = alice.Key
		m.From = alice.Key
		m.Date = time.Now()
		m.GroupedID = grouped
		m.Media = model.Media{Kind: model.MediaPhoto, Width: 800, Height: 600, Location: model.MediaLocation{Kind: model.LocationPhoto, PhotoID: int64(id), AccessHash: 1}}
		return m
	}
	album1, album2 := photo(1, 99), photo(2, 99)
	standalone := photo(3, 0)
	a.OnHistory(alice.Key, 0, []*model.Message{album1, album2, standalone}, true, false)
	a.openPhoto(album2)
	if a.viewerCount.Peek() != 2 || a.viewerPhotos[0] != album1 || a.viewerPhotos[1] != album2 {
		t.Fatalf("album photos = %d %+v", a.viewerCount.Peek(), a.viewerPhotos)
	}
	a.viewerPrev()
	if a.viewerMsg.Peek() != album1 {
		t.Fatal("album previous failed")
	}
}

func TestGlobalSearchOpensResultAtMessage(t *testing.T) {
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
	tt := ui.NewTester(a.View, 900, 640)
	a.searchQuery.Set("hello")
	a.openGlobalSearch()
	tt.Advance(400 * time.Millisecond)
	if len(svc.searches) != 1 || svc.searches[0] != "hello" {
		t.Fatalf("searches = %v", svc.searches)
	}
	m := model.NewMessage()
	m.ID = 42
	m.Peer = alice.Key
	m.From = alice.Key
	m.Date = time.Now()
	m.Text = "hello search result"
	a.OnSearchResults("hello", searchOptionsAll(), []*model.Message{m}, true, false)
	tt.Frame()
	if !tt.HasText("hello search result") || !tt.HasText("Alice") {
		t.Fatalf("search results missing: %v", tt.Texts())
	}
	if err := tt.Click("hello search result"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.selected.Peek() != string(alice.Key) {
		t.Fatalf("selected = %q", a.selected.Peek())
	}
	if len(svc.historyAt) != 1 || svc.historyAt[0] != (searchTarget{peer: alice.Key, id: 42}) {
		t.Fatalf("historyAt = %+v", svc.historyAt)
	}
	a.OnHistoryAt(alice.Key, 0, []*model.Message{m}, m.ID)
	tt.Advance(100 * time.Millisecond)
	h := a.reg.Histories[alice.Key]
	if h == nil || h.Loading || len(h.Messages) != 1 || h.Messages[0].ID != 42 {
		t.Fatalf("history after jump = %+v", h)
	}
	if h.Primed {
		t.Fatal("jumped history must reload latest on next open")
	}
}

func TestChatSearchScopesToSelectedChat(t *testing.T) {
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
	a.selected.Set(string(alice.Key))
	a.narrowChat.Set(true)
	tt := ui.NewTester(a.View, 900, 640)
	a.openChatSearch()
	tt.Frame()
	if a.searchScope.Peek() != "chat" || a.searchPeer != alice.Key {
		t.Fatalf("scope = %q peer = %q", a.searchScope.Peek(), a.searchPeer)
	}
	if !tt.HasText("This chat") || !tt.HasText("Global") {
		t.Fatalf("scope chips missing: %v", tt.Texts())
	}
	a.searchQuery.Set("hello")
	a.searchChanged("hello")
	tt.Advance(400 * time.Millisecond)
	if len(svc.chatSearches) != 1 || svc.chatSearches[0] != (chatSearch{peer: alice.Key, query: "hello"}) {
		t.Fatalf("chat searches = %+v", svc.chatSearches)
	}
	if len(svc.searches) != 0 {
		t.Fatalf("unexpected global searches: %v", svc.searches)
	}
	m := model.NewMessage()
	m.ID = 7
	m.Peer = alice.Key
	m.From = alice.Key
	m.Date = time.Now()
	m.Text = "hello from this chat"
	a.OnChatSearchResults(alice.Key, "hello", searchOptionsAll(), []*model.Message{m}, true, false)
	tt.Frame()
	if !tt.HasText("hello from this chat") {
		t.Fatalf("chat result missing: %v", tt.Texts())
	}
	other := model.NewMessage()
	other.ID = 9
	other.Peer = alice.Key
	other.From = alice.Key
	other.Date = time.Now()
	other.Text = "stale global result"
	a.OnSearchResults("hello", searchOptionsAll(), []*model.Message{other}, true, false)
	tt.Frame()
	if tt.HasText("stale global result") {
		t.Fatal("global response replaced chat-scoped results")
	}
}

func TestForwardMessagePicker(t *testing.T) {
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
	a.reg.Dialogs = []*model.Dialog{model.NewDialog(alice), model.NewDialog(bob)}
	a.reg.DialogsSig.Set(a.reg.Dialogs)
	a.OnReady(self)
	m := model.NewMessage()
	m.ID = 5
	m.Peer = alice.Key
	m.From = alice.Key
	m.Date = time.Now()
	m.Text = "forward this"
	tt := ui.NewTester(a.View, 900, 640)
	a.openForward(m)
	tt.Advance(60 * time.Millisecond)
	if !a.forwardOpen.Peek() || !tt.HasText("Forward message") || !tt.HasText("forward this") || !tt.HasText("Bob") {
		t.Fatalf("forward dialog missing: open=%v texts=%v", a.forwardOpen.Peek(), tt.Texts())
	}
	a.query.Set("zzz")
	a.forwardQuery.Set("bo")
	tt.Frame()
	filtered := a.forwardDialogs()
	if len(filtered) != 1 || filtered[0].Peer != bob {
		t.Fatalf("forward filter = %+v", filtered)
	}
	if !tt.HasText("Bob") || tt.HasText("Alice") {
		t.Fatalf("forward filter failed: %v", tt.Texts())
	}
	if err := tt.Click("Bob"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.forwardOpen.Peek() {
		t.Fatal("forward dialog did not close")
	}
	if len(svc.forwards) != 1 {
		t.Fatalf("forwards = %+v", svc.forwards)
	}
	got := svc.forwards[0]
	if got.to != bob.Key || got.from != alice.Key || len(got.ids) != 1 || got.ids[0] != 5 {
		t.Fatalf("forward = %+v", got)
	}
}

func TestMultiSelectForwardAndDelete(t *testing.T) {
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
	a.reg.Dialogs = []*model.Dialog{model.NewDialog(alice), model.NewDialog(bob)}
	a.reg.DialogsSig.Set(a.reg.Dialogs)
	a.OnReady(self)
	a.selected.Set(string(alice.Key))
	a.narrowChat.Set(true)
	m1 := model.NewMessage()
	m1.ID = 1
	m1.Peer = alice.Key
	m1.From = alice.Key
	m1.Date = time.Now().Add(-time.Minute)
	m1.Text = "Hello one"
	m2 := model.NewMessage()
	m2.ID = 2
	m2.Peer = alice.Key
	m2.From = alice.Key
	m2.Date = time.Now()
	m2.Text = "Hello two"
	a.OnHistory(alice.Key, 0, []*model.Message{m1, m2}, true, false)
	tt := ui.NewTester(a.View, 900, 640)
	a.startSelection(alice.Key, 1)
	tt.Frame()
	h := a.reg.Histories[alice.Key]
	if !h.Selecting || !h.Selected[1] || !tt.HasText("1 selected") {
		t.Fatalf("selection not started: %+v texts=%v", h.Selected, tt.Texts())
	}
	rect, ok := tt.Find("Hello one")
	if !ok {
		t.Fatal("message text not found")
	}
	tt.ClickAt(rect.Center())
	tt.Frame()
	if h.Selecting {
		t.Fatal("clicking the only selected message did not leave selection mode")
	}
	a.startSelection(alice.Key, 1)
	a.toggleSelection(alice.Key, 2)
	tt.Frame()
	if len(h.Selected) != 2 || !tt.HasText("2 selected") {
		t.Fatalf("selection = %+v texts=%v", h.Selected, tt.Texts())
	}
	a.forwardSelected(alice.Key)
	tt.Advance(60 * time.Millisecond)
	if !a.forwardOpen.Peek() || !tt.HasText("2 messages") {
		t.Fatalf("selection forward did not open: %v %v", a.forwardOpen.Peek(), tt.Texts())
	}
	a.forwardTo(bob)
	tt.Frame()
	if len(svc.forwards) != 1 || len(svc.forwards[0].ids) != 2 || svc.forwards[0].ids[0] != 1 || svc.forwards[0].ids[1] != 2 {
		t.Fatalf("forwards = %+v", svc.forwards)
	}
	a.OnForwarded(bob.Key)
	tt.Frame()
	if h.Selecting {
		t.Fatal("selection was not cleared after forwarding")
	}
	a.startSelection(alice.Key, 1)
	a.deleteSelectedNow(alice.Key, []int{1})
	tt.Frame()
	if h.MessageByID(1) != nil || h.Selecting {
		t.Fatalf("batch delete failed: selecting=%v messages=%d", h.Selecting, len(h.Messages))
	}
}

func TestGlobalSearchLoadMore(t *testing.T) {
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
	m1 := model.NewMessage()
	m1.ID = 2
	m1.Peer = alice.Key
	m1.From = alice.Key
	m1.Date = time.Now()
	m1.Text = "first page result"
	m2 := model.NewMessage()
	m2.ID = 1
	m2.Peer = alice.Key
	m2.From = alice.Key
	m2.Date = time.Now().Add(-time.Hour)
	m2.Text = "second page result"
	tt := ui.NewTester(a.View, 900, 640)
	a.searchQuery.Set("hello")
	a.openGlobalSearch()
	tt.Advance(400 * time.Millisecond)
	a.OnSearchResults("hello", searchOptionsAll(), []*model.Message{m1}, false, false)
	tt.Frame()
	if !tt.HasText("Load more results") {
		t.Fatalf("load more missing: %v", tt.Texts())
	}
	a.loadMoreSearch()
	tt.Frame()
	if len(svc.searchesMore) != 1 || svc.searchesMore[0] != "hello" {
		t.Fatalf("search more = %v", svc.searchesMore)
	}
	a.OnSearchResults("hello", searchOptionsAll(), []*model.Message{m2}, true, true)
	tt.Frame()
	if !tt.HasText("first page result") || !tt.HasText("second page result") {
		t.Fatalf("paged results missing: %v", tt.Texts())
	}
	if tt.HasText("Load more results") {
		t.Fatal("load more still shown after the last page")
	}
}

func TestChatSearchLoadMore(t *testing.T) {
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
	a.selected.Set(string(alice.Key))
	a.narrowChat.Set(true)
	tt := ui.NewTester(a.View, 900, 640)
	a.openChatSearch()
	a.searchQuery.Set("hello")
	a.searchChanged("hello")
	tt.Advance(400 * time.Millisecond)
	m := model.NewMessage()
	m.ID = 2
	m.Peer = alice.Key
	m.From = alice.Key
	m.Date = time.Now()
	m.Text = "chat page one"
	a.OnChatSearchResults(alice.Key, "hello", searchOptionsAll(), []*model.Message{m}, false, false)
	tt.Frame()
	if !tt.HasText("Load more results") {
		t.Fatalf("chat load more missing: %v", tt.Texts())
	}
	a.loadMoreSearch()
	if len(svc.chatSearchesMore) != 1 || svc.chatSearchesMore[0] != (chatSearch{peer: alice.Key, query: "hello"}) {
		t.Fatalf("chat search more = %+v", svc.chatSearchesMore)
	}
}

func TestProfileEditorSavesNameAndBio(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{
		Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "Old Name",
		FirstName: "Old", LastName: "Name", Bio: "old bio", IsSelf: true,
	}
	svc := &fakeService{ready: true, self: self}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.Self = self
	a.OnReady(self)
	tt := ui.NewTester(a.View, 900, 640)
	a.openProfileEditor()
	tt.Advance(60 * time.Millisecond)
	if !a.profileOpen.Peek() || !tt.HasText("Edit profile") {
		t.Fatalf("profile dialog missing: %v", tt.Texts())
	}
	if a.profileFirst.Peek() != "Old" || a.profileLast.Peek() != "Name" || a.profileBio.Peek() != "old bio" {
		t.Fatalf("profile fields = %q %q %q", a.profileFirst.Peek(), a.profileLast.Peek(), a.profileBio.Peek())
	}
	a.profileFirst.Set("New")
	a.profileLast.Set("Person")
	a.profileBio.Set("new bio")
	a.profileUsername.Set("new_handle")
	a.saveProfile()
	for i := 0; i < 200 && (a.profileChecking.Peek() || a.profileOpen.Peek()); i++ {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
	}
	if a.profileOpen.Peek() {
		t.Fatal("profile dialog did not close")
	}
	if svc.checkedUsername != "new_handle" {
		t.Fatalf("checked username = %q", svc.checkedUsername)
	}
	if svc.profileFirst != "New" || svc.profileLast != "Person" || svc.profileBio != "new bio" {
		t.Fatalf("saved profile = %q %q %q", svc.profileFirst, svc.profileLast, svc.profileBio)
	}
	if svc.profileUsername != "new_handle" {
		t.Fatalf("saved username = %q", svc.profileUsername)
	}
	a.openProfileEditor()
	a.profileFirst.Set("   ")
	a.saveProfile()
	tt.Frame()
	if !a.profileOpen.Peek() || a.profileErr.Peek() == "" {
		t.Fatalf("empty first name accepted: open=%v err=%q", a.profileOpen.Peek(), a.profileErr.Peek())
	}
}

func TestSaveProfileRejectsTakenUsername(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{
		Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "Old Name",
		FirstName: "Old", IsSelf: true, Username: "old_name",
	}
	svc := &fakeService{ready: true, self: self, usernameTaken: true}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.Self = self
	a.OnReady(self)
	tt := ui.NewTester(a.View, 900, 640)
	tt.Frame()
	a.openProfileEditor()
	a.profileUsername.Set("taken_name")
	a.saveProfile()
	for i := 0; i < 200 && a.profileChecking.Peek(); i++ {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
	}
	if !a.profileOpen.Peek() || a.profileErr.Peek() != i18n.T("profile.usernameTaken") {
		t.Fatalf("taken username open=%v err=%q", a.profileOpen.Peek(), a.profileErr.Peek())
	}
	if svc.profileUsername != "" {
		t.Fatalf("taken username was sent: %q", svc.profileUsername)
	}
}

func TestOpenChatFromSelectionOnlyOnce(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	alice := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Alice", Sig: ui.NewSignal(0)}
	svc := &fakeService{ready: true, self: &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, IsSelf: true}}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(alice)
	a.reg.Dialogs = []*model.Dialog{model.NewDialog(alice)}
	a.reg.SetDialogs(a.reg.Dialogs)
	tt := ui.NewTester(a.View, 900, 640)
	tt.Frame()
	a.openChat(alice.Key)
	tt.Frame()
	if len(svc.fullPeerLoads) != 1 || svc.fullPeerLoads[0] != alice.Key {
		t.Fatalf("full peer loads = %v", svc.fullPeerLoads)
	}
	if len(svc.historyLoads) != 1 {
		t.Fatalf("history loads = %v", svc.historyLoads)
	}
}

func TestOpenLinkedDiscussion(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	channel := &model.Peer{
		Key: model.ChannelKey(70), Kind: model.PeerChannel, ID: 70, AccessHash: 71,
		Title: "News", IsChannel: true, LinkedChatID: 80, Sig: ui.NewSignal(0),
	}
	group := &model.Peer{
		Key: model.ChannelKey(80), Kind: model.PeerChannel, ID: 80, AccessHash: 81,
		Title: "News chat", IsGroup: true, Sig: ui.NewSignal(0),
	}
	a := newTestApp(&cfg, &fakeService{ready: true}, Hooks{})
	a.reg.UpsertPeer(channel)
	a.reg.UpsertPeer(group)
	a.reg.Dialogs = []*model.Dialog{model.NewDialog(group)}
	a.openDiscussion(channel)
	if a.selected.Peek() != string(group.Key) {
		t.Fatalf("selected = %q, want %q", a.selected.Peek(), group.Key)
	}
}

func TestBlockAndUnblockPeer(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	alice := &model.Peer{Key: model.UserKey(9), Kind: model.PeerUser, ID: 9, AccessHash: 90, Title: "Alice"}
	svc := &fakeService{ready: true, self: self}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(alice)
	a.reg.Self = self
	a.OnReady(self)
	a.blockPeerNow(alice, true)
	if svc.blockCalls != 1 || svc.blockedPeer != alice.Key || !svc.blockedValue {
		t.Fatalf("block call = %d %q %v", svc.blockCalls, svc.blockedPeer, svc.blockedValue)
	}
	a.OnPeerBlocked(alice.Key, true)
	if !alice.Blocked {
		t.Fatal("peer not marked blocked")
	}
	a.toggleBlockPeer(alice)
	if svc.blockCalls != 2 || svc.blockedValue {
		t.Fatalf("unblock call = %d %v", svc.blockCalls, svc.blockedValue)
	}
	a.OnPeerBlocked(alice.Key, false)
	if alice.Blocked {
		t.Fatal("peer still blocked")
	}
}

func TestForwardToSavedMessages(t *testing.T) {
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
	m := model.NewMessage()
	m.ID = 3
	m.Peer = alice.Key
	m.From = alice.Key
	m.Date = time.Now()
	m.Text = "save this"
	tt := ui.NewTester(a.View, 900, 640)
	a.openForward(m)
	tt.Advance(60 * time.Millisecond)
	if !tt.HasText("Saved Messages") {
		t.Fatalf("saved messages target missing: %v", tt.Texts())
	}
	if err := tt.Click("Saved Messages"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if len(svc.forwards) != 1 {
		t.Fatalf("forwards = %+v", svc.forwards)
	}
	if got := svc.forwards[0]; got.to != self.Key || got.from != alice.Key || len(got.ids) != 1 || got.ids[0] != 3 {
		t.Fatalf("saved forward = %+v", got)
	}
}

func TestSearchFilterSwitchesRequest(t *testing.T) {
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
	tt := ui.NewTester(a.View, 900, 640)
	a.searchQuery.Set("hello")
	a.openGlobalSearch()
	tt.Advance(400 * time.Millisecond)
	if len(svc.searchFilters) != 1 || svc.searchFilters[0] != model.SearchFilterAll {
		t.Fatalf("initial filters = %v", svc.searchFilters)
	}
	if err := tt.Click("Photos"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.searchFilter.Peek() != model.SearchFilterPhotos {
		t.Fatalf("filter = %q", a.searchFilter.Peek())
	}
	if len(svc.searchFilters) != 2 || svc.searchFilters[1] != model.SearchFilterPhotos {
		t.Fatalf("filters after switch = %v", svc.searchFilters)
	}
	photo := model.NewMessage()
	photo.ID = 4
	photo.Peer = alice.Key
	photo.From = alice.Key
	photo.Date = time.Now()
	photo.Media = model.Media{Kind: model.MediaPhoto, Width: 100, Height: 100}
	a.OnSearchResults("hello", searchOptionsAll(), []*model.Message{photo}, true, false)
	tt.Frame()
	if len(a.searchResults.Peek()) != 0 {
		t.Fatal("stale all-filter response was applied to the photo filter")
	}
	a.OnSearchResults("hello", searchOptionsPhotos(), []*model.Message{photo}, true, false)
	tt.Frame()
	if len(a.searchResults.Peek()) != 1 {
		t.Fatalf("photo results = %v", a.searchResults.Peek())
	}
}

func TestAddAndDeleteContact(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	alice := &model.Peer{Key: model.UserKey(8), Kind: model.PeerUser, ID: 8, Title: "Alice", FirstName: "Alice", Phone: "+15550101234"}
	svc := &fakeService{ready: true, self: self}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(alice)
	a.reg.Self = self
	a.OnReady(self)
	tt := ui.NewTester(a.View, 900, 640)
	a.openContactEditor(alice)
	tt.Advance(60 * time.Millisecond)
	if !a.contactOpen.Peek() || a.contactPhone.Peek() != "+15550101234" || a.contactFirst.Peek() != "Alice" {
		t.Fatalf("contact form = open=%v phone=%q first=%q", a.contactOpen.Peek(), a.contactPhone.Peek(), a.contactFirst.Peek())
	}
	a.contactPhone.Set("1 (555) 010-9999")
	a.contactFirst.Set("Alice")
	a.contactLast.Set("Cooper")
	a.saveContact()
	tt.Frame()
	if a.contactOpen.Peek() {
		t.Fatal("contact dialog did not close")
	}
	if svc.contactPhone != "+15550109999" || svc.contactFirst != "Alice" || svc.contactLast != "Cooper" {
		t.Fatalf("contact saved = %q %q %q", svc.contactPhone, svc.contactFirst, svc.contactLast)
	}
	a.OnContact(alice.Key, true)
	if !alice.IsContact {
		t.Fatal("contact flag was not set")
	}
	a.deleteContactNow(alice)
	if svc.deletedContact != alice.Key {
		t.Fatalf("deleted contact = %q", svc.deletedContact)
	}
	a.OnContact(alice.Key, false)
	if alice.IsContact {
		t.Fatal("contact flag was not cleared")
	}
	a.openContactEditor(alice)
	a.contactPhone.Set("123")
	a.contactFirst.Set("Alice")
	a.saveContact()
	tt.Frame()
	if !a.contactOpen.Peek() || a.contactErr.Peek() == "" {
		t.Fatalf("invalid phone accepted: open=%v err=%q", a.contactOpen.Peek(), a.contactErr.Peek())
	}
}
