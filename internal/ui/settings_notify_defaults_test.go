package appui

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/config"
	"github.com/alimy/graem/internal/model"
)

func TestDefaultNotificationSettings(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	svc := &fakeService{ready: true, notifyDefaults: model.NotifyDefaults{
		Users:  model.NotifySettings{ShowPreviews: false, Sound: false, SoundSet: true},
		Groups: model.NotifySettings{ShowPreviews: true, Sound: true, SoundSet: true},
	}}
	a := newTestApp(&cfg, svc, Hooks{})
	a.screen.Set(ScreenMain)
	a.ready.Set(true)
	a.OpenSettings()
	a.settingsPage.Set("notifications")
	tt := ui.NewTester(a.View, 1000, 760)
	tt.Frame()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) && !a.defaultNotifyLoaded {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
	}
	tt.Frame()
	if !tt.HasText("Default notification settings") || !tt.HasText("Private chats") ||
		!tt.HasText("Groups") || !tt.HasText("Channels") {
		t.Fatalf("default notify section missing: %v", tt.Texts())
	}
	if err := tt.Click("Private chats"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !a.defaultNotifyOpen.Peek() || a.defaultNotifyKind != "users" || a.defaultNotifyPreviews.Peek() ||
		a.defaultNotifySound.Peek() || !tt.HasText("Message previews") {
		t.Fatalf("default notify dialog = open %v kind %q previews %v sound %v texts %v",
			a.defaultNotifyOpen.Peek(), a.defaultNotifyKind, a.defaultNotifyPreviews.Peek(), a.defaultNotifySound.Peek(), tt.Texts())
	}
	a.defaultNotifyPreviews.Set(true)
	tt.Frame()
	if len(svc.notifyDefaultsSaved) != 1 || svc.notifyDefaultsSaved[0].Kind != "users" ||
		!svc.notifyDefaultsSaved[0].Settings.ShowPreviews || !svc.notifyDefaultsSaved[0].Settings.SoundSet {
		t.Fatalf("saved defaults = %+v", svc.notifyDefaultsSaved)
	}
	a.closeDefaultNotifyDialog()
	a.setDefaultNotifyPreset("channels", len(notifyMutePresets)-1)
	if len(svc.notifyDefaultsSaved) != 2 || svc.notifyDefaultsSaved[1].Kind != "channels" ||
		!svc.notifyDefaultsSaved[1].Settings.MuteUntil.After(time.Now().Add(365*24*time.Hour)) {
		t.Fatalf("mute default = %+v", svc.notifyDefaultsSaved)
	}
}

func TestNotificationPreviewSetting(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	saved := 0
	svc := &fakeService{ready: true}
	a := newTestApp(&cfg, svc, Hooks{SaveConfig: func() error { saved++; return nil }})
	a.screen.Set(ScreenMain)
	a.ready.Set(true)
	a.OpenSettings()
	a.settingsPage.Set("notifications")
	tt := ui.NewTester(a.View, 1000, 760)
	tt.Frame()
	if !cfg.NotificationPreviews || !a.notificationPreviews.Peek() {
		t.Fatal("default previews should be on")
	}
	a.notificationPreviews.Set(false)
	tt.Frame()
	if cfg.NotificationPreviews || a.notificationPreviews.Peek() || saved == 0 {
		t.Fatalf("previews off = cfg %v sig %v saved %d", cfg.NotificationPreviews, a.notificationPreviews.Peek(), saved)
	}
}
