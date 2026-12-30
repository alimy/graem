package appui

import (
	"testing"
	"time"
)

func TestExportCustomRange(t *testing.T) {
	from, until, ok := exportCustomRange("2024-01-01", "2024-01-31")
	if !ok || from.Format("2006-01-02") != "2024-01-01" || until.Format("2006-01-02") != "2024-02-01" {
		t.Fatalf("range = %v %v %v", from, until, ok)
	}
	if _, _, ok := exportCustomRange("bad", ""); ok {
		t.Fatal("invalid date accepted")
	}
	if _, _, ok := exportCustomRange("2024-02-01", "2024-01-01"); ok {
		t.Fatal("reversed range accepted")
	}
	if from, until, ok := exportCustomRange("", ""); !ok || !from.IsZero() || !until.IsZero() {
		t.Fatalf("empty range = %v %v %v", from, until, ok)
	}
	_ = time.Now()
}
