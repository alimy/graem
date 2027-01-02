package appui

import (
	"bytes"
	"compress/gzip"
	"errors"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/alimy/graem/internal/config"
	"github.com/alimy/graem/internal/model"
	"github.com/alimy/graem/third_party/tlottie"
	"github.com/egoist/mygo/ui"
)

func TestCloudWallpaperSave(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	a := newTestApp(&cfg, &fakeService{ready: true}, Hooks{SaveConfig: func() error { return nil }})
	tt := ui.NewTester(a.View, 900, 640)
	tt.Frame()
	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewRGBA(image.Rect(0, 0, 1, 1))); err != nil {
		t.Fatal(err)
	}
	a.saveCloudWallpaper(buf.Bytes())
	for i := 0; i < 200 && cfg.CloudWallpaperFile == ""; i++ {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
	}
	if cfg.CloudWallpaperFile == "" || a.chatWallpaper.Peek() == nil {
		t.Fatalf("wallpaper = %q bitmap=%v", cfg.CloudWallpaperFile, a.chatWallpaper.Peek())
	}
	if _, err := os.Stat(cfg.CloudWallpaperFile); err != nil {
		t.Fatalf("wallpaper file: %v", err)
	}
	a.clearCloudWallpaper()
	if cfg.CloudWallpaperFile != "" || a.chatWallpaper.Peek() != nil {
		t.Fatalf("cleared wallpaper = %q %v", cfg.CloudWallpaperFile, a.chatWallpaper.Peek())
	}
}

func TestTwoStepPasswordFlow(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	svc := &fakeService{ready: true, twoStepState: model.TwoStepState{
		Enabled:      true,
		Hint:         "pet name",
		HasRecovery:  true,
		LoginEmail:   "a***@example.com",
		PendingEmail: "p***@example.com",
		Passkeys: []model.Passkey{
			{ID: "pk1", Name: "Laptop passkey", Date: time.Now().Add(-time.Hour)},
		},
	}}
	a := newTestApp(&cfg, svc, Hooks{})
	tt := ui.NewTester(a.View, 900, 640)
	tt.Frame()
	a.openTwoStepDialog()
	for i := 0; i < 200 && (a.twoStepLoading.Peek() || !a.twoStepStateReady); i++ {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
	}
	if !a.twoStepStateReady || !a.twoStepEnabled.Peek() || a.twoStepHintInput.Peek() != "pet name" {
		t.Fatalf("two-step state ready=%v enabled=%v hint=%q", a.twoStepStateReady, a.twoStepEnabled.Peek(), a.twoStepHintInput.Peek())
	}
	if a.twoStepRecovery.Peek() != "a***@example.com" || len(a.twoStepPasskeys.Peek()) != 1 ||
		!tt.HasText("Laptop passkey") || !tt.HasText("Pending verification: p***@example.com") {
		t.Fatalf("security info = %q %+v texts=%v", a.twoStepRecovery.Peek(), a.twoStepPasskeys.Peek(), tt.Texts())
	}
	a.deletePasskeyNow("pk1")
	for i := 0; i < 200 && svc.deletedPasskey == ""; i++ {
		tt.Advance(10 * time.Millisecond)
	}
	if svc.deletedPasskey != "pk1" {
		t.Fatalf("deleted passkey = %q", svc.deletedPasskey)
	}
	for i := 0; i < 200 && len(a.twoStepPasskeys.Peek()) != 0; i++ {
		tt.Advance(10 * time.Millisecond)
	}
	if len(a.twoStepPasskeys.Peek()) != 0 {
		t.Fatalf("passkeys after delete = %+v", a.twoStepPasskeys.Peek())
	}
	a.twoStepCurrent.Set("old-password")
	a.twoStepNew.Set("new-password")
	a.twoStepHintInput.Set("new hint")
	a.saveTwoStepPassword()
	for i := 0; i < 200 && (svc.twoStepNew == "" || a.twoStepOpen.Peek()); i++ {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
	}
	if svc.twoStepCurrent != "old-password" || svc.twoStepNew != "new-password" || svc.twoStepHint != "new hint" {
		t.Fatalf("two-step save = %q %q %q", svc.twoStepCurrent, svc.twoStepNew, svc.twoStepHint)
	}
	if a.twoStepOpen.Peek() || a.twoStepEnabled.Peek() != true || a.twoStepHint.Peek() != "new hint" {
		t.Fatalf("two-step after save open=%v enabled=%v hint=%q", a.twoStepOpen.Peek(), a.twoStepEnabled.Peek(), a.twoStepHint.Peek())
	}
}

