package appui

import (
	"testing"

	"github.com/alimy/graem/internal/config"
)

func TestSetNotificationSoundFile(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	saved := 0
	a := newTestApp(&cfg, &fakeService{ready: true}, Hooks{SaveConfig: func() error {
		saved++
		return nil
	}})
	a.setNotificationSoundFile("/tmp/custom.wav")
	if cfg.NotificationSoundFile != "/tmp/custom.wav" || a.notificationSoundFile.Peek() != "/tmp/custom.wav" || saved != 1 {
		t.Fatalf("sound file = cfg %q signal %q saved %d", cfg.NotificationSoundFile, a.notificationSoundFile.Peek(), saved)
	}
	a.setNotificationSoundFile("")
	if cfg.NotificationSoundFile != "" || a.notificationSoundFile.Peek() != "" {
		t.Fatalf("cleared sound file = cfg %q signal %q", cfg.NotificationSoundFile, a.notificationSoundFile.Peek())
	}
}
