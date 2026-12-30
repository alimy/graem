package appui

import (
	"errors"
	"image"
	"strings"
	"testing"
	"time"

	"github.com/alimy/graem/internal/config"
	"github.com/alimy/graem/internal/model"
	graemtg "github.com/alimy/graem/internal/tg"
	"github.com/egoist/mygo/ui"
)

func TestDeleteCustomFolder(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	svc := &fakeService{ready: true}
	a := newTestApp(&cfg, svc, Hooks{})
	ui.NewTester(a.View, 900, 640)
	a.OnFolders([]model.Folder{{ID: 2, Title: "Work"}})
	a.setFolderID(2)
	a.deleteFolderNow(2)
	if svc.deletedFolder != 2 {
		t.Fatalf("deleted folder = %d", svc.deletedFolder)
	}
	a.OnFolderDeleted(2)
	if len(a.folders.Peek()) != 0 || a.customFolder.Peek() != 0 {
		t.Fatalf("folders = %v current=%d", a.folders.Peek(), a.customFolder.Peek())
	}
}

func TestUploadGroupPhotoCallsService(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	group := &model.Peer{Key: model.ChatKey(9), Kind: model.PeerChat, ID: 9, Title: "Group", IsGroup: true}
	svc := &fakeService{ready: true, self: self}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(group)
	a.reg.Self = self
	a.OnReady(self)
	ui.NewTester(a.View, 900, 700)
	a.groupPeer = group.Key
	a.uploadGroupPhoto("/tmp/group.png")
	if svc.peerPhotoPath != "/tmp/group.png" {
		t.Fatalf("peer photo = %q", svc.peerPhotoPath)
	}
}

func TestRenameCustomFolder(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	svc := &fakeService{ready: true}
	a := newTestApp(&cfg, svc, Hooks{})
	tt := ui.NewTester(a.View, 900, 640)
	a.OnFolders([]model.Folder{{ID: 2, Title: "Work", Emoticon: "💼"}})
	a.openFolderEditor(2, "Work", "💼")
	tt.Advance(60 * time.Millisecond)
	a.folderEditTitle.Set("Projects")
	a.folderEditEmoji.Set("🚀")
	a.folderEditRules.Set(model.FolderFilters{Groups: true, ExcludeMuted: true})
	a.saveFolderEdit()
	tt.Frame()
	if svc.renamedFolderID != 2 || svc.renamedTitle != "Projects" || svc.renamedEmoji != "🚀" {
		t.Fatalf("renamed = %d %q %q", svc.renamedFolderID, svc.renamedTitle, svc.renamedEmoji)
	}
	if svc.folderRulesID != 2 || !svc.folderRules.Groups || !svc.folderRules.ExcludeMuted {
		t.Fatalf("folder rules = %d %+v", svc.folderRulesID, svc.folderRules)
	}
	a.OnFolderRenamed(2, "Projects", "🚀")
	folders := a.folders.Peek()
	if len(folders) != 1 || folders[0].Title != "Projects" || folders[0].Emoticon != "🚀" {
		t.Fatalf("folders = %+v", folders)
	}
}

func TestCreateCustomFolder(t *testing.T) {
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
	tt := ui.NewTester(a.View, 900, 700)
	a.openFolderCreate()
	tt.Advance(60 * time.Millisecond)
	a.folderCreateTitle.Set("Work")
	a.folderCreateEmoji.Set("💼")
	a.toggleFolderCreate(alice.Key)
	a.toggleFolderCreate(bob.Key)
	a.saveFolderCreate()
	tt.Frame()
	if a.folderCreateOpen.Peek() {
		t.Fatal("folder dialog did not close")
	}
	if svc.createdFolderTitle != "Work" || svc.createdFolderEmoji != "💼" || len(svc.createdFolderPeers) != 2 {
		t.Fatalf("created folder = %q %q %v", svc.createdFolderTitle, svc.createdFolderEmoji, svc.createdFolderPeers)
	}
}

