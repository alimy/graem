package tg

import "testing"

func TestParseStatsGraphJSON(t *testing.T) {
	points, err := parseStatsGraphJSON(`{"columns":[["x",1,2,3],["y",10,25,15]]}`)
	if err != nil || len(points) != 3 {
		t.Fatalf("points = %+v err=%v", points, err)
	}
	if points[0].X != 1 || points[1].Y != 25 || points[2].X != 3 || points[2].Y != 15 {
		t.Fatalf("parsed points = %+v", points)
	}
	if _, err := parseStatsGraphJSON(`{"columns":[["x",1],["y",2,3]]}`); err == nil {
		t.Fatal("mismatched columns accepted")
	}
	if _, err := parseStatsGraphJSON(`not json`); err == nil {
		t.Fatal("invalid json accepted")
	}
}
