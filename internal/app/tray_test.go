package app

import (
	"bytes"
	"image/png"
	"testing"
)

func TestTrayIconIsPNG(t *testing.T) {
	data := trayIcon()
	if len(data) == 0 {
		t.Fatal("empty tray icon")
	}
	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("decode tray icon: %v", err)
	}
	if img.Bounds().Dx() != 32 || img.Bounds().Dy() != 32 {
		t.Fatalf("tray icon = %v", img.Bounds())
	}
}
