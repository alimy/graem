package appui

import (
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/i18n"
	"github.com/alimy/graem/internal/model"
)

var scheduleField = s.Of(
	s.Width(s.Fill), s.MinHeight(84), s.MaxHeight(160),
	s.Padding(9, 12), s.FontSize(13), s.Radius(8),
	s.Background(s.Palette.Surface),
	s.BorderWidth(1), s.BorderColor(s.Palette.Border),
)

func (a *App) openSchedule() {
	peer := a.selectedPeer()
	if peer == nil || !a.ready.Get() {
		return
	}
	if !a.service.IsReady() {
		a.toast(i18n.T("auth.connecting"))
		return
	}
	a.schedulePeer = peer.Key
	a.scheduleReply = 0
	if m := a.replyTo.Peek(); m != nil {
		a.scheduleReply = m.ID
	}
	a.scheduleText.Set(a.draft.Peek())
	a.scheduleDate.Set(time.Now().Add(time.Hour).Truncate(time.Minute))
	a.scheduleErr.Set("")
	a.scheduleOpen.Set(true)
	if a.ctx != nil {
		a.ctx.After(50*time.Millisecond, func() {
			if a.scheduleEl.Valid() {
				a.scheduleEl.Focus()
			}
		})
	}
}

func (a *App) closeSchedule() {
	a.scheduleOpen.Set(false)
}

func (a *App) saveSchedule() {
	text := strings.TrimSpace(a.scheduleText.Peek())
	if text == "" {
		a.scheduleErr.Set(i18n.T("schedule.required"))
		return
	}
	when := a.scheduleDate.Peek()
	if !when.After(time.Now().Add(30 * time.Second)) {
		a.scheduleErr.Set(i18n.T("schedule.past"))
		return
	}
	peer := a.reg.Peer(a.schedulePeer)
	if peer == nil {
		a.scheduleErr.Set(i18n.T("schedule.failed"))
		return
	}
	a.service.SendTextScheduled(peer, text, when, a.scheduleReply)
	a.scheduleOpen.Set(false)
	a.draft.Set("")
	a.replyTo.Set(nil)
	if d := a.reg.Dialog(peer.Key); d != nil {
		d.Draft = ""
		d.Touch()
		a.saveDialog(d)
	}
	if a.hooks.Store != nil {
		a.hooks.Store.PersistDraft(peer.Key, "", nil, 0)
	}
}

func (a *App) OnScheduled(_ model.PeerKey) {
	a.toast(i18n.T("chat.scheduled"))
}

func (a *App) scheduleDialog() {
	ui.Dialog(a.scheduleOpen, func(panel ui.Element) {
		panel.Label(i18n.T("schedule.title"))
		panel.Style(
			s.Width(s.Percent(92)), s.MaxWidth(620),
			s.Padding(20), s.Gap(10),
		)
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Text(i18n.T("schedule.title")).Style(
				s.FontSize(19), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text), s.Grow(1),
			)
			a.iconButton(iconClose, 32, a.closeSchedule)
		})
		area := ui.TextArea(a.scheduleText).
			Placeholder(i18n.T("chat.placeholder")).
			Lines(3, 6).
			Style(scheduleField)
		area.Label(i18n.T("schedule.title"))
		area.Ref(&a.scheduleEl)
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Start), s.Gap(20)).Children(func() {
			ui.Calendar(a.scheduleDate)
			ui.Column().Style(s.Gap(6)).Children(func() {
				ui.Text(i18n.T("schedule.time")).Style(profileLabel)
				ui.TimeInput(a.scheduleDate)
			})
		})
		ui.Show(func() bool { return a.scheduleErr.Get() != "" }, func() {
			ui.Text(func() string { return a.scheduleErr.Get() }).Style(profileError)
		})
		ui.Row().Style(s.Width(s.Fill), s.Justify(s.End), s.Gap(8), s.PaddingTop(4)).Children(func() {
			ui.Button(i18n.T("common.cancel")).OnClick(a.closeSchedule)
			ui.PrimaryButton(i18n.T("schedule.send")).OnClick(a.saveSchedule)
		})
	})
}
