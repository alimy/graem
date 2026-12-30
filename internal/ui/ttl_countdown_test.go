package appui

import (
	"testing"
	"time"

	"github.com/alimy/graem/internal/model"
)

func TestTTLCountdownLabel(t *testing.T) {
	now := time.Now()
	m := model.NewMessage()
	m.Date = now.Add(-10 * time.Second)
	m.TTLPeriod = 60
	if got := ttlCountdownLabel(m, now); got != "0:50" {
		t.Fatalf("countdown = %q", got)
	}
	m.Date = now.Add(-61 * time.Second)
	if got := ttlCountdownLabel(m, now); got != "0:00" {
		t.Fatalf("expired countdown = %q", got)
	}
}
