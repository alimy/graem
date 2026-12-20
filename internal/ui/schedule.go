package appui

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/egoist/mygo"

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
	a.scheduleExistingMedia = model.MediaNone
	a.scheduleExistingName = ""
	a.scheduleMediaPath = ""
	a.scheduleMediaName = ""
	if m := a.replyTo.Peek(); m != nil {
		a.scheduleReply = m.ID
	}
	a.scheduleText.Set(a.draft.Peek())
	a.scheduleDate.Set(time.Now().Add(time.Hour).Truncate(time.Minute))
	a.scheduleRepeat.Set(0)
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
	if m == nil || m.ID <= 0 {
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
	a.scheduleExistingMedia = m.Media.Kind
	a.scheduleExistingName = scheduleMediaName(m.Media)
	a.scheduleMediaPath = ""
	a.scheduleMediaName = ""
	a.scheduleText.Set(m.Text)
	a.scheduleDate.Set(m.Date)
	a.scheduleRepeat.Set(m.RepeatPeriod)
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
	existing := a.scheduleExistingID
	if text == "" && !(existing > 0 && (a.scheduleExistingMedia != model.MediaNone || a.scheduleMediaPath != "")) {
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
	repeat := a.scheduleRepeat.Peek()
	if existing > 0 {
		if a.scheduleMediaPath != "" {
			a.service.ReplaceScheduledMedia(peer, existing, a.scheduleMediaPath, text, when, repeat)
			a.scheduleMediaPath = ""
			a.scheduleMediaName = ""
		} else {
			a.service.EditScheduled(peer, existing, text, when, repeat)
		}
		a.scheduleExistingID = 0
		a.scheduleExistingMedia = model.MediaNone
		a.scheduleExistingName = ""
	} else {
		a.service.SendTextScheduled(peer, text, when, a.scheduleReply, topicID, repeat)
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

func (a *App) scheduleTitle() string {
	if a.scheduleExistingID > 0 {
		return i18n.T("schedule.editTitle")
	}
	return i18n.T("schedule.title")
}

func (a *App) scheduleDialog() {
	ui.Dialog(a.scheduleOpen, func(panel ui.Element) {
		title := a.scheduleTitle()
		panel.Label(title)
		panel.Style(
			s.Width(s.Percent(92)), s.MaxWidth(620),
			s.Padding(20), s.Gap(10),
		)
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Text(title).Style(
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
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(10)).Children(func() {
			ui.Text(i18n.T("schedule.repeat")).Style(profileLabel)
			ui.Dynamic(func() {
				ui.MenuButton(a.repeatLabel(a.scheduleRepeat.Get()), a.openRepeatMenu)
			})
		})
		ui.Show(func() bool {
			return a.scheduleExistingID > 0 || a.scheduleMediaPath != ""
		}, func() {
			a.scheduleMediaRow()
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

func scheduleMediaName(media model.Media) string {
	if media.FileName != "" {
		return media.FileName
	}
	if media.Title != "" {
		return media.Title
	}
	switch media.Kind {
	case model.MediaPhoto:
		return i18n.T("chat.photo")
	case model.MediaVideo:
		return i18n.T("chat.video")
	case model.MediaVoice:
		return i18n.T("chat.voice")
	case model.MediaAudio:
		return i18n.T("chat.audio")
	default:
		return i18n.T("chat.file")
	}
}

func (a *App) scheduleMediaRow() {
	label := a.scheduleExistingName
	if a.scheduleMediaPath != "" {
		label = a.scheduleMediaName
	}
	if label == "" {
		label = i18n.T("schedule.noMedia")
	}
	buttonLabel := i18n.T("schedule.replaceMedia")
	if a.scheduleExistingMedia == model.MediaNone && a.scheduleMediaPath == "" {
		buttonLabel = i18n.T("schedule.addMedia")
	}
	ui.Row().Style(
		s.Width(s.Fill), s.MinHeight(40), s.Padding(6, 10), s.Gap(8),
		s.Align(s.Center), s.Radius(8), s.Background(s.Palette.Surface),
	).Children(func() {
		ui.Icon(iconAttach).Style(s.Width(18), s.Height(18), s.TextColor(s.Palette.TextMuted))
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(1)).Children(func() {
			ui.Text(i18n.T("schedule.media")).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
			ui.Text(label).Style(s.FontSize(13), s.SingleLine(true))
		})
		ui.Button(buttonLabel).Style(s.Height(30)).OnClick(a.pickScheduleMedia)
	})
}

func (a *App) pickScheduleMedia() {
	ctx := a.ctx
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Title:    i18n.T("schedule.replaceMedia"),
			Multiple: false,
		})
		if err != nil || len(paths) == 0 {
			return
		}
		if ctx == nil {
			return
		}
		ctx.Post(func() {
			a.scheduleMediaPath = paths[0]
			a.scheduleMediaName = filepath.Base(paths[0])
			a.scheduleErr.Set("")
		})
	}()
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
			label := i18n.DateLabel(m.Date, time.Now()) + " · " + i18n.ClockLabel(m.Date)
			if m.RepeatPeriod > 0 {
				label = a.repeatLabel(m.RepeatPeriod) + " · " + label
			}
			ui.Text(label).Style(scheduledDate)
			ui.Text(model.FirstLine(a.messagePreview(m), 140)).Style(scheduledTextStyle)
		})
		a.iconButtonElement(iconEdit, 30, func() { a.openReschedule(m) }).
			Label(i18n.T("schedule.reschedule"))
		a.iconButtonElement(iconSend, 30, func() { a.sendScheduledNow(m) }).
			Label(i18n.T("schedule.sendNow"))
		a.iconButtonElement(iconDelete, 30, func() { a.deleteScheduled(m) }).
			Label(i18n.T("schedule.delete"))
	})
}

func (a *App) repeatLabel(seconds int) string {
	switch seconds {
	case 0:
		return i18n.T("schedule.repeatNever")
	case 86400:
		return i18n.T("schedule.repeatDaily")
	case 7 * 86400:
		return i18n.T("schedule.repeatWeekly")
	case 30 * 86400:
		return i18n.T("schedule.repeatMonthly")
	}
	if seconds%86400 == 0 {
		return i18n.Tf("schedule.repeatDays", seconds/86400)
	}
	return i18n.Tf("schedule.repeatHours", maxInt(seconds/3600, 1))
}

func (a *App) openRepeatMenu(menu *ui.Menu) {
	styleMenu(menu)
	options := []struct {
		seconds int
		label   string
	}{
		{0, i18n.T("schedule.repeatNever")},
		{86400, i18n.T("schedule.repeatDaily")},
		{7 * 86400, i18n.T("schedule.repeatWeekly")},
		{30 * 86400, i18n.T("schedule.repeatMonthly")},
	}
	current := a.scheduleRepeat.Peek()
	for _, option := range options {
		option := option
		menu.Item(option.label).
			Radio(current == option.seconds).
			OnClick(func() { a.scheduleRepeat.Set(option.seconds) })
	}
}
