package media

import (
	"bytes"
	"context"
	"crypto/sha1"
	"encoding/hex"
	"errors"
	"fmt"
	"image"
	"os"
	"path/filepath"
	"sync"
	"time"

	_ "golang.org/x/image/webp"

	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/model"
)

type Fetcher interface {
	Download(ctx context.Context, loc model.MediaLocation) ([]byte, error)
}

type Store struct {
	dir     string
	fetcher Fetcher
	post    func(func())

	mu      sync.Mutex
	signals map[string]*ui.Signal[*ui.Bitmap]
	errors  map[string]*ui.Signal[string]
	loading map[string]bool
	used    map[string]uint64
	sizes   map[string]int64
	bytes   int64
	clock   uint64
}

func New(dir string, fetcher Fetcher, post func(func())) *Store {
	s := &Store{
		dir:     dir,
		fetcher: fetcher,
		post:    post,
		signals: map[string]*ui.Signal[*ui.Bitmap]{},
		errors:  map[string]*ui.Signal[string]{},
		loading: map[string]bool{},
		used:    map[string]uint64{},
		sizes:   map[string]int64{},
	}
	_ = os.MkdirAll(dir, 0o700)
	go s.cleanup()
	return s
}

func (s *Store) Get(loc model.MediaLocation, maxSide int) *ui.Signal[*ui.Bitmap] {
	return s.get(loc, maxSide, true)
}

func (s *Store) GetLazy(loc model.MediaLocation, maxSide int) *ui.Signal[*ui.Bitmap] {
	return s.get(loc, maxSide, false)
}

func (s *Store) get(loc model.MediaLocation, maxSide int, auto bool) *ui.Signal[*ui.Bitmap] {
	if loc.Kind == model.LocationNone {
		return ui.NewSignalFunc[*ui.Bitmap](nil, nil)
	}
	key := cacheKey(loc, maxSide)
	s.mu.Lock()
	if sig, ok := s.signals[key]; ok {
		s.clock++
		s.used[key] = s.clock
		s.mu.Unlock()
		return sig
	}
	sig := ui.NewSignalFunc[*ui.Bitmap](nil, nil)
	s.signals[key] = sig
	s.ensureErrorLocked(key)
	s.used[key] = s.clock
	loading := s.loading[key]
	s.loading[key] = true
	s.mu.Unlock()

	if loading {
		return sig
	}
	go s.load(key, loc, maxSide, sig, auto)
	return sig
}

func (s *Store) ensureErrorLocked(key string) *ui.Signal[string] {
	if s.errors == nil {
		s.errors = map[string]*ui.Signal[string]{}
	}
	if sig, ok := s.errors[key]; ok {
		return sig
	}
	sig := ui.NewSignal("")
	s.errors[key] = sig
	return sig
}

func (s *Store) LoadError(loc model.MediaLocation, maxSide int) *ui.Signal[string] {
	if loc.Kind == model.LocationNone {
		return ui.NewSignal("")
	}
	key := cacheKey(loc, maxSide)
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.ensureErrorLocked(key)
}

func (s *Store) Request(loc model.MediaLocation, maxSide int) {
	if s == nil || loc.Kind == model.LocationNone {
		return
	}
	key := cacheKey(loc, maxSide)
	s.mu.Lock()
	sig, ok := s.signals[key]
	if !ok {
		sig = ui.NewSignalFunc[*ui.Bitmap](nil, nil)
		s.signals[key] = sig
		s.used[key] = s.clock
	}
	errSig := s.ensureErrorLocked(key)
	if s.loading[key] || sig.Peek() != nil {
		s.mu.Unlock()
		return
	}
	s.loading[key] = true
	s.mu.Unlock()
	if errSig.Peek() != "" {
		s.post(func() { errSig.Set("") })
	}
	go s.load(key, loc, maxSide, sig, true)
}

func (s *Store) load(key string, loc model.MediaLocation, maxSide int, sig *ui.Signal[*ui.Bitmap], auto bool) {
	fail := func(message string) {
		s.mu.Lock()
		errSig := s.ensureErrorLocked(key)
		s.mu.Unlock()
		s.post(func() { errSig.Set(message) })
		s.finishLoading(key)
	}
	path := filepath.Join(s.dir, key)
	data, err := os.ReadFile(path)
	if err != nil {
		if !auto {
			s.finishLoading(key)
			return
		}
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		defer cancel()
		data, err = s.fetcher.Download(ctx, loc)
		if err != nil {
			fail("download failed")
			return
		}
		tmp := path + ".tmp"
		if err := os.WriteFile(tmp, data, 0o600); err == nil {
			_ = os.Rename(tmp, path)
		}
	}
	if !mediaDecodable(data) {
		fail("unsupported media")
		return
	}
	bitmap, err := ui.DecodeBitmapScaled(data, maxSide)
	if err != nil {
		fail("decode failed")
		return
	}
	w, h := bitmap.Size()
	s.mu.Lock()
	s.sizes[key] = int64(w * h * 4)
	s.bytes += int64(w * h * 4)
	errSig := s.ensureErrorLocked(key)
	s.mu.Unlock()
	s.post(func() {
		errSig.Set("")
		sig.Set(bitmap)
		s.evict()
	})
	s.finishLoading(key)
}

