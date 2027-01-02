package appui

import (
	"fmt"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/i18n"
	"github.com/alimy/graem/internal/model"
)

func (a *App) openCallRating(peer *model.Peer, seconds int) {
	if peer == nil || seconds <= 0 {
		return
	}
	a.callRatingPeer.Set(peer)
	a.callRatingStars.Set(0)
	a.callRatingComment.Set("")
	a.callRatingBusy.Set(false)
	a.callRatingErr.Set("")
	a.callRatingOpen.Set(true)
}

func (a *App) closeCallRating() {
	if a.callRatingBusy.Peek() {
		return
	}
	a.callRatingOpen.Set(false)
	a.callRatingPeer.Set(nil)
	a.callRatingStars.Set(0)
	a.callRatingComment.Set("")
	a.callRatingErr.Set("")
}

func (a *App) submitCallRating() {
	peer := a.callRatingPeer.Peek()
	stars := a.callRatingStars.Peek()
	if peer == nil || stars <= 0 || a.callRatingBusy.Peek() || a.service == nil {
		return
	}
	comment := strings.TrimSpace(a.callRatingComment.Peek())
	a.callRatingBusy.Set(true)
	a.callRatingErr.Set("")
	go func() {
		err := a.service.SetCallRating(peer, stars, comment)
		a.postUI(func() {
			a.callRatingBusy.Set(false)
			if err != nil {
				a.callRatingErr.Set(i18n.T("call.rateFailed") + ": " + err.Error())
				return
			}
			a.callRatingOpen.Set(false)
			a.callRatingPeer.Set(nil)
			a.callRatingStars.Set(0)
			a.callRatingComment.Set("")
			a.toast(i18n.T("call.rateThanks"))
		})
	}()
}

func (a *App) callRatingDialog() {
	ui.Dialog(a.callRatingOpen, func(panel ui.Element) {
		panel.Label(i18n.T("call.rateTitle"))
		panel.Style(s.Width(360), s.MaxWidth(s.Percent(92)), s.Padding(20), s.Gap(12))
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Text(i18n.T("call.rateTitle")).Style(
				s.FontSize(19), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text), s.Grow(1),
			)
			a.iconButton(iconClose, 32, a.closeCallRating)
		})
		ui.Dynamic(func() {
			peer := a.callRatingPeer.Get()
			if peer == nil {
				return
			}
			peer.Sig.Get()
			ui.Text(peer.DisplayName()).Style(s.FontSize(15), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text))
		})
		ui.Row().Style(s.Width(s.Fill), s.Justify(s.Center), s.Gap(6)).Children(func() {
			for i := 1; i <= 5; i++ {
				stars := i
				ui.Box().Style(
					s.Width(42), s.Height(42), s.Radius(21), s.Align(s.Center), s.Justify(s.Center),
					s.Cursor(s.CursorPointer),
					s.Background(func() s.Color {
						if a.callRatingStars.Get() >= stars {
							return s.Palette.Accent.Alpha(0.2)
						}
						return s.Palette.Surface
					}),
				).Label(fmt.Sprintf("%d", stars)).Tooltip(fmt.Sprintf("%d", stars)).Focusable().Role(ui.RoleButton).
					Children(func() {
						ui.Text(func() string {
							if a.callRatingStars.Get() >= stars {
								return "★"
							}
							return "☆"
						}).Style(s.FontSize(22), s.TextColor(s.Palette.Accent))
					}).OnClick(func() { a.callRatingStars.Set(stars) })
			}
		})
		ui.TextArea(a.callRatingComment).
			Placeholder(i18n.T("call.rateComment")).
			MaxLength(512).
			Lines(2, 4).
			Style(
				s.Width(s.Fill), s.MinHeight(56), s.Padding(8, 10), s.FontSize(13), s.Radius(6),
				s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
			).
			Label(i18n.T("call.rateComment"))
		ui.Show(func() bool { return a.callRatingErr.Get() != "" }, func() {
			ui.Text(func() string { return a.callRatingErr.Get() }).Style(
				s.FontSize(12), s.TextColor(s.Palette.Danger), s.MaxLines(3),
			)
		})
		ui.Row().Style(s.Width(s.Fill), s.Justify(s.End), s.Gap(8)).Children(func() {
			ui.Button(i18n.T("call.rateSkip")).OnClick(a.closeCallRating)
			ui.PrimaryButton(i18n.T("call.rateSend")).
				Disabled(func() bool { return a.callRatingStars.Get() <= 0 || a.callRatingBusy.Get() }).
				OnClick(a.submitCallRating)
		})
	})
}
