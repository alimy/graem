package appui

import (
	"context"
	"fmt"
	"time"

	"github.com/egoist/mygo/ui"
)

const (
	mapPreviewWidth  = 320
	mapPreviewHeight = 120
	mapAttribution   = "© OpenStreetMap contributors"
)

func mapPreviewKey(lat, lon float64) string {
	return fmt.Sprintf("%.5f|%.5f|%d|%d", lat, lon, mapPreviewWidth, mapPreviewHeight)
}

func (a *App) mapPreview(lat, lon float64) *ui.Signal[*ui.Bitmap] {
	key := mapPreviewKey(lat, lon)
	if sig, ok := a.mapPreviews[key]; ok {
		return sig
	}
	sig := ui.NewSignalFunc[*ui.Bitmap](nil, nil)
	a.mapPreviews[key] = sig
	if a.mapPreviewer == nil {
		a.mapFailures[key] = true
		return sig
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		img, err := a.mapPreviewer.Preview(ctx, lat, lon, mapPreviewWidth, mapPreviewHeight)
		post := func(fn func()) {
			if a.ctx != nil {
				a.ctx.Post(fn)
				return
			}
			fn()
		}
		if err != nil {
			post(func() {
				a.mapFailures[key] = true
				a.mapRev.Update(func(v int) int { return v + 1 })
			})
			return
		}
		bitmap := ui.NewBitmap(img)
		post(func() {
			sig.Set(bitmap)
			a.mapRev.Update(func(v int) int { return v + 1 })
		})
	}()
	return sig
}

func (a *App) mapPreviewFailed(lat, lon float64) bool {
	return a.mapFailures[mapPreviewKey(lat, lon)]
}

func (a *App) openMapLocation(lat, lon float64) {
	if lat == 0 && lon == 0 {
		return
	}
	a.openExternalLink(fmt.Sprintf(
		"https://www.openstreetmap.org/?mlat=%.6f&mlon=%.6f#map=15/%.6f/%.6f",
		lat, lon, lat, lon))
}
