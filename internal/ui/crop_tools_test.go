package appui

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/alimy/graem/internal/config"
	"github.com/egoist/mygo/ui"
)

func TestCropGeometryTransforms(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 2, 1))
	red := color.RGBA{R: 255, A: 255}
	blue := color.RGBA{B: 255, A: 255}
	src.SetRGBA(0, 0, red)
	src.SetRGBA(1, 0, blue)

	clockwise := rotateCropImage(src, true)
	if clockwise.Bounds().Dx() != 1 || clockwise.Bounds().Dy() != 2 {
		t.Fatalf("clockwise size = %v", clockwise.Bounds())
	}
	if clockwise.At(0, 0) != color.RGBAModel.Convert(red) || clockwise.At(0, 1) != color.RGBAModel.Convert(blue) {
		t.Fatalf("clockwise pixels = %v %v", clockwise.At(0, 0), clockwise.At(0, 1))
	}
	ccw := rotateCropImage(src, false)
	if ccw.At(0, 0) != color.RGBAModel.Convert(blue) || ccw.At(0, 1) != color.RGBAModel.Convert(red) {
		t.Fatalf("counter-clockwise pixels = %v %v", ccw.At(0, 0), ccw.At(0, 1))
	}
	flipped := flipCropImage(src)
	if flipped.At(0, 0) != color.RGBAModel.Convert(blue) || flipped.At(1, 0) != color.RGBAModel.Convert(red) {
		t.Fatalf("flipped pixels = %v %v", flipped.At(0, 0), flipped.At(1, 0))
	}
	flat := image.NewRGBA(image.Rect(0, 0, 1, 1))
	flat.SetRGBA(0, 0, color.RGBA{R: 100, G: 150, B: 200, A: 255})
	gray := filterCropImage(flat, 1).(*image.RGBA)
	got := gray.RGBAAt(0, 0)
	if got.R != got.G || got.G != got.B || got.A != 255 {
		t.Fatalf("grayscale pixel = %+v", got)
	}
	sepia := filterCropImage(flat, 2).(*image.RGBA).RGBAAt(0, 0)
	if sepia.R <= sepia.G || sepia.G <= sepia.B {
		t.Fatalf("sepia pixel = %+v", sepia)
	}
}

func TestCropEditorRotateAndFilterOutput(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	a := newTestApp(&cfg, &fakeService{ready: true}, Hooks{})
	path := filepath.Join(t.TempDir(), "photo.png")
	src := image.NewRGBA(image.Rect(0, 0, 400, 300))
	for y := 0; y < 300; y++ {
		for x := 0; x < 400; x++ {
			src.SetRGBA(x, y, color.RGBA{R: 100, G: 150, B: 200, A: 255})
		}
	}
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(file, src); err != nil {
		t.Fatal(err)
	}
	_ = file.Close()
	a.ready.Set(true)
	a.screen.Set(ScreenMain)
	tt := ui.NewTester(a.View, 900, 640)
	a.openStoryCropEditor(path)
	waitCrop := func() {
		deadline := time.Now().Add(2 * time.Second)
		for time.Now().Before(deadline) && (a.cropLoading.Peek() || a.cropBitmap.Peek() == nil) {
			tt.Advance(10 * time.Millisecond)
			tt.Frame()
		}
	}
	waitCrop()
	if a.cropBitmap.Peek() == nil {
		t.Fatalf("crop not loaded: %q", a.cropErr.Peek())
	}
	a.rotateCropImage(true)
	waitCrop()
	if a.cropImage == nil || a.cropImage.Bounds().Dx() != 300 || a.cropImage.Bounds().Dy() != 400 {
		t.Fatalf("rotated bounds = %v", a.cropImage.Bounds())
	}
	a.setCropFilter(1)
	waitCrop()
	if a.cropFilter.Peek() != 1 {
		t.Fatalf("filter = %d", a.cropFilter.Peek())
	}
	a.applyCrop()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) && (a.cropBusy.Peek() || a.storyPostPath.Peek() == "") {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
	}
	out := a.storyPostPath.Peek()
	if out == "" || a.cropOpen.Peek() {
		t.Fatalf("crop out=%q open=%v err=%q", out, a.cropOpen.Peek(), a.cropErr.Peek())
	}
	defer os.Remove(out)
	f, err := os.Open(out)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	img, _, err := image.Decode(f)
	if err != nil {
		t.Fatal(err)
	}
	r, g, b, _ := img.At(img.Bounds().Dx()/2, img.Bounds().Dy()/2).RGBA()
	if r>>8 != g>>8 || g>>8 != b>>8 {
		t.Fatalf("filtered output pixel = %d,%d,%d", r>>8, g>>8, b>>8)
	}
}

func TestCropBrightnessAndContrastAdjustments(t *testing.T) {
	flat := image.NewRGBA(image.Rect(0, 0, 1, 1))
	flat.SetRGBA(0, 0, color.RGBA{R: 100, G: 150, B: 200, A: 255})
	bright := adjustCropImage(flat, cropAdjustment{Contrast: 100, Brightness: 20}).(*image.RGBA).RGBAAt(0, 0)
	if bright.R != 151 || bright.G != 201 || bright.B != 251 {
		t.Fatalf("brightness pixel = %+v", bright)
	}
	contrast := adjustCropImage(flat, cropAdjustment{Contrast: 150}).(*image.RGBA).RGBAAt(0, 0)
	if contrast.R != 86 || contrast.G != 161 || contrast.B != 236 {
		t.Fatalf("contrast pixel = %+v", contrast)
	}
}
