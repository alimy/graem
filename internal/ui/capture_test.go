package appui

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/gotd/td/telegram/auth/qrlogin"

	"github.com/alimy/graem/internal/config"
	"github.com/alimy/graem/internal/maps"
	"github.com/alimy/graem/internal/model"
	graemtg "github.com/alimy/graem/internal/tg"
)

func TestCaptureScreens(t *testing.T) {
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
	save := func(name string, tt *ui.Tester) {
		img := tt.Image()
		if img == nil {
			t.Fatalf("%s: no image", name)
		}
		f, err := os.Create(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		if err := png.Encode(f, img); err != nil {
			t.Fatal(err)
		}
	}

	qrToken := qrlogin.NewToken([]byte("graem-capture-token"), int(time.Now().Add(time.Minute).Unix()))
	qrImage, err := graemtg.QRImage(qrToken)
	if err != nil {
		t.Fatal(err)
	}
	if f, err := os.Create(filepath.Join(dir, "qr-src.png")); err == nil {
		_ = png.Encode(f, qrImage)
		_ = f.Close()
	}
	t.Logf("qr source bounds: %v", qrImage.Bounds())

	authApp := newTestApp(&cfg, &fakeService{ready: true}, Hooks{})
	authApp.OnQRToken(graemtg.QRToken{Image: qrImage, Expires: time.Now().Add(time.Minute)})
	authApp.OnAuth(graemtg.AuthState{Step: graemtg.StepQR})
	authTester := ui.NewTester(authApp.View, 900, 640)
	if bm := authApp.qrImage.Peek(); bm != nil {
		w, h := bm.Size()
		t.Logf("qr bitmap: %dx%d", w, h)
	}
	if r, ok := authTester.Find("QR code"); ok {
		t.Logf("qr rect: %+v", r)
	}
	save("qr.png", authTester)

	missing := config.Default()
	configApp := newTestApp(&missing, &fakeService{}, Hooks{})
	configTester := ui.NewTester(configApp.View, 900, 640)
	save("config.png", configTester)

	welcomeSvc := &fakeService{ready: true, accounts: []model.Account{
		{ID: 7050681931, Title: "Kin", Username: "kin", Active: true},
		{ID: 6990010046, Title: "Bee"},
	}}
	welcomeApp := newTestApp(&cfg, welcomeSvc, Hooks{})
	welcomeApp.OnAccountsChanged(welcomeSvc.accounts)
	welcomeApp.OnAuth(graemtg.AuthState{Step: graemtg.StepWelcome})
	welcomeTester := ui.NewTester(welcomeApp.View, 900, 640)
	save("welcome.png", welcomeTester)

	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true, Sig: ui.NewSignal(0)}
	alice := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Alice", Username: "alice", Sig: ui.NewSignal(0)}
	bob := &model.Peer{Key: model.UserKey(8), Kind: model.PeerUser, ID: 8, Title: "Bob", Sig: ui.NewSignal(0)}
	dialog := model.NewDialog(alice)
	dialog.LastText = "See you at noon"
	dialog.LastDate = time.Now()
	dialog.TopMessageID = 2
	dialog.Unread = 2
	bob.Online = true
	bobDialog := model.NewDialog(bob)
	bobDialog.LastText = "Photo"
	bobDialog.Unread = 3
	bobDialog.UnreadReactions = 2
	bobDialog.LastKind = "photo"
	bobDialog.LastDate = time.Now().Add(-time.Hour)
	svc := &fakeService{ready: true, self: self}
	mainApp := newTestApp(&cfg, svc, Hooks{})
	mainApp.reg.UpsertPeer(self)
	mainApp.reg.UpsertPeer(alice)
	mainApp.reg.UpsertPeer(bob)
	mainApp.reg.Self = self
	mainApp.reg.Dialogs = []*model.Dialog{dialog, bobDialog}
	mainApp.reg.DialogsSig.Set(mainApp.reg.Dialogs)
	mainApp.OnReady(self)
	mainApp.selected.Set(string(alice.Key))
	m1 := model.NewMessage()
	m1.ID = 1
	m1.Peer = alice.Key
	m1.From = alice.Key
	m1.Date = time.Now().Add(-3 * time.Minute)
	m1.Text = "Hello there! How are you?"
	m1.Reactions = []model.MessageReaction{
		{Emoji: "❤️", Count: 2, Chosen: true},
		{Emoji: "🔥", Count: 1},
	}
	m2 := model.NewMessage()
	m2.ID = 2
	m2.Peer = alice.Key
	m2.From = self.Key
	m2.Out = true
	m2.State = model.StateRead
	m2.Date = time.Now().Add(-2 * time.Minute)
	m2.Text = "I'm fine, thanks. See you at noon."
	m2.Reactions = []model.MessageReaction{
		{Emoji: "👍", Count: 1, Chosen: true},
		{Emoji: "🎉", Count: 4},
	}
	mainApp.OnHistory(alice.Key, 0, []*model.Message{m1, m2}, true, false)
	mainTester := ui.NewTester(mainApp.View, 800, 600)
	mainTester.Advance(200 * time.Millisecond)
	save("main.png", mainTester)
	svc.reactionUsers = []model.ReactionUser{
		{Peer: alice, Emoji: "❤️", Date: time.Now().Add(-time.Minute)},
		{Peer: bob, Emoji: "🔥", Date: time.Now().Add(-2 * time.Minute)},
	}
	mainApp.openReactionList(m1)
	mainTester.Advance(200 * time.Millisecond)
	save("reactions.png", mainTester)
	mainApp.closeReactionList()
	mainTester.Frame()
	svc.translation = "Hello, how are you?"
	mainApp.openTranslation(m1)
	mainTester.Advance(200 * time.Millisecond)
	save("translation.png", mainTester)
	mainApp.closeTranslation()
	mainApp.translateInline(m1)
	deadlineTranslation := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadlineTranslation) && !m1.ShowTranslation {
		mainTester.Frame()
		time.Sleep(5 * time.Millisecond)
	}
	save("translation-inline.png", mainTester)
	if err := mainTester.Click("Main menu"); err != nil {
		t.Fatal(err)
	}
	mainTester.Advance(200 * time.Millisecond)
	save("menu-main.png", mainTester)
	mainTester.Hover("Theme")
	mainTester.Advance(200 * time.Millisecond)
	save("menu-theme.png", mainTester)
	mainTester.Key(0, ui.KeyEscape)
	mainTester.Frame()
	mainTester.RightClickAt(ui.Point{X: 508, Y: 180})
	mainTester.Advance(200 * time.Millisecond)
	save("menu-message.png", mainTester)
	mainTester.Key(0, ui.KeyEscape)
	mainTester.Frame()
	if err := mainTester.Click("Chat options"); err != nil {
		t.Fatal(err)
	}
	mainTester.Advance(200 * time.Millisecond)
	save("menu-chat.png", mainTester)
	mainTester.Key(0, ui.KeyEscape)
	mainTester.Frame()
	mainApp.attachOpen.Set(true)
	mainTester.Advance(100 * time.Millisecond)
	save("attach.png", mainTester)
	mainApp.attachOpen.Set(false)
	mainTester.Frame()
	mainApp.SetThemeMode("dark")
	mainTester.Advance(200 * time.Millisecond)
	save("main-dark.png", mainTester)
	if err := mainTester.Click("Main menu"); err != nil {
		t.Fatal(err)
	}
	mainTester.Advance(200 * time.Millisecond)
	save("menu-main-dark.png", mainTester)
	mainTester.Key(0, ui.KeyEscape)
	mainTester.Frame()
	mainApp.SetThemeMode("light")
	mainTester.Frame()
	mainApp.setInfoOpen(true)
	mainTester.Resize(1120, 600)
	mainTester.Frame()
	save("info.png", mainTester)
	mainApp.setInfoOpen(false)
	mainTester.Resize(800, 600)
	mainApp.openChatInfoDialog()
	mainTester.Frame()
	save("chat-info.png", mainTester)
	mainApp.infoDialogOpen.Set(false)
	mainApp.openNotifySettings(dialog)
	mainTester.Frame()
	save("notify.png", mainTester)
	mainApp.closeNotifySettings()
	mainApp.openLocation()
	mainTester.Frame()
	save("location.png", mainTester)
	mainApp.closeLocation()
	alice.Phone, alice.IsContact = "+1 555 0100", true
	bob.Phone, bob.IsContact = "+1 555 0101", true
	mainApp.openSendContact()
	mainTester.Frame()
	save("contact-send.png", mainTester)
	mainApp.closeSendContact()
	mainApp.openCreatePoll()
	mainApp.pollQuestion.Set("Lunch?")
	mainApp.pollOptions[0].Set("Pizza")
	mainApp.pollOptions[1].Set("Soup")
	mainTester.Frame()
	save("poll-create.png", mainTester)
	mainApp.pollQuiz.Set(true)
	mainApp.pollCorrect[0].Set(true)
	mainTester.Frame()
	save("poll-quiz.png", mainTester)
	mainApp.closeCreatePoll()
	mainApp.openCreateTodo()
	mainApp.todoTitle.Set("Groceries")
	mainApp.todoItems[0].Set("Milk")
	mainApp.addTodoItem()
	mainApp.todoItems[1].Set("Bread")
	mainTester.Frame()
	save("todo-create.png", mainTester)
	mainApp.closeCreateTodo()
	mainApp.openExportChat()
	mainTester.Frame()
	save("export.png", mainTester)
	mainApp.closeExportChat()
	mainApp.OpenSettings()
	mainTester.Frame()
	save("settings.png", mainTester)
	var settingsWindowView func()
	windowApp := newTestApp(&cfg, svc, Hooks{
		OpenWindow: func(o WindowSpec, v func()) WindowHandle {
			settingsWindowView = v
			return &fakeWindowHandle{}
		},
	})
	windowApp.reg.UpsertPeer(self)
	windowApp.reg.UpsertPeer(alice)
	windowApp.reg.Self = self
	windowApp.reg.Dialogs = []*model.Dialog{dialog, bobDialog}
	windowApp.OnReady(self)
	windowApp.ready.Set(true)
	windowApp.OpenSettings()
	if settingsWindowView != nil {
		settingsWindowTester := ui.NewTester(settingsWindowView, 960, 720)
		save("settings-window.png", settingsWindowTester)
		windowApp.settingsPage.Set("about")
		settingsWindowTester.Frame()
		save("settings-about.png", settingsWindowTester)
		windowApp.settingsPage.Set("advanced")
		settingsWindowTester.Frame()
		save("settings-advanced-window.png", settingsWindowTester)
		var downloadsWindowView func()
		dlSvc := &fakeService{ready: true, download: []byte("hello")}
		dlApp := newTestApp(&cfg, dlSvc, Hooks{
			OpenWindow: func(o WindowSpec, v func()) WindowHandle {
				downloadsWindowView = v
				return &fakeWindowHandle{}
			},
		})
		dlApp.ready.Set(true)
		dlApp.reg.UpsertPeer(alice)
		dlApp.downloadMedia(downloadTestMessage(alice.Key))
		waitDownload(t, dlApp, DownloadDone)
		dlApp.openDownloads()
		if downloadsWindowView != nil {
			downloadsTester := ui.NewTester(downloadsWindowView, 760, 620)
			save("downloads.png", downloadsTester)
		}
		var filesWindowView func()
		filesSvc := &fakeService{ready: true, download: []byte("hello")}
		filesPaths := testPaths()
		filesPaths.DataDir = t.TempDir()
		filesApp := New(&cfg, filesPaths, filesSvc, Hooks{
			OpenWindow: func(o WindowSpec, v func()) WindowHandle {
				filesWindowView = v
				return &fakeWindowHandle{}
			},
		})
		filesApp.reg.UpsertPeer(alice)
		filesApp.downloadMedia(downloadTestMessage(alice.Key))
		waitDownload(t, filesApp, DownloadDone)
		filesApp.openFileArchive()
		deadlineFiles := time.Now().Add(2 * time.Second)
		for len(filesApp.fileArchive.Peek()) == 0 && time.Now().Before(deadlineFiles) {
			time.Sleep(5 * time.Millisecond)
		}
		if filesWindowView != nil {
			filesTester := ui.NewTester(filesWindowView, 820, 640)
			save("files.png", filesTester)
		}
	}
	mainApp.settingsPage.Set("advanced")
	mainTester.Frame()
	save("advanced.png", mainTester)
	mainApp.settingsPage.Set("data")
	mainApp.refreshCacheStats()
	for i := 0; i < 100 && mainApp.cacheScanning.Peek(); i++ {
		mainTester.Advance(10 * time.Millisecond)
		mainTester.Frame()
	}
	mainTester.Frame()
	save("settings-data.png", mainTester)
	svc.privacySettings = []model.PrivacySetting{
		{Key: "last_seen", Value: "contacts"},
		{Key: "profile_photo", Value: "everybody"},
		{Key: "calls", Value: "nobody"},
		{Key: "phone_number", Value: "contacts"},
		{Key: "groups", Value: "everybody"},
		{Key: "voice_messages", Value: "contacts"},
		{Key: "forwards", Value: "everybody"},
	}
	mainApp.settingsPage.Set("privacy")
	mainApp.loadPrivacy()
	for i := 0; i < 100 && (mainApp.privacyLoading.Peek() || !mainApp.privacyLoaded); i++ {
		mainTester.Advance(10 * time.Millisecond)
		mainTester.Frame()
	}
	mainTester.Frame()
	save("settings-privacy.png", mainTester)
	svc.authorizations = []model.Authorization{
		{Hash: 1, Current: true, DeviceModel: "MacBook Pro", Platform: "macOS", SystemVersion: "14.5", AppName: "Graem", DateActive: time.Now()},
		{Hash: 2, DeviceModel: "Pixel 8", Platform: "Android", SystemVersion: "15", IP: "203.0.113.4", Country: "NL", DateActive: time.Now().Add(-2 * time.Hour)},
	}
	mainApp.settingsPage.Set("devices")
	mainApp.loadAuthorizations()
	for i := 0; i < 100 && (mainApp.authsLoading.Peek() || !mainApp.authsLoaded); i++ {
		mainTester.Advance(10 * time.Millisecond)
		mainTester.Frame()
	}
	mainTester.Frame()
	save("settings-devices.png", mainTester)
	svc.twoStepState = model.TwoStepState{Enabled: true, Hint: "pet name"}
	mainApp.openTwoStepDialog()
	for i := 0; i < 100 && (mainApp.twoStepLoading.Peek() || !mainApp.twoStepStateReady); i++ {
		mainTester.Advance(10 * time.Millisecond)
		mainTester.Frame()
	}
	mainTester.Frame()
	save("settings-two-step.png", mainTester)
	mainApp.closeTwoStepDialog()
	contact := &model.Peer{
		Key: model.UserKey(9), Kind: model.PeerUser, ID: 9, AccessHash: 99,
		Title: "Carol", Username: "carol", IsContact: true, Sig: ui.NewSignal(0),
	}
	mainApp.reg.UpsertPeer(contact)
	mainApp.privacyValues["last_seen"] = "contacts"
	mainApp.openPrivacyExceptions("last_seen")
	mainTester.Frame()
	save("settings-privacy-exceptions.png", mainTester)
	mainApp.closePrivacyExceptions()
	mainApp.openProxySettings()
	mainTester.Frame()
	save("proxy.png", mainTester)
	mainApp.proxyChoice.Set("manual")
	mainApp.proxyScheme.Set("socks5")
	mainApp.proxyHost.Set("127.0.0.1")
	mainApp.proxyPort.Set("7899")
	mainApp.proxyUser.Set("")
	mainApp.proxyPass.Set("")
	mainTester.Frame()
	save("proxy-manual.png", mainTester)
	mainApp.proxyChoice.Set("pac")
	mainApp.proxyPACURL.Set("https://example.com/proxy.pac")
	mainTester.Frame()
	save("proxy-pac.png", mainTester)
	mainApp.proxyChoice.Set("mtproxy")
	mainApp.proxyMTHost.Set("mtproxy.example")
	mainApp.proxyMTPort.Set("443")
	mainApp.proxyMTSecret.Set("0123456789abcdef0123456789abcdef")
	mainTester.Frame()
	save("proxy-mtproto.png", mainTester)
	mainApp.openProxyImport()
	mainApp.proxyImportText.Set("https://t.me/socks?server=proxy.example&port=1080&user=user&pass=pass")
	mainTester.Frame()
	save("proxy-import.png", mainTester)
	mainApp.closeProxyImport()
	mainApp.closeProxySettings()
	mainApp.closeSettings()
	mainTester.Frame()

	tile := image.NewRGBA(image.Rect(0, 0, maps.TileSize, maps.TileSize))
	for y := 0; y < maps.TileSize; y++ {
		for x := 0; x < maps.TileSize; x++ {
			tile.Set(x, y, color.RGBA{R: 190, G: 210, B: 180, A: 255})
		}
	}
	var tileData bytes.Buffer
	_ = png.Encode(&tileData, tile)
	mainApp.mapPreviewer = maps.NewWithFetcher(t.TempDir(), func(context.Context, int, int, int) ([]byte, error) {
		return tileData.Bytes(), nil
	})
	place := model.NewMessage()
	place.ID = 5
	place.Peer = alice.Key
	place.From = alice.Key
	place.Date = time.Now()
	place.Media = model.Media{Kind: model.MediaGeo, GeoLat: 41.90278, GeoLong: 12.49639}
	mainApp.OnNewMessage(place)
	key := mapPreviewKey(place.Media.GeoLat, place.Media.GeoLong)
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if sig := mainApp.mapPreviews[key]; sig != nil && sig.Peek() != nil {
			break
		}
		mainTester.Frame()
		time.Sleep(5 * time.Millisecond)
	}
	mainTester.Frame()
	save("map.png", mainTester)
	mainApp.attachOpen.Set(true)
	mainTester.Frame()
	save("attach-hover.png", mainTester)
	mainApp.CloseComposerPopovers()
	mainApp.emojiOpen.Set(true)
	mainTester.Frame()
	save("emoji-hover.png", mainTester)
	mainApp.CloseComposerPopovers()
	mainApp.recordRecentSearch("dinner plans")
	mainApp.openGlobalSearch()
	mainTester.Frame()
	save("search-recent.png", mainTester)
	mainApp.searchQuery.Set("ali")
	mainApp.searchChanged("ali")
	mainTester.Frame()
	save("search-suggestions.png", mainTester)
	mainApp.closeGlobalSearch()
	mainApp.highlightPeer.Set(alice.Key)
	mainApp.highlightQuery.Set("Hello")
	mainApp.jumpContext.Set(alice.Key)
	if h := mainApp.reg.Histories[alice.Key]; h != nil {
		h.Rebuild()
	}
	mainTester.Frame()
	save("search-context.png", mainTester)
	mainApp.SetThemeMode("dark")
	mainTester.Frame()
	save("search-context-dark.png", mainTester)
	mainApp.SetThemeMode("light")
	mainTester.Frame()
	mainApp.highlightPeer.Set("")
	mainApp.highlightQuery.Set("")
	mainApp.jumpContext.Set("")
	mainTester.Frame()
	svc.inlineResults = &model.InlineResults{
		QueryID: 42,
		Results: []model.InlineResult{
			{ID: "a", Type: "gif", Title: "Dancing cat", Description: "GIF · Tenor"},
			{ID: "b", Type: "photo", Title: "Cat photo", Description: "Photo"},
			{ID: "c", Type: "article", Title: "Cat facts", Description: "Article"},
		},
	}
	mainApp.draft.Set("@gif cat")
	mainApp.inlineQueryChanged("@gif cat")
	mainTester.Advance(400 * time.Millisecond)
	mainTester.Frame()
	save("inline-bot.png", mainTester)
	mainApp.closeInline()
	svc.stickerSets = []model.StickerSet{{ID: 1, AccessHash: 2, Title: "Cats", Count: 12}}
	emojis := []string{"😺", "😸", "😹", "😻", "😼", "😽", "🙀", "😿", "😾", "🐱", "🐈", "🐈‍⬛"}
	stickerDocs := make([]model.Sticker, 0, len(emojis))
	for i, emoji := range emojis {
		stickerDocs = append(stickerDocs, model.Sticker{DocumentID: int64(100 + i), AccessHash: 2, Emoji: emoji})
	}
	svc.stickerSetDocs = map[int64][]model.Sticker{1: stickerDocs}
	mainApp.emojiOpen.Set(true)
	mainApp.openStickerTab()
	deadlineStickers := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadlineStickers) {
		if len(mainApp.stickers.Peek()) > 0 && !mainApp.stickersLoading.Peek() {
			break
		}
		mainTester.Frame()
		time.Sleep(5 * time.Millisecond)
	}
	mainTester.Frame()
	save("stickers.png", mainTester)
	svc.stickerSearchResults = stickerDocs[:6]
	mainApp.stickerSearch.Set("cat")
	mainApp.stickerSearchChanged("cat")
	deadlineSearch := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadlineSearch) {
		mainTester.Frame()
		if !mainApp.stickerSearching.Peek() && len(mainApp.stickerSearchDocs.Peek()) > 0 {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	save("stickers-search.png", mainTester)
	mainApp.stickerSearch.Set("")
	mainApp.stickerSearchChanged("")
	mainApp.openStickerTab()
	mainTester.Frame()
	if err := mainTester.RightClick("Cats"); err != nil {
		t.Fatal(err)
	}
	mainTester.Advance(200 * time.Millisecond)
	save("stickers-menu.png", mainTester)
	mainTester.Key(0, ui.KeyEscape)
	mainTester.Frame()
	svc.savedGifs = []model.Sticker{{DocumentID: 700, AccessHash: 702, MimeType: "video/mp4"}, {DocumentID: 701, AccessHash: 702, MimeType: "video/mp4"}}
	mainApp.openGifTab()
	deadlineGifs := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadlineGifs) {
		mainTester.Frame()
		if !mainApp.savedGifsLoading.Peek() && len(mainApp.savedGifs.Peek()) > 0 {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	save("gifs.png", mainTester)
	mainTester.RightClickAt(ui.Point{X: 540, Y: 300})
	mainTester.Frame()
	save("gifs-menu.png", mainTester)
	mainApp.CloseComposerPopovers()
}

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

func saveImage(t *testing.T, dir, name string, tt *ui.Tester) {
	t.Helper()
	img := tt.Image()
	if img == nil {
		t.Fatalf("%s: no image", name)
	}
	f, err := os.Create(filepath.Join(dir, name))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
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

func gradientPNG(t *testing.T, w, h int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.SetRGBA(x, y, color.RGBA{
				R: uint8(40 + 170*x/w),
				G: uint8(80 + 120*y/h),
				B: uint8(160 - 100*x/w),
				A: 255,
			})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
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

func TestCaptureInvoice(t *testing.T) {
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
		Kind:        model.MediaInvoice,
		Title:       "Premium subscription",
		Description: "One month of Premium with custom emoji and more.",
		Currency:    "USD",
		TotalAmount: 599,
	}
	a.OnHistory(alice.Key, 0, []*model.Message{message}, true, false)
	tt := ui.NewTester(a.View, 800, 600)
	tt.Frame()
	saveImage(t, dir, "invoice.png", tt)
}

func TestCaptureDiceAndGame(t *testing.T) {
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
	dice := model.NewMessage()
	dice.ID = 1
	dice.Peer = alice.Key
	dice.From = alice.Key
	dice.Date = time.Now()
	dice.Media = model.Media{Kind: model.MediaDice, DiceEmoticon: "🎲", DiceValue: 4}
	game := model.NewMessage()
	game.ID = 2
	game.Peer = alice.Key
	game.From = alice.Key
	game.Date = time.Now()
	game.Media = model.Media{
		Kind:          model.MediaGame,
		Title:         "2048",
		Description:   "Join the numbers and get to the 2048 tile!",
		GameShortName: "2048",
	}
	a.OnHistory(alice.Key, 0, []*model.Message{dice, game}, true, false)
	tt := ui.NewTester(a.View, 800, 600)
	tt.Frame()
	saveImage(t, dir, "dice-game.png", tt)
}

func TestCaptureWebPagePreview(t *testing.T) {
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
	message.Text = "https://example.com/article"
	message.Media = model.Media{
		Kind:        model.MediaWebPage,
		URL:         "https://example.com/article",
		WebPageType: "article",
		SiteName:    "Example",
		Title:       "How tdesktop lays out link previews",
		Description: "A short summary of the article and why the card is rendered this way.",
	}
	a.OnHistory(alice.Key, 0, []*model.Message{message}, true, false)
	tt := ui.NewTester(a.View, 800, 600)
	tt.Frame()
	saveImage(t, dir, "webpage-preview.png", tt)
}

func TestCaptureServiceMessages(t *testing.T) {
	dir := os.Getenv("GRAEM_SHOT_DIR")
	if dir == "" {
		t.Skip("set GRAEM_SHOT_DIR to capture screens")
	}
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true, Sig: ui.NewSignal(0)}
	alice := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Alice", Sig: ui.NewSignal(0)}
	bob := &model.Peer{Key: model.UserKey(8), Kind: model.PeerUser, ID: 8, Title: "Bob", Sig: ui.NewSignal(0)}
	group := &model.Peer{Key: model.ChatKey(100), Kind: model.PeerChat, ID: 100, Title: "Design", IsGroup: true, Sig: ui.NewSignal(0)}
	community := &model.Peer{Key: model.ChannelKey(200), Kind: model.PeerChannel, ID: 200, Title: "Design Hub", IsChannel: true, Sig: ui.NewSignal(0)}
	svc := &fakeService{ready: true, self: self}
	a := newTestApp(&cfg, svc, Hooks{})
	for _, peer := range []*model.Peer{self, alice, bob, group, community} {
		a.reg.UpsertPeer(peer)
	}
	a.reg.Self = self
	a.reg.Dialogs = []*model.Dialog{model.NewDialog(group)}
	a.reg.DialogsSig.Set(a.reg.Dialogs)
	a.OnReady(self)
	a.selected.Set(string(group.Key))
	now := time.Now()
	service := func(id int, from *model.Peer, action model.ServiceAction) *model.Message {
		m := model.NewMessage()
		m.ID = id
		m.Peer = group.Key
		m.From = from.Key
		m.Date = now.Add(time.Duration(id) * time.Minute)
		m.Service = true
		m.ServiceAction = action
		return m
	}
	messages := []*model.Message{
		service(1, alice, model.ServiceAction{Kind: model.ServiceActionChatCreate, Title: "Design"}),
		service(2, alice, model.ServiceAction{Kind: model.ServiceActionChatAddUser, Users: []model.PeerKey{alice.Key}}),
		service(3, alice, model.ServiceAction{Kind: model.ServiceActionChatAddUser, Users: []model.PeerKey{bob.Key}}),
		service(4, bob, model.ServiceAction{Kind: model.ServiceActionChatDeleteUser, Users: []model.PeerKey{bob.Key}}),
		service(5, alice, model.ServiceAction{Kind: model.ServiceActionChatJoinedViaCommunity, Target: community.Key}),
	}
	a.OnHistory(group.Key, 0, messages, true, false)
	tt := ui.NewTester(a.View, 800, 600)
	tt.Frame()
	saveImage(t, dir, "service-messages.png", tt)
}

func TestCaptureScrollingAvatars(t *testing.T) {
	dir := os.Getenv("GRAEM_SHOT_DIR")
	if dir == "" {
		t.Skip("set GRAEM_SHOT_DIR to capture screens")
	}
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true, Sig: ui.NewSignal(0)}
	alice := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Alice", Sig: ui.NewSignal(0)}
	bob := &model.Peer{Key: model.UserKey(8), Kind: model.PeerUser, ID: 8, Title: "Bob", Sig: ui.NewSignal(0)}
	group := &model.Peer{Key: model.ChatKey(100), Kind: model.PeerChat, ID: 100, Title: "Design", IsGroup: true, Sig: ui.NewSignal(0)}
	svc := &fakeService{ready: true, self: self}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(alice)
	a.reg.UpsertPeer(bob)
	a.reg.UpsertPeer(group)
	a.reg.Self = self
	a.reg.Dialogs = []*model.Dialog{model.NewDialog(group)}
	a.reg.DialogsSig.Set(a.reg.Dialogs)
	a.OnReady(self)
	a.selected.Set(string(group.Key))
	now := time.Now()
	messages := make([]*model.Message, 0, 80)
	for i := 1; i <= 80; i++ {
		m := model.NewMessage()
		m.ID = i
		m.Peer = group.Key
		m.From = alice.Key
		if i > 40 {
			m.From = bob.Key
		}
		m.Date = now.Add(time.Duration(i) * time.Minute)
		m.Text = fmt.Sprintf("Message %d", i)
		messages = append(messages, m)
	}
	a.OnHistory(group.Key, 0, messages, true, false)
	h := a.reg.Histories[group.Key]
	indexOf := func(id int) int {
		for i, row := range h.Rows {
			if row.Msg != nil && row.Msg.ID == id {
				return i
			}
		}
		return 0
	}
	tt := ui.NewTester(a.View, 800, 600)
	a.msgList.ScrollTo(indexOf(60), s.Center)
	tt.Advance(400 * time.Millisecond)
	saveImage(t, dir, "avatars-scroll.png", tt)
	a.msgList.ScrollToEnd()
	tt.Advance(400 * time.Millisecond)
	saveImage(t, dir, "avatars-scroll-end.png", tt)
}

func TestCaptureInlineCustomEmoji(t *testing.T) {
	dir := os.Getenv("GRAEM_SHOT_DIR")
	if dir == "" {
		t.Skip("set GRAEM_SHOT_DIR to capture screens")
	}
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true, Sig: ui.NewSignal(0)}
	alice := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Alice", Sig: ui.NewSignal(0)}
	var pngData bytes.Buffer
	img := image.NewRGBA(image.Rect(0, 0, 32, 32))
	for y := 0; y < 32; y++ {
		for x := 0; x < 32; x++ {
			img.Set(x, y, color.RGBA{R: 242, G: 92, B: 140, A: 255})
		}
	}
	if err := png.Encode(&pngData, img); err != nil {
		t.Fatal(err)
	}
	svc := &fakeService{ready: true, self: self, download: pngData.Bytes(), emojiDocs: []model.Sticker{{
		DocumentID: 88, MimeType: "image/png", Emoji: "😺",
		Location: model.MediaLocation{Kind: model.LocationDocument, PhotoID: 88},
	}}}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(alice)
	a.reg.Self = self
	a.reg.Dialogs = []*model.Dialog{model.NewDialog(alice)}
	a.reg.DialogsSig.Set(a.reg.Dialogs)
	a.OnReady(self)
	a.selected.Set(string(alice.Key))
	msg := model.NewMessage()
	msg.ID = 1
	msg.Peer = alice.Key
	msg.From = alice.Key
	msg.Date = time.Now()
	msg.Text = "Hello 😺 inline!"
	msg.Entities = []model.Entity{{Kind: model.EntityCustomEmoji, Offset: 6, Length: 2, UserID: 88}}
	a.OnHistory(alice.Key, 0, []*model.Message{msg}, true, false)
	tt := ui.NewTester(a.View, 800, 600)
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		tt.Frame()
		if len(a.customEmoji) > 0 {
			tt.Advance(100 * time.Millisecond)
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	saveImage(t, dir, "inline-emoji.png", tt)
}

func TestCaptureSpoiler(t *testing.T) {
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
	svc := &fakeService{ready: true, self: self, download: gradientPNG(t, 640, 480)}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(alice)
	a.reg.Self = self
	a.reg.Dialogs = []*model.Dialog{model.NewDialog(alice)}
	a.reg.DialogsSig.Set(a.reg.Dialogs)
	a.OnReady(self)
	a.selected.Set(string(alice.Key))
	a.narrowChat.Set(true)
	revealed := model.NewMessage()
	revealed.ID = 1
	revealed.Peer = alice.Key
	revealed.From = alice.Key
	revealed.Date = time.Now().Add(-time.Minute)
	revealed.Media = model.Media{
		Kind: model.MediaPhoto, Width: 640, Height: 480, Spoiler: true,
		Location: model.MediaLocation{Kind: model.LocationPhoto, PhotoID: 1, AccessHash: 1},
	}
	revealed.MediaRevealed = true
	hidden := model.NewMessage()
	hidden.ID = 2
	hidden.Peer = alice.Key
	hidden.From = alice.Key
	hidden.Date = time.Now()
	hidden.Text = "Spoiler inside"
	hidden.Media = model.Media{
		Kind: model.MediaPhoto, Width: 640, Height: 480, Spoiler: true,
		Location: model.MediaLocation{Kind: model.LocationPhoto, PhotoID: 2, AccessHash: 1},
	}
	a.OnHistory(alice.Key, 0, []*model.Message{revealed, hidden}, true, false)
	tt := ui.NewTester(a.View, 1000, 700)
	for i := 0; i < 50; i++ {
		tt.Frame()
		if a.media.Get(revealed.Media.Location, 900).Peek() != nil {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	tt.Frame()
	saveImage(t, dir, "spoiler.png", tt)
}
