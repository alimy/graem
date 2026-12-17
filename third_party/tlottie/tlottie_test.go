package tlottie

import (
	"image"
	"os"
	"testing"
)

func testAnimation(t *testing.T) []byte {
	t.Helper()
	if err := Available(); err != nil {
		t.Skipf("tlottie native library unavailable: %v", err)
	}
	data, err := os.ReadFile("../../internal/tgs/testdata/tiny.json")
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func TestRender(t *testing.T) {
	data := testAnimation(t)
	renderer, err := New(data)
	if err != nil {
		t.Fatal(err)
	}
	defer renderer.Close()
	if renderer.Width() <= 0 || renderer.Height() <= 0 || renderer.FrameCount() <= 0 || renderer.FrameRate() <= 0 {
		t.Fatalf("composition = %dx%d %d frames at %v fps",
			renderer.Width(), renderer.Height(), renderer.FrameCount(), renderer.FrameRate())
	}
	for _, size := range [][2]int{{32, 32}, {64, 48}} {
		frame, err := renderer.Render(0, size[0], size[1])
		if err != nil {
			t.Fatal(err)
		}
		if frame.Rect.Dx() != size[0] || frame.Rect.Dy() != size[1] {
			t.Fatalf("frame = %v", frame.Rect)
		}
		if blankAlpha(frame) {
			t.Fatalf("%dx%d frame is blank", size[0], size[1])
		}
	}
	if err := renderer.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := renderer.Render(0, 32, 32); err == nil {
		t.Fatal("rendered with a closed renderer")
	}
}

func TestRenderWithOptions(t *testing.T) {
	data := testAnimation(t)
	renderer, err := NewWithOptions(data, Options{
		Layers: []LayerColorReplacement{{LayerNamePrefix: "shape", Color: 0xffff0000}},
		Colors: []ColorReplacement{{SourceColor: 0xff000000, TargetColor: 0xff00ff00}},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer renderer.Close()
	frame, err := renderer.Render(1, 48, 48)
	if err != nil {
		t.Fatal(err)
	}
	if blankAlpha(frame) {
		t.Fatal("frame with options is blank")
	}
}

func blankAlpha(img *image.RGBA) bool {
	for i := 3; i < len(img.Pix); i += 4 {
		if img.Pix[i] != 0 {
			return false
		}
	}
	return true
}
