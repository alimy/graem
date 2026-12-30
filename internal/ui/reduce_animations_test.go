package appui

import (
	"testing"

	"github.com/alimy/graem/internal/config"
)

func TestReduceAnimationsSetting(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	saved := 0
	a := newTestApp(&cfg, &fakeService{ready: true}, Hooks{SaveConfig: func() error { saved++; return nil }})
	a.setReduceAnimations(true)
	if !cfg.ReduceAnimations || !a.reduceAnimations.Peek() || saved == 0 {
		t.Fatalf("reduce animations = cfg=%v sig=%v saved=%d", cfg.ReduceAnimations, a.reduceAnimations.Peek(), saved)
	}
	a.setReduceAnimations(false)
	if cfg.ReduceAnimations || a.reduceAnimations.Peek() || saved != 2 {
		t.Fatalf("reduce animations off = cfg=%v sig=%v saved=%d", cfg.ReduceAnimations, a.reduceAnimations.Peek(), saved)
	}
}
