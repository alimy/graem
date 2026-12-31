package appui

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/config"
	"github.com/alimy/graem/internal/model"
)

type botTestWindow struct{}

func (w *botTestWindow) Close() {}
func (w *botTestWindow) Focus() {}

func TestInlineButtonsOpenWebAppAndCallback(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	alice := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Alice"}
	svc := &fakeService{ready: true, self: self, botButtonMessage: "Done"}
	var webURL string
	a := newTestApp(&cfg, svc, Hooks{
		OpenWebWindow: func(opts WebWindowSpec) WindowHandle {
			webURL = opts.URL
			return &botTestWindow{}
		},
	})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(alice)
	a.reg.Self = self
	a.OnReady(self)
	msg := model.NewMessage()
	msg.ID = 10
	msg.Peer = alice.Key
	msg.From = alice.Key
	msg.Date = time.Now()
	msg.Text = "open"
	msg.Buttons = [][]model.MessageButton{
		{{Text: "Open App", URL: "https://t.me/app", WebApp: true}},
		{{Text: "Press", Callback: []byte{7, 8}}},
		{{Text: "Send Me", SendText: "hello bot"}},
	}
	a.selected.Set(string(alice.Key))
	a.OnHistory(alice.Key, 0, []*model.Message{msg}, true, false)
	tt := ui.NewTester(a.View, 900, 640)
	tt.Frame()
	if err := tt.Click("Open App"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if webURL != "https://t.me/app" || a.webWin == nil {
		t.Fatalf("web app = %q win=%v", webURL, a.webWin)
	}
	if err := tt.Click("Press"); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 200 && (svc.botButtonMsgID == 0 || len(svc.botButtonData) != 2); i++ {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
	}
	if svc.botButtonPeer != alice.Key || svc.botButtonMsgID != 10 ||
		len(svc.botButtonData) != 2 || svc.botButtonData[0] != 7 || svc.botButtonData[1] != 8 {
		t.Fatalf("callback = %q %d %v", svc.botButtonPeer, svc.botButtonMsgID, svc.botButtonData)
	}
	if err := tt.Click("Send Me"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if len(svc.sent) != 1 || svc.sent[0] != "hello bot" {
		t.Fatalf("reply keyboard send = %v", svc.sent)
	}
}