func TestSharedMediaDialog(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	peer := &model.Peer{
		Key: model.UserKey(42), Kind: model.PeerUser, ID: 42, AccessHash: 43,
		Title: "Alice", Sig: ui.NewSignal(0),
	}
	photo := model.NewMessage()
	photo.ID = 1
	photo.Peer = peer.Key
	photo.Media.Kind = model.MediaPhoto
	photo.Media.Location = model.MediaLocation{Kind: model.LocationPhoto, PhotoID: 11, AccessHash: 12}
	file := model.NewMessage()
	file.ID = 2
	file.Peer = peer.Key
	file.Media.Kind = model.MediaFile
	file.Media.FileName = "brief.pdf"
	file.Media.Size = 2048
	link := model.NewMessage()
	link.ID = 3
	link.Peer = peer.Key
	link.Media.URL = "https://example.com/post"
	link.Media.Title = "Example post"
	svc := &fakeService{ready: true, sharedMedia: []*model.Message{photo, file, link}}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(peer)
	tt := ui.NewTester(a.View, 1000, 720)
	tt.Frame()
	a.openSharedMedia(peer)
	for i := 0; i < 200 && (a.sharedLoading.Peek() || len(a.sharedItems.Peek()) != 3); i++ {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
	}
	if !a.sharedOpen.Peek() || svc.sharedMediaFilter != model.SearchFilterMedia || len(a.sharedItems.Peek()) != 3 {
		t.Fatalf("shared media = %+v filter=%q open=%v", a.sharedItems.Peek(), svc.sharedMediaFilter, a.sharedOpen.Peek())
	}
	a.setSharedFilter(model.SearchFilterLinks)
	for i := 0; i < 200 && (svc.sharedMediaFilter != model.SearchFilterLinks || a.sharedOffset != 3); i++ {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
	}
	if a.sharedFilter.Peek() != model.SearchFilterLinks || a.sharedOffset != 3 {
		t.Fatalf("shared links filter=%q offset=%d", a.sharedFilter.Peek(), a.sharedOffset)
	}
	a.loadMoreSharedMedia()
	for i := 0; i < 200 && svc.sharedMediaOffset != 3; i++ {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
	}
	if svc.sharedMediaOffset != 3 {
		t.Fatalf("shared load more offset = %d", svc.sharedMediaOffset)
	}
	if sharedMessageLink(link) != "https://example.com/post" {
		t.Fatalf("shared link = %q", sharedMessageLink(link))
	}
	a.closeSharedMedia()
	if a.sharedOpen.Peek() {
		t.Fatal("shared media dialog did not close")
	}
}

