package appui

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/config"
)

func TestCallsSettingsPage(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	saved := 0
	a := newTestApp(&cfg, &fakeService{ready: true}, Hooks{SaveConfig: func() error { saved++; return nil }})
	a.screen.Set(ScreenMain)
	a.ready.Set(true)
	a.OpenSettings()
	a.settingsPage.Set("calls")
	tt := ui.NewTester(a.View, 1000, 720)
	tt.Frame()
	for _, text := range []string{"Calls", "Call volume", "Play ringtone", "Noise suppression", "Output device", "Input device", "Camera"} {
		if !tt.HasText(text) {
			t.Fatalf("calls settings missing %q: %v", text, tt.Texts())
		}
	}
	a.setCallVolume(0.5)
	a.callRingtone.Set(false)
	a.callNoiseSuppression.Set(false)
	tt.Frame()
	if cfg.CallVolume != 0.5 || a.callVolume.Peek() != 0.5 || cfg.CallRingtone || cfg.CallNoiseSuppression || saved < 3 {
		t.Fatalf("call config = %+v saved=%d", cfg, saved)
	}
}
