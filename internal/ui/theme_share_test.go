package appui

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/config"
)

func TestThemeShareParseAndApply(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	a := newTestApp(&cfg, &fakeService{ready: true}, Hooks{})
	a.screen.Set(ScreenMain)
	a.ready.Set(true)
	a.OpenSettings()
	a.settingsPage.Set("look")
	tt := ui.NewTester(a.View, 1000, 760)
	tt.Frame()
	if !tt.HasText("Theme sharing") || !tt.HasText("Export theme") || !tt.HasText("Import theme") {
		t.Fatalf("theme sharing rows missing: %v", tt.Texts())
	}
	share, err := parseThemeShare([]byte(`{
		"version": 1,
		"mode": "dark",
		"accent": "#336699",
		"chat_background": "blue",
		"ui_scale": 1.1,
		"message_font_scale": 1.15,
		"message_density": "compact",
		"reduce_animations": true,
		"high_contrast": true
	}`))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	a.applyThemeShare(share)
	tt.Frame()
	if cfg.Theme != "dark" || cfg.Accent != "#336699" || cfg.ChatBackground != "blue" ||
		cfg.UIScale != 1.1 || cfg.MessageFontScale != 1.15 || cfg.MessageDensity != "compact" ||
		!cfg.ReduceAnimations || !cfg.HighContrast {
		t.Fatalf("applied theme = %+v", cfg)
	}
	if _, err := parseThemeShare([]byte(`{"version":1,"mode":"neon"}`)); err == nil {
		t.Fatal("invalid mode accepted")
	}
	if _, err := parseThemeShare([]byte(`{"version":9}`)); err == nil {
		t.Fatal("invalid version accepted")
	}
}
