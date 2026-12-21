package appui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/i18n"
	"github.com/alimy/graem/internal/model"
)

func (a *App) openTranslation(m *model.Message) {
	if m == nil || m.ID <= 0 || m.Text == "" {
		return
	}
	peer := a.reg.Peer(m.Peer)
	if peer == nil {
		return
	}
	a.translationMsg = m
	a.translationText.Set("")
	a.translationErr.Set("")
	a.translationLoading.Set(true)
	a.translationOpen.Set(true)
	lang := string(i18n.Resolve(a.cfg.Language))
	go func() {
		text, err := a.service.TranslateMessage(peer, m.ID, lang)
		post := func(fn func()) {
			if a.ctx != nil {
				a.ctx.Post(fn)
				return
			}
			fn()
		}
		post(func() {
			if !a.translationOpen.Peek() || a.translationMsg != m {
				return
			}
			a.translationLoading.Set(false)
			if err != nil {
				a.translationErr.Set(err.Error())
				return
			}
			a.translationText.Set(text)
		})
	}()
}

func (a *App) closeTranslation() {
	a.translationOpen.Set(false)
	a.translationLoading.Set(false)
	a.translationText.Set("")
	a.translationErr.Set("")
	a.translationMsg = nil
}

func (a *App) translationDialog() {
	ui.Dialog(a.translationOpen, func(panel ui.Element) {
		panel.Label(i18n.T("chat.translation"))
		panel.Style(
			s.Width(s.Percent(92)), s.MaxWidth(520),
			s.MaxHeight(s.Percent(72)), s.Padding(18), s.Gap(10),
		)
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Text(i18n.T("chat.translation")).Style(
				s.FontSize(18), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text), s.Grow(1),
			)
			a.iconButton(iconClose, 32, a.closeTranslation)
		})
		ui.Text(func() string {
			if a.translationMsg == nil {
				return ""
			}
			return model.FirstLine(a.translationMsg.Text, 160)
		}).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.MaxLines(2))
		ui.Show(func() bool { return a.translationLoading.Get() }, func() {
			ui.Row().Style(s.Width(s.Fill), s.Padding(12), s.Align(s.Center), s.Gap(8)).Children(func() {
				ui.Spinner()
				ui.Text(i18n.T("chat.translating")).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
			})
		}, func() {
			ui.Show(func() bool { return a.translationErr.Get() != "" }, func() {
				ui.Column().Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
					ui.Text(i18n.T("chat.translationFailed")).Style(s.FontSize(12), s.TextColor(s.Palette.Danger))
					ui.Text(func() string { return a.translationErr.Get() }).Style(
						s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.MaxLines(3),
					)
				})
			}, func() {
				ui.ScrollView().Style(s.Width(s.Fill), s.MaxHeight(360)).Children(func() {
					ui.Text(func() string { return a.translationText.Get() }).Selectable().Style(
						s.FontSize(14), s.LineHeight(1.45), s.TextColor(s.Palette.Text),
					)
				})
			})
		})
	})
}
