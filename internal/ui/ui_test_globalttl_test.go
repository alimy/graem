package appui

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/config"
)

func TestGlobalHistoryTTLSetting(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	svc := &fakeService{ready: true, globalTTL: 86400}
	a := newTestApp(&cfg, svc, Hooks{})
	tt := ui.NewTester(a.View, 900, 640)
	tt.Frame()
	a.loadGlobalTTL()
	for i := 0; i < 200 && (!a.globalTTLLoaded || a.globalTTL.Peek() != 86400); i++ {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
	}
	if !a.globalTTLLoaded || a.globalTTL.Peek() != 86400 || a.globalTTLLabel() != "1 day" {
		t.Fatalf("global ttl = loaded=%v value=%d label=%q", a.globalTTLLoaded, a.globalTTL.Peek(), a.globalTTLLabel())
	}
	a.setGlobalTTL(3600)
	for i := 0; i < 200 && svc.globalTTL != 3600; i++ {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
	}
	for i := 0; i < 200 && a.globalTTL.Peek() != 3600; i++ {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
	}
	if svc.globalTTL != 3600 || a.globalTTL.Peek() != 3600 || a.globalTTLLabel() != "1 hour" {
		t.Fatalf("set global ttl = %d/%d label=%q", svc.globalTTL, a.globalTTL.Peek(), a.globalTTLLabel())
	}
}
