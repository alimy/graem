package appui

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/config"
	"github.com/alimy/graem/internal/model"
)

func TestWebsitesSettingsPage(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	now := time.Now()
	svc := &fakeService{ready: true, websites: []model.WebAuthorization{
		{Hash: 11, Domain: "example.com", Browser: "Firefox", IP: "127.0.0.1", DateActive: now},
	}}
	a := newTestApp(&cfg, svc, Hooks{})
	a.screen.Set(ScreenMain)
	a.ready.Set(true)
	a.OpenSettings()
	a.settingsPage.Set("websites")
	tt := ui.NewTester(a.View, 1000, 700)
	tt.Frame()
	a.loadWebAuthorizations()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) && !a.websitesLoaded {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
	}
	if !a.websitesLoaded {
		t.Fatal("websites did not load")
	}
	tt.Frame()
	if !tt.HasText("example.com") || !tt.HasText("Firefox") {
		t.Fatalf("websites texts = %v", tt.Texts())
	}
	a.terminateWebAuthorization(a.websites.Peek()[0])
	deadline = time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) && len(a.websites.Peek()) > 0 {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
	}
	if svc.terminatedWebHash != 11 || len(a.websites.Peek()) > 0 {
		t.Fatalf("terminate = %d %d", svc.terminatedWebHash, len(a.websites.Peek()))
	}
	a.terminateAllWebAuthorizations()
	for time.Now().Before(deadline) && !svc.terminatedAllWebsites {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
	}
	if !svc.terminatedAllWebsites {
		t.Fatal("terminate all not called")
	}
}
