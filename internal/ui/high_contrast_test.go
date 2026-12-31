package appui

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/config"
	"github.com/alimy/graem/internal/theme"
)

func TestHighContrastSetting(t *testing.T) {
	theme.SetHighContrast(false)
	defer theme.SetHighContrast(false)
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	saved := 0
	a := newTestApp(&cfg, &fakeService{ready: true}, Hooks{SaveConfig: func() error { saved++; return nil }})
	a.screen.Set(ScreenMain)
	a.ready.Set(true)
	a.OpenSettings()
	a.settingsPage.Set("look")
	tt := ui.NewTester(a.View, 1000, 760)
	tt.Frame()
	if !tt.HasText("High contrast") {
		t.Fatalf("appearance page missing high contrast: %v", tt.Texts())
	}
	a.highContrast.Set(true)
	tt.Frame()
	if !cfg.HighContrast || !a.highContrast.Peek() || !theme.HighContrast() || saved == 0 {
		t.Fatalf("high contrast = cfg=%v sig=%v theme=%v saved=%d", cfg.HighContrast, a.highContrast.Peek(), theme.HighContrast(), saved)
	}
	a.setHighContrast(false)
	if cfg.HighContrast || a.highContrast.Peek() || theme.HighContrast() || saved == 0 {
		t.Fatalf("high contrast off = cfg=%v sig=%v theme=%v saved=%d", cfg.HighContrast, a.highContrast.Peek(), theme.HighContrast(), saved)
	}
}
