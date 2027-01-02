package appui

import (
	"context"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
)

func (a *App) remoteImage(raw string) *ui.Signal[*ui.Bitmap] {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ui.NewSignalFunc[*ui.Bitmap](nil, nil)
	}
	if a.remoteImages == nil {
		a.remoteImages = map[string]*ui.Signal[*ui.Bitmap]{}
	}
	if sig, ok := a.remoteImages[raw]; ok {
		return sig
	}
	if len(a.remoteImages) > 200 {
		a.remoteImages = map[string]*ui.Signal[*ui.Bitmap]{}
	}
	sig := ui.NewSignalFunc[*ui.Bitmap](nil, nil)
	a.remoteImages[raw] = sig
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, raw, nil)
		if err != nil {
			return
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			return
		}
		defer resp.Body.Close()
		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			return
		}
		data, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
		if err != nil || len(data) == 0 {
			return
		}
		bitmap, err := ui.DecodeBitmapScaled(data, 192)
		if err != nil {
			return
		}
		a.postUI(func() { sig.Set(bitmap) })
	}()
	return sig
}
