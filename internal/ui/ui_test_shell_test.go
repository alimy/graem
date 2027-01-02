package appui

import (
	"image"
	"strings"
	"testing"
	"time"

	"github.com/alimy/graem/internal/config"
	"github.com/alimy/graem/internal/i18n"
	"github.com/alimy/graem/internal/model"
	graemtg "github.com/alimy/graem/internal/tg"
	"github.com/egoist/mygo/ui"
)

func TestConfigPageAndRetry(t *testing.T) {
	cfg := config.Default()
	svc := &fakeService{ready: true}
	reloaded := false
	a := newTestApp(&cfg, svc, Hooks{
		ReloadConfig: func() error {
			reloaded = true
			cfg.APIID = 123
			cfg.APIHash = "hash"
			return nil
		},
	})
	tt := ui.NewTester(a.View, 900, 600)
	if !tt.HasText("Telegram API credentials required") {
		t.Fatalf("config page not shown: %v", tt.Texts())
	}
	if err := tt.Click("Retry"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !reloaded {
		t.Fatal("reload hook not called")
	}
	if !tt.HasText("Welcome to Græm") {
		t.Fatalf("welcome not shown after retry: %v", tt.Texts())
	}
}

func TestAuthCodeEmailAndResendTimer(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	svc := &fakeService{ready: false}
	a := newTestApp(&cfg, svc, Hooks{})
	a.OnAuth(graemtg.AuthState{
		Step: graemtg.StepCode, Phone: "+15551234567",
		CodeType: "email", CodeLength: 6, EmailPattern: "a***@example.com", ResendIn: 60,
	})
	tt := ui.NewTester(a.View, 900, 640)
	tt.Frame()
	if !tt.HasText("We've sent the code to your email a***@example.com.") {
		t.Fatalf("email hint missing: %v", tt.Texts())
	}
	contains := func(want string) bool {
		for _, text := range tt.Texts() {
			if strings.Contains(text, want) {
				return true
			}
		}
		return false
	}
	if !contains("Resend code in") {
		t.Fatalf("resend timer missing: %v", tt.Texts())
	}
	tt.Advance(61 * time.Second)
	if !tt.HasText("Resend code") {
		t.Fatalf("resend link missing: %v", tt.Texts())
	}
	if err := tt.Click("Resend code"); err != nil {
		t.Fatal(err)
	}
	if svc.resendCodes != 1 {
		t.Fatalf("resend calls = %d", svc.resendCodes)
	}
	if !contains("Resend code in") {
		t.Fatalf("resend timer did not restart: %v", tt.Texts())
	}
}

func TestAuthPhoneAndQR(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	svc := &fakeService{ready: true}
	a := newTestApp(&cfg, svc, Hooks{})
	a.authForm.phone.Set("+15551234567")
	a.OnAuth(graemtg.AuthState{Step: graemtg.StepPhone})
	tt := ui.NewTester(a.View, 900, 600)
	if !tt.HasText("Your phone") {
		t.Fatalf("phone step not shown: %v", tt.Texts())
	}
	if err := tt.Click("Next"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if svc.phone != "+15551234567" {
		t.Fatalf("phone sent = %q", svc.phone)
	}

	img := image.NewRGBA(image.Rect(0, 0, 32, 32))
	a.OnQRToken(graemtg.QRToken{Image: img, Expires: time.Now().Add(time.Minute)})
	a.OnAuth(graemtg.AuthState{Step: graemtg.StepQR})
	tt.Frame()
	if !tt.HasText("Log in to Telegram by QR Code") {
		t.Fatalf("QR step not shown: %v", tt.Texts())
	}
	if tt.Image() == nil {
		t.Fatal("no rendered image")
	}
}

func TestMainChatRendersMessages(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true, Sig: ui.NewSignal(0)}
	alice := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Alice", Sig: ui.NewSignal(0)}
	dialog := model.NewDialog(alice)
	dialog.LastText = "Hello there"
	dialog.LastDate = time.Now()
	dialog.TopMessageID = 2
	dialog.ReadInboxMaxID = 2
	svc := &fakeService{ready: true, self: self}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(alice)
	a.reg.Self = self
	a.reg.Dialogs = []*model.Dialog{dialog}
	a.reg.DialogsSig.Set(a.reg.Dialogs)
	a.OnReady(self)
	a.selected.Set(string(alice.Key))
	m1 := model.NewMessage()
	m1.ID = 1
	m1.Peer = alice.Key
	m1.From = alice.Key
	m1.Date = time.Now().Add(-time.Minute)
	m1.Text = "Hello there"
	m2 := model.NewMessage()
	m2.ID = 2
	m2.Peer = alice.Key
	m2.From = self.Key
	m2.Out = true
	m2.State = model.StateRead
	m2.Date = time.Now()
	m2.Text = "Hi Alice"
	a.OnHistory(alice.Key, 0, []*model.Message{m1, m2}, true, false)
	tt := ui.NewTester(a.View, 1000, 700)
	if !tt.HasText("Alice") {
		t.Fatalf("chat list row missing: %v", tt.Texts())
	}
	if !tt.HasText("Hello there") || !tt.HasText("Hi Alice") {
		t.Fatalf("messages missing: %v", tt.Texts())
	}
	if err := tt.Focus("Message field"); err != nil {
		t.Fatalf("focus composer: %v", err)
	}
	tt.Type("New message")
	t.Logf("draft after type = %q focused=%v", a.draft.Peek(), tt.Focused("Message field"))
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	t.Logf("draft after enter = %q sent=%v", a.draft.Peek(), svc.sent)
	if len(svc.sent) != 1 || svc.sent[0] != "New message" {
		t.Fatalf("sent = %v", svc.sent)
	}
}

func TestThemeAndSettings(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	svc := &fakeService{ready: true}
	saved := 0
	a := newTestApp(&cfg, svc, Hooks{SaveConfig: func() error { saved++; return nil }})
	tt := ui.NewTester(a.View, 1000, 700)
	a.screen.Set(ScreenMain)
	a.ready.Set(true)
	a.OpenSettings()
	tt.Frame()
	if !tt.HasText("Settings") {
		t.Fatalf("settings not shown: %v", tt.Texts())
	}
	a.SetThemeMode("dark")
	tt.Frame()
	if cfg.Theme != "dark" || saved == 0 {
		t.Fatalf("theme = %q saved = %d", cfg.Theme, saved)
	}
}

func TestChatSelectionLoadsHistory(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	alice := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Alice", Sig: ui.NewSignal(0)}
	d := model.NewDialog(alice)
	d.LastText = "Hello"
	d.LastDate = time.Now()
	svc := &fakeService{ready: true}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(alice)
	a.reg.Dialogs = []*model.Dialog{d}
	a.reg.DialogsSig.Set(a.reg.Dialogs)
	a.ready.Set(true)
	a.screen.Set(ScreenMain)
	tt := ui.NewTester(a.View, 800, 600)
	if err := tt.Click("Alice"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Frame()
	if a.selected.Peek() != string(alice.Key) {
		t.Fatalf("selected = %q", a.selected.Peek())
	}
	if len(svc.historyLoads) == 0 || svc.historyLoads[0] != alice.Key {
		t.Fatalf("history loads = %v", svc.historyLoads)
	}
}

func TestProxySettingsDialog(t *testing.T) {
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
	if !tt.HasText("Connection type") {
		t.Fatalf("connection type row missing: %v", tt.Texts())
	}
	if err := tt.Click("Connection type"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.HasText("Proxy settings") {
		t.Fatalf("proxy dialog missing: %v", tt.Texts())
	}
	if err := tt.Click("Disable proxy"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if svc.proxyMode != "disabled" {
		t.Fatalf("service proxy mode = %q", svc.proxyMode)
	}
}

func TestCachedMessagesShownWhenOpeningChat(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	alice := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Alice", Sig: ui.NewSignal(0)}
	d := model.NewDialog(alice)
	d.LastText = "cached"
	d.LastDate = time.Now()
	m := model.NewMessage()
	m.ID = 5
	m.Peer = alice.Key
	m.From = alice.Key
	m.Date = time.Now()
	m.Text = "cached message"
	st := &fakeStore{cached: map[model.PeerKey][]*model.Message{alice.Key: {m}}}
	svc := &fakeService{ready: true}
	a := newTestApp(&cfg, svc, Hooks{Store: st})
	a.reg.UpsertPeer(alice)
	a.reg.Dialogs = []*model.Dialog{d}
	a.reg.DialogsSig.Set(a.reg.Dialogs)
	a.OnReady(alice)
	a.selected.Set(string(alice.Key))
	tt := ui.NewTester(a.View, 800, 600)
	for i := 0; i < 200 && !tt.HasText("cached message"); i++ {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
	}
	if len(st.loaded) == 0 || st.loaded[0] != alice.Key {
		t.Fatalf("cached load = %v", st.loaded)
	}
	if !tt.HasText("cached message") {
		t.Fatalf("cached message missing: %v", tt.Texts())
	}
}

func TestCachedMessagesReadDoesNotBlockChatOpen(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	alice := &model.Peer{Key: model.UserKey(8), Kind: model.PeerUser, ID: 8, Title: "Alice", Sig: ui.NewSignal(0)}
	d := model.NewDialog(alice)
	d.LastText = "cached"
	d.LastDate = time.Now()
	m := model.NewMessage()
	m.ID = 6
	m.Peer = alice.Key
	m.From = alice.Key
	m.Date = time.Now()
	m.Text = "slow cached message"
	base := &fakeStore{cached: map[model.PeerKey][]*model.Message{alice.Key: {m}}}
	st := &blockingCacheStore{fakeStore: base, release: make(chan struct{})}
	a := newTestApp(&cfg, &fakeService{ready: true}, Hooks{Store: st})
	a.reg.UpsertPeer(alice)
	a.reg.Dialogs = []*model.Dialog{d}
	a.reg.DialogsSig.Set(a.reg.Dialogs)
	a.OnReady(alice)
	a.selected.Set(string(alice.Key))
	tt := ui.NewTester(a.View, 800, 600)
	tt.Frame()
	start := time.Now()
	a.openChat(alice.Key)
	if elapsed := time.Since(start); elapsed > 100*time.Millisecond {
		t.Fatalf("opening a chat blocked on cached messages for %s", elapsed)
	}
	close(st.release)
	for i := 0; i < 200 && !tt.HasText("slow cached message"); i++ {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
	}
	if !tt.HasText("slow cached message") {
		t.Fatalf("cached message missing after load: %v", tt.Texts())
	}
}

func TestOfflineCachedAccountShowsChats(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Kin", IsSelf: true}
	alice := &model.Peer{Key: model.UserKey(8), Kind: model.PeerUser, ID: 8, Title: "Alice"}
	d := model.NewDialog(alice)
	d.LastText = "cached preview"
	d.LastDate = time.Now()
	svc := &fakeService{ready: true, self: self}
	a := newTestApp(&cfg, svc, Hooks{Store: &fakeStore{}})
	a.OnCached(self, []*model.Peer{self, alice}, []*model.Dialog{d})
	tt := ui.NewTester(a.View, 800, 600)
	tt.Frame()
	if a.reg.Self == nil || a.reg.Self.ID != 7 {
		t.Fatalf("self not applied")
	}
	if a.connected.Get() {
		t.Fatalf("offline cache marked connected")
	}
	if !tt.HasText("Alice") || !tt.HasText("cached preview") || !tt.HasText(i18n.T("auth.connecting")) {
		t.Fatalf("offline cache missing: %v", tt.Texts())
	}
	a.OnReady(self)
	tt.Frame()
	if !a.connected.Get() {
		t.Fatalf("network ready did not connect")
	}
	if tt.HasText(i18n.T("auth.connecting")) {
		t.Fatalf("connecting banner still visible")
	}
}

func TestReconnectReloadsOfflineHistory(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Kin", IsSelf: true}
	alice := &model.Peer{Key: model.UserKey(8), Kind: model.PeerUser, ID: 8, Title: "Alice"}
	d := model.NewDialog(alice)
	d.LastDate = time.Now()
	svc := &fakeService{ready: true, self: self}
	a := newTestApp(&cfg, svc, Hooks{Store: &fakeStore{}})
	a.OnCached(self, []*model.Peer{self, alice}, []*model.Dialog{d})
	a.selected.Set(string(alice.Key))
	a.openChat(alice.Key)
	if len(svc.historyLoads) != 1 {
		t.Fatalf("offline load = %v", svc.historyLoads)
	}
	a.OnReady(self)
	if len(svc.historyLoads) != 2 {
		t.Fatalf("reconnect did not reload: %v", svc.historyLoads)
	}
}

func TestManualProxyFormSavesSettings(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	cfg.ProxyScheme = "socks5"
	cfg.ProxyHost = "127.0.0.1"
	cfg.ProxyPort = 7899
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
	if err := tt.Click("Manual proxy"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.HasText("SOCKS5") || !tt.HasText("HTTP") || !tt.HasText("Host") || !tt.HasText("Port") {
		t.Fatalf("manual form missing: %v", tt.Texts())
	}
	a.proxyPort.Set("70000")
	tt.Frame()
	if err := tt.Click("Save"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if svc.manualHost != "" || !tt.HasText(i18n.T("proxy.invalidPort")) {
		t.Fatalf("invalid port was saved: %+v", svc)
	}
	a.proxyScheme.Set("http")
	a.proxyHost.Set("proxy.example")
	a.proxyPort.Set("8081")
	a.proxyUser.Set("user")
	a.proxyPass.Set("secret")
	tt.Frame()
	if err := tt.Click("Save"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if svc.manualScheme != "http" || svc.manualHost != "proxy.example" || svc.manualPort != 8081 || svc.manualUser != "user" || svc.manualPass != "secret" {
		t.Fatalf("manual proxy = %+v", svc)
	}
	if a.proxyMode.Peek() != "manual" || a.proxyOpen.Peek() {
		t.Fatalf("mode = %q open = %v", a.proxyMode.Peek(), a.proxyOpen.Peek())
	}
}

func TestPhotoViewerNavigationAndZoom(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Kin", IsSelf: true}
	alice := &model.Peer{Key: model.UserKey(8), Kind: model.PeerUser, ID: 8, Title: "Alice"}
	svc := &fakeService{ready: true, self: self}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(alice)
	a.reg.Self = self
	a.OnReady(self)
	photo := func(id int) *model.Message {
		m := model.NewMessage()
		m.ID = id
		m.Peer = alice.Key
		m.From = alice.Key
		m.Date = time.Now()
		m.GroupedID = 77
		m.Media = model.Media{
			Kind:     model.MediaPhoto,
			Width:    800,
			Height:   600,
			Location: model.MediaLocation{Kind: model.LocationPhoto, PhotoID: int64(id), AccessHash: 1},
		}
		return m
	}
	m1, m2 := photo(1), photo(2)
	a.OnHistory(alice.Key, 0, []*model.Message{m1, m2}, true, false)
	a.openPhoto(m2)
	tt := ui.NewTester(a.View, 800, 600)
	tt.Frame()
	if !a.viewerOpen.Peek() || a.viewerIndex.Peek() != 1 || a.viewerCount.Peek() != 2 {
		t.Fatalf("viewer state = open %v index %d count %d", a.viewerOpen.Peek(), a.viewerIndex.Peek(), a.viewerCount.Peek())
	}
	if !tt.HasText("Alice") || !tt.HasText("2 / 2") {
		t.Fatalf("viewer header missing: %v", tt.Texts())
	}
	tt.Key(0, ui.KeyLeft)
	tt.Frame()
	if a.viewerIndex.Peek() != 0 || !tt.HasText("1 / 2") {
		t.Fatalf("previous photo failed: index %d", a.viewerIndex.Peek())
	}
	if err := tt.Click("Zoom in"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.viewerZoom.Peek() <= 1 || !tt.HasText("150%") {
		t.Fatalf("zoom = %v", a.viewerZoom.Peek())
	}
	if err := tt.Click("Close photo"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.viewerOpen.Peek() {
		t.Fatal("viewer still open")
	}
	a.openPhoto(m1)
	tt.Frame()
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if a.viewerOpen.Peek() {
		t.Fatal("Escape did not close the viewer")
	}
}

func TestPhotoMessageOpensViewer(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Kin", IsSelf: true}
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
	m.Media = model.Media{Kind: model.MediaPhoto, Width: 800, Height: 600, Location: model.MediaLocation{Kind: model.LocationPhoto, PhotoID: 5, AccessHash: 1}}
	a.selected.Set(string(alice.Key))
	a.narrowChat.Set(true)
	a.OnHistory(alice.Key, 0, []*model.Message{m}, true, false)
	tt := ui.NewTester(a.View, 800, 600)
	tt.Frame()
	if err := tt.Click("Photo"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !a.viewerOpen.Peek() || a.viewerIndex.Peek() != 0 {
		t.Fatalf("photo click did not open viewer: %v %d", a.viewerOpen.Peek(), a.viewerIndex.Peek())
	}
}

func TestPhotoViewerSideNavigationButtons(t *testing.T) {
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
	photo := func(id int) *model.Message {
		m := model.NewMessage()
		m.ID = id
		m.Peer = alice.Key
		m.From = alice.Key
		m.Date = time.Now()
		m.GroupedID = 77
		m.Media = model.Media{
			Kind: model.MediaPhoto, Width: 800, Height: 600,
			Location: model.MediaLocation{Kind: model.LocationPhoto, PhotoID: int64(id), AccessHash: 1},
		}
		return m
	}
	m1, m2 := photo(1), photo(2)
	a.OnHistory(alice.Key, 0, []*model.Message{m1, m2}, true, false)
	a.openPhoto(m2)
	tt := ui.NewTester(a.View, 800, 600)
	tt.Frame()
	if err := tt.Click("Previous photo"); err != nil {
		t.Fatalf("previous side button: %v", err)
	}
	tt.Frame()
	if a.viewerIndex.Peek() != 0 {
		t.Fatalf("previous index = %d", a.viewerIndex.Peek())
	}
	if err := tt.Click("Next photo"); err != nil {
		t.Fatalf("next side button: %v", err)
	}
	tt.Frame()
	if a.viewerIndex.Peek() != 1 {
		t.Fatalf("next index = %d", a.viewerIndex.Peek())
	}
	for _, label := range []string{"Zoom out", "Zoom in", "Reset zoom", "Save photo", "Close photo"} {
		if _, ok := tt.Find(label); !ok {
			t.Fatalf("bottom control %q missing: %v", label, tt.Texts())
		}
	}
}

func TestPhotoViewerDoubleClickAndWheelZoom(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Kin", IsSelf: true}
	alice := &model.Peer{Key: model.UserKey(8), Kind: model.PeerUser, ID: 8, Title: "Alice"}
	a := newTestApp(&cfg, &fakeService{ready: true, self: self, download: gradientPNG(t, 800, 600)}, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(alice)
	a.reg.Self = self
	a.OnReady(self)
	m := model.NewMessage()
	m.ID = 1
	m.Peer = alice.Key
	m.From = alice.Key
	m.Date = time.Now()
	m.Media = model.Media{
		Kind: model.MediaPhoto, Width: 800, Height: 600,
		Location: model.MediaLocation{Kind: model.LocationPhoto, PhotoID: 1, AccessHash: 1},
	}
	a.OnHistory(alice.Key, 0, []*model.Message{m}, true, false)
	a.openPhoto(m)
	tt := ui.NewTester(a.View, 800, 600)
	for i := 0; i < 100; i++ {
		tt.Frame()
		if a.media.Get(m.Media.Location, 1600).Peek() != nil {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	tt.Frame()
	rect, ok := tt.Find("Photo")
	if !ok {
		t.Fatalf("photo canvas missing: %v", tt.Texts())
	}
	center := rect.Center()
	tt.ClickCount(center, 2)
	tt.Frame()
	if a.viewerZoom.Peek() != 2 {
		t.Fatalf("double click zoom = %v", a.viewerZoom.Peek())
	}
	tt.ClickCount(center, 1)
	tt.ClickCount(center, 2)
	tt.Frame()
	if a.viewerZoom.Peek() != 1 {
		t.Fatalf("double click reset zoom = %v", a.viewerZoom.Peek())
	}
	tt.Wheel(center, 0, -40, false, ui.Cmd)
	tt.Frame()
	if a.viewerZoom.Peek() <= 1 {
		t.Fatalf("wheel zoom = %v", a.viewerZoom.Peek())
	}
}
