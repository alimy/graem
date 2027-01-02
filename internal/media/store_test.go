package media

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/alimy/graem/internal/model"
)

type fakeFetcher struct {
	mu    sync.Mutex
	calls int
	data  []byte
	err   error
}

func (f *fakeFetcher) Download(context.Context, model.MediaLocation) ([]byte, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls++
	return f.data, f.err
}

func pngBytes(t *testing.T) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 4, 4))
	for y := 0; y < 4; y++ {
		for x := 0; x < 4; x++ {
			img.Set(x, y, color.RGBA{R: 20, G: 120, B: 220, A: 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestStoreFetchesAndCaches(t *testing.T) {
	dir := t.TempDir()
	fetcher := &fakeFetcher{data: pngBytes(t)}
	done := make(chan struct{}, 1)
	store := New(dir, fetcher, func(fn func()) {
		fn()
		select {
		case done <- struct{}{}:
		default:
		}
	})
	loc := model.MediaLocation{Kind: model.LocationPhoto, PhotoID: 1, AccessHash: 2}
	sig := store.Get(loc, 32)
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("timed out waiting for bitmap")
	}
	if sig.Peek() == nil {
		t.Fatal("bitmap not set")
	}
	again := store.Get(loc, 32)
	if again != sig {
		t.Fatal("second Get made another signal")
	}
	fetcher.mu.Lock()
	calls := fetcher.calls
	fetcher.mu.Unlock()
	if calls != 1 {
		t.Fatalf("downloads = %d, want 1", calls)
	}
}

func TestStoreCachesRawBytes(t *testing.T) {
	dir := t.TempDir()
	fetcher := &fakeFetcher{data: []byte("sticker-bytes")}
	store := New(dir, fetcher, func(fn func()) { fn() })
	loc := model.MediaLocation{Kind: model.LocationDocument, PhotoID: 7, AccessHash: 8}
	ctx := context.Background()
	first, err := store.Bytes(ctx, loc)
	if err != nil || string(first) != "sticker-bytes" {
		t.Fatalf("first bytes = %q %v", first, err)
	}
	second, err := store.Bytes(ctx, loc)
	if err != nil || string(second) != "sticker-bytes" {
		t.Fatalf("second bytes = %q %v", second, err)
	}
	fetcher.mu.Lock()
	calls := fetcher.calls
	fetcher.mu.Unlock()
	if calls != 1 {
		t.Fatalf("downloads = %d, want 1", calls)
	}
}

func TestStoreLazyAndRequest(t *testing.T) {
	dir := t.TempDir()
	fetcher := &fakeFetcher{data: pngBytes(t)}
	done := make(chan struct{}, 1)
	store := New(dir, fetcher, func(fn func()) {
		fn()
		select {
		case done <- struct{}{}:
		default:
		}
	})
	loc := model.MediaLocation{Kind: model.LocationPhoto, PhotoID: 9, AccessHash: 3}
	sig := store.GetLazy(loc, 32)
	time.Sleep(50 * time.Millisecond)
	fetcher.mu.Lock()
	calls := fetcher.calls
	fetcher.mu.Unlock()
	if calls != 0 || sig.Peek() != nil {
		t.Fatalf("lazy load fetched %d times, bitmap %v", calls, sig.Peek())
	}
	store.Request(loc, 32)
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("timed out waiting for requested bitmap")
	}
	if sig.Peek() == nil {
		t.Fatal("requested bitmap is nil")
	}
}

func TestStoreDecodesWebP(t *testing.T) {
	data, err := base64.StdEncoding.DecodeString("UklGRiQAAABXRUJQVlA4IBgAAAAwAQCdASoBAAEAAwA0JaQAA3AA/vuUAAA=")
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan struct{}, 1)
	store := New(t.TempDir(), &fakeFetcher{data: data}, func(fn func()) {
		fn()
		select {
		case done <- struct{}{}:
		default:
		}
	})
	loc := model.MediaLocation{Kind: model.LocationDocument, PhotoID: 5, AccessHash: 6, ThumbSize: "m"}
	sig := store.Get(loc, 32)
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("timed out decoding webp")
	}
	if sig.Peek() == nil {
		t.Fatal("webp bitmap is nil")
	}
}

func TestMediaDecodable(t *testing.T) {
	if mediaDecodable(nil) {
		t.Fatal("nil image accepted")
	}
	if !mediaDecodable(pngBytes(t)) {
		t.Fatal("valid PNG rejected")
	}
	if mediaDecodable(bytes.Repeat([]byte{0}, maxMediaBytes+1)) {
		t.Fatal("oversized image accepted")
	}
}

func TestCacheKeyIncludesFileReference(t *testing.T) {
	a := model.MediaLocation{Kind: model.LocationDocument, PhotoID: 1, AccessHash: 2, FileReference: []byte{1, 2}}
	b := a
	b.FileReference = []byte{1, 3}
	if cacheKey(a, 320) == cacheKey(b, 320) {
		t.Fatal("file reference not part of the cache key")
	}
}

func TestStatsAndClear(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "one"), []byte("hello"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "two"), []byte("world!"), 0o600); err != nil {
		t.Fatal(err)
	}
	store := New(dir, nil, func(func()) {})
	files, bytes, err := store.Stats()
	if err != nil {
		t.Fatal(err)
	}
	if files != 2 || bytes != 11 {
		t.Fatalf("stats = %d files, %d bytes", files, bytes)
	}
	if err := store.Clear(); err != nil {
		t.Fatal(err)
	}
	files, bytes, err = store.Stats()
	if err != nil {
		t.Fatal(err)
	}
	if files != 0 || bytes != 0 {
		t.Fatalf("stats after clear = %d files, %d bytes", files, bytes)
	}
}

func TestStoreReportsLoadErrorAndRetries(t *testing.T) {
	fetcher := &fakeFetcher{err: errors.New("offline")}
	posted := make(chan struct{}, 8)
	store := New(t.TempDir(), fetcher, func(fn func()) {
		fn()
		select {
		case posted <- struct{}{}:
		default:
		}
	})
	loc := model.MediaLocation{Kind: model.LocationPhoto, PhotoID: 21, AccessHash: 22}
	sig := store.Get(loc, 32)
	errSig := store.LoadError(loc, 32)
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) && errSig.Peek() == "" {
		select {
		case <-posted:
		case <-time.After(10 * time.Millisecond):
		}
	}
	if errSig.Peek() == "" || sig.Peek() != nil {
		t.Fatalf("load error = %q bitmap=%v", errSig.Peek(), sig.Peek())
	}
	fetcher.mu.Lock()
	fetcher.err = nil
	fetcher.data = pngBytes(t)
	fetcher.mu.Unlock()
	store.Request(loc, 32)
	deadline = time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) && sig.Peek() == nil {
		select {
		case <-posted:
		case <-time.After(10 * time.Millisecond):
		}
	}
	if sig.Peek() == nil || errSig.Peek() != "" {
		t.Fatalf("retry bitmap=%v err=%q", sig.Peek(), errSig.Peek())
	}
}