func TestReorderCustomFolders(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	svc := &fakeService{ready: true}
	a := newTestApp(&cfg, svc, Hooks{})
	ui.NewTester(a.View, 900, 640)
	a.OnFolders([]model.Folder{{ID: 2, Title: "Work"}, {ID: 3, Title: "Friends"}})
	a.moveFolder(3, -1)
	folders := a.folders.Peek()
	if len(folders) != 2 || folders[0].ID != 3 || folders[1].ID != 2 {
		t.Fatalf("folders = %+v", folders)
	}
	if len(svc.folderOrder) != 2 || svc.folderOrder[0] != 3 || svc.folderOrder[1] != 2 {
		t.Fatalf("order = %v", svc.folderOrder)
	}
	a.OnFoldersOrder([]int{2, 3})
	folders = a.folders.Peek()
	if folders[0].ID != 2 || folders[1].ID != 3 {
		t.Fatalf("canonical folders = %+v", folders)
	}
}

func TestFolderColorTag(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	svc := &fakeService{ready: true}
	a := newTestApp(&cfg, svc, Hooks{})
	ui.NewTester(a.View, 900, 640)
	a.OnFolders([]model.Folder{{ID: 2, Title: "Work"}})
	a.setFolderColor(2, 3)
	if svc.folderColorID != 2 || svc.folderColor != 3 {
		t.Fatalf("folder color = %d %d", svc.folderColorID, svc.folderColor)
	}
	a.OnFolderColor(2, 3)
	folders := a.folders.Peek()
	if len(folders) != 1 || !folders[0].HasColor || folders[0].Color != 3 {
		t.Fatalf("folders = %+v", folders)
	}
}

func TestContactNoteEditing(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	alice := &model.Peer{
		Key: model.UserKey(8), Kind: model.PeerUser, ID: 8, Title: "Alice",
		FirstName: "Alice", IsContact: true, Note: "met at the conference",
	}
	svc := &fakeService{ready: true, self: self}
	store := &fakeStore{}
	a := newTestApp(&cfg, svc, Hooks{Store: store})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(alice)
	a.reg.Self = self
	a.OnReady(self)
	ui.NewTester(a.View, 900, 640)
	a.openContactEditor(alice)
	if a.contactNote.Peek() != "met at the conference" {
		t.Fatalf("note = %q", a.contactNote.Peek())
	}
	a.contactNote.Set("prefers email")
	a.saveContact()
	if !svc.contactSaved || svc.contactNote != "prefers email" {
		t.Fatalf("saved note = %v %q", svc.contactSaved, svc.contactNote)
	}
	a.OnContactNote(alice.Key, "prefers email")
	if alice.Note != "prefers email" || store.notes[alice.Key] != "prefers email" {
		t.Fatalf("peer note = %q stored=%q", alice.Note, store.notes[alice.Key])
	}
	a.OnContactNote(alice.Key, "")
	if alice.Note != "" || store.notes[alice.Key] != "" {
		t.Fatalf("cleared note = %q stored=%q", alice.Note, store.notes[alice.Key])
	}
}

func TestPromoteAndDemoteMember(t *testing.T) {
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
	a.membersPeer = channel.Key
	a.membersOpen.Set(true)
	a.OnMembers(channel.Key, []*model.Peer{alice, bob}, 2, true)
	tt.Frame()
	if !a.membersCanManage.Peek() {
		t.Fatal("admin management is hidden")
	}
	a.openAdminEditor(bob)
	if !a.promoteOpen.Peek() || a.promoteEditing {
		t.Fatalf("promote dialog = %v editing=%v", a.promoteOpen.Peek(), a.promoteEditing)
	}
	if !a.promoteChange.Peek() || !a.promoteDelete.Peek() || !a.promoteBan.Peek() {
		t.Fatal("default rights are not set")
	}
	a.promoteRank.Set("Moderator")
	a.promoteChange.Set(false)
	a.promoteAddAdmins.Set(true)
	a.promoteAnonymous.Set(true)
	a.promotePostStories.Set(true)
	a.promoteEditStories.Set(true)
	a.promoteDelStories.Set(true)
	a.promoteDirect.Set(true)
	a.promoteRanks.Set(true)
	a.promoteLinked.Set(true)
	a.promoteWelcome.Set(true)
	a.saveAdminEditor()
	if a.promoteOpen.Peek() {
		t.Fatal("promote dialog did not close")
	}
	if svc.promotedPeer != channel.Key || svc.promotedMember != bob.Key || svc.promotedRank != "Moderator" {
		t.Fatalf("promoted = %q %q %q", svc.promotedPeer, svc.promotedMember, svc.promotedRank)
	}
	if svc.promotedRights.ChangeInfo || !svc.promotedRights.BanUsers || !svc.promotedRights.Other ||
		!svc.promotedRights.AddAdmins || !svc.promotedRights.Anonymous ||
		!svc.promotedRights.PostStories || !svc.promotedRights.EditStories || !svc.promotedRights.DeleteStories ||
		!svc.promotedRights.ManageDirectMessages || !svc.promotedRights.ManageRanks ||
		!svc.promotedRights.ManageLinkedPeers || !svc.promotedRights.ManageWelcomeMessages {
		t.Fatalf("rights = %+v", svc.promotedRights)
	}
	a.OnMemberPromoted(channel.Key, bob.Key, svc.promotedRights, "Moderator")
	tt.Frame()
	if !bob.IsAdmin || bob.AdminRank != "Moderator" {
		t.Fatalf("bob role = admin=%v rank=%q", bob.IsAdmin, bob.AdminRank)
	}
	if !tt.HasText("Moderator") {
		t.Fatalf("role is missing: %v", tt.Texts())
	}
	a.demoteAdminNow(channel, bob)
	if svc.demotedPeer != channel.Key || svc.demotedMember != bob.Key {
		t.Fatalf("demoted = %q %q", svc.demotedPeer, svc.demotedMember)
	}
	a.OnMemberDemoted(channel.Key, bob.Key)
	tt.Frame()
	if bob.IsAdmin || bob.AdminRank != "" {
		t.Fatalf("bob role after demotion = admin=%v rank=%q", bob.IsAdmin, bob.AdminRank)
	}
}

