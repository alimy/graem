package maps

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/png"
	"sync"
	"testing"
)

func tilePNG(t *testing.T, c color.RGBA) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, TileSize, TileSize))
	for y := 0; y < TileSize; y++ {
		for x := 0; x < TileSize; x++ {
			img.Set(x, y, c)
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestPreview(t *testing.T) {
	data := tilePNG(t, color.RGBA{R: 20, G: 120, B: 200, A: 255})
	var mu sync.Mutex
	calls := 0
	previewer := NewWithFetcher(t.TempDir(), func(context.Context, int, int, int) ([]byte, error) {
		mu.Lock()
		calls++
		mu.Unlock()
		return data, nil
	})
	img, err := previewer.Preview(context.Background(), 41.90278, 12.49639, 320, 120)
	if err != nil {
		t.Fatal(err)
	}
	if b := img.Bounds(); b.Dx() != 320 || b.Dy() != 120 {
		t.Fatalf("preview bounds = %v", b)
	}
	mu.Lock()
	first := calls
	mu.Unlock()
	if first == 0 {
		t.Fatal("no tiles fetched")
	}
	if _, err := previewer.Preview(context.Background(), 41.90278, 12.49639, 320, 120); err != nil {
		t.Fatal(err)
	}
	mu.Lock()
	if calls != first {
		t.Fatalf("cached preview fetched tiles again: %d -> %d", first, calls)
	}
	mu.Unlock()

	other := NewWithFetcher(previewer.dir, func(context.Context, int, int, int) ([]byte, error) {
		t.Fatal("disk cache missed")
		return nil, nil
	})
	if _, err := other.Preview(context.Background(), 41.90278, 12.49639, 320, 120); err != nil {
		t.Fatal(err)
	}
	if _, err := previewer.Preview(context.Background(), 200, 12, 320, 120); err == nil {
		t.Fatal("invalid coordinates accepted")
	}
}
