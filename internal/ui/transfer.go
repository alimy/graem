package appui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/i18n"
	"github.com/alimy/graem/internal/model"
)

func (a *App) openTransfer(member *model.Peer) {
	peer := a.reg.Peer(a.membersPeer)
	if peer == nil || member == nil || !peer.IsCreator || member.IsCreator {
		return
	}
	a.transferPeer = peer.Key
	a.transferTarget = member.Key
	a.transferPassword.Set("")
	a.transferErr.Set("")
	a.transferBusy.Set(false)
	a.transferOpen.Set(true)
}

func (a *App) closeTransfer() {
	a.transferOpen.Set(false)
	a.transferPassword.Set("")
	a.transferErr.Set("")
}

func (a *App) confirmTransfer() {
	if a.transferBusy.Peek() || a.service == nil {
		return
	}
	peer := a.reg.Peer(a.transferPeer)
	member := a.reg.Peer(a.transferTarget)
	if peer == nil || member == nil {
		a.closeTransfer()
		return
	}
	password := a.transferPassword.Peek()
	a.transferBusy.Set(true)
	a.transferErr.Set("")
	go func() {
		err := a.service.TransferChatOwner(peer, member, password)
		a.postUI(func() {
			a.transferBusy.Set(false)
			if err != nil {
				a.transferErr.Set(err.Error())
				return
			}
			a.closeTransfer()
			a.toast(i18n.T("chat.transferOwnerDone"))
		})
	}()
}

func (a *App) transferDialog() {
	ui.Dialog(a.transferOpen, func(panel ui.Element) {
		panel.Label(i18n.T("chat.transferOwner"))
		panel.Style(s.Width(420), s.MaxWidth(s.Percent(92)), s.Padding(18), s.Gap(12))
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Text(i18n.T("chat.transferOwner")).Style(
				s.FontSize(19), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text), s.Grow(1),
			)
			a.iconButton(iconClose, 32, a.closeTransfer)
		})
		ui.Text(func() string {
			member := a.reg.Peer(a.transferTarget)
			if member == nil {
				return ""
			}
			member.Sig.Get()
			return i18n.Tf("chat.transferOwnerConfirm", member.DisplayName())
		}).Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
		ui.TextInput(a.transferPassword).
			Placeholder(i18n.T("chat.transferOwnerPassword")).
			Password(true).
			Label(i18n.T("chat.transferOwnerPassword")).
			Style(profileField)
		ui.Show(func() bool { return a.transferErr.Get() != "" }, func() {
			ui.Text(func() string { return a.transferErr.Get() }).Style(
				s.FontSize(12), s.TextColor(s.Palette.Danger), s.MaxLines(2),
			)
		})
		ui.Row().Style(s.Width(s.Fill), s.Justify(s.End), s.Gap(8)).Children(func() {
			ui.Button(i18n.T("common.cancel")).OnClick(a.closeTransfer)
			ui.PrimaryButton(i18n.T("chat.transferOwner")).
				Disabled(func() bool { return a.transferBusy.Get() }).
				OnClick(a.confirmTransfer)
		})
	})
}
