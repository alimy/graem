package tgs

import (
	"bytes"
	"compress/gzip"
	"context"
	"image"
	"io"
	"os"
	"testing"

	"github.com/alimy/graem/third_party/tlottie"
)

func TestDecodeAndDispatchers(t *testing.T) {
	if err := tlottie.Available(); err != nil {
		t.Skipf("tlottie native library unavailable: %v", err)
	}
	raw, err := os.ReadFile("testdata/tiny.json")
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	writer := gzip.NewWriter(&buf)
	if _, err := writer.Write(raw); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	if !IsTGS("application/x-tgsticker") || IsTGS("image/gif") {
		t.Fatal("TGS MIME detection")
	}
	decoded, err := Decode(buf.Bytes())
	if err != nil || !bytes.Equal(decoded, raw) {
		t.Fatalf("decode = %d bytes, %v", len(decoded), err)
	}
	ctx := context.Background()
	decoder, err := NewDecoder(ctx, raw, 96)
	if err != nil {
		t.Fatalf("tlottie decoder: %v", err)
	}
	defer decoder.Close()
	frame, err := decoder.Next()
	if err != nil || frame.Image == nil || frame.Duration <= 0 {
		t.Fatalf("first frame = %+v %v", frame, err)
	}
	rgba, ok := frame.Image.(*image.RGBA)
	if !ok || rgba.Rect.Dx() <= 0 || rgba.Rect.Dy() <= 0 {
		t.Fatalf("frame bitmap = %T %v", frame.Image, rgba.Rect)
	}
	painted := false
	for i := 3; i < len(rgba.Pix); i += 4 {
		if rgba.Pix[i] != 0 {
			painted = true
			break
		}
	}
	if !painted {
		t.Fatal("tlottie rendered a blank frame")
	}
	if err := decoder.Rewind(); err != nil {
		t.Fatal(err)
	}
	if frame, err = decoder.Next(); err != nil || frame.Image == nil {
		t.Fatalf("rewound frame = %+v %v", frame, err)
	}
	for {
		if _, err := decoder.Next(); err != nil {
			if err != io.EOF {
				t.Fatalf("frame end = %v", err)
			}
			break
		}
	}
}
