package tlottie

import (
	_ "embed"
	"errors"
	"fmt"
	"image"
	"runtime"
	"sync"
	"unsafe"

	"github.com/egoist/mygo/ffi"
)

//go:embed mygo-plugin.json
var manifest []byte

var lib = ffi.New("tlottie", manifest)

var apiMu sync.Mutex

var fns struct {
	New            func(json unsafe.Pointer, size uintptr) unsafe.Pointer                                                                                                                  `ffi:"tlottie_new"`
	NewWithOptions func(json unsafe.Pointer, size uintptr, fitz uint32, layers unsafe.Pointer, layersLen uintptr, colors unsafe.Pointer, colorsLen uintptr, channel uint32) unsafe.Pointer `ffi:"tlottie_new_with_options"`
	Drop           func(renderer unsafe.Pointer)                                                                                                                                           `ffi:"tlottie_drop"`
	Width          func(renderer unsafe.Pointer) uint32                                                                                                                                    `ffi:"tlottie_width"`
	Height         func(renderer unsafe.Pointer) uint32                                                                                                                                    `ffi:"tlottie_height"`
	FrameRate      func(renderer unsafe.Pointer) float32                                                                                                                                   `ffi:"tlottie_frame_rate"`
	FrameCount     func(renderer unsafe.Pointer) uint32                                                                                                                                    `ffi:"tlottie_frame_count"`
	Render         func(renderer unsafe.Pointer, frame float32, width, height uint32, out unsafe.Pointer, outLen uintptr, antialias uint32) int32                                          `ffi:"tlottie_render"`
}

const (
	ChannelRGBA uint32 = 0
	ChannelBGRA uint32 = 1
)

type LayerColorReplacement struct {
	LayerNamePrefix string
	Color           uint32
}

type ColorReplacement struct {
	SourceColor uint32
	TargetColor uint32
}

type Options struct {
	FitzModifier uint32
	Layers       []LayerColorReplacement
	Colors       []ColorReplacement
	ChannelOrder uint32
}

type layerReplacement struct {
	prefix unsafe.Pointer
	length uintptr
	color  uint32
}

type colorReplacement struct {
	source uint32
	target uint32
}

type Renderer struct {
	ptr    unsafe.Pointer
	width  int
	height int
	fps    float32
	total  int

	mu     sync.Mutex
	buf    *image.RGBA
	closed bool
}

func Available() error {
	return lib.Bind(&fns)
}

func New(data []byte) (*Renderer, error) {
	return newRenderer(data, Options{})
}

func NewWithOptions(data []byte, opts Options) (*Renderer, error) {
	return newRenderer(data, opts)
}

func newRenderer(data []byte, opts Options) (*Renderer, error) {
	apiMu.Lock()
	defer apiMu.Unlock()
	if len(data) == 0 {
		return nil, errors.New("tlottie: empty animation")
	}
	if err := Available(); err != nil {
		return nil, err
	}
	var json unsafe.Pointer
	if len(data) > 0 {
		json = unsafe.Pointer(&data[0])
	}
	var ptr unsafe.Pointer
	if opts.FitzModifier == 0 && len(opts.Layers) == 0 && len(opts.Colors) == 0 && opts.ChannelOrder == ChannelRGBA {
		ptr = fns.New(json, uintptr(len(data)))
	} else {
		layers := make([]layerReplacement, 0, len(opts.Layers))
		prefixes := make([][]byte, 0, len(opts.Layers))
		for _, replacement := range opts.Layers {
			prefix := []byte(replacement.LayerNamePrefix)
			prefixes = append(prefixes, prefix)
			var p unsafe.Pointer
			if len(prefix) > 0 {
				p = unsafe.Pointer(&prefix[0])
			}
			layers = append(layers, layerReplacement{
				prefix: p,
				length: uintptr(len(prefix)),
				color:  replacement.Color,
			})
		}
		colors := make([]colorReplacement, 0, len(opts.Colors))
		for _, replacement := range opts.Colors {
			colors = append(colors, colorReplacement{
				source: replacement.SourceColor,
				target: replacement.TargetColor,
			})
		}
		var layersPtr, colorsPtr unsafe.Pointer
		if len(layers) > 0 {
			layersPtr = unsafe.Pointer(&layers[0])
		}
		if len(colors) > 0 {
			colorsPtr = unsafe.Pointer(&colors[0])
		}
		ptr = fns.NewWithOptions(json, uintptr(len(data)), opts.FitzModifier,
			layersPtr, uintptr(len(layers)),
			colorsPtr, uintptr(len(colors)),
			opts.ChannelOrder)
		runtime.KeepAlive(prefixes)
	}
	if ptr == nil {
		return nil, errors.New("tlottie: could not parse animation")
	}
	renderer := &Renderer{
		ptr:    ptr,
		width:  int(fns.Width(ptr)),
		height: int(fns.Height(ptr)),
		fps:    fns.FrameRate(ptr),
		total:  int(fns.FrameCount(ptr)),
	}
	return renderer, nil
}

func (r *Renderer) Width() int {
	if r == nil {
		return 0
	}
	return r.width
}

func (r *Renderer) Height() int {
	if r == nil {
		return 0
	}
	return r.height
}

func (r *Renderer) FrameRate() float32 {
	if r == nil {
		return 0
	}
	return r.fps
}

func (r *Renderer) FrameCount() int {
	if r == nil {
		return 0
	}
	return r.total
}

func (r *Renderer) Render(frame float32, width, height int) (*image.RGBA, error) {
	if r == nil {
		return nil, errors.New("tlottie: nil renderer")
	}
	if width <= 0 || height <= 0 {
		return nil, errors.New("tlottie: invalid size")
	}
	if width > 4096 || height > 4096 {
		return nil, errors.New("tlottie: size is too large")
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.closed || r.ptr == nil {
		return nil, errors.New("tlottie: renderer is closed")
	}
	if r.buf == nil || r.buf.Rect.Dx() != width || r.buf.Rect.Dy() != height {
		r.buf = image.NewRGBA(image.Rect(0, 0, width, height))
	}
	apiMu.Lock()
	status := fns.Render(r.ptr, frame, uint32(width), uint32(height),
		unsafe.Pointer(&r.buf.Pix[0]), uintptr(width*height), 1)
	apiMu.Unlock()
	if status != 0 {
		return nil, fmt.Errorf("tlottie: render failed (%d)", status)
	}
	return r.buf, nil
}

func (r *Renderer) Close() error {
	if r == nil {
		return nil
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.closed || r.ptr == nil {
		return nil
	}
	r.closed = true
	apiMu.Lock()
	fns.Drop(r.ptr)
	apiMu.Unlock()
	r.ptr = nil
	r.buf = nil
	return nil
}
