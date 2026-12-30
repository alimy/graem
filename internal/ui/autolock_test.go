package appui

import (
	"testing"
	"time"

	"github.com/alimy/graem/internal/config"
)

func TestAutoLockTimer(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	cfg.AutoLockSeconds = 60
	saved := 0
	a := newTestApp(&cfg, &fakeService{ready: true}, Hooks{SaveConfig: func() error { saved++; return nil }})
	a.passcodeEnabled.Set(true)
	now := time.Now()
	a.checkAutoLock(false, now)
	if a.locked.Peek() {
		t.Fatal("locked immediately")
	}
	a.checkAutoLock(false, now.Add(61*time.Second))
	if !a.locked.Peek() {
		t.Fatal("did not lock after timeout")
	}
	a.locked.Set(false)
	a.checkAutoLock(false, now.Add(120*time.Second))
	a.checkAutoLock(true, now.Add(130*time.Second))
	a.checkAutoLock(false, now.Add(140*time.Second))
	if a.locked.Peek() {
		t.Fatal("active window did not reset idle timer")
	}
	a.setAutoLock(300)
	if cfg.AutoLockSeconds != 300 || a.autoLock.Peek() != 300 || saved == 0 {
		t.Fatalf("auto lock = cfg=%d sig=%d saved=%d", cfg.AutoLockSeconds, a.autoLock.Peek(), saved)
	}
	if got := autoLockLabel(300); got != "5 minutes" {
		t.Fatalf("label = %q", got)
	}
}
