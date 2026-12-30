package appui

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/config"
	"github.com/alimy/graem/internal/model"
)

func TestMessageSelectionShortcutsCopyAndMediaLabels(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	alice := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Alice"}
	a := newTestApp(&cfg, &fakeService{ready: true, self: self}, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(alice)
	a.reg.Self = self
	a.OnReady(self)
	text := model.NewMessage()
	text.ID = 1
	text.Peer = alice.Key
	text.From = alice.Key
	text.Date = time.Now()
	text.Text = "hello"
	photo := model.NewMessage()
	photo.ID = 2
	photo.Peer = alice.Key
	photo.From = alice.Key
	photo.Date = time.Now()
	photo.Text = "a caption"
	photo.Media = model.Media{
		Kind: model.MediaPhoto, Width: 640, Height: 480,
		Location: model.MediaLocation{Kind: model.LocationPhoto, PhotoID: 9, AccessHash: 10},
	}
	service := model.NewMessage()
	service.ID = 3
	service.Peer = alice.Key
	service.From = alice.Key
	service.Date = time.Now()
	service.Service = true
	service.ServiceKind = "*tg.MessageActionHistoryClear"
	service.ServiceText = "cleared the history"
	a.selected.Set(string(alice.Key))
	a.OnHistory(alice.Key, 0, []*model.Message{text, photo, service}, true, false)
	tt := ui.NewTester(a.View, 900, 640)
	tt.Frame()
	label := a.messageRowLabel(model.ChatRow{Kind: model.RowMessage, Msg: photo})
	if !strings.Contains(label, "Photo") || !strings.Contains(label, "a caption") {
		t.Fatalf("photo label = %q", label)
	}
	tt.Key(ui.Ctrl|ui.Shift, ui.KeyA)
	tt.Frame()
	h := a.reg.Histories[alice.Key]
	if !h.Selecting || h.Selected[text.ID] != true || h.Selected[photo.ID] != true || h.Selected[service.ID] {
		t.Fatalf("select all = %v %v", h.Selecting, h.Selected)
	}
	tt.Key(ui.Ctrl|ui.Shift, ui.KeyC)
	tt.Frame()
	if got := tt.Clipboard(); got != "hello\n\na caption" {
		t.Fatalf("clipboard = %q", got)
	}
}

func TestAltUpDownSwitchesChats(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	alice := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Alice"}
	bob := &model.Peer{Key: model.UserKey(8), Kind: model.PeerUser, ID: 8, Title: "Bob"}
	a := newTestApp(&cfg, &fakeService{ready: true, self: self}, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(alice)
	a.reg.UpsertPeer(bob)
	a.reg.Self = self
	da := model.NewDialog(alice)
	da.LastDate = time.Now().Add(-time.Hour)
	db := model.NewDialog(bob)
	db.LastDate = time.Now()
	a.reg.Dialogs = []*model.Dialog{da, db}
	a.reg.DialogsSig.Set(a.reg.Dialogs)
	a.OnReady(self)
	a.selected.Set(string(alice.Key))
	tt := ui.NewTester(a.View, 900, 640)
	tt.Frame()
	tt.Key(ui.Alt, ui.KeyDown)
	tt.Frame()
	if a.selected.Peek() != string(bob.Key) {
		t.Fatalf("Alt+Down selected = %q", a.selected.Peek())
	}
	tt.Key(ui.Alt, ui.KeyUp)
	tt.Frame()
	if a.selected.Peek() != string(alice.Key) {
		t.Fatalf("Alt+Up selected = %q", a.selected.Peek())
	}
}
