package appui

import (
	"strings"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/i18n"
)

func (a *App) openRecord(kind string) {
	if kind != "video" {
		kind = "voice"
	}
	if a.service == nil || !a.service.IsReady() {
		a.toast(i18n.T("auth.connecting"))
		return
	}
	a.recordKind.Set(kind)
	a.recordOpen.Set(true)
}

func (a *App) closeRecord() {
	a.recordOpen.Set(false)
}

func (a *App) chooseRecordFallback() {
	kind := a.recordKind.Peek()
	a.closeRecord()
	if kind == "video" {
		a.attachVideo()
		return
	}
	a.attachAudio()
}

func (a *App) attachVideo() {
	peer := a.selectedPeer()
	if peer == nil || a.service == nil {
		return
	}
	ctx := a.ctx
	caption := strings.TrimSpace(a.draft.Peek())
	reply := 0
	if m := a.replyTo.Peek(); m != nil {
		reply = m.ID
	}
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Title: i18n.T("chat.attach.video"),
			Filters: []mygo.FileFilter{{
				Name:       "Videos",
				Extensions: []string{"mp4", "mov", "webm", "mkv"},
				MIMETypes:  []string{"video/*"},
			}},
		})
		if err != nil || len(paths) == 0 {
			return
		}
		ctx.Post(func() {
			current := a.selectedPeer()
			if current == nil {
				return
			}
			a.openUploadPreview(current, paths[:1], false, caption, reply, a.topicIDFor(current))
		})
	}()
}

func (a *App) recordDialog() {
	ui.Dialog(a.recordOpen, func(panel ui.Element) {
		panel.Label(i18n.T("record.title"))
		panel.Style(s.Width(400), s.MaxWidth(s.Percent(92)), s.Padding(20), s.Gap(12))
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Text(func() string { return i18n.T("record." + a.recordKind.Get()) }).Style(
				s.FontSize(19), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text), s.Grow(1),
			)
			a.iconButton(iconClose, 32, a.closeRecord)
		})
		ui.Text(func() string { return i18n.T("record." + a.recordKind.Get() + "Hint") }).Style(
			s.FontSize(13), s.TextColor(s.Palette.TextMuted), s.LineHeight(1.4),
		)
		ui.Row().Style(s.Width(s.Fill), s.Justify(s.End), s.Gap(8), s.PaddingTop(4)).Children(func() {
			ui.Button(i18n.T("common.cancel")).OnClick(a.closeRecord)
			ui.PrimaryButton(i18n.T("record.chooseFile")).OnClick(a.chooseRecordFallback)
		})
	})
}
