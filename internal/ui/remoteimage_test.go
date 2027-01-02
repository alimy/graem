package appui

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/alimy/graem/internal/config"
	"github.com/egoist/mygo/ui"
)

func TestRemoteImageLoadsAndCaches(t *testing.T) {
	data := gradientPNG(t, 64, 64)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/png")
		_, _ = w.Write(data)
	}))
	defer server.Close()
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	a := newTestApp(&cfg, &fakeService{ready: true}, Hooks{})
	tt := ui.NewTester(a.View, 400, 300)
	tt.Frame()
	sig := a.remoteImage(server.URL + "/thumb.png")
	waitFor(t, func() bool {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
		return sig.Peek() != nil
	})
	if got := a.remoteImage(server.URL + "/thumb.png"); got != sig {
		t.Fatal("remote image was not cached")
	}
}
