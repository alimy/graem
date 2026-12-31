package appui

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/config"
)

func TestAdvancedSupportLinks(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	a := newTestApp(&cfg, &fakeService{ready: true}, Hooks{})
	a.screen.Set(ScreenMain)
	a.ready.Set(true)
	a.OpenSettings()
	a.settingsPage.Set("advanced")
	tt := ui.NewTester(a.View, 1000, 760)
	tt.Frame()
	for _, text := range []string{"Support", "Telegram FAQ", "Ask a question"} {
		if !tt.HasText(text) {
			t.Fatalf("advanced support missing %q: %v", text, tt.Texts())
		}
	}
}
