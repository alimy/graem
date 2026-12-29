package appui

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/alimy/graem/internal/config"
	"github.com/alimy/graem/internal/model"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestCaptureCloudBubbles(t *testing.T) {
	dir := os.Getenv("GRAEM_SHOT_DIR")
	if dir == "" {
		t.Skip("set GRAEM_SHOT_DIR to capture screens")
	}
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	cfg.Theme = "dark"
	cfg.CloudThemeMode = "light"
	cfg.CloudMessageColors = []int{0xe6f5d5, 0xf0f6d1}
	cfg.CloudVariants = []config.CloudVariant{
		{Base: "day", Mode: "light", Accent: 0xff29b071, MessageColors: []int{0xe6f5d5, 0xf0f6d1}},
		{Base: "night", Mode: "dark", Accent: 0xff5288c1, MessageColors: []int{0x1f2a44, 0x2b5278}},
	}
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true, Sig: ui.NewSignal(0)}
	roo := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Roo", Sig: ui.NewSignal(0)}
	svc := &fakeService{ready: true, self: self}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(roo)
	a.reg.Self = self
	a.reg.Dialogs = []*model.Dialog{model.NewDialog(roo)}
	a.reg.DialogsSig.Set(a.reg.Dialogs)
	a.OnReady(self)
	a.selected.Set(string(roo.Key))
	m1 := model.NewMessage()
	m1.ID = 1
	m1.Peer = roo.Key
	m1.From = self.Key
	m1.Out = true
	m1.State = model.StateRead
	m1.Date = time.Now().Add(-2 * time.Minute)
	m1.Text = "Outgoing bubble on a pale cloud theme"
	m2 := model.NewMessage()
	m2.ID = 2
	m2.Peer = roo.Key
	m2.From = self.Key
	m2.Out = true
	m2.State = model.StateRead
	m2.Date = time.Now().Add(-time.Minute)
	m2.Media = model.Media{Kind: model.MediaSticker}
	a.OnHistory(roo.Key, 0, []*model.Message{m1, m2}, true, false)
	tt := ui.NewTester(a.View, 800, 600)
	tt.Frame()
	saveImage(t, dir, "cloud-dark.png", tt)
}

func TestCaptureVoiceMessages(t *testing.T) {
	dir := os.Getenv("GRAEM_SHOT_DIR")
	if dir == "" {
		t.Skip("set GRAEM_SHOT_DIR to capture screens")
	}
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true, Sig: ui.NewSignal(0)}
	mira := &model.Peer{Key: model.UserKey(9), Kind: model.PeerUser, ID: 9, Title: "Mira", Online: true, Sig: ui.NewSignal(0)}
	svc := &fakeService{ready: true, self: self}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(mira)
	a.reg.Self = self
	a.reg.Dialogs = []*model.Dialog{model.NewDialog(mira)}
	a.reg.DialogsSig.Set(a.reg.Dialogs)
	a.OnReady(self)
	a.selected.Set(string(mira.Key))
	voice := model.NewMessage()
	voice.ID = 1
	voice.Peer = mira.Key
	voice.From = mira.Key
	voice.Date = time.Now().Add(-4 * time.Minute)
	waveform := make([]uint8, 48)
	for i := range waveform {
		waveform[i] = uint8(4 + (i*11+7)%24)
	}
	voice.Media = model.Media{Kind: model.MediaVoice, Duration: 18, Size: 24000, Waveform: waveform, Location: model.MediaLocation{Kind: model.LocationDocument, PhotoID: 10}}
	audio := model.NewMessage()
	audio.ID = 2
	audio.Peer = mira.Key
	audio.From = self.Key
	audio.Out = true
	audio.State = model.StateRead
	audio.Date = time.Now().Add(-2 * time.Minute)
	audio.Media = model.Media{Kind: model.MediaAudio, Duration: 215, Title: "Midnight Drive", FileName: "midnight-drive.mp3", Size: 4200000, Location: model.MediaLocation{Kind: model.LocationDocument, PhotoID: 11}}
	a.OnHistory(mira.Key, 0, []*model.Message{voice, audio}, true, false)
	a.inlineAudioKey.Set(audioMessageKey(audio))
	a.inlineAudioDur.Set(215)
	a.inlineAudioPos.Set(74)
	a.inlineAudioPlaying.Set(true)
	light := ui.NewTester(a.View, 800, 600)
	light.Frame()
	saveImage(t, dir, "voice-cards.png", light)
	cfg.Theme = "dark"
	a.SetThemeMode("dark")
	light.Frame()
	saveImage(t, dir, "voice-cards-dark.png", light)
}

