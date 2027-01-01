package appui

import (
	"testing"

	"github.com/alimy/graem/internal/config"
	"github.com/egoist/mygo/ui"
)

func TestVideoSpeedSettingAndControl(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	saved := 0
	a := newTestApp(&cfg, &fakeService{ready: true}, Hooks{SaveConfig: func() error {
		saved++
		return nil
	}})
	a.ready.Set(true)
	a.screen.Set(ScreenMain)
	a.videoOpen.Set(true)
	a.videoLoading.Set(false)
	tt := ui.NewTester(a.View, 800, 600)
	tt.Frame()
	if !tt.HasText("1x") {
		t.Fatalf("video speed control missing: %v", tt.Texts())
	}
	a.setVideoSpeed(1.5)
	tt.Frame()
	if a.videoSpeed.Peek() != 1.5 || cfg.VideoSpeed != 1.5 || saved != 1 {
		t.Fatalf("video speed = %v cfg=%v saves=%d", a.videoSpeed.Peek(), cfg.VideoSpeed, saved)
	}
	if !tt.HasText("1.5x") {
		t.Fatalf("video speed label did not update: %v", tt.Texts())
	}
	a.setVideoSpeed(9)
	tt.Frame()
	if a.videoSpeed.Peek() != 1 || cfg.VideoSpeed != 1 {
		t.Fatalf("invalid video speed = %v cfg=%v", a.videoSpeed.Peek(), cfg.VideoSpeed)
	}
}
