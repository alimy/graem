package tgs

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"sync"
	"time"

	native "github.com/egoist/mygo/plugins/lottie"
	"github.com/egoist/mygo/ui"
	thorvg "github.com/xo/lottie"
)

const DefaultSize = 192

func IsTGS(mime string) bool {
	return mime == "application/x-tgsticker"
}

func Decode(data []byte) ([]byte, error) {
	reader, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	defer reader.Close()
	return io.ReadAll(reader)
}

func LoadNative(data []byte) (*native.Animation, error) {
	return native.Load(data)
}

var (
	rendererOnce sync.Once
	renderer     *thorvg.Renderer
	rendererErr  error
	rendererMu   sync.Mutex
)

func Warm(ctx context.Context) error {
	rendererOnce.Do(func() {
		renderer, rendererErr = thorvg.New(ctx)
	})
	return rendererErr
}

func videoRenderer(ctx context.Context) (*thorvg.Renderer, error) {
	if err := Warm(ctx); err != nil {
		return nil, err
	}
	rendererMu.Lock()
	defer rendererMu.Unlock()
	if renderer == nil {
		return nil, errors.New("tgs: ThorVG renderer is not available")
	}
	return renderer, nil
}

type VideoAnimation struct {
	anim   *thorvg.Animation
	width  int
	height int
	fps    float32
	total  int
	mu     sync.Mutex
	closed bool
}

func LoadVideo(ctx context.Context, data []byte, maxSide int) (*VideoAnimation, error) {
	if maxSide <= 0 {
		maxSide = DefaultSize
	}
	width, height, err := compositionSize(data, maxSide)
	if err != nil {
		return nil, err
	}
	renderer, err := videoRenderer(ctx)
	if err != nil {
		return nil, err
	}
	anim, err := renderer.Load(ctx, data, thorvg.Options{Width: width, Height: height})
	if err != nil {
		return nil, err
	}
	fps := anim.FPS()
	total := int(anim.TotalFrames())
	return &VideoAnimation{
		anim: anim, width: width, height: height, fps: fps, total: total,
	}, nil
}

func compositionSize(data []byte, maxSide int) (int, int, error) {
	var meta struct {
		W  float64 `json:"w"`
		H  float64 `json:"h"`
		Fr float64 `json:"fr"`
	}
	if err := json.Unmarshal(data, &meta); err != nil {
		return 0, 0, fmt.Errorf("tgs: decode composition: %w", err)
	}
	if meta.W <= 0 || meta.H <= 0 {
		return 0, 0, errors.New("tgs: composition has no size")
	}
	width, height := meta.W, meta.H
	if width > height {
		height = height * float64(maxSide) / width
		width = float64(maxSide)
	} else {
		width = width * float64(maxSide) / height
		height = float64(maxSide)
	}
	return max(1, int(width+0.5)), max(1, int(height+0.5)), nil
}

func (a *VideoAnimation) Width() int  { return a.width }
func (a *VideoAnimation) Height() int { return a.height }

func (a *VideoAnimation) Frame(frame float32) (ui.VideoFrame, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.closed || a.anim == nil {
		return ui.VideoFrame{}, errors.New("tgs: animation is closed")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	img, err := a.anim.Frame(ctx, frame)
	if err != nil {
		return ui.VideoFrame{}, err
	}
	duration := 100 * time.Millisecond
	if a.fps > 0 {
		duration = time.Duration(float64(time.Second) / float64(a.fps))
	}
	return ui.VideoFrame{Image: img, Duration: duration}, nil
}

func (a *VideoAnimation) Close() error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.closed || a.anim == nil {
		return nil
	}
	a.closed = true
	return a.anim.Close(context.Background())
}

type Decoder struct {
	animation *VideoAnimation
	next      int
	mu        sync.Mutex
}

func NewDecoder(ctx context.Context, data []byte, maxSide int) (*Decoder, error) {
	animation, err := LoadVideo(ctx, data, maxSide)
	if err != nil {
		return nil, err
	}
	return &Decoder{animation: animation}, nil
}

func (d *Decoder) Next() (ui.VideoFrame, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.animation == nil || d.next >= d.animation.total {
		return ui.VideoFrame{}, io.EOF
	}
	frame, err := d.animation.Frame(float32(d.next))
	if err != nil {
		return ui.VideoFrame{}, err
	}
	d.next++
	return frame, nil
}

func (d *Decoder) Rewind() error {
	d.mu.Lock()
	d.next = 0
	d.mu.Unlock()
	return nil
}

func (d *Decoder) Close() error {
	d.mu.Lock()
	defer d.mu.Unlock()
	animation := d.animation
	d.animation = nil
	if animation != nil {
		return animation.Close()
	}
	return nil
}