func TestCaptureStickyDate(t *testing.T) {
	dir := os.Getenv("GRAEM_SHOT_DIR")
	if dir == "" {
		t.Skip("set GRAEM_SHOT_DIR to capture screens")
	}
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true, Sig: ui.NewSignal(0)}
	mira := &model.Peer{Key: model.UserKey(9), Kind: model.PeerUser, ID: 9, Title: "Mira", Sig: ui.NewSignal(0)}
	svc := &fakeService{ready: true, self: self}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(mira)
	a.reg.Self = self
	a.reg.Dialogs = []*model.Dialog{model.NewDialog(mira)}
	a.reg.DialogsSig.Set(a.reg.Dialogs)
	a.OnReady(self)
	a.selected.Set(string(mira.Key))
	now := time.Now()
	messages := make([]*model.Message, 0, 60)
	for i := 1; i <= 60; i++ {
		m := model.NewMessage()
		m.ID = i
		m.Peer = mira.Key
		m.From = mira.Key
		m.Date = now.AddDate(0, 0, -(2 - i/25)).Add(time.Duration(i) * time.Minute)
		m.Text = fmt.Sprintf("Message %d with a date header", i)
		messages = append(messages, m)
	}
	a.OnHistory(mira.Key, 0, messages, true, false)
	tt := ui.NewTester(a.View, 800, 600)
	h := a.reg.Histories[mira.Key]
	target := 0
	for i, row := range h.Rows {
		if row.Msg != nil && row.Msg.ID == 35 {
			target = i
			break
		}
	}
	a.msgList.ScrollTo(target, s.Center)
	tt.Advance(400 * time.Millisecond)
	saveImage(t, dir, "sticky-date.png", tt)
	if a.stickyDate.Peek() == "" {
		t.Fatal("sticky date is empty after scrolling")
	}
}

func TestCaptureInvitePreview(t *testing.T) {
	dir := os.Getenv("GRAEM_SHOT_DIR")
	if dir == "" {
		t.Skip("set GRAEM_SHOT_DIR to capture screens")
	}
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	svc := &fakeService{ready: true, invitePreview: &model.PeerPreview{
		Title:      "Private Design Club",
		About:      "Invite only. Weekly critiques and design challenges.",
		Members:    314,
		InviteHash: "abc123",
	}}
	a := newTestApp(&cfg, svc, Hooks{})
	tt := ui.NewTester(a.View, 900, 640)
	tt.Frame()
	a.openInvitePreview("abc123")
	for i := 0; i < 100 && (a.previewLoading.Peek() || a.preview.Peek() == nil); i++ {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
	}
	tt.Frame()
	saveImage(t, dir, "invite-preview.png", tt)
}

func TestCaptureCropEditor(t *testing.T) {
	dir := os.Getenv("GRAEM_SHOT_DIR")
	if dir == "" {
		t.Skip("set GRAEM_SHOT_DIR to capture screens")
	}
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	src := image.NewRGBA(image.Rect(0, 0, 800, 500))
	for y := 0; y < 500; y++ {
		for x := 0; x < 800; x++ {
			src.Set(x, y, color.RGBA{R: uint8(x * 255 / 800), G: uint8(y * 255 / 500), B: 180, A: 255})
		}
	}
	path := filepath.Join(t.TempDir(), "crop.png")
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(file, src); err != nil {
		t.Fatal(err)
	}
	_ = file.Close()
	a := newTestApp(&cfg, &fakeService{ready: true}, Hooks{})
	tt := ui.NewTester(a.View, 900, 700)
	tt.Frame()
	a.openCropEditor(path, "", true)
	for i := 0; i < 200 && (a.cropLoading.Peek() || a.cropBitmap.Peek() == nil); i++ {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
	}
	a.cropZoom.Set(1.4)
	tt.Frame()
	saveImage(t, dir, "crop-editor.png", tt)
}

