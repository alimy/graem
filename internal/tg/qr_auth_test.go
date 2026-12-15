package tg

import (
	"testing"
	"time"

	"github.com/gotd/td/tg"
	"github.com/gotd/td/tgerr"
)

type recordingHandler struct {
	Handler
	auth  AuthState
	token QRToken
}

func (h *recordingHandler) OnAuth(state AuthState)  { h.auth = state }
func (h *recordingHandler) OnQRToken(token QRToken) { h.token = token }

func TestHandleQREvent(t *testing.T) {
	h := &recordingHandler{}
	c := &Client{handler: h}
	falseToken := QRToken{Expires: time.Now().Add(time.Minute)}
	ok, err := c.handleQREvent(nil, qrEvent{kind: qrTokenEvent, token: falseToken})
	if err != nil || ok || h.token.Expires != falseToken.Expires {
		t.Fatalf("token event: ok=%v err=%v token=%+v", ok, err, h.token)
	}

	auth := &tg.AuthAuthorization{User: &tg.User{ID: 7}}
	ok, err = c.handleQREvent(nil, qrEvent{kind: qrResultEvent, auth: auth})
	if err != nil || !ok || c.selfUser == nil || c.selfUser.ID != 7 {
		t.Fatalf("result event: ok=%v err=%v self=%+v", ok, err, c.selfUser)
	}

	ok, err = c.handleQREvent(nil, qrEvent{kind: qrResultEvent, err: tgerr.New(401, "SESSION_PASSWORD_NEEDED")})
	if err != nil || ok || h.auth.Step != StepPassword || !h.auth.PasswordAfterQR {
		t.Fatalf("2FA event: ok=%v err=%v state=%+v", ok, err, h.auth)
	}

	ok, err = c.handleQREvent(nil, qrEvent{kind: qrResultEvent, err: tgerr.New(400, "QR_EXPIRED")})
	if err == nil || ok || h.auth.Error == "" {
		t.Fatalf("error event: ok=%v err=%v state=%+v", ok, err, h.auth)
	}
}
