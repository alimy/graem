package maps

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"image/draw"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"
)

const (
	TileSize        = 256
	maxTileBytes    = 1 << 20
	defaultZoom     = 15
	userAgentString = "Graem/0.1.0 (+https://github.com/alimy/graem)"
)

type Fetcher func(ctx context.Context, z, x, y int) ([]byte, error)

type Previewer struct {
	dir   string
	fetch Fetcher

	mu    sync.Mutex
	tiles map[string]image.Image
}

func New(dir string) *Previewer {
	return NewWithFetcher(dir, fetchOpenStreetMap)
}

func NewWithFetcher(dir string, fetch Fetcher) *Previewer {
	if fetch == nil {
		fetch = fetchOpenStreetMap
	}
	return &Previewer{dir: dir, fetch: fetch, tiles: map[string]image.Image{}}
}

func (p *Previewer) Preview(ctx context.Context, lat, lon float64, width, height int) (*image.RGBA, error) {
	if p == nil {
		return nil, fmt.Errorf("maps: no previewer")
	}
	if width <= 0 || height <= 0 {
		return nil, fmt.Errorf("maps: invalid size")
	}
	if !validLatLon(lat, lon) {
		return nil, fmt.Errorf("maps: invalid coordinates")
	}
	centerX, centerY := project(lat, lon, defaultZoom)
	left := int(math.Floor(centerX - float64(width)/2))
	top := int(math.Floor(centerY - float64(height)/2))
	out := image.NewRGBA(image.Rect(0, 0, width, height))
	tiles := 1 << defaultZoom
	loaded := 0
	firstX := floorDiv(left, TileSize)
	lastX := floorDiv(left+width-1, TileSize)
	firstY := floorDiv(top, TileSize)
	lastY := floorDiv(top+height-1, TileSize)
	for ty := firstY; ty <= lastY; ty++ {
		if ty < 0 || ty >= tiles {
			continue
		}
		for tx := firstX; tx <= lastX; tx++ {
			wrapped := ((tx % tiles) + tiles) % tiles
			tile, err := p.tile(ctx, defaultZoom, wrapped, ty)
			if err != nil {
				continue
			}
			loaded++
			x0, x1 := max(left, tx*TileSize), min(left+width, (tx+1)*TileSize)
			y0, y1 := max(top, ty*TileSize), min(top+height, (ty+1)*TileSize)
			if x1 <= x0 || y1 <= y0 {
				continue
			}
			draw.Draw(out,
				image.Rect(x0-left, y0-top, x1-left, y1-top),
				tile,
				image.Pt(x0-tx*TileSize, y0-ty*TileSize),
				draw.Src)
		}
	}
	if loaded == 0 {
		return nil, fmt.Errorf("maps: no tiles available")
	}
	return out, nil
}

func (p *Previewer) tile(ctx context.Context, z, x, y int) (image.Image, error) {
	key := fmt.Sprintf("%d/%d/%d", z, x, y)
	p.mu.Lock()
	if tile, ok := p.tiles[key]; ok {
		p.mu.Unlock()
		return tile, nil
	}
	p.mu.Unlock()

	path := filepath.Join(p.dir, fmt.Sprintf("%d", z), fmt.Sprintf("%d", x), fmt.Sprintf("%d.png", y))
	if data, err := os.ReadFile(path); err == nil {
		if img, _, err := image.Decode(bytes.NewReader(data)); err == nil {
			p.remember(key, img)
			return img, nil
		}
	}
	ctx, cancel := context.WithTimeout(ctx, 12*time.Second)
	defer cancel()
	data, err := p.fetch(ctx, z, x, y)
	if err != nil {
		return nil, err
	}
	if len(data) == 0 {
		return nil, fmt.Errorf("maps: empty tile")
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err == nil {
		_ = os.Rename(tmp, path)
	}
	p.remember(key, img)
	return img, nil
}

func (p *Previewer) remember(key string, img image.Image) {
	p.mu.Lock()
	if len(p.tiles) >= 128 {
		p.tiles = map[string]image.Image{}
	}
	p.tiles[key] = img
	p.mu.Unlock()
}

func fetchOpenStreetMap(ctx context.Context, z, x, y int) ([]byte, error) {
	url := fmt.Sprintf("https://tile.openstreetmap.org/%d/%d/%d.png", z, x, y)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", userAgentString)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("maps: tile status %s", resp.Status)
	}
	return io.ReadAll(io.LimitReader(resp.Body, maxTileBytes))
}

func project(lat, lon float64, zoom int) (float64, float64) {
	n := math.Exp2(float64(zoom))
	x := (lon + 180) / 360 * n
	rad := lat * math.Pi / 180
	y := (1 - math.Log(math.Tan(rad)+1/math.Cos(rad))/math.Pi) / 2 * n
	return x * TileSize, y * TileSize
}

func validLatLon(lat, lon float64) bool {
	return !math.IsNaN(lat) && !math.IsNaN(lon) && lat >= -85.05112878 && lat <= 85.05112878 && lon >= -180 && lon <= 180
}

func floorDiv(a, b int) int {
	if a < 0 {
		return -((-a + b - 1) / b)
	}
	return a / b
}
