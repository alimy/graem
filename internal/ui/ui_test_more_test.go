package appui

import (
	"errors"
	"testing"
	"time"

	"github.com/alimy/graem/internal/config"
	"github.com/alimy/graem/internal/i18n"
	"github.com/alimy/graem/internal/model"
	"github.com/alimy/graem/internal/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestComposerHoverPopovers(t *testing.T) {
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
	a.reg.Dialogs = []*model.Dialog{model.NewDialog(alice)}
	a.OnReady(self)
	a.selected.Set(string(alice.Key))
	tt := ui.NewTester(a.View, 900, 700)
	tt.Frame()
	if err := tt.Hover("Attach"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !a.attachOpen.Peek() || !tt.HasText("Photo or file") {
		t.Fatalf("attach hover = %v %v", a.attachOpen.Peek(), tt.Texts())
	}
	tt.MoveTo(ui.Point{X: 20, Y: 20})
	tt.Advance(400 * time.Millisecond)
	tt.Frame()
	if a.attachOpen.Peek() {
		t.Fatal("attach panel stayed open after the pointer left")
	}
	if err := tt.Hover("Emoji"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !a.emojiOpen.Peek() {
		t.Fatalf("emoji hover did not open the panel: %v", tt.Texts())
	}
	a.CloseComposerPopovers()
	tt.Frame()
	if a.emojiOpen.Peek() || a.attachOpen.Peek() {
		t.Fatal("popovers stayed open after losing focus")
	}
}

func TestComposerUpEditsLastMessage(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	alice := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Alice"}
	a := newTestApp(&cfg, &fakeService{ready: true, self: self}, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(alice)
	a.reg.Self = self
	a.reg.Dialogs = []*model.Dialog{model.NewDialog(alice)}
	a.OnReady(self)
	a.selected.Set(string(alice.Key))
	in := model.NewMessage()
	in.ID = 1
	in.Peer = alice.Key
	in.From = alice.Key
	in.Date = time.Now().Add(-time.Minute)
	in.Text = "incoming"
	out := model.NewMessage()
	out.ID = 2
	out.Peer = alice.Key
	out.From = self.Key
	out.Out = true
	out.State = model.StateRead
	out.Date = time.Now()
	out.Text = "outgoing"
	a.OnHistory(alice.Key, 0, []*model.Message{in, out}, true, false)
	tt := ui.NewTester(a.View, 900, 640)
	tt.Frame()
	if err := tt.Focus("Message field"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyUp)
	tt.Frame()
	if a.editing.Peek() != out || a.draft.Peek() != "outgoing" {
		t.Fatalf("up edit = %+v %q", a.editing.Peek(), a.draft.Peek())
	}
}

func TestMarkDialogUnread(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	alice := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Alice"}
	svc := &fakeService{ready: true}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(alice)
	d := model.NewDialog(alice)
	d.TopMessageID = 10
	d.ReadInboxMaxID = 10
	h := model.NewHistory(alice)
	h.ReadInboxMaxID = 10
	a.reg.Histories[alice.Key] = h
	a.reg.Dialogs = []*model.Dialog{d}
	a.markDialogUnread(d)
	if svc.unreadPeer != alice.Key || !svc.unreadState {
		t.Fatalf("service unread = %s %v", svc.unreadPeer, svc.unreadState)
	}
	if d.Unread != 1 || d.ReadInboxMaxID != 9 || h.ReadInboxMaxID != 9 {
		t.Fatalf("dialog read state = %d %d %d", d.Unread, d.ReadInboxMaxID, h.ReadInboxMaxID)
	}
}

func TestStartupSplashWhileRestoringSession(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	a := newTestApp(&cfg, &fakeService{ready: true, self: self}, Hooks{})
	a.SetStarting(true)
	tt := ui.NewTester(a.View, 900, 640)
	tt.Frame()
	if tt.HasText("Welcome to Græm") {
		t.Fatalf("startup showed the add-account page: %v", tt.Texts())
	}
	if !tt.HasText("Connecting…") {
		t.Fatalf("startup splash missing: %v", tt.Texts())
	}
	a.OnCached(self, []*model.Peer{self}, nil)
	tt.Frame()
	if a.starting.Peek() {
		t.Fatal("startup splash did not end")
	}
	if tt.HasText("Welcome to Græm") {
		t.Fatalf("cached startup showed the add-account page: %v", tt.Texts())
	}
}

func TestInfoSidebarResizesWindow(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	var deltas []int
	a := newTestApp(&cfg, &fakeService{ready: true}, Hooks{ResizeMain: func(delta int) {
		deltas = append(deltas, delta)
	}})
	tt := ui.NewTester(a.View, 900, 600)
	tt.Frame()
	a.setInfoOpen(true)
	if !a.infoOpen.Peek() || len(deltas) != 1 || deltas[0] != theme.InfoWidth {
		t.Fatalf("open sidebar = %v %v", a.infoOpen.Peek(), deltas)
	}
	a.setInfoOpen(false)
	if a.infoOpen.Peek() || len(deltas) != 2 || deltas[1] != -theme.InfoWidth {
		t.Fatalf("close sidebar = %v %v", a.infoOpen.Peek(), deltas)
	}
}

func TestChatInfoDialogShowsDetails(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	alice := &model.Peer{Key: model.UserKey(8), Kind: model.PeerUser, ID: 8, Title: "Alice", Username: "alice"}
	svc := &fakeService{ready: true, self: self}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(alice)
	a.reg.Self = self
	a.reg.Dialogs = []*model.Dialog{model.NewDialog(alice)}
	a.reg.DialogsSig.Set(a.reg.Dialogs)
	a.OnReady(self)
	tt := ui.NewTester(a.View, 900, 640)
	a.openChat(alice.Key)
	tt.Frame()
	a.openChatInfoDialog()
	tt.Frame()
	if !a.infoDialogOpen.Peek() {
		t.Fatal("info dialog not open")
	}
	if !tt.HasText("Alice") || !tt.HasText("@alice") || !tt.HasText("Messages") {
		t.Fatalf("info dialog content = %v", tt.Texts())
	}
	a.infoDialogOpen.Set(false)
	tt.Frame()
	if a.infoDialogOpen.Peek() {
		t.Fatal("info dialog did not close")
	}
}

func TestComposerControlsCentered(t *testing.T) {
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
	tt := ui.NewTester(a.View, 800, 600)
	a.openChat(alice.Key)
	tt.Frame()
	labels := []string{"Attach", "Message field", "Emoji", "Send"}
	var middle float32
	for i, label := range labels {
		r, ok := tt.Find(label)
		if !ok {
			t.Fatalf("%s not found", label)
		}
		center := r.Y + r.H/2
		if i == 0 {
			middle = center
			continue
		}
		diff := center - middle
		if diff < 0 {
			diff = -diff
		}
		if diff > 2 {
			t.Fatalf("%s center %.1f differs from %.1f", label, center, middle)
		}
	}
}

func TestCloudBubbleContrast(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	cfg.CloudMessageColors = []int{0xe6f5d5, 0xf0f6d1}
	cfg.CloudThemeMode = "light"
	cfg.Theme = "light"
	a := newTestApp(&cfg, &fakeService{ready: true}, Hooks{})
	if _, ink, _, _, _ := a.bubbleColors(true); ink.R != 0 || ink.G != 0 || ink.B != 0 {
		t.Fatalf("pale cloud bubble ink = %v, want black", ink)
	}
	cfg.CloudMessageColors = []int{0x1f2a44, 0x2b5278}
	cfg.CloudThemeMode = "dark"
	cfg.Theme = "dark"
	if _, ink, _, _, _ := a.bubbleColors(true); ink.R != 255 || ink.G != 255 || ink.B != 255 {
		t.Fatalf("dark cloud bubble ink = %v, want white", ink)
	}
	cfg.CloudMessageColors = []int{0xe6f5d5, 0xf0f6d1}
	cfg.CloudThemeMode = "light"
	cfg.Theme = "dark"
	if _, ok := a.cloudMessageColors(); ok {
		t.Fatal("light cloud bubbles still active in the dark theme")
	}
	cfg.CloudVariants = []config.CloudVariant{
		{Base: "day", Mode: "light", Accent: 0xff29b071, MessageColors: []int{0xe6f5d5, 0xf0f6d1}},
		{Base: "night", Mode: "dark", Accent: 0xff5288c1, MessageColors: []int{0x2b5278, 0x1f2a44}},
	}
	if colors, ok := a.cloudMessageColors(); !ok || colors[0] != 0x2b5278 {
		t.Fatalf("dark cloud variant colors = %v %v", colors, ok)
	}
}

func TestCloudThemeKeepsDayAndNightVariants(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	a := newTestApp(&cfg, &fakeService{ready: true}, Hooks{})
	tt := ui.NewTesterWith(a.View, 900, 700, ui.TesterOptions{Dark: true})
	a.openCloudThemes()
	a.OnThemes([]model.CloudTheme{{
		ID: 7, Title: "Day & Night", Base: "day", Mode: "light",
		Accent: 0xff29b071, MessageColors: []int{0xe6f5d5, 0xf0f6d1},
		Variants: []model.CloudThemeVariant{
			{Base: "day", Mode: "light", Accent: 0xff29b071, MessageColors: []int{0xe6f5d5, 0xf0f6d1}},
			{Base: "night", Mode: "dark", Accent: 0xff5288c1, MessageColors: []int{0x2b5278, 0x1f2a44}},
		},
	}})
	tt.Frame()
	if !tt.HasText("day · light / night · dark") {
		t.Fatalf("variants missing from theme row: %v", tt.Texts())
	}
	if err := tt.Click("Day & Night"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if len(cfg.CloudVariants) != 2 || cfg.Theme != "system" {
		t.Fatalf("applied variants = %+v theme=%q", cfg.CloudVariants, cfg.Theme)
	}
	if colors, ok := a.cloudMessageColors(); !ok || colors[0] != 0x2b5278 {
		t.Fatalf("dark variant colors = %v %v", colors, ok)
	}
	if _, ink, _, _, _ := a.bubbleColors(true); ink.R != 255 || ink.G != 255 || ink.B != 255 {
		t.Fatalf("dark variant ink = %v", ink)
	}
	if accent := a.ctx.Theme().Accent; accent.R != 0x52 || accent.G != 0x88 || accent.B != 0xc1 {
		t.Fatalf("dark cloud accent = %v", accent)
	}
}

func TestCloudThemeMigratesSelectedVariants(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	cfg.CloudThemeID = 7
	cfg.CloudThemeMode = "light"
	cfg.CloudMessageColors = []int{0xe6f5d5, 0xf0f6d1}
	svc := &fakeService{ready: true}
	a := newTestApp(&cfg, svc, Hooks{})
	a.OnReady(nil)
	if svc.themeLoads != 1 {
		t.Fatalf("theme loads = %d", svc.themeLoads)
	}
	a.OnThemes([]model.CloudTheme{{
		ID: 7, Title: "Day & Night", Base: "day", Mode: "light",
		Variants: []model.CloudThemeVariant{
			{Base: "day", Mode: "light", Accent: 0xff29b071, MessageColors: []int{0xe6f5d5, 0xf0f6d1}},
			{Base: "night", Mode: "dark", Accent: 0xff5288c1, MessageColors: []int{0x1f2a44, 0x2b5278}},
		},
	}})
	if len(cfg.CloudVariants) != 2 {
		t.Fatalf("migrated variants = %+v", cfg.CloudVariants)
	}
}

func TestInlineAudioReportsDownloadFailure(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	mira := &model.Peer{Key: model.UserKey(9), Kind: model.PeerUser, ID: 9, Title: "Mira"}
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
	voice.ID = 3
	voice.Peer = mira.Key
	voice.From = mira.Key
	voice.Media = model.Media{Kind: model.MediaVoice, Duration: 9, Location: model.MediaLocation{Kind: model.LocationDocument}}
	a.OnHistory(mira.Key, 0, []*model.Message{voice}, true, false)
	tt := ui.NewTester(a.View, 800, 600)
	tt.Frame()
	a.toggleInlineAudio(voice, 0)
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) && a.inlineAudioErr.Peek() == "" {
		tt.Frame()
		time.Sleep(5 * time.Millisecond)
	}
	if a.inlineAudioErr.Peek() == "" || a.inlineAudioLoading.Peek() || a.inlineAudioPlaying.Peek() {
		t.Fatalf("inline audio state = %q loading=%v playing=%v", a.inlineAudioErr.Peek(), a.inlineAudioLoading.Peek(), a.inlineAudioPlaying.Peek())
	}
	a.stopInlineAudio()
	if a.inlineAudioKey.Peek() != "" {
		t.Fatal("inline audio did not stop")
	}
}

func TestSearchContextReturnsToLatest(t *testing.T) {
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
	tt := ui.NewTester(a.View, 800, 600)
	a.openGlobalSearch()
	a.searchQuery.Set("hello")
	a.submitSearch()
	result := model.NewMessage()
	result.ID = 42
	result.Peer = alice.Key
	result.From = alice.Key
	result.Date = time.Now()
	result.Text = "hello search result"
	a.OnSearchResults("hello", searchOptionsAll(), []*model.Message{result}, true, false)
	tt.Frame()
	if err := tt.Click("hello search result"); err != nil {
		t.Fatal(err)
	}
	before, after := model.NewMessage(), model.NewMessage()
	before.ID = 41
	before.Peer = alice.Key
	before.From = alice.Key
	before.Date = result.Date.Add(-time.Minute)
	before.Text = "before"
	after.ID = 43
	after.Peer = alice.Key
	after.From = alice.Key
	after.Date = result.Date.Add(time.Minute)
	after.Text = "after"
	a.OnHistoryAt(alice.Key, 0, []*model.Message{before, result, after}, result.ID)
	tt.Frame()
	if a.highlightPeer.Peek() != alice.Key || a.highlightQuery.Peek() != "hello" {
		t.Fatalf("highlight = %q %q", a.highlightPeer.Peek(), a.highlightQuery.Peek())
	}
	if !tt.HasText("Search results for \"hello\"") || !tt.HasText("Back to latest") {
		t.Fatalf("jump context banner missing: %v", tt.Texts())
	}
	loads := len(svc.historyLoads)
	if err := tt.Click("Back to latest"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.jumpContext.Peek() != "" || a.highlightQuery.Peek() != "" || a.highlightPeer.Peek() != "" {
		t.Fatalf("context after return = %q %q %q", a.jumpContext.Peek(), a.highlightPeer.Peek(), a.highlightQuery.Peek())
	}
	if len(svc.historyLoads) != loads+1 {
		t.Fatalf("latest reloads = %v", svc.historyLoads)
	}
}

func TestBubbleTailCorners(t *testing.T) {
	_, _, br, bl := bubbleCorners(model.GroupSingle, true)
	if br != 0 || bl != theme.BubbleRadius {
		t.Fatalf("outgoing single corners = %v %v", br, bl)
	}
	_, _, br, bl = bubbleCorners(model.GroupSingle, false)
	if bl != 0 || br != theme.BubbleRadius {
		t.Fatalf("incoming single corners = %v %v", br, bl)
	}
	_, _, br, bl = bubbleCorners(model.GroupMiddle, true)
	if br != theme.BubbleSmall || bl != theme.BubbleRadius {
		t.Fatalf("middle outgoing corners = %v %v", br, bl)
	}
}

func TestStickyDateFollowsScroll(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	mira := &model.Peer{Key: model.UserKey(9), Kind: model.PeerUser, ID: 9, Title: "Mira"}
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
	messages := make([]*model.Message, 0, 50)
	for i := 1; i <= 50; i++ {
		m := model.NewMessage()
		m.ID = i
		m.Peer = mira.Key
		m.From = mira.Key
		m.Date = now.AddDate(0, 0, -1).Add(time.Duration(i) * time.Minute)
		m.Text = "sticky date test"
		messages = append(messages, m)
	}
	a.OnHistory(mira.Key, 0, messages, true, false)
	tt := ui.NewTester(a.View, 800, 600)
	h := a.reg.Histories[mira.Key]
	target := 0
	for i, row := range h.Rows {
		if row.Msg != nil && row.Msg.ID == 25 {
			target = i
			break
		}
	}
	a.msgList.ScrollTo(target, s.Center)
	for i := 0; i < 20 && a.stickyDate.Peek() == ""; i++ {
		tt.Advance(50 * time.Millisecond)
		tt.Frame()
	}
	if a.stickyDate.Peek() == "" {
		t.Fatal("sticky date is empty after scrolling")
	}
	a.msgList.ScrollTo(0, s.Start)
	for i := 0; i < 20 && a.stickyDate.Peek() != ""; i++ {
		tt.Advance(50 * time.Millisecond)
		tt.Frame()
	}
	if a.stickyDate.Peek() != "" {
		t.Fatalf("sticky date = %q with date row visible", a.stickyDate.Peek())
	}
}

func TestPACProxyFormSavesSettings(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	svc := &fakeService{ready: true, proxyMode: "system"}
	a := newTestApp(&cfg, svc, Hooks{})
	a.screen.Set(ScreenMain)
	a.ready.Set(true)
	a.settingsPage.Set("advanced")
	a.OpenSettings()
	tt := ui.NewTester(a.View, 900, 640)
	tt.Frame()
	if err := tt.Click("Connection type"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click("Automatic (PAC)"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.HasText("PAC script URL") {
		t.Fatalf("PAC form missing: %v", tt.Texts())
	}
	a.proxyPACURL.Set("")
	tt.Frame()
	if err := tt.Click("Save"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if svc.pacSource != "" || !tt.HasText(i18n.T("proxy.pacRequired")) {
		t.Fatalf("empty PAC source was saved: %q", svc.pacSource)
	}
	a.proxyPACURL.Set("https://example.com/proxy.pac")
	tt.Frame()
	if err := tt.Click("Save"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if svc.pacSource != "https://example.com/proxy.pac" || a.proxyMode.Peek() != "pac" || a.proxyOpen.Peek() {
		t.Fatalf("PAC proxy = %+v mode=%q open=%v", svc, a.proxyMode.Peek(), a.proxyOpen.Peek())
	}
}

func TestStickerSetsLoadFromCacheOffline(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	stickers := []model.Sticker{{DocumentID: 11, AccessHash: 22, Emoji: "😺", MimeType: "application/x-tgsticker"}}
	storage := &fakeStore{
		stickerSets: []model.StickerSet{{ID: 5, AccessHash: 6, Title: "Cached", Count: 1}},
		stickerDocs: map[int64][]model.Sticker{5: stickers},
	}
	svc := &fakeService{ready: true, stickerErr: errors.New("offline")}
	a := newTestApp(&cfg, svc, Hooks{Store: storage})
	tt := ui.NewTester(a.View, 800, 600)
	a.openStickerTab()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) && (len(a.stickerSets.Peek()) == 0 || len(a.stickers.Peek()) == 0) {
		tt.Frame()
		time.Sleep(5 * time.Millisecond)
	}
	if len(a.stickerSets.Peek()) != 1 || len(a.stickers.Peek()) != 1 {
		t.Fatalf("cached sticker panel = %v %v", a.stickerSets.Peek(), a.stickers.Peek())
	}
	if a.stickerErr.Peek() != "" {
		t.Fatalf("offline error shown over cache: %q", a.stickerErr.Peek())
	}
}

func TestStickerSetsPersistFetchedData(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	set := model.StickerSet{ID: 9, AccessHash: 10, Title: "Network", Count: 1}
	stickers := []model.Sticker{{DocumentID: 12, AccessHash: 13, Emoji: "🐱", MimeType: "application/x-tgsticker"}}
	storage := &fakeStore{}
	svc := &fakeService{ready: true, stickerSets: []model.StickerSet{set}, stickerSetDocs: map[int64][]model.Sticker{set.ID: stickers}}
	a := newTestApp(&cfg, svc, Hooks{Store: storage})
	tt := ui.NewTester(a.View, 800, 600)
	a.openStickerTab()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) && (len(storage.stickerSets) == 0 || len(storage.stickerDocs[set.ID]) == 0) {
		tt.Frame()
		time.Sleep(5 * time.Millisecond)
	}
	if len(storage.stickerSets) != 1 || storage.stickerSets[0].ID != set.ID || len(storage.stickerDocs[set.ID]) != 1 {
		t.Fatalf("persisted sticker cache = %v %v", storage.stickerSets, storage.stickerDocs)
	}
}

func TestDesktopShortcuts(t *testing.T) {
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
	d := model.NewDialog(alice)
	d.TopMessageID = 10
	d.ReadInboxMaxID = 10
	a.reg.Dialogs = []*model.Dialog{d}
	a.reg.DialogsSig.Set(a.reg.Dialogs)
	a.OnReady(self)
	tt := ui.NewTester(a.View, 900, 640)
	a.selected.Set(string(alice.Key))
	out := model.NewMessage()
	out.ID = 9
	out.Peer = alice.Key
	out.From = self.Key
	out.Out = true
	out.Text = "outgoing"
	out.Date = time.Now()
	a.OnHistory(alice.Key, 0, []*model.Message{out}, true, false)
	tt.Frame()
	tt.Key(ui.Ctrl, ui.KeyE)
	tt.Frame()
	if a.editing.Peek() != out || a.draft.Peek() != "outgoing" {
		t.Fatalf("Ctrl+E edit = %+v %q", a.editing.Peek(), a.draft.Peek())
	}
	a.cancelComposerMode()
	a.draft.Set("")
	tt.Key(ui.Ctrl|ui.Shift, ui.KeyU)
	tt.Frame()
	if svc.unreadPeer != alice.Key || !svc.unreadState {
		t.Fatalf("Ctrl+Shift+U unread = %v %v", svc.unreadPeer, svc.unreadState)
	}
	tt.Key(ui.Ctrl, ui.KeyF)
	tt.Frame()
	if !a.searchOpen.Peek() || a.searchScope.Peek() != "chat" || a.searchPeer != alice.Key {
		t.Fatalf("Ctrl+F search = open=%v scope=%q peer=%q", a.searchOpen.Peek(), a.searchScope.Peek(), a.searchPeer)
	}
	a.closeGlobalSearch()
	if h := a.reg.Histories[alice.Key]; h != nil {
		h.Selecting = true
		h.Selected = map[int]bool{out.ID: true}
		tt.Frame()
		tt.Key(0, ui.KeyEscape)
		tt.Frame()
		if h.Selecting {
			t.Fatal("Escape did not clear message selection")
		}
	}
}

func TestMTProxyFormSavesSettings(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	svc := &fakeService{ready: true, proxyMode: "system"}
	a := newTestApp(&cfg, svc, Hooks{})
	a.screen.Set(ScreenMain)
	a.ready.Set(true)
	a.settingsPage.Set("advanced")
	a.OpenSettings()
	tt := ui.NewTester(a.View, 900, 640)
	tt.Frame()
	if err := tt.Click("Connection type"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click("MTProto proxy"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.HasText("Secret") || !tt.HasText("Host") {
		t.Fatalf("MTProto form missing: %v", tt.Texts())
	}
	a.proxyMTHost.Set("mtproxy.example")
	a.proxyMTPort.Set("443")
	a.proxyMTSecret.Set("0123456789abcdef0123456789abcdef")
	tt.Frame()
	if err := tt.Click("Save"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if svc.mtHost != "mtproxy.example" || svc.mtPort != 443 || svc.mtSecret == "" ||
		a.proxyMode.Peek() != "mtproxy" || a.proxyOpen.Peek() {
		t.Fatalf("MTProto proxy = %+v mode=%q open=%v", svc, a.proxyMode.Peek(), a.proxyOpen.Peek())
	}
}

func TestSaveMessageToSavedMessages(t *testing.T) {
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
	a.saveMessagesToSaved(alice.Key, []int{5, 6})
	if len(svc.forwards) != 1 {
		t.Fatalf("forwards = %+v", svc.forwards)
	}
	got := svc.forwards[0]
	if got.to != self.Key || got.from != alice.Key || len(got.ids) != 2 || got.ids[0] != 5 || got.ids[1] != 6 {
		t.Fatalf("saved forward = %+v", got)
	}
}

func TestToggleReactionAppliesLocally(t *testing.T) {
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
	msg := model.NewMessage()
	msg.ID = 9
	msg.Peer = alice.Key
	msg.From = alice.Key
	msg.Text = "react to me"
	a.toggleReaction(msg, "👍", 0)
	if svc.reactionPeer != alice.Key || svc.reactionMsgID != 9 || svc.reactionEmoji != "👍" {
		t.Fatalf("sent reaction = %v %d %q", svc.reactionPeer, svc.reactionMsgID, svc.reactionEmoji)
	}
	if len(msg.Reactions) != 1 || msg.Reactions[0].Count != 1 || !msg.Reactions[0].Chosen {
		t.Fatalf("reactions after add = %+v", msg.Reactions)
	}
	a.toggleReaction(msg, "👍", 0)
	if len(msg.Reactions) != 0 || svc.reactionEmoji != "" {
		t.Fatalf("reactions after remove = %+v sent=%q", msg.Reactions, svc.reactionEmoji)
	}
	a.toggleReaction(msg, "🔥", 0)
	a.toggleReaction(msg, "❤️", 0)
	if len(msg.Reactions) != 1 || msg.Reactions[0].Emoji != "❤️" || !msg.Reactions[0].Chosen || msg.Reactions[0].Count != 1 {
		t.Fatalf("reactions after switch = %+v", msg.Reactions)
	}
	a.toggleReaction(msg, "", 88)
	if len(msg.Reactions) != 1 || msg.Reactions[0].DocumentID != 88 || !msg.Reactions[0].Chosen || svc.reactionDocID != 88 {
		t.Fatalf("custom reaction = %+v doc=%d", msg.Reactions, svc.reactionDocID)
	}
	a.toggleReaction(msg, "", 88)
	if len(msg.Reactions) != 0 || svc.reactionDocID != 0 || svc.reactionEmoji != "" {
		t.Fatalf("custom reaction removal = %+v doc=%d emoji=%q", msg.Reactions, svc.reactionDocID, svc.reactionEmoji)
	}
}