func TestInviteLinkDialog(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	channel := &model.Peer{
		Key: model.ChannelKey(320), Kind: model.PeerChannel, ID: 320, AccessHash: 321,
		Title: "Design", IsChannel: true, Sig: ui.NewSignal(0),
	}
	svc := &fakeService{ready: true, inviteLinks: []model.ExportedInvite{
		{Link: "https://t.me/+design", Permanent: true, Usage: 4},
		{Link: "https://t.me/+limited", Title: "Launch", Usage: 2, UsageLimit: 10},
	}}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(channel)
	tt := ui.NewTester(a.View, 900, 640)
	tt.Frame()
	a.openInviteLinkDialog(channel)
	for i := 0; i < 200 && (a.inviteLinkLoading.Peek() || len(a.inviteLinks.Peek()) == 0); i++ {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
	}
	if len(a.inviteLinks.Peek()) != 2 || !a.inviteLinkOpen.Peek() {
		t.Fatalf("invite links = %+v open=%v", a.inviteLinks.Peek(), a.inviteLinkOpen.Peek())
	}
	a.setInviteAllAdmins(true)
	for i := 0; i < 200 && !svc.inviteAllAdmins; i++ {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
	}
	if !svc.inviteAllAdmins {
		t.Fatal("all-admin invite filter not applied")
	}
	a.showInviteForm(nil)
	a.inviteTitle.Set("Partners")
	a.inviteLimit.Set("25")
	a.inviteDays.Set("7")
	a.inviteRequest.Set(true)
	svc.createdInvite = model.ExportedInvite{Link: "https://t.me/+partners", Title: "Partners", UsageLimit: 25}
	a.saveInviteForm()
	for i := 0; i < 200 && (svc.inviteCreateTitle != "Partners" || a.inviteBusy.Peek()); i++ {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
	}
	if svc.inviteCreateLimit != 25 || !svc.inviteCreateRequest || svc.inviteCreateExpire.IsZero() || a.inviteFormOpen.Peek() {
		t.Fatalf("create invite = %q/%d/%v open=%v", svc.inviteCreateTitle, svc.inviteCreateLimit, svc.inviteCreateExpire, a.inviteFormOpen.Peek())
	}
	invite := a.inviteLinks.Peek()[1]
	a.showInviteForm(&invite)
	a.inviteTitle.Set("Launch 2")
	a.inviteLimit.Set("")
	a.saveInviteForm()
	for i := 0; i < 200 && (svc.inviteEditTitle != "Launch 2" || a.inviteBusy.Peek()); i++ {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
	}
	if svc.inviteEditLink != invite.Link || svc.inviteEditLimit != 0 || svc.inviteEditRevoke {
		t.Fatalf("edit invite = %+v", svc)
	}
	a.revokeInviteLink(invite)
	for i := 0; i < 200 && (svc.inviteEditRevoke == false || a.inviteBusy.Peek()); i++ {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
	}
	if !svc.inviteEditRevoke {
		t.Fatal("invite link was not revoked")
	}
	a.closeInviteLinkDialog()
	if a.inviteLinkOpen.Peek() {
		t.Fatal("invite link dialog did not close")
	}
}

func TestInvitePreviewAndJoin(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	joined := &model.Peer{
		Key: model.ChannelKey(300), Kind: model.PeerChannel, ID: 300, AccessHash: 301,
		Title: "Private Club", IsChannel: true, Sig: ui.NewSignal(0),
	}
	svc := &fakeService{ready: true, invitePreview: &model.PeerPreview{
		Title: "Private Club", About: "Invite only.", Members: 42, InviteHash: "abc",
	}, invitedPeer: joined}
	a := newTestApp(&cfg, svc, Hooks{})
	tt := ui.NewTester(a.View, 900, 640)
	tt.Frame()
	a.openInvitePreview("abc")
	for i := 0; i < 200 && (a.previewLoading.Peek() || a.preview.Peek() == nil); i++ {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
	}
	if a.preview.Peek() == nil || a.preview.Peek().Title != "Private Club" || a.preview.Peek().InviteHash != "abc" {
		t.Fatalf("invite preview = %+v", a.preview.Peek())
	}
	a.joinPreviewPeer()
	for i := 0; i < 200 && a.selected.Peek() == ""; i++ {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
	}
	if a.selected.Peek() != string(joined.Key) || a.previewOpen.Peek() {
		t.Fatalf("after invite join selected=%q open=%v", a.selected.Peek(), a.previewOpen.Peek())
	}
}

func TestParseInviteLink(t *testing.T) {
	for _, raw := range []string{
		"https://t.me/+abc123",
		"t.me/joinchat/abc123",
		"tg://join?invite=abc123",
	} {
		if hash, ok := parseInviteLink(raw); !ok || hash != "abc123" {
			t.Fatalf("invite link %q = %q %v", raw, hash, ok)
		}
	}
	if _, ok := parseInviteLink("https://t.me/designhub"); ok {
		t.Fatal("public link parsed as invite")
	}
}