func TestReorderCustomFoldersByDrag(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	svc := &fakeService{ready: true, self: self}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.Self = self
	a.OnReady(self)
	tt := ui.NewTester(a.View, 900, 640)
	a.OnFolders([]model.Folder{{ID: 2, Title: "W"}, {ID: 3, Title: "F"}})
	tt.Frame()
	from, ok := tt.Find("W")
	if !ok {
		t.Fatalf("W tab missing: %v", tt.Texts())
	}
	to, ok := tt.Find("F")
	if !ok {
		t.Fatalf("F tab missing: %v", tt.Texts())
	}
	tt.Press(from.Center(), 0)
	tt.MoveTo(ui.Point{X: from.Center().X + 8, Y: from.Center().Y + 8})
	tt.MoveTo(to.Center())
	if a.folderDragging.Peek() != 2 || a.folderDropTarget.Peek() != 3 {
		t.Fatalf("drag state = %d %d", a.folderDragging.Peek(), a.folderDropTarget.Peek())
	}
	tt.Release(to.Center())
	tt.Frame()
	folders := a.folders.Peek()
	if len(folders) != 2 || folders[0].ID != 3 || folders[1].ID != 2 {
		t.Fatalf("folders after drag = %+v", folders)
	}
	if len(svc.folderOrder) != 2 || svc.folderOrder[0] != 3 || svc.folderOrder[1] != 2 {
		t.Fatalf("order = %v", svc.folderOrder)
	}
	if a.folderDragging.Peek() != 0 || a.folderDropTarget.Peek() != 0 {
		t.Fatalf("drag state after drop = %d %d", a.folderDragging.Peek(), a.folderDropTarget.Peek())
	}
	from, ok = tt.Find("F")
	if !ok {
		t.Fatalf("F tab missing after drag: %v", tt.Texts())
	}
	to, ok = tt.Find("W")
	if !ok {
		t.Fatalf("W tab missing after drag: %v", tt.Texts())
	}
	tt.Drag(from.Center(), to.Center())
	tt.Frame()
	folders = a.folders.Peek()
	if len(folders) != 2 || folders[0].ID != 2 || folders[1].ID != 3 {
		t.Fatalf("folders after drag back = %+v", folders)
	}
}

func TestMoveCustomFolderToIndex(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	svc := &fakeService{ready: true}
	a := newTestApp(&cfg, svc, Hooks{})
	ui.NewTester(a.View, 900, 640)
	a.OnFolders([]model.Folder{{ID: 2, Title: "A"}, {ID: 3, Title: "B"}, {ID: 4, Title: "C"}})
	a.moveFolderTo(4, 2)
	assertFolderOrder(t, a, []int{4, 2, 3})
	a.moveFolderTo(2, 3)
	assertFolderOrder(t, a, []int{4, 3, 2})
	a.moveFolderTo(3, 4)
	assertFolderOrder(t, a, []int{3, 4, 2})
	if len(svc.folderOrder) != 3 || svc.folderOrder[0] != 3 || svc.folderOrder[1] != 4 || svc.folderOrder[2] != 2 {
		t.Fatalf("saved order = %v", svc.folderOrder)
	}
}