func TestCaptureSharedMedia(t *testing.T) {
	dir := os.Getenv("GRAEM_SHOT_DIR")
	if dir == "" {
		t.Skip("set GRAEM_SHOT_DIR to capture screens")
	}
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
	video := model.NewMessage()
	video.ID = 2
	video.Peer = peer.Key
	video.Media.Kind = model.MediaVideo
	video.Media.Duration = 75
	file := model.NewMessage()
	file.ID = 3
	file.Peer = peer.Key
	file.Media.Kind = model.MediaFile
	file.Media.FileName = "design-brief.pdf"
	file.Media.Size = 2_400_000
	svc := &fakeService{ready: true, sharedMedia: []*model.Message{photo, video}}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(peer)
	tt := ui.NewTester(a.View, 1000, 720)
	tt.Frame()
	a.openSharedMedia(peer)
	for i := 0; i < 200 && (a.sharedLoading.Peek() || len(a.sharedItems.Peek()) == 0); i++ {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
	}
	tt.Frame()
	saveImage(t, dir, "shared-media.png", tt)
	svc.sharedMedia = []*model.Message{file}
	a.setSharedFilter(model.SearchFilterFiles)
	for i := 0; i < 200 && (a.sharedLoading.Peek() || a.sharedFilter.Peek() != model.SearchFilterFiles); i++ {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
	}
	tt.Frame()
	saveImage(t, dir, "shared-media-files.png", tt)
}

