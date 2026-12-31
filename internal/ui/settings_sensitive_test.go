package appui

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/config"
	"github.com/alimy/graem/internal/model"
)

func TestSensitiveContentSetting(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	svc := &fakeService{ready: true, contentSettings: model.ContentSettings{
		SensitiveEnabled: false, SensitiveCanChange: true,
	}}
	a := newTestApp(&cfg, svc, Hooks{})
	a.screen.Set(ScreenMain)
	a.ready.Set(true)
	a.OpenSettings()
	a.settingsPage.Set("chat")
	tt := ui.NewTester(a.View, 1000, 760)
	tt.Frame()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) && !a.sensitiveLoaded {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
	}
	tt.Frame()
	if !tt.HasText("Sensitive content") || !tt.HasText("Show sensitive content") {
		t.Fatalf("sensitive section missing: %v", tt.Texts())
	}
	a.sensitiveContent.Set(true)
	tt.Frame()
	waitFor(t, func() bool {
		tt.Frame()
		return len(svc.contentSettingsSaved) == 1
	})
	if len(svc.contentSettingsSaved) != 1 || !svc.contentSettingsSaved[0] || !a.sensitiveCurrent {
		t.Fatalf("sensitive save = %+v current=%v", svc.contentSettingsSaved, a.sensitiveCurrent)
	}
}
