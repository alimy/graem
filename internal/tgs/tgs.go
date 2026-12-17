package tgs

import (
	"bytes"
	"compress/gzip"
	"context"
	"errors"
	"io"
	"sync"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/third_party/tlottie"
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

type VideoAnimation struct {
	renderer *tlottie.Renderer
	width    int
	height   int
	fps      float32
	total    int
	mu       sync.Mutex
	closed   bool
}

func LoadVideo(ctx context.Context, data []byte, maxSide int) (*VideoAnimation, error) {
	if maxSide <= 0 {
		maxSide = DefaultSize
	}
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
	}
	renderer, err := tlottie.New(data)
	if err != nil {
		return nil, err
	}
	width, height := fitSize(renderer.Width(), renderer.Height(), maxSide)
	if width <= 0 || height <= 0 {
		_ = renderer.Close()
		return nil, errors.New("tgs: composition has no size")
	}
	fps := renderer.FrameRate()
	if fps <= 0 {
		fps = 30
	}
	total := renderer.FrameCount()
	if total <= 0 {
		total = 1
	}
	return &VideoAnimation{
		renderer: renderer, width: width, height: height, fps: fps, total: total,
	}, nil
}

func fitSize(width, height, maxSide int) (int, int) {
	if width <= 0 || height <= 0 {
		return 0, 0
	}
	if width > height {
		height = max(1, height*maxSide/width)
		width = maxSide
	} else {
		width = max(1, width*maxSide/height)
		height = maxSide
	}
	return width, height
}

func (a *VideoAnimation) Width() int  { return a.width }
func (a *VideoAnimation) Height() int { return a.height }

func (a *VideoAnimation) Frame(frame float32) (ui.VideoFrame, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.closed || a.renderer == nil {
		return ui.VideoFrame{}, errors.New("tgs: animation is closed")
	}
	img, err := a.renderer.Render(frame, a.width, a.height)
	if err != nil {
		return ui.VideoFrame{}, err
	}
	duration := time.Duration(float64(time.Second) / float64(a.fps))
	return ui.VideoFrame{Image: img, Duration: duration}, nil
}

func (a *VideoAnimation) Close() error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.closed || a.renderer == nil {
		return nil
	}
	a.closed = true
	err := a.renderer.Close()
	a.renderer = nil
	return err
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