func TestStoryMentionOpensViewer(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	alice := &model.Peer{Key: model.UserKey(8), Kind: model.PeerUser, ID: 8, Title: "Alice"}
	story := model.NewMessage()
	story.ID = 7
	story.StoryID = 7
	story.Peer = alice.Key
	story.From = alice.Key
	story.Date = time.Now().Add(-time.Hour)
	story.Text = "story caption"
	story.Media = model.Media{
		Kind: model.MediaPhoto, Width: 720, Height: 1280,
		Location: model.MediaLocation{Kind: model.LocationPhoto, PhotoID: 77, AccessHash: 9},
	}
	svc := &fakeService{ready: true, self: self, storyMsg: story}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(alice)
	a.reg.Self = self
	a.OnReady(self)
	mention := model.NewMessage()
	mention.ID = 6
	mention.Peer = alice.Key
	mention.From = alice.Key
	mention.Date = time.Now()
	mention.Media = model.Media{
		Kind: model.MediaStory, StoryPeer: alice.Key, StoryID: 7, StoryMention: true,
	}
	a.selected.Set(string(alice.Key))
	a.OnHistory(alice.Key, 0, []*model.Message{mention}, true, false)
	tt := ui.NewTester(a.View, 900, 640)
	tt.Frame()
	if err := tt.Click("Mentioned in a story"); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 200 && !a.viewerOpen.Peek(); i++ {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
	}
	if svc.storyPeer != alice.Key || svc.storyID != 7 {
		t.Fatalf("story request = %q %d", svc.storyPeer, svc.storyID)
	}
	if !a.viewerOpen.Peek() || a.viewerMsg.Peek() != story {
		t.Fatalf("story viewer open=%v msg=%+v", a.viewerOpen.Peek(), a.viewerMsg.Peek())
	}
	tt.Advance(5 * time.Second)
	tt.Frame()
	if err := tt.Click("React to story"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click("👍"); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 200 && svc.storyReactionID == 0; i++ {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
	}
	if svc.storyReactionPeer != alice.Key || svc.storyReactionID != 7 || svc.storyReactionEmoji != "👍" {
		t.Fatalf("story reaction = %q %d %q", svc.storyReactionPeer, svc.storyReactionID, svc.storyReactionEmoji)
	}
}

func TestStoryUnavailableKeepsViewerClosed(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	alice := &model.Peer{Key: model.UserKey(8), Kind: model.PeerUser, ID: 8, Title: "Alice"}
	svc := &fakeService{ready: true, self: self, storyErr: errors.New("gone")}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(alice)
	a.reg.Self = self
	a.OnReady(self)
	mention := model.NewMessage()
	mention.ID = 6
	mention.Peer = alice.Key
	mention.From = alice.Key
	mention.Date = time.Now()
	mention.Media = model.Media{Kind: model.MediaStory, StoryPeer: alice.Key, StoryID: 7}
	a.selected.Set(string(alice.Key))
	a.OnHistory(alice.Key, 0, []*model.Message{mention}, true, false)
	tt := ui.NewTester(a.View, 900, 640)
	tt.Frame()
	if err := tt.Click("Story"); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 100 && svc.storyID == 0; i++ {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
	}
	tt.Advance(20 * time.Millisecond)
	tt.Frame()
	if a.viewerOpen.Peek() {
		t.Fatal("unavailable story opened viewer")
	}
}

func TestServicePeerMissingOpensUnavailablePreview(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	svc := &fakeService{ready: true, peerPreviewErr: errors.New("no access hash")}
	a := newTestApp(&cfg, svc, Hooks{})
	tt := ui.NewTester(a.View, 900, 640)
	tt.Frame()
	key := model.ChannelKey(321)
	a.openServicePeer(key)
	for i := 0; i < 200 && (a.previewLoading.Peek() || a.preview.Peek() == nil); i++ {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
	}
	data := a.preview.Peek()
	if !a.previewOpen.Peek() || data == nil || !data.Unavailable || data.Peer == nil || data.Peer.Key != key {
		t.Fatalf("unavailable preview = %+v open=%v", data, a.previewOpen.Peek())
	}
}

func TestChatPreviewOfflineFallback(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	channel := &model.Peer{
		Key: model.ChannelKey(210), Kind: model.PeerChannel, ID: 210,
		Title: "Cached Channel", IsChannel: true, Sig: ui.NewSignal(0),
	}
	svc := &fakeService{ready: true, peerPreviewErr: errors.New("offline")}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(channel)
	tt := ui.NewTester(a.View, 900, 640)
	tt.Frame()
	a.openChatPreview(channel)
	for i := 0; i < 200 && (a.previewLoading.Peek() || a.preview.Peek() == nil); i++ {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
	}
	data := a.preview.Peek()
	if data == nil || !data.Unavailable || data.Peer == nil || data.Peer.Key != channel.Key {
		t.Fatalf("offline preview = %+v", data)
	}
}

func TestChatPreviewJoin(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	community := &model.Peer{
		Key: model.ChannelKey(200), Kind: model.PeerChannel, ID: 200, AccessHash: 201,
		Title: "Design Hub", Username: "designhub", IsChannel: true, Sig: ui.NewSignal(0),
	}
	preview := &model.PeerPreview{
		Peer:    community,
		About:   "A place for design notes.",
		Members: 1200,
	}
	svc := &fakeService{ready: true, peerPreview: preview}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(community)
	tt := ui.NewTester(a.View, 900, 640)
	tt.Frame()
	a.openServicePeer(community.Key)
	for i := 0; i < 200 && (a.previewLoading.Peek() || a.preview.Peek() == nil); i++ {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
	}
	if !a.previewOpen.Peek() || a.preview.Peek() == nil || a.preview.Peek().About != "A place for design notes." {
		t.Fatalf("preview = %+v open=%v", a.preview.Peek(), a.previewOpen.Peek())
	}
	a.joinPreviewPeer()
	for i := 0; i < 200 && (svc.joinedPeer == nil || a.previewOpen.Peek() || a.selected.Peek() != string(community.Key)); i++ {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
	}
	if svc.joinedPeer == nil || svc.joinedPeer.Key != community.Key {
		t.Fatalf("joined peer = %+v", svc.joinedPeer)
	}
	if a.previewOpen.Peek() || a.selected.Peek() != string(community.Key) || a.reg.Dialog(community.Key) == nil {
		t.Fatalf("after join open=%v selected=%q dialog=%v", a.previewOpen.Peek(), a.selected.Peek(), a.reg.Dialog(community.Key))
	}
}

func TestAuthorizationsLoadAndTerminate(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	current := model.Authorization{
		Hash: 1, Current: true, DeviceModel: "This laptop", Platform: "Linux",
		DateActive: time.Now(),
	}
	other := model.Authorization{
		Hash: 2, DeviceModel: "Phone", Platform: "Android", IP: "203.0.113.4",
		DateActive: time.Now().Add(-time.Hour),
	}
	svc := &fakeService{ready: true, authorizations: []model.Authorization{current, other}}
	a := newTestApp(&cfg, svc, Hooks{})
	tt := ui.NewTester(a.View, 900, 640)
	tt.Frame()
	a.loadAuthorizations()
	for i := 0; i < 200 && (a.authsLoading.Peek() || !a.authsLoaded); i++ {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
	}
	if !a.authsLoaded || len(a.authorizations.Peek()) != 2 {
		t.Fatalf("authorizations = %+v loaded=%v", a.authorizations.Peek(), a.authsLoaded)
	}
	a.terminateAuthorization(other)
	for i := 0; i < 200 && (svc.terminatedHash == 0 || len(a.authorizations.Peek()) != 1); i++ {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
	}
	if svc.terminatedHash != 2 || len(a.authorizations.Peek()) != 1 || a.authorizations.Peek()[0].Hash != 1 {
		t.Fatalf("terminated = %d authorizations=%+v", svc.terminatedHash, a.authorizations.Peek())
	}
	a.authorizations.Set([]model.Authorization{current, other})
	svc.terminateErr = errors.New("network")
	a.terminateAuthorization(other)
	for i := 0; i < 200 && len(a.authorizations.Peek()) == 1; i++ {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
	}
	if len(a.authorizations.Peek()) != 2 {
		t.Fatalf("authorizations changed after failed terminate: %+v", a.authorizations.Peek())
	}
}

func TestPrivacyExceptions(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	contact := &model.Peer{
		Key: model.UserKey(9), Kind: model.PeerUser, ID: 9, AccessHash: 99,
		Title: "Carol", IsContact: true, Sig: ui.NewSignal(0),
	}
	svc := &fakeService{ready: true, privacySettings: []model.PrivacySetting{
		{Key: "last_seen", Value: "contacts"},
	}}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(contact)
	tt := ui.NewTester(a.View, 900, 640)
	tt.Frame()
	a.loadPrivacy()
	for i := 0; i < 200 && (a.privacyLoading.Peek() || !a.privacyLoaded); i++ {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
	}
	if !a.privacyLoaded || a.privacyValues["last_seen"] != "contacts" {
		t.Fatalf("privacy not loaded: loaded=%v values=%+v", a.privacyLoaded, a.privacyValues)
	}
	a.openPrivacyExceptions("last_seen")
	if len(a.privacyExceptions.users) != 1 || !a.privacyExceptions.open.Peek() {
		t.Fatalf("privacy exception users = %+v open=%v", a.privacyExceptions.users, a.privacyExceptions.open.Peek())
	}
	a.privacyExceptions.allow[9].Set(true)
	a.savePrivacyExceptions()
	for i := 0; i < 200 && (len(svc.privacyAllow) == 0 || a.privacyExceptions.open.Peek()); i++ {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
	}
	if len(svc.privacyAllow) != 1 || svc.privacyAllow[0].ID != 9 || svc.privacySetValue != "contacts" {
		t.Fatalf("privacy exceptions sent = %+v value=%q", svc.privacyAllow, svc.privacySetValue)
	}
	if a.privacyExceptions.open.Peek() {
		t.Fatal("privacy exceptions dialog did not close")
	}
}

func TestPrivacySettingsLoadAndSave(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	svc := &fakeService{ready: true, privacySettings: []model.PrivacySetting{
		{Key: "last_seen", Value: "contacts"},
		{Key: "profile_photo", Value: "everybody"},
	}}
	a := newTestApp(&cfg, svc, Hooks{})
	tt := ui.NewTester(a.View, 900, 640)
	tt.Frame()
	a.loadPrivacy()
	for i := 0; i < 200 && (a.privacyLoading.Peek() || !a.privacyLoaded); i++ {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
	}
	if !a.privacyLoaded || a.privacyValues["last_seen"] != "contacts" || a.privacyValues["profile_photo"] != "everybody" {
		t.Fatalf("privacy values = %+v", a.privacyValues)
	}
	a.setPrivacy("last_seen", "nobody")
	for i := 0; i < 200 && svc.privacySetKey == ""; i++ {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
	}
	if svc.privacySetKey != "last_seen" || svc.privacySetValue != "nobody" || a.privacyValues["last_seen"] != "nobody" {
		t.Fatalf("privacy save = %q %q values=%+v", svc.privacySetKey, svc.privacySetValue, a.privacyValues)
	}
	svc.privacySetErr = errors.New("network")
	a.setPrivacy("profile_photo", "nobody")
	for i := 0; i < 200 && a.privacyValues["profile_photo"] != "everybody"; i++ {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
	}
	if a.privacyValues["profile_photo"] != "everybody" {
		t.Fatalf("privacy not restored: %+v", a.privacyValues)
	}
}

func TestDataStorageCacheStatsAndClear(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	svc := &fakeService{ready: true}
	store := &fakeStore{dbSize: 12345}
	a := newTestApp(&cfg, svc, Hooks{Store: store})
	a.paths.MediaDir = t.TempDir()
	tt := ui.NewTester(a.View, 900, 640)
	tt.Frame()
	if err := os.MkdirAll(a.paths.MediaDir, 0o700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(a.paths.MediaDir, "cached-media")
	if err := os.WriteFile(path, []byte("mango"), 0o600); err != nil {
		t.Fatal(err)
	}
	if a.media == nil {
		t.Fatal("media store not initialized")
	}
	a.refreshCacheStats()
	for i := 0; i < 200 && (a.cacheScanning.Peek() || !a.cacheStatsLoaded); i++ {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
	}
	if a.cacheMediaFiles.Peek() != 1 || a.cacheMediaBytes.Peek() != 5 || a.cacheDBBytes.Peek() != 12345 {
		t.Fatalf("cache stats = %d files, %d bytes, db %d", a.cacheMediaFiles.Peek(), a.cacheMediaBytes.Peek(), a.cacheDBBytes.Peek())
	}
	a.clearMediaCache()
	for i := 0; i < 200 && a.cacheScanning.Peek(); i++ {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
	}
	if a.cacheMediaFiles.Peek() != 0 || a.cacheMediaBytes.Peek() != 0 {
		t.Fatalf("cache not cleared: %d files, %d bytes", a.cacheMediaFiles.Peek(), a.cacheMediaBytes.Peek())
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("media cache file still exists: %v", err)
	}
}

func TestMessageAppearanceSettings(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	saved := 0
	a := newTestApp(&cfg, &fakeService{ready: true}, Hooks{SaveConfig: func() error { saved++; return nil }})
	ui.NewTester(a.View, 900, 640)
	a.setMessageFontScale(1.15)
	if cfg.MessageFontScale != 1.15 || a.messageFontScale.Peek() != 1.15 {
		t.Fatalf("font scale = %v %v", cfg.MessageFontScale, a.messageFontScale.Peek())
	}
	a.setMessageFontScale(2)
	if cfg.MessageFontScale != 1 || a.messageFontScale.Peek() != 1 {
		t.Fatalf("normalized font scale = %v %v", cfg.MessageFontScale, a.messageFontScale.Peek())
	}
	a.setMessageDensity("compact")
	if cfg.MessageDensity != "compact" || a.messageDensity.Peek() != "compact" {
		t.Fatalf("density = %q %q", cfg.MessageDensity, a.messageDensity.Peek())
	}
	a.setMessageDensity("other")
	if cfg.MessageDensity != "normal" || a.messageDensity.Peek() != "normal" {
		t.Fatalf("normalized density = %q %q", cfg.MessageDensity, a.messageDensity.Peek())
	}
	if saved == 0 {
		t.Fatal("settings were not saved")
	}
}

func TestCloudThemesApply(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	saved := 0
	svc := &fakeService{ready: true}
	a := newTestApp(&cfg, svc, Hooks{SaveConfig: func() error { saved++; return nil }})
	tt := ui.NewTester(a.View, 900, 700)
	a.openCloudThemes()
	if svc.themeLoads != 1 || !a.cloudThemesOpen.Peek() {
		t.Fatalf("theme loads = %d open=%v", svc.themeLoads, a.cloudThemesOpen.Peek())
	}
	a.OnThemes([]model.CloudTheme{
		{ID: 1, Title: "Night", Base: "night", Mode: "dark", Accent: 0xff5288c1, MessageColors: []int{0x5288c1, 0x2b5278}},
	})
	tt.Frame()
	if !tt.HasText("Night") {
		t.Fatalf("cloud theme missing: %v", tt.Texts())
	}
	if err := tt.Click("Night"); err != nil {
		t.Fatal(err)
	}
	if cfg.CloudThemeID != 1 || cfg.CloudThemeTitle != "Night" || cfg.CloudThemeMode != "dark" ||
		cfg.CloudAccent != 0xff5288c1 || len(cfg.CloudMessageColors) != 2 || cfg.Theme != "dark" || a.themeMode.Peek() != "dark" || saved == 0 {
		t.Fatalf("applied cloud theme = %+v mode=%q saved=%d", cfg, a.themeMode.Peek(), saved)
	}
	if a.cloudThemesOpen.Peek() {
		t.Fatal("cloud themes dialog did not close")
	}
}

func TestAnimatedStickerNativeRuntime(t *testing.T) {
	if err := tlottie.Available(); err != nil {
		t.Skipf("tlottie native library unavailable: %v", err)
	}
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	alice := &model.Peer{Key: model.UserKey(8), Kind: model.PeerUser, ID: 8, Title: "Alice"}
	raw, err := os.ReadFile("../tgs/testdata/tiny.json")
	if err != nil {
		t.Fatal(err)
	}
	var compressed bytes.Buffer
	writer := gzip.NewWriter(&compressed)
	if _, err := writer.Write(raw); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	svc := &fakeService{ready: true, self: self, download: compressed.Bytes()}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(alice)
	a.reg.Self = self
	a.reg.Dialogs = []*model.Dialog{model.NewDialog(alice)}
	a.reg.DialogsSig.Set(a.reg.Dialogs)
	a.OnReady(self)
	a.selected.Set(string(alice.Key))
	tt := ui.NewTester(a.View, 900, 700)
	m := model.NewMessage()
	m.ID = 21
	m.Peer = alice.Key
	m.From = alice.Key
	m.Date = time.Now()
	m.Media = model.Media{
		Kind:     model.MediaSticker,
		MimeType: "application/x-tgsticker",
		Location: model.MediaLocation{Kind: model.LocationDocument, PhotoID: 21, AccessHash: 1},
	}
	a.OnHistory(alice.Key, 0, []*model.Message{m}, true, false)
	tt.Frame()
	key := gifKey(m)
	deadline := time.Now().Add(3 * time.Second)
	for a.stickerRuntimes[key] == nil && time.Now().Before(deadline) {
		tt.Frame()
		time.Sleep(5 * time.Millisecond)
	}
	runtime := a.stickerRuntimes[key]
	if runtime == nil || runtime.video == nil {
		t.Fatalf("sticker runtime = %+v", runtime)
	}
	a.OnLoggedOut()
	if len(a.stickerRuntimes) != 0 {
		t.Fatal("sticker runtimes were not closed")
	}
}

func TestPollVoting(t *testing.T) {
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
	poll := model.NewMessage()
	poll.ID = 30
	poll.Peer = alice.Key
	poll.From = alice.Key
	poll.Date = time.Now()
	poll.Media = model.Media{Kind: model.MediaPoll, Poll: &model.Poll{
		ID: 1, Question: "Lunch?", Total: 0,
		Answers: []model.PollAnswer{
			{Text: "Yes", Option: []byte("a")},
			{Text: "No", Option: []byte("b")},
		},
	}}
	multi := model.NewMessage()
	multi.ID = 31
	multi.Peer = alice.Key
	multi.From = alice.Key
	multi.Date = time.Now().Add(time.Second)
	multi.Media = model.Media{Kind: model.MediaPoll, Poll: &model.Poll{
		ID: 2, Question: "Pick", Multiple: true,
		Answers: []model.PollAnswer{
			{Text: "Alpha", Option: []byte("x")},
			{Text: "Beta", Option: []byte("y")},
		},
	}}
	a.OnHistory(alice.Key, 0, []*model.Message{poll, multi}, true, false)
	tt.Frame()
	if err := tt.Click("Yes"); err != nil {
		t.Fatal(err)
	}
	if svc.voteMsgID != 30 || len(svc.voteOptions) != 1 || string(svc.voteOptions[0]) != "a" {
		t.Fatalf("single vote = %d %q", svc.voteMsgID, svc.voteOptions)
	}
	if !poll.Media.Poll.Answers[0].Chosen || poll.Media.Poll.Answers[1].Chosen {
		t.Fatalf("optimistic chosen = %+v", poll.Media.Poll.Answers)
	}
	a.OnPollUpdate(alice.Key, 30, &model.Poll{
		Total: 10,
		Answers: []model.PollAnswer{
			{Option: []byte("a"), Voters: 7, Chosen: true},
			{Option: []byte("b"), Voters: 3},
		},
	})
	tt.Frame()
	if poll.Media.Poll.Total != 10 || poll.Media.Poll.Answers[0].Voters != 7 {
		t.Fatalf("poll update = %+v", poll.Media.Poll)
	}
	if err := tt.Click("Alpha"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Beta"); err != nil {
		t.Fatal(err)
	}
	svc.voteOptions = nil
	if err := tt.Click("Vote"); err != nil {
		t.Fatal(err)
	}
	if len(svc.voteOptions) != 2 {
		t.Fatalf("multiple vote options = %q", svc.voteOptions)
	}
}

func TestInviteLinkQRCode(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	svc := &fakeService{ready: true}
	a := newTestApp(&cfg, svc, Hooks{})
	a.openInviteLinkQR(model.ExportedInvite{Link: "https://t.me/+design"})
	waitFor(t, func() bool { return a.contactQRImage.Peek() != nil })
	if !a.contactQROpen.Peek() || svc.qrText != "https://t.me/+design" || a.contactQRText != "https://t.me/+design" {
		t.Fatalf("invite qr = open %v qrText %q text %q", a.contactQROpen.Peek(), svc.qrText, a.contactQRText)
	}
	a.closeContactQR()
	a.openInviteLinkQR(model.ExportedInvite{})
	if a.contactQROpen.Peek() || a.contactQRImage.Peek() != nil {
		t.Fatal("empty invite link opened qr")
	}
}
