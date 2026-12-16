package tg

import (
	"testing"
	"time"

	"github.com/alimy/graem/internal/model"
)

func TestNormalizeSearchOptions(t *testing.T) {
	opts := normalizeSearchOptions(model.SearchOptions{Filter: "bogus", FolderID: -3})
	if opts.Filter != model.SearchFilterAll || opts.FolderID != -1 {
		t.Fatalf("normalized options = %+v", opts)
	}
	since := time.Unix(1700000000, 0)
	until := time.Unix(1800000000, 0)
	opts = normalizeSearchOptions(model.SearchOptions{Filter: model.SearchFilterPhotos, FolderID: 7, MinDate: since, MaxDate: until})
	if opts.Filter != model.SearchFilterPhotos || opts.FolderID != 7 {
		t.Fatalf("kept options = %+v", opts)
	}
	var minDate, maxDate int
	setSearchDates(&minDate, &maxDate, opts)
	if minDate != 1700000000 || maxDate != 1800000000 {
		t.Fatalf("dates = %d %d", minDate, maxDate)
	}
	minDate, maxDate = 0, 0
	setSearchDates(&minDate, &maxDate, model.SearchOptions{})
	if minDate != 0 || maxDate != 0 {
		t.Fatalf("empty dates = %d %d", minDate, maxDate)
	}
}
