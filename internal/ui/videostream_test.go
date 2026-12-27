package appui

import (
	"bytes"
	"io"
	"net/http"
	"testing"

	"github.com/alimy/graem/internal/config"
	"github.com/alimy/graem/internal/model"
)

func TestVideoStreamServer(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	data := bytes.Repeat([]byte("0123456789abcdef"), 1024)
	svc := &fakeService{ready: true, download: data}
	a := newTestApp(&cfg, svc, Hooks{})
	stream, err := a.startVideoStream(model.MediaLocation{
		Kind: model.LocationDocument, PhotoID: 1, AccessHash: 2,
	}, int64(len(data)))
	if err != nil {
		t.Fatal(err)
	}
	defer stream.close()
	req, err := http.NewRequest(http.MethodGet, stream.url, nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Range", "bytes=8196-8205")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusPartialContent {
		t.Fatalf("status = %d", resp.StatusCode)
	}
	if svc.streamOffset != 8192 {
		t.Fatalf("stream offset = %d", svc.streamOffset)
	}
	if string(body) != string(data[8196:8206]) {
		t.Fatalf("range body = %q", body)
	}
	if got := resp.Header.Get("Content-Range"); got != "bytes 8196-8205/16384" {
		t.Fatalf("content range = %q", got)
	}
}

func TestVideoStreamServerFull(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	data := []byte("streamed-video")
	svc := &fakeService{ready: true, download: data}
	a := newTestApp(&cfg, svc, Hooks{})
	stream, err := a.startVideoStream(model.MediaLocation{
		Kind: model.LocationDocument, PhotoID: 1, AccessHash: 2,
	}, int64(len(data)))
	if err != nil {
		t.Fatal(err)
	}
	defer stream.close()
	resp, err := http.Get(stream.url)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK || string(body) != "streamed-video" {
		t.Fatalf("status=%d body=%q", resp.StatusCode, body)
	}
}

func TestParseHTTPRange(t *testing.T) {
	cases := []struct {
		header string
		start  int64
		end    int64
		ranged bool
		valid  bool
	}{
		{"", 0, 0, false, true},
		{"bytes=0-0", 0, 0, true, true},
		{"bytes=90-", 90, 99, true, true},
		{"bytes=-10", 90, 99, true, true},
		{"bytes=-1000", 0, 99, true, true},
		{"bytes=50-1000", 50, 99, true, true},
		{"bytes=100-", 0, 0, true, false},
		{"bytes=abc", 0, 0, true, false},
		{"bytes=0-1,3-4", 0, 0, true, false},
		{"items=0-1", 0, 0, true, false},
	}
	for _, tc := range cases {
		start, end, ranged, valid := parseHTTPRange(tc.header, 100)
		if start != tc.start || end != tc.end || ranged != tc.ranged || valid != tc.valid {
			t.Fatalf("%q = (%d,%d,%v,%v)", tc.header, start, end, ranged, valid)
		}
	}
}
