package tg

import (
	"bytes"
	"image"
	"image/png"

	"github.com/gotd/td/telegram/auth/qrlogin"
	"rsc.io/qr"
)

// QRImage renders the login token as a QR image. Token.Image from rsc.io/qr
// does not scale its pixels, so we use the package's PNG encoder instead.
func QRImage(token qrlogin.Token) (image.Image, error) {
	return QRCodeImage(token.URL())
}

func QRCodeImage(text string) (image.Image, error) {
	code, err := qr.Encode(text, qr.M)
	if err != nil {
		return nil, err
	}
	data := code.PNG()
	return png.Decode(bytes.NewReader(data))
}
