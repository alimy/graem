package appui

import (
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/i18n"
	"github.com/alimy/graem/internal/model"
)

type notifyMutePreset struct {
	key      string
	duration time.Duration
}

var notifyMutePresets = []notifyMutePreset{
	{key: "off"},
	{key: "1h", duration: time.Hour},
	{key: "4h", duration: 4 * time.Hour},
	{key: "8h", duration: 8 * time.Hour},
	{key: "1d", duration: 24 * time.Hour},
	{key: "2d", duration: 48 * time.Hour},
	{key: "1w", duration: 7 * 24 * time.Hour},
	{key: "forever"},
}

func (a *App) openNotifySettings(d *model.Dialog) {
	if d == nil || d.Peer == nil {
		return
	}
	a.notifyPeer = d.Peer.Key
	a.notifyApplying = true
	a.notifyPreviews.Set(d.ShowPreviews)
	a.notifySound.Set(d.NotifySound)
	a.notifyStories.Set(d.StoriesMuted)
	a.notifyApplying = false
	a.notifyOpen.Set(true)
}

func (a *App) closeNotifySettings() {
	a.notifyOpen.Set(false)
}

func (a *App) notificationMenu(m *ui.Menu, d *model.Dialog) {
	if m == nil || d == nil || d.Peer == nil {
		return
	}
	a.notifyMuteMenu(m, d.Peer.Key)
}

func (a *App) notifyTarget(peer model.PeerKey) *model.Dialog {
	if d := a.reg.Dialog(peer); d != nil {
		return d
	}
	for _, list := range a.customDialogs.Peek() {
		for _, d := range list {
			if d != nil && d.Peer != nil && d.Peer.Key == peer {
				return d
			}
		}
	}
	return nil
}

func (a *App) notifyDialogs(peer model.PeerKey) []*model.Dialog {
	seen := map[*model.Dialog]bool{}
	var out []*model.Dialog
	add := func(d *model.Dialog) {
		if d == nil || d.Peer == nil || d.Peer.Key != peer || seen[d] {
			return
		}
		seen[d] = true
		out = append(out, d)
	}
	add(a.reg.Dialog(peer))
	for _, list := range a.customDialogs.Peek() {
		for _, d := range list {
			add(d)
		}
	}
	return out
}

func (a *App) notifyMuteMenu(m *ui.Menu, peer model.PeerKey) {
	d := a.notifyTarget(peer)
	if m == nil || d == nil {
		return
	}
	current, until := notifyPresetState(d)
	if current < 0 {
		m.Item(i18n.Tf("chat.notifications.until", i18n.DateLabel(until, time.Now()))).Disabled(true)
		m.Separator()
	}
	for i := range notifyMutePresets {
		index := i
		m.Item(i18n.T("chat.notifications." + notifyMutePresets[i].key)).
			Radio(current == i).
			OnClick(func() { a.setNotifyPreset(peer, index) })
	}
}

func notifyMuteLabel(d *model.Dialog) string {
	index, until := notifyPresetState(d)
	if index < 0 {
		return i18n.Tf("chat.notifications.until", i18n.DateLabel(until, time.Now()))
	}
	return i18n.T("chat.notifications." + notifyMutePresets[index].key)
}

func notifyPresetState(d *model.Dialog) (int, time.Time) {
	if d == nil || !d.Muted || d.MuteUntil.IsZero() {
		return 0, time.Time{}
	}
	remaining := time.Until(d.MuteUntil)
	if remaining <= 0 {
		return 0, time.Time{}
	}
	if remaining > 9*365*24*time.Hour {
		return len(notifyMutePresets) - 1, d.MuteUntil
	}
	for i := 1; i < len(notifyMutePresets)-1; i++ {
		delta := remaining - notifyMutePresets[i].duration
		if delta < 0 {
			delta = -delta
		}
		if delta < 2*time.Minute {
			return i, d.MuteUntil
		}
	}
	return -1, d.MuteUntil
}

func notifyPresetUntil(index int) time.Time {
	if index <= 0 {
		return time.Time{}
	}
	if index >= len(notifyMutePresets)-1 {
		return time.Unix(math.MaxInt32, 0)
	}
	return time.Now().Add(notifyMutePresets[index].duration)
}

func (a *App) expireMutes(now time.Time) {
	seen := map[*model.Dialog]bool{}
	var dialogs []*model.Dialog
	for _, d := range a.reg.Dialogs {
		if d != nil && !seen[d] {
			seen[d] = true
			dialogs = append(dialogs, d)
		}
	}
	for _, list := range a.customDialogs.Peek() {
		for _, d := range list {
			if d != nil && !seen[d] {
				seen[d] = true
				dialogs = append(dialogs, d)
			}
		}
	}
	changed := false
	for _, d := range dialogs {
		if !d.Muted || d.MuteUntil.IsZero() || d.MuteUntil.After(now) {
			continue
		}
		d.Muted = false
		d.MuteUntil = time.Time{}
		d.Touch()
		a.saveDialog(d)
		changed = true
	}
	if changed {
		a.updateBadge()
	}
}

func (a *App) setNotifyPreset(peer model.PeerKey, index int) {
	d := a.notifyTarget(peer)
	if d == nil {
		return
	}
	settings := d.NotifySettings()
	settings.MuteUntil = notifyPresetUntil(index)
	a.applyNotifySettings(peer, settings)
}

