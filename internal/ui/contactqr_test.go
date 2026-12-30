package appui

import (
	"testing"

	"github.com/alimy/graem/internal/config"
	"github.com/alimy/graem/internal/model"
)

func TestContactQRDialog(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	alice := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Alice", Username: "alice"}
	svc := &fakeService{ready: true}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(alice)
	a.openContactQR(alice)
	waitFor(t, func() bool { return a.contactQRImage.Peek() != nil })
	if !a.contactQROpen.Peek() || svc.qrText != "https://t.me/alice" || a.contactQRText != "https://t.me/alice" {
		t.Fatalf("qr = open=%v text=%q qrText=%q", a.contactQROpen.Peek(), a.contactQRText, svc.qrText)
	}
	a.closeContactQR()
	if a.contactQROpen.Peek() || a.contactQRImage.Peek() != nil {
		t.Fatal("contact QR should reset on close")
	}
	phone := &model.Peer{Key: model.UserKey(8), Kind: model.PeerUser, ID: 8, Phone: "+86 138 0013 8000"}
	if got := contactQRText(phone); got != "https://t.me/+8613800138000" {
		t.Fatalf("phone qr text = %q", got)
	}
}
