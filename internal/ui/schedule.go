package appui

import (
	"fmt"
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
	a.scheduleExistingID = 0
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

func (a *App) openReschedule(m *model.Message) {
	if m == nil || m.ID <= 0 || m.Text == "" || m.Media.Kind != model.MediaNone {
		return
	}
	peer := a.reg.Peer(a.scheduledPeer)
	if peer == nil {
		peer = a.selectedPeer()
	}
	if peer == nil || !a.service.IsReady() {
		return
	}
	a.scheduledOpen.Set(false)
	a.schedulePeer = peer.Key
	a.scheduleReply = m.ReplyToID
	a.scheduleExistingID = m.ID
	a.scheduleText.Set(m.Text)
	a.scheduleDate.Set(m.Date)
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
	topicID := a.topicIDFor(peer)
	existing := a.scheduleExistingID
	if existing > 0 {
		a.service.RescheduleText(peer, existing, text, when, a.scheduleReply, topicID)
		a.scheduleExistingID = 0
	} else {
		a.service.SendTextScheduled(peer, text, when, a.scheduleReply, topicID)
	}
	a.scheduleOpen.Set(false)
	if existing == 0 {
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
}

func (a *App) OnScheduled(peer model.PeerKey) {
	a.toast(i18n.T("chat.scheduled"))
	if a.scheduledOpen.Peek() && peer == a.scheduledPeer {
		if p := a.reg.Peer(peer); p != nil {
			a.scheduledLoading.Set(true)
			a.service.LoadScheduled(p)
		}
	}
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

var (
	scheduledRow = s.Of(
		s.Width(s.Fill), s.Height(66), s.Padding(8, 10),
		s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(10),
		s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border),
	)
	scheduledDate      = s.Of(s.FontSize(11), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Accent))
	scheduledTextStyle = s.Of(s.FontSize(13), s.SingleLine(true), s.Grow(1))
)

func (a *App) openScheduledMessages() {
	peer := a.selectedPeer()
	if peer == nil || !a.ready.Get() {
		return
	}
	a.scheduledPeer = peer.Key
	a.scheduledMsgs.Set(nil)
	a.scheduledLoading.Set(true)
	a.scheduledOpen.Set(true)
	a.service.LoadScheduled(peer)
}

func (a *App) closeScheduledMessages() {
	a.scheduledOpen.Set(false)
}

func (a *App) OnScheduledMessages(peer model.PeerKey, messages []*model.Message) {
	if peer != a.scheduledPeer {
		return
	}
	a.scheduledMsgs.Set(messages)
	a.scheduledLoading.Set(false)
}

func (a *App) OnScheduledRemoved(peer model.PeerKey, ids []int) {
	if peer != a.scheduledPeer {
		return
	}
	remove := make(map[int]bool, len(ids))
	for _, id := range ids {
		remove[id] = true
	}
	current := a.scheduledMsgs.Peek()
	out := make([]*model.Message, 0, len(current))
	for _, m := range current {
		if m != nil && !remove[m.ID] {
			out = append(out, m)
		}
	}
	a.scheduledMsgs.Set(out)
	a.scheduledLoading.Set(false)
}

func (a *App) sendScheduledNow(m *model.Message) {
	if m == nil {
		return
	}
	peer := a.reg.Peer(a.scheduledPeer)
	if peer == nil {
		return
	}
	a.service.SendScheduledNow(peer, []int{m.ID})
}

func (a *App) deleteScheduled(m *model.Message) {
	if m == nil {
		return
	}
	peer := a.reg.Peer(a.scheduledPeer)
	if peer == nil {
		return
	}
	a.service.DeleteScheduled(peer, []int{m.ID})
}

func (a *App) scheduledDialog() {
	ui.Dialog(a.scheduledOpen, func(panel ui.Element) {
		panel.Label(i18n.T("chat.scheduledMessages"))
		panel.Style(
			s.Width(s.Percent(92)), s.MaxWidth(620),
			s.Height(s.Percent(70)), s.MaxHeight(640),
			s.Padding(18), s.Gap(10),
		)
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Text(i18n.T("chat.scheduledMessages")).Style(
				s.FontSize(19), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text), s.Grow(1),
			)
			a.iconButton(iconClose, 32, a.closeScheduledMessages)
		})
		ui.Box().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(func() {
			ui.Show(func() bool { return a.scheduledLoading.Get() }, func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(8)).Children(func() {
					ui.Spinner()
					ui.Text(i18n.T("chats.loading")).Style(searchHintText)
				})
			}, func() {
				ui.Show(func() bool { return len(a.scheduledMsgs.Get()) == 0 }, func() {
					ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
						ui.Text(i18n.T("schedule.empty")).Style(searchHintText)
					})
				}, func() {
					ui.List(func() []*model.Message { return a.scheduledMsgs.Get() },
						func(m *model.Message) string {
							if m == nil {
								return ""
							}
							return fmt.Sprintf("%d", m.ID)
						},
						func(m *model.Message, _ ui.ListRow) {
							a.scheduledRowView(m)
						}).
						EstimatedRowHeight(66).
						RowStyle(s.Of(s.Width(s.Fill), s.Height(66))).
						Style(s.Width(s.Fill), s.Height(s.Fill)).
						Label(i18n.T("chat.scheduledMessages"))
				})
			})
		})
	})
}

func (a *App) scheduledRowView(m *model.Message) {
	if m == nil {
		return
	}
	ui.Row().Style(scheduledRow).Children(func() {
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(3)).Children(func() {
			ui.Text(model.DateLabel(m.Date, time.Now()) + " · " + model.ClockLabel(m.Date)).Style(scheduledDate)
			ui.Text(model.FirstLine(model.PreviewText(m), 140)).Style(scheduledTextStyle)
		})
		if m.Text != "" && m.Media.Kind == model.MediaNone {
			a.iconButtonElement(iconEdit, 30, func() { a.openReschedule(m) }).
				Label(i18n.T("schedule.reschedule"))
		}
		a.iconButtonElement(iconSend, 30, func() { a.sendScheduledNow(m) }).
			Label(i18n.T("schedule.sendNow"))
		a.iconButtonElement(iconDelete, 30, func() { a.deleteScheduled(m) }).
			Label(i18n.T("schedule.delete"))
	})
}
