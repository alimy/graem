package tg

import (
	"testing"
	"time"

	"github.com/gotd/td/telegram/auth/qrlogin"
)

func TestQRImage(t *testing.T) {
	token := qrlogin.NewToken([]byte("graem-qr-test-token"), int(time.Now().Add(time.Minute).Unix()))
	img, err := QRImage(token)
	if err != nil {
		t.Fatal(err)
	}
	b := img.Bounds()
	if b.Dx() < 100 || b.Dy() < 100 || b.Dx() != b.Dy() {
		t.Fatalf("QR bounds = %v", b)
	}
}