func TestCaptureInviteLinks(t *testing.T) {
	dir := os.Getenv("GRAEM_SHOT_DIR")
	if dir == "" {
		t.Skip("set GRAEM_SHOT_DIR to capture screens")
	}
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	channel := &model.Peer{
		Key: model.ChannelKey(320), Kind: model.PeerChannel, ID: 320, AccessHash: 321,
		Title: "Design", IsChannel: true, Sig: ui.NewSignal(0),
	}
	svc := &fakeService{ready: true, inviteLinks: []model.ExportedInvite{
		{Link: "https://t.me/+design", Permanent: true, Usage: 42},
		{
			Link: "https://t.me/+launch", Title: "Launch", Usage: 7, UsageLimit: 25,
			ExpireDate: time.Now().Add(6 * 24 * time.Hour),
		},
		{Link: "https://t.me/+approval", Title: "Approval", RequestNeeded: true},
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
	tt.Frame()
	saveImage(t, dir, "invite-links.png", tt)
	a.showInviteForm(nil)
	a.inviteTitle.Set("Partners")
	a.inviteLimit.Set("25")
	a.inviteDays.Set("7")
	tt.Frame()
	saveImage(t, dir, "invite-links-form.png", tt)
}

func TestCaptureChatPreview(t *testing.T) {
	dir := os.Getenv("GRAEM_SHOT_DIR")
	if dir == "" {
		t.Skip("set GRAEM_SHOT_DIR to capture screens")
	}
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	community := &model.Peer{
		Key: model.ChannelKey(200), Kind: model.PeerChannel, ID: 200, AccessHash: 201,
		Title: "Design Hub", Username: "designhub", IsChannel: true, Sig: ui.NewSignal(0),
	}
	svc := &fakeService{ready: true, peerPreview: &model.PeerPreview{
		Peer:    community,
		About:   "A place for design notes, critiques and weekly challenges.",
		Members: 1200,
		Messages: []*model.Message{
			{ID: 1, Text: "Welcome to the community!", Date: time.Now().Add(-time.Hour)},
			{ID: 2, Text: "This week's challenge is typography.", Date: time.Now().Add(-20 * time.Minute)},
		},
	}}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(community)
	a.OnReady(&model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true})
	tt := ui.NewTester(a.View, 900, 640)
	tt.Frame()
	a.openChatPreview(community)
	for i := 0; i < 100 && (a.previewLoading.Peek() || a.preview.Peek() == nil); i++ {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
	}
	tt.Frame()
	saveImage(t, dir, "chat-preview.png", tt)
}

func TestCapturePaidMedia(t *testing.T) {
	dir := os.Getenv("GRAEM_SHOT_DIR")
	if dir == "" {
		t.Skip("set GRAEM_SHOT_DIR to capture screens")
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
	a.selected.Set(string(alice.Key))
	message := model.NewMessage()
	message.ID = 1
	message.Peer = alice.Key
	message.From = alice.Key
	message.Date = time.Now()
	message.Media = model.Media{Kind: model.MediaPaidMedia, PaidStars: 25, PaidCount: 3}
	a.OnHistory(alice.Key, 0, []*model.Message{message}, true, false)
	tt := ui.NewTester(a.View, 800, 600)
	tt.Frame()
	saveImage(t, dir, "paid-media.png", tt)
}

func TestCaptureStoryMention(t *testing.T) {
	dir := os.Getenv("GRAEM_SHOT_DIR")
	if dir == "" {
		t.Skip("set GRAEM_SHOT_DIR to capture screens")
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
	a.selected.Set(string(alice.Key))
	message := model.NewMessage()
	message.ID = 1
	message.Peer = alice.Key
	message.From = alice.Key
	message.Date = time.Now()
	message.Media = model.Media{
		Kind:         model.MediaStory,
		StoryPeer:    alice.Key,
		StoryID:      42,
		StoryMention: true,
	}
	a.OnHistory(alice.Key, 0, []*model.Message{message}, true, false)
	tt := ui.NewTester(a.View, 800, 600)
	tt.Frame()
	saveImage(t, dir, "story-mention.png", tt)
}

func TestCaptureGiveaway(t *testing.T) {
	dir := os.Getenv("GRAEM_SHOT_DIR")
	if dir == "" {
		t.Skip("set GRAEM_SHOT_DIR to capture screens")
	}
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true, Sig: ui.NewSignal(0)}
	channel := &model.Peer{Key: model.ChannelKey(9), Kind: model.PeerChannel, ID: 9, Title: "Graem News", IsChannel: true, Sig: ui.NewSignal(0)}
	svc := &fakeService{ready: true, self: self}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(channel)
	a.reg.Self = self
	a.reg.Dialogs = []*model.Dialog{model.NewDialog(channel)}
	a.reg.DialogsSig.Set(a.reg.Dialogs)
	a.OnReady(self)
	a.selected.Set(string(channel.Key))
	giveaway := model.NewMessage()
	giveaway.ID = 1
	giveaway.Peer = channel.Key
	giveaway.From = channel.Key
	giveaway.Date = time.Now()
	giveaway.Media = model.Media{
		Kind:             model.MediaGiveaway,
		Description:      "Extra stickers for the winners.",
		GiveawayQuantity: 5,
		GiveawayMonths:   12,
		GiveawayUntil:    time.Now().Add(7 * 24 * time.Hour),
		GiveawayOnlyNew:  true,
	}
	results := model.NewMessage()
	results.ID = 2
	results.Peer = channel.Key
	results.From = channel.Key
	results.Date = time.Now()
	results.Media = model.Media{
		Kind:              model.MediaGiveawayResults,
		GiveawayWinners:   5,
		GiveawayUnclaimed: 2,
		GiveawayMonths:    12,
	}
	a.OnHistory(channel.Key, 0, []*model.Message{giveaway, results}, true, false)
	tt := ui.NewTester(a.View, 800, 600)
	tt.Frame()
	saveImage(t, dir, "giveaway.png", tt)
}