func (s *Store) finishLoading(key string) {
	s.mu.Lock()
	s.loading[key] = false
	s.mu.Unlock()
}

func (s *Store) evict() {
	s.mu.Lock()
	defer s.mu.Unlock()
	const limit = 160
	const maxBytes = int64(128 << 20)
	for len(s.signals) > limit || s.bytes > maxBytes {
		var oldestKey string
		var oldest uint64 = ^uint64(0)
		for key, used := range s.used {
			if used < oldest {
				oldest, oldestKey = used, key
			}
		}
		if oldestKey == "" {
			return
		}
		delete(s.signals, oldestKey)
		delete(s.errors, oldestKey)
		delete(s.used, oldestKey)
		s.bytes -= s.sizes[oldestKey]
		delete(s.sizes, oldestKey)
	}
}

func (s *Store) cleanup() {
	cutoff := time.Now().AddDate(0, 0, -30)
	var total int64
	var files []string
	_ = filepath.WalkDir(s.dir, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return nil
		}
		total += info.Size()
		files = append(files, path)
		if info.ModTime().Before(cutoff) {
			_ = os.Remove(path)
		}
		return nil
	})
	const maxCache = int64(1 << 30)
	if total <= maxCache {
		return
	}
	for _, path := range files {
		if total <= maxCache/2 {
			break
		}
		if info, err := os.Stat(path); err == nil {
			if os.Remove(path) == nil {
				total -= info.Size()
			}
		}
	}
}

const (
	maxMediaBytes  = 64 << 20
	maxMediaPixels = 80_000_000
)

func mediaDecodable(data []byte) bool {
	if len(data) == 0 || len(data) > maxMediaBytes {
		return false
	}
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return true
	}
	if cfg.Width <= 0 || cfg.Height <= 0 {
		return false
	}
	return int64(cfg.Width)*int64(cfg.Height) <= maxMediaPixels
}

func cacheKey(loc model.MediaLocation, maxSide int) string {
	ref := sha1.Sum(loc.FileReference)
	h := sha1.Sum([]byte(fmt.Sprintf("%d|%s|%d|%d|%s|%d|%d|%x",
		loc.Kind, loc.Peer, loc.PhotoID, loc.AccessHash, loc.ThumbSize, maxSide, len(loc.FileReference), ref)))
	return hex.EncodeToString(h[:])
}

func (s *Store) Stats() (files int, bytes int64, err error) {
	if s == nil {
		return 0, 0, nil
	}
	err = filepath.WalkDir(s.dir, func(_ string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			return nil
		}
		info, infoErr := entry.Info()
		if infoErr != nil {
			return nil
		}
		files++
		bytes += info.Size()
		return nil
	})
	if errors.Is(err, os.ErrNotExist) {
		return 0, 0, nil
	}
	return files, bytes, err
}

func (s *Store) Clear() error {
	if s == nil {
		return nil
	}
	entries, err := os.ReadDir(s.dir)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}
	for _, entry := range entries {
		if err := os.RemoveAll(filepath.Join(s.dir, entry.Name())); err != nil {
			return err
		}
	}
	s.mu.Lock()
	s.bytes = 0
	s.sizes = map[string]int64{}
	s.used = map[string]uint64{}
	s.mu.Unlock()
	return nil
}

func (s *Store) Bytes(ctx context.Context, loc model.MediaLocation) ([]byte, error) {
	if s == nil || loc.Kind == model.LocationNone {
		return nil, fmt.Errorf("media: no location")
	}
	key := "raw-" + cacheKey(loc, 0)
	path := filepath.Join(s.dir, key)
	if data, err := os.ReadFile(path); err == nil {
		return data, nil
	}
	data, err := s.fetcher.Download(ctx, loc)
	if err != nil {
		return nil, err
	}
	if len(data) == 0 {
		return nil, fmt.Errorf("media: downloaded no bytes")
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err == nil {
		if err := os.Rename(tmp, path); err != nil {
			_ = os.Remove(tmp)
		}
	}
	return data, nil
}