func (a *App) applyNotifyToggles() {
	if a.notifyApplying {
		return
	}
	d := a.notifyTarget(a.notifyPeer)
	if d == nil {
		return
	}
	settings := d.NotifySettings()
	settings.ShowPreviews = a.notifyPreviews.Peek()
	settings.Sound = a.notifySound.Peek()
	settings.StoriesMuted = a.notifyStories.Peek()
	settings.StoriesSet = true
	if settings.ShowPreviews == d.ShowPreviews && settings.Sound == d.NotifySound && settings.StoriesMuted == d.StoriesMuted {
		return
	}
	a.applyNotifySettings(d.Peer.Key, settings)
}

func (a *App) applyNotifySettings(peer model.PeerKey, settings model.NotifySettings) {
	dialogs := a.notifyDialogs(peer)
	if len(dialogs) == 0 || dialogs[0].Peer == nil {
		return
	}
	settings.SoundSet = settings.Sound != dialogs[0].NotifySound
	a.service.SetNotifySettings(dialogs[0].Peer, settings)
	for _, d := range dialogs {
		d.ApplyNotify(settings)
		a.saveDialog(d)
	}
	a.reg.SetMuted(peer, settings.MuteUntil.After(time.Now()))
	if a.notifyOpen.Peek() && a.notifyPeer == peer {
		a.notifyApplying = true
		a.notifyPreviews.Set(settings.ShowPreviews)
		a.notifySound.Set(settings.Sound)
		a.notifyStories.Set(settings.StoriesMuted)
		a.notifyApplying = false
	}
	a.updateBadge()
}

func (a *App) notifyDialog() {
	ui.Dialog(a.notifyOpen, func(panel ui.Element) {
		panel.Label(i18n.T("chat.notifications"))
		panel.Style(
			s.Width(s.Percent(92)), s.MaxWidth(520),
			s.Padding(20), s.Gap(10),
		)
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Column().Style(s.Grow(1), s.Gap(2), s.MinWidth(0)).Children(func() {
				ui.Text(i18n.T("chat.notifications")).Style(
					s.FontSize(19), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text),
				)
				ui.Text(func() string {
					peer := a.reg.Peer(a.notifyPeer)
					if peer == nil {
						return ""
					}
					peer.Sig.Get()
					return peer.DisplayName()
				}).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
			})
			a.iconButton(iconClose, 32, a.closeNotifySettings)
		})
		ui.Dynamic(func() {
			ui.Row().Style(
				settingsRowStyle, s.Cursor(s.CursorPointer),
				s.Hover(s.Background(s.Palette.SurfaceHover)),
			).Menu(func(m *ui.Menu) {
				styleMenu(m)
				a.notifyMuteMenu(m, a.notifyPeer)
			}).Children(func() {
				ui.Text(i18n.T("chat.notifications.mute")).Style(settingsLabel)
				ui.Text(func() string {
					d := a.notifyTarget(a.notifyPeer)
					if d == nil {
						return ""
					}
					d.Sig.Get()
					return notifyMuteLabel(d)
				}).Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
				ui.Icon(iconDown).Style(s.Width(14), s.Height(14), s.TextColor(s.Palette.TextMuted))
			})
		})
		ui.Row().Style(settingsRowStyle).Children(func() {
			ui.Column().Style(s.Grow(1), s.Gap(2), s.MinWidth(0)).Children(func() {
				ui.Text(i18n.T("chat.notifications.previews")).Style(settingsLabel)
				ui.Text(i18n.T("chat.notifications.previewsHint")).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
			})
			ui.Switch(a.notifyPreviews, "")
		})
		ui.Row().Style(settingsRowStyle).Children(func() {
			ui.Column().Style(s.Grow(1), s.Gap(2), s.MinWidth(0)).Children(func() {
				ui.Text(i18n.T("chat.notifications.sound")).Style(settingsLabel)
				ui.Text(i18n.T("chat.notifications.soundHint")).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
			})
			ui.Switch(a.notifySound, "")
		})
		ui.Watch(func() bool { return a.notifyPreviews.Get() }, func(v, prev bool) {
			if v != prev {
				a.applyNotifyToggles()
			}
		})
		ui.Watch(func() bool { return a.notifySound.Get() }, func(v, prev bool) {
			if v != prev {
				a.applyNotifyToggles()
			}
		})
		ui.Row().Style(settingsRowStyle).Children(func() {
			ui.Column().Style(s.Grow(1), s.Gap(2), s.MinWidth(0)).Children(func() {
				ui.Text(i18n.T("chat.notifications.stories")).Style(settingsLabel)
				ui.Text(i18n.T("chat.notifications.storiesHint")).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
			})
			ui.Switch(a.notifyStories, "")
		})
		ui.Watch(func() bool { return a.notifyStories.Get() }, func(v, prev bool) {
			if v != prev {
				a.applyNotifyToggles()
			}
		})
		ui.Row().Style(s.Width(s.Fill), s.Justify(s.End), s.PaddingTop(4)).Children(func() {
			ui.PrimaryButton(i18n.T("common.close")).OnClick(a.closeNotifySettings)
		})
	})
}
