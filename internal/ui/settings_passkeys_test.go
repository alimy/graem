package appui

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/config"
	"github.com/alimy/graem/internal/model"
)

func TestSettingsPasskeysPage(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	svc := &fakeService{ready: true, twoStepState: model.TwoStepState{
		Passkeys: []model.Passkey{{ID: "pk1", Name: "Laptop passkey", Date: time.Now()}},
	}}
	a := newTestApp(&cfg, svc, Hooks{})
	a.screen.Set(ScreenMain)
	a.ready.Set(true)
	a.OpenSettings()
	a.settingsPage.Set("passkeys")
	tt := ui.NewTester(a.View, 1000, 700)
	tt.Frame()
	a.loadTwoStepState()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) && a.twoStepLoading.Peek() {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
	}
	tt.Frame()
	if !tt.HasText("Laptop passkey") {
		t.Fatalf("passkeys texts = %v", tt.Texts())
	}
}
