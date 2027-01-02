package appui

import (
	"testing"

	"github.com/alimy/graem/internal/config"
)

func TestSetCallRingtoneFile(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	saved := 0
	a := newTestApp(&cfg, &fakeService{ready: true}, Hooks{SaveConfig: func() error {
		saved++
		return nil
	}})
	a.setCallRingtoneFile("/tmp/ring.wav")
	if cfg.CallRingtoneFile != "/tmp/ring.wav" || a.callRingtoneFile.Peek() != "/tmp/ring.wav" || saved != 1 {
		t.Fatalf("ringtone file = cfg %q signal %q saved %d", cfg.CallRingtoneFile, a.callRingtoneFile.Peek(), saved)
	}
	a.setCallRingtoneFile("")
	if cfg.CallRingtoneFile != "" || a.callRingtoneFile.Peek() != "" {
		t.Fatalf("cleared ringtone file = cfg %q signal %q", cfg.CallRingtoneFile, a.callRingtoneFile.Peek())
	}
}
