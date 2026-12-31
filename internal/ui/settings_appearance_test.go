package appui

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/config"
)

func TestSettingsAppearanceAndAccent(t *testing.T) {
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
	for _, text := range []string{"Appearance", "Light and dark", "Theme color", "Lime", "Interface scale", "Chat background"} {
		if !tt.HasText(text) {
			t.Fatalf("appearance page missing %q: %v", text, tt.Texts())
		}
	}
	a.setThemeAccent("#4B3BF5")
	if cfg.Accent != "#4B3BF5" || cfg.CloudAccent != 0 || a.accent.Peek() != "#4B3BF5" || saved == 0 {
		t.Fatalf("accent = cfg=%q cloud=%d sig=%q saved=%d", cfg.Accent, cfg.CloudAccent, a.accent.Peek(), saved)
	}
	tt.Frame()
	if !tt.HasText("Indigo") {
		t.Fatalf("accent label not updated: %v", tt.Texts())
	}
	a.setTheme("dark")
	if cfg.Theme != "dark" || a.themeMode.Peek() != "dark" {
		t.Fatalf("theme = %q %q", cfg.Theme, a.themeMode.Peek())
	}
}

func TestCustomAccentColor(t *testing.T) {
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
	if !tt.HasText("Custom color") {
		t.Fatalf("custom color row missing: %v", tt.Texts())
	}
	a.accentCustomInput.Set("336699")
	a.applyCustomAccent()
	tt.Frame()
	if cfg.Accent != "#336699" || a.accent.Peek() != "#336699" || saved == 0 || a.accentCustomErr.Peek() != "" {
		t.Fatalf("custom accent = cfg %q accent %q saved %d err %q", cfg.Accent, a.accent.Peek(), saved, a.accentCustomErr.Peek())
	}
	a.accentCustomInput.Set("xyz")
	a.applyCustomAccent()
	tt.Frame()
	if a.accentCustomErr.Peek() != "Enter a valid #RRGGBB color." || cfg.Accent != "#336699" {
		t.Fatalf("invalid accent = err %q cfg %q", a.accentCustomErr.Peek(), cfg.Accent)
	}
}
