package appui

import (
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/config"
)

func TestStoryCropEditorOutputsPortrait(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	svc := &fakeService{ready: true}
	a := newTestApp(&cfg, svc, Hooks{})
	path := filepath.Join(t.TempDir(), "story.png")
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(file, image.NewRGBA(image.Rect(0, 0, 400, 300))); err != nil {
		t.Fatal(err)
	}
	_ = file.Close()
	a.ready.Set(true)
	a.screen.Set(ScreenMain)
	tt := ui.NewTester(a.View, 900, 640)
	a.openStoryCropEditor(path)
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) && (a.cropLoading.Peek() || a.cropBitmap.Peek() == nil) {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
	}
	if a.cropBitmap.Peek() == nil || !a.cropStory {
		t.Fatalf("story crop not loaded: err=%q story=%v", a.cropErr.Peek(), a.cropStory)
	}
	a.applyCrop()
	for time.Now().Before(deadline) && (a.cropBusy.Peek() || a.storyPostPath.Peek() == "") {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
	}
	out := a.storyPostPath.Peek()
	if out == "" || a.cropOpen.Peek() {
		t.Fatalf("story crop out=%q open=%v err=%q", out, a.cropOpen.Peek(), a.cropErr.Peek())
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
	if img.Bounds().Dx() != 540 || img.Bounds().Dy() != 960 {
		t.Fatalf("story crop size = %v", img.Bounds())
	}
}