func TestSearchDateAndFolderFilters(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	svc := &fakeService{ready: true, self: self}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.Self = self
	a.OnReady(self)
	tt := ui.NewTester(a.View, 900, 640)
	a.openGlobalSearch()
	a.OnFolders([]model.Folder{{ID: 3, Title: "Work"}})
	a.searchQuery.Set("hello")
	tt.Frame()
	if !tt.HasText("Date: Any time") || !tt.HasText("Folder: All chats") {
		t.Fatalf("search filters missing: %v", tt.Texts())
	}
	if err := tt.Click("Date: Any time"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click("Last week"); err != nil {
		t.Fatal(err)
	}
	if a.searchDate.Peek() != "week" {
		t.Fatalf("date filter = %q", a.searchDate.Peek())
	}
	if len(svc.searchOptions) != 1 {
		t.Fatalf("date search calls = %d", len(svc.searchOptions))
	}
	first := svc.searchOptions[0]
	if first.Filter != model.SearchFilterAll || first.FolderID != -1 || first.MinDate.IsZero() {
		t.Fatalf("date options = %+v", first)
	}
	if first.MinDate.After(time.Now().Add(-6 * 24 * time.Hour)) {
		t.Fatalf("week filter starts too late: %v", first.MinDate)
	}
	stale := model.NewMessage()
	stale.ID = 1
	stale.Peer = model.UserKey(8)
	stale.Date = time.Now()
	a.OnSearchResults("hello", searchOptionsAll(), []*model.Message{stale}, true, false)
	if len(a.searchResults.Peek()) != 0 {
		t.Fatal("stale date response was applied")
	}
	a.OnSearchResults("hello", a.searchOptions(), []*model.Message{stale}, true, false)
	if len(a.searchResults.Peek()) != 1 {
		t.Fatal("current date response was dropped")
	}
	if err := tt.Click("Folder: All chats"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click("Work"); err != nil {
		t.Fatal(err)
	}
	if a.searchFolder.Peek() != 3 {
		t.Fatalf("folder filter = %d", a.searchFolder.Peek())
	}
	if len(svc.searchOptions) != 2 {
		t.Fatalf("folder search calls = %d", len(svc.searchOptions))
	}
	second := svc.searchOptions[1]
	if second.FolderID != 3 || second.MinDate.IsZero() {
		t.Fatalf("folder options = %+v", second)
	}
	a.setSearchDate("any")
	last := svc.searchOptions[len(svc.searchOptions)-1]
	if !last.MinDate.IsZero() {
		t.Fatalf("any-time filter = %v", last.MinDate)
	}
}

func TestChatSearchSenderFilter(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	channel := &model.Peer{Key: model.ChannelKey(42), Kind: model.PeerChannel, ID: 42, Title: "Channel", IsChannel: true}
	bob := &model.Peer{Key: model.UserKey(9), Kind: model.PeerUser, ID: 9, Title: "Bob", Username: "bob"}
	svc := &fakeService{ready: true, self: self}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(channel)
	a.reg.UpsertPeer(bob)
	a.reg.Self = self
	a.OnReady(self)
	tt := ui.NewTester(a.View, 900, 640)
	a.searchPeer = channel.Key
	a.searchScope.Set("chat")
	a.searchQuery.Set("hello")
	a.resetSearchFilters()
	a.openSearchDialog()
	tt.Frame()
	if !tt.HasText("From: Anyone") {
		t.Fatalf("sender filter missing: %v", tt.Texts())
	}
	if err := tt.Click("From: Anyone"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !a.searchFromOpen.Peek() {
		t.Fatal("sender picker did not open")
	}
	if len(svc.memberLoads) != 1 || svc.memberLoads[0] != channel.Key {
		t.Fatalf("member loads = %v", svc.memberLoads)
	}
	a.OnMembers(channel.Key, []*model.Peer{bob}, 1, false)
	tt.Frame()
	if len(a.searchFromList.Peek()) != 1 || a.searchFromLoading.Peek() {
		t.Fatalf("picker members = %v loading=%v", a.searchFromList.Peek(), a.searchFromLoading.Peek())
	}
	if !tt.HasText("Search from") || !tt.HasText("Anyone") || !tt.HasText("Bob") {
		t.Fatalf("picker texts = %v", tt.Texts())
	}
	a.selectSearchFrom(bob)
	if a.searchFrom.Peek() != string(bob.Key) || a.searchFromOpen.Peek() {
		t.Fatalf("sender = %q open=%v", a.searchFrom.Peek(), a.searchFromOpen.Peek())
	}
	if len(svc.chatSearchOptions) == 0 {
		t.Fatal("chat search was not sent")
	}
	opts := svc.chatSearchOptions[len(svc.chatSearchOptions)-1]
	if opts.From != bob.Key || opts.Filter != model.SearchFilterAll {
		t.Fatalf("chat search options = %+v", opts)
	}
	a.clearSearchFrom()
	opts = svc.chatSearchOptions[len(svc.chatSearchOptions)-1]
	if a.searchFrom.Peek() != "" || opts.From != "" {
		t.Fatalf("cleared sender = %q %q", a.searchFrom.Peek(), opts.From)
	}
}

func TestChatSearchSenderPickerForUser(t *testing.T) {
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
	ui.NewTester(a.View, 900, 640)
	a.searchPeer = alice.Key
	a.searchScope.Set("chat")
	a.openSearchFromPicker()
	if len(svc.memberLoads) != 0 {
		t.Fatalf("private chat loaded channel members: %v", svc.memberLoads)
	}
	members := a.searchFromList.Peek()
	if len(members) != 2 || members[0] != self || members[1] != alice || a.searchFromLoading.Peek() {
		t.Fatalf("private chat senders = %v loading=%v", members, a.searchFromLoading.Peek())
	}
}

func TestForumTopicsAndMessageScoping(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	forum := &model.Peer{
		Key: model.ChannelKey(42), Kind: model.PeerChannel, ID: 42,
		Title: "Forum", IsChannel: true, IsForum: true,
	}
	svc := &fakeService{ready: true, self: self}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(forum)
	a.reg.Self = self
	a.OnReady(self)
	tt := ui.NewTester(a.View, 900, 700)
	a.openChat(forum.Key)
	tt.Frame()
	if a.activeTopic.Peek() != 1 || len(svc.topicLoads) == 0 || svc.topicLoads[len(svc.topicLoads)-1] != forum.Key {
		t.Fatalf("forum open = topic %d loads %v", a.activeTopic.Peek(), svc.topicLoads)
	}
	if len(svc.historyTopics) == 0 || svc.historyTopics[len(svc.historyTopics)-1] != 1 {
		t.Fatalf("history topics = %v", svc.historyTopics)
	}
	a.OnTopics(forum.Key, []*model.Topic{{ID: 5, Title: "News", IconColor: 0x6fb9f0, Unread: 2}})
	tt.Frame()
	if !tt.HasText("General") || !tt.HasText("News") {
		t.Fatalf("topic tabs missing: %v", tt.Texts())
	}
	if err := tt.Click("News"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.activeTopic.Peek() != 5 {
		t.Fatalf("active topic = %d", a.activeTopic.Peek())
	}
	if svc.historyTopics[len(svc.historyTopics)-1] != 5 {
		t.Fatalf("topic history loads = %v", svc.historyTopics)
	}
	h := a.currentHistory()
	if h == nil || h.TopicID != 5 || len(h.Messages) != 0 {
		t.Fatalf("topic history = %+v", h)
	}
	message := model.NewMessage()
	message.ID = 10
	message.Peer = forum.Key
	message.From = self.Key
	message.TopicID = 5
	message.Date = time.Now()
	message.Text = "topic five"
	a.OnHistory(forum.Key, 5, []*model.Message{message}, true, false)
	tt.Frame()
	if !tt.HasText("topic five") {
		t.Fatalf("topic message missing: %v", tt.Texts())
	}
	a.openTopicCreate()
	a.topicCreateTitle.Set("Support")
	a.saveTopicCreate()
	if svc.createdTopicPeer != forum.Key || svc.createdTopicTitle != "Support" {
		t.Fatalf("created topic = %q %q", svc.createdTopicPeer, svc.createdTopicTitle)
	}
	a.OnTopicCreated(forum.Key, &model.Topic{ID: 7, Title: "Support"})
	tt.Frame()
	if a.activeTopic.Peek() != 7 || !tt.HasText("Support") {
		t.Fatalf("new topic = %d texts=%v", a.activeTopic.Peek(), tt.Texts())
	}
	other := model.NewMessage()
	other.ID = 11
	other.Peer = forum.Key
	other.From = self.Key
	other.TopicID = 5
	other.Date = time.Now()
	other.Text = "other topic"
	a.OnNewMessage(other)
	h = a.currentHistory()
	if h == nil || h.MessageByID(11) != nil {
		t.Fatal("message from another topic entered the active history")
	}
	a.setActiveTopic(5)
	a.OnNewMessage(other)
	h = a.currentHistory()
	if h == nil || h.MessageByID(11) == nil {
		t.Fatal("message did not enter its active topic")
	}
}

func TestEmojiCategories(t *testing.T) {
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
	if err := tt.Click("Alice"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	a.emojiOpen.Set(true)
	tt.Frame()
	if !tt.HasText("😀") {
		t.Fatalf("emoji panel missing: %v", tt.Texts())
	}
	if err := tt.Click("Animals & nature"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.emojiCategory.Peek() != 2 || !tt.HasText("🐶") {
		t.Fatalf("nature category = %d texts=%v", a.emojiCategory.Peek(), tt.Texts())
	}
	for i, category := range emojiCategories {
		if len(category.emojis) == 0 {
			t.Fatalf("category %d has no emoji", i)
		}
	}
}

func TestLockedSessionUnlock(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	svc := &fakeService{ready: true, locked: true}
	a := newTestApp(&cfg, svc, Hooks{})
	tt := ui.NewTester(a.View, 900, 640)
	tt.Frame()
	if !tt.HasText("Græm is locked") {
		t.Fatalf("lock screen missing: %v", tt.Texts())
	}
	svc.unlockErr = errors.New("wrong")
	a.lockPass.Set("bad")
	a.unlockSession()
	for i := 0; i < 200 && !tt.HasText("Wrong passcode."); i++ {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
	}
	if !tt.HasText("Wrong passcode.") || !a.locked.Peek() {
		t.Fatalf("wrong passcode = locked=%v texts=%v", a.locked.Peek(), tt.Texts())
	}
	svc.unlockErr = nil
	a.lockPass.Set("secret")
	a.unlockSession()
	for i := 0; i < 200 && a.locked.Peek(); i++ {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
	}
	if a.locked.Peek() || svc.unlockedPass != "secret" || tt.HasText("Græm is locked") {
		t.Fatalf("unlock = locked=%v pass=%q texts=%v", a.locked.Peek(), svc.unlockedPass, tt.Texts())
	}
}

func TestSessionPasscodeDialog(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	svc := &fakeService{ready: true}
	a := newTestApp(&cfg, svc, Hooks{})
	tt := ui.NewTester(a.View, 900, 640)
	a.openPasscodeDialog()
	tt.Frame()
	a.passcodeNew.Set("1234")
	a.passcodeConfirm.Set("1234")
	a.savePasscode()
	for i := 0; i < 200 && a.passcodeBusy.Peek(); i++ {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
	}
	if svc.passcodeNext != "1234" || !svc.passcodeEnabled || !a.passcodeEnabled.Peek() || a.passcodeOpen.Peek() {
		t.Fatalf("set passcode = next=%q enabled=%v signal=%v open=%v", svc.passcodeNext, svc.passcodeEnabled, a.passcodeEnabled.Peek(), a.passcodeOpen.Peek())
	}
	a.openPasscodeDialog()
	a.passcodeCurrent.Set("1234")
	a.passcodeNew.Set("5678")
	a.passcodeConfirm.Set("5678")
	a.savePasscode()
	for i := 0; i < 200 && a.passcodeBusy.Peek(); i++ {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
	}
	if svc.passcodeCurrent != "1234" || svc.passcodeNext != "5678" {
		t.Fatalf("change passcode = %q %q", svc.passcodeCurrent, svc.passcodeNext)
	}
	a.openPasscodeDialog()
	a.passcodeCurrent.Set("5678")
	a.removePasscode()
	for i := 0; i < 200 && a.passcodeBusy.Peek(); i++ {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
	}
	if svc.passcodeEnabled || a.passcodeEnabled.Peek() || a.passcodeOpen.Peek() {
		t.Fatalf("remove passcode = enabled=%v signal=%v open=%v", svc.passcodeEnabled, a.passcodeEnabled.Peek(), a.passcodeOpen.Peek())
	}
	a.openPasscodeDialog()
	a.passcodeNew.Set("1234")
	a.passcodeConfirm.Set("9999")
	a.savePasscode()
	if a.passcodeErr.Peek() == "" || !a.passcodeOpen.Peek() {
		t.Fatalf("mismatch = err=%q open=%v", a.passcodeErr.Peek(), a.passcodeOpen.Peek())
	}
}

func TestAccountSwitcher(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	svc := &fakeService{
		ready: true,
		accounts: []model.Account{
			{ID: 1, Title: "Alice", Active: true},
			{ID: 2, Title: "Bob"},
		},
	}
	a := newTestApp(&cfg, svc, Hooks{})
	tt := ui.NewTester(a.View, 900, 640)
	tt.Frame()
	if !tt.HasText("Saved accounts") || !tt.HasText("Alice") || !tt.HasText("Bob") {
		t.Fatalf("saved accounts missing: %v", tt.Texts())
	}
	if err := tt.Click("Bob"); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 200 && svc.switchedAccount != 2; i++ {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
	}
	if svc.switchedAccount != 2 {
		t.Fatalf("switched = %d", svc.switchedAccount)
	}
	a.passcodeEnabled.Set(true)
	svc.switchedAccount = 0
	a.switchAccount(1)
	if svc.switchedAccount != 0 {
		t.Fatal("switched accounts with a passcode set")
	}
	a.passcodeEnabled.Set(false)
	a.addAccount()
	for i := 0; i < 200 && svc.addAccountCalls != 1; i++ {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
	}
	if svc.addAccountCalls != 1 {
		t.Fatalf("add account calls = %d", svc.addAccountCalls)
	}
	accounts := []model.Account{{ID: 2, Title: "Bob", Active: true}}
	a.OnAccountSwitched(accounts)
	if len(a.accounts.Peek()) != 1 || !a.accounts.Peek()[0].Active {
		t.Fatalf("accounts after switch = %+v", a.accounts.Peek())
	}
}

func TestQRCodeExpiryAndRefresh(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	svc := &fakeService{ready: false}
	a := newTestApp(&cfg, svc, Hooks{})
	a.OnAuth(graemtg.AuthState{Step: graemtg.StepQR})
	a.OnQRToken(graemtg.QRToken{
		Image:   image.NewRGBA(image.Rect(0, 0, 1, 1)),
		Expires: time.Now().Add(time.Hour),
	})
	tt := ui.NewTester(a.View, 900, 640)
	tt.Frame()
	contains := func(want string) bool {
		for _, text := range tt.Texts() {
			if strings.Contains(text, want) {
				return true
			}
		}
		return false
	}
	if !contains("QR code expires in") {
		t.Fatalf("expiry missing: %v", tt.Texts())
	}
	a.qrExpires.Set(time.Now().Add(-time.Second))
	a.tick.Update(func(v int) int { return v + 1 })
	tt.Frame()
	if !tt.HasText("QR code expired. Refresh to try again.") {
		t.Fatalf("expired text missing: %v", tt.Texts())
	}
	if err := tt.Click("Refresh"); err != nil {
		t.Fatal(err)
	}
	if !svc.qrStarted {
		t.Fatal("refresh did not restart QR login")
	}
}

func TestForumCachedTopics(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	forum := &model.Peer{Key: model.ChannelKey(42), Kind: model.PeerChannel, ID: 42, Title: "Forum", IsChannel: true, IsForum: true}
	svc := &fakeService{ready: true, self: self}
	store := &fakeStore{topics: map[model.PeerKey][]model.Topic{
		forum.Key: {{ID: 9, Title: "Cached topic"}},
	}}
	a := newTestApp(&cfg, svc, Hooks{Store: store})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(forum)
	a.reg.Self = self
	a.OnReady(self)
	tt := ui.NewTester(a.View, 900, 700)
	tt.Frame()
	a.openChat(forum.Key)
	for i := 0; i < 200 && !tt.HasText("Cached topic"); i++ {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
	}
	if !tt.HasText("Cached topic") {
		t.Fatalf("cached topics missing: %v", tt.Texts())
	}
	a.OnTopics(forum.Key, []*model.Topic{{ID: 10, Title: "Fresh topic"}})
	tt.Frame()
	if len(store.topics[forum.Key]) != 1 || store.topics[forum.Key][0].ID != 10 {
		t.Fatalf("persisted topics = %+v", store.topics[forum.Key])
	}
}
