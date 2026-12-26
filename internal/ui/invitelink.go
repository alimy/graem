package appui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/i18n"
	"github.com/alimy/graem/internal/model"
)

func (a *App) openInviteLinkDialog(peer *model.Peer) {
	if peer == nil {
		return
	}
	a.inviteLinkPeer = peer
	a.inviteLinkValue.Set("")
	a.inviteLinkErr.Set("")
	a.inviteLinkLoading.Set(true)
	a.inviteLinkOpen.Set(true)
	go func() {
		link, err := a.service.ExportInviteLink(peer)
		a.postUI(func() {
			a.inviteLinkLoading.Set(false)
			if err != nil {
				a.inviteLinkErr.Set(err.Error())
				return
			}
			a.inviteLinkValue.Set(link)
		})
	}()
}

func (a *App) closeInviteLinkDialog() {
	a.inviteLinkOpen.Set(false)
	a.inviteLinkLoading.Set(false)
	a.inviteLinkErr.Set("")
	a.inviteLinkValue.Set("")
	a.inviteLinkPeer = nil
}

func (a *App) inviteLinkDialog() {
	ui.Dialog(a.inviteLinkOpen, func(panel ui.Element) {
		panel.Label(i18n.T("chat.inviteLink"))
		panel.Style(s.Width(s.Percent(92)), s.MaxWidth(480), s.Padding(18), s.Gap(10))
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Text(i18n.T("chat.inviteLink")).Style(
				s.FontSize(18), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text), s.Grow(1),
			)
			a.iconButton(iconClose, 32, a.closeInviteLinkDialog)
		})
		ui.Text(func() string {
			if a.inviteLinkPeer == nil {
				return ""
			}
			return a.inviteLinkPeer.DisplayName()
		}).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
		ui.Dynamic(func() {
			if a.inviteLinkLoading.Get() {
				ui.Row().Style(s.Width(s.Fill), s.Height(64), s.Align(s.Center), s.Justify(s.Center), s.Gap(8)).Children(func() {
					ui.Spinner()
					ui.Text(i18n.T("preview.loading")).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
				})
				return
			}
			if errText := a.inviteLinkErr.Get(); errText != "" {
				ui.Column().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
					ui.Text(i18n.T("chat.inviteLinkFailed")).Style(s.FontSize(12), s.TextColor(s.Palette.Danger))
					ui.Text(errText).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.MaxLines(2))
				})
				return
			}
			link := a.inviteLinkValue.Get()
			if link == "" {
				return
			}
			ui.Box().Style(
				s.Width(s.Fill), s.Padding(10), s.Radius(6),
				s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
			).Children(func() {
				ui.Text(link).Selectable().Style(s.FontSize(12), s.TextColor(s.Palette.Text), s.Font("monospace"))
			})
			ui.Row().Style(s.Width(s.Fill), s.Justify(s.End), s.Gap(8)).Children(func() {
				ui.Button(i18n.T("common.cancel")).OnClick(a.closeInviteLinkDialog)
				ui.PrimaryButton(i18n.T("chat.copyInvite")).OnClick(func() {
					if a.ctx != nil {
						a.ctx.WriteClipboard(link)
					}
					a.toast(i18n.T("chat.inviteCopied"))
				})
			})
		})
	})
}
