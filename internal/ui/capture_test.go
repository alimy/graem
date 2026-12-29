package appui

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/alimy/graem/internal/config"
	"github.com/alimy/graem/internal/maps"
	"github.com/alimy/graem/internal/model"
	graemtg "github.com/alimy/graem/internal/tg"
	"github.com/egoist/mygo/ui"
	"github.com/gotd/td/telegram/auth/qrlogin"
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
