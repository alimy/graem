package appui

import (
	"math"
	"testing"
	"time"

	"github.com/alimy/graem/internal/config"
	"github.com/alimy/graem/internal/model"
)

func TestNotifyPresetState(t *testing.T) {
	d := model.NewDialog(nil)
	if index, _ := notifyPresetState(d); index != 0 {
		t.Fatalf("unmuted preset = %d", index)
	}
	d.Muted = true
	d.MuteUntil = time.Now().Add(7 * 24 * time.Hour)
	if index, _ := notifyPresetState(d); index != 6 {
		t.Fatalf("week preset = %d", index)
	}
	d.MuteUntil = time.Unix(math.MaxInt32, 0)
	if index, _ := notifyPresetState(d); index != len(notifyMutePresets)-1 {
		t.Fatalf("forever preset = %d", index)
	}
	d.MuteUntil = time.Now().Add(3 * time.Hour)
	if index, _ := notifyPresetState(d); index != -1 {
		t.Fatalf("custom preset = %d", index)
	}
	if until := notifyPresetUntil(0); !until.IsZero() {
		t.Fatalf("off until = %v", until)
	}
	if until := notifyPresetUntil(1); until.Before(time.Now().Add(59 * time.Minute)) {
		t.Fatalf("hour until = %v", until)
	}
	if until := notifyPresetUntil(len(notifyMutePresets) - 1); until.Year() < 2037 {
		t.Fatalf("forever until = %v", until)
	}
}

func TestPerChatNotifySettings(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	svc := &fakeService{ready: true}
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	alice := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Alice"}
	calls := 0
	var gotOpts NotifyOptions
	a := newTestApp(&cfg, svc, Hooks{Notify: func(peer *model.Peer, text string, opts NotifyOptions) {
		calls++
		gotOpts = opts
	}})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(alice)
	a.reg.Self = self
	dialog := model.NewDialog(alice)
	a.reg.Dialogs = []*model.Dialog{dialog}

	m := model.NewMessage()
	m.ID = 1
	m.Peer = alice.Key
	m.From = alice.Key
	m.Date = time.Now()
	m.Text = "hello"
	a.OnNewMessage(m)
	if calls != 1 || !gotOpts.ShowPreviews || gotOpts.SoundOff {
		t.Fatalf("default notify = %d %+v", calls, gotOpts)
	}

	dialog.ShowPreviews = false
	dialog.NotifySound = false
	m2 := model.NewMessage()
	m2.ID = 2
	m2.Peer = alice.Key
	m2.From = alice.Key
	m2.Date = time.Now()
	m2.Text = "secret"
	a.OnNewMessage(m2)
	if calls != 2 || gotOpts.ShowPreviews || !gotOpts.SoundOff {
		t.Fatalf("per-chat notify = %d %+v", calls, gotOpts)
	}

	dialog.Muted = true
	dialog.MuteUntil = time.Now().Add(time.Hour)
	m3 := model.NewMessage()
	m3.ID = 3
	m3.Peer = alice.Key
	m3.From = alice.Key
	m3.Date = time.Now()
	m3.Text = "muted"
	a.OnNewMessage(m3)
	if calls != 2 {
		t.Fatalf("muted chat notified %d times", calls)
	}

	a.setNotifyPreset(alice.Key, 1)
	if len(svc.notifySettings) != 1 {
		t.Fatalf("notify updates = %d", len(svc.notifySettings))
	}
	settings := svc.notifySettings[0]
	if settings.ShowPreviews || settings.Sound || settings.SoundSet {
		t.Fatalf("stored settings = %+v", settings)
	}
	if !settings.MuteUntil.After(time.Now().Add(59 * time.Minute)) {
		t.Fatalf("mute until = %v", settings.MuteUntil)
	}
	if !dialog.Muted {
		t.Fatal("dialog not muted")
	}

	a.setNotifyPreset(alice.Key, 0)
	if dialog.Muted || !dialog.MuteUntil.IsZero() {
		t.Fatalf("unmute = %v %v", dialog.Muted, dialog.MuteUntil)
	}

	a.openNotifySettings(dialog)
	if !a.notifyOpen.Peek() || a.notifyPeer != alice.Key || a.notifyPreviews.Peek() || a.notifySound.Peek() {
		t.Fatalf("dialog state = %v %s %v %v", a.notifyOpen.Peek(), a.notifyPeer, a.notifyPreviews.Peek(), a.notifySound.Peek())
	}
	a.notifySound.Set(true)
	a.applyNotifyToggles()
	if len(svc.notifySettings) != 3 || !svc.notifySettings[2].Sound || !svc.notifySettings[2].SoundSet {
		t.Fatalf("sound toggle = %+v", svc.notifySettings)
	}
	dialog.StoriesMuted = false
	a.openNotifySettings(dialog)
	a.notifyStories.Set(true)
	a.applyNotifyToggles()
	if len(svc.notifySettings) != 4 || !svc.notifySettings[3].StoriesMuted || !svc.notifySettings[3].StoriesSet || !dialog.StoriesMuted {
		t.Fatalf("stories toggle = %+v dialog=%v", svc.notifySettings, dialog.StoriesMuted)
	}
}
