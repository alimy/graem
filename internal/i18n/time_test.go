package i18n

import (
	"testing"
	"time"
)

func TestLocalizedDateLabels(t *testing.T) {
	defer SetLang(EN)
	now := time.Date(2026, 12, 15, 15, 4, 0, 0, time.Local)
	SetLang(EN)
	if got := DateLabel(now, now); got != "Today" {
		t.Fatalf("today en = %q", got)
	}
	if got := DateLabel(now.AddDate(0, 0, -1), now); got != "Yesterday" {
		t.Fatalf("yesterday en = %q", got)
	}
	jan := time.Date(now.Year(), 1, 2, 12, 0, 0, 0, time.Local)
	if got := DateLabel(jan, now); got != "2 January" {
		t.Fatalf("date en = %q", got)
	}
	if got := TimeLabel(now, now); got != "15:04" {
		t.Fatalf("time en = %q", got)
	}
	SetLang(ZH)
	if got := DateLabel(now, now); got != "今天" {
		t.Fatalf("today zh = %q", got)
	}
	if got := DateLabel(now.AddDate(0, 0, -1), now); got != "昨天" {
		t.Fatalf("yesterday zh = %q", got)
	}
	if got := DateLabel(jan, now); got != "1月2日" {
		t.Fatalf("date zh = %q", got)
	}
	if got := TimeLabel(now, now); got != "15:04" {
		t.Fatalf("time zh = %q", got)
	}
}
