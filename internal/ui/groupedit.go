package appui

import (
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/i18n"
	"github.com/alimy/graem/internal/model"
)

func (a *App) openGroupEditor(peer *model.Peer) {
	if peer == nil || (!peer.IsGroup && !peer.IsChannel) {
		return
	}
	if !a.service.IsReady() {
		a.toast(i18n.T("auth.connecting"))
		return
	}
	a.groupPeer = peer.Key
	a.groupTitle.Set(peer.Title)
	a.groupAbout.Set(peer.Bio)
	a.groupErr.Set("")
	a.groupEditOpen.Set(true)
	if a.ctx != nil {
		a.ctx.After(50*time.Millisecond, func() {
			if a.groupEl.Valid() {
				a.groupEl.Focus()
			}
		})
	}
}

func (a *App) closeGroupEditor() {
	a.groupEditOpen.Set(false)
}

func (a *App) saveGroupInfo() {
	title := strings.TrimSpace(a.groupTitle.Peek())
	if title == "" {
		a.groupErr.Set(i18n.T("chat.titleRequired"))
		return
	}
	peer := a.reg.Peer(a.groupPeer)
	if peer == nil {
		a.groupErr.Set(i18n.T("chat.editFailed"))
		return
	}
	a.service.EditPeerInfo(peer, title, a.groupAbout.Peek())
	a.groupEditOpen.Set(false)
}

func (a *App) OnPeerInfo(peer model.PeerKey, title, about string) {
	p := a.reg.Peer(peer)
	if p == nil {
		return
	}
	p.Title = title
	p.Bio = about
	p.Touch()
	if d := a.reg.Dialog(peer); d != nil {
		d.Touch()
	}
	if a.hooks.Store != nil {
		a.hooks.Store.PersistPeers([]*model.Peer{p})
	}
}

func (a *App) groupEditDialog() {
	ui.Dialog(a.groupEditOpen, func(panel ui.Element) {
		title := i18n.T("chat.editGroup")
		if self := a.reg.Peer(a.groupPeer); self != nil && self.IsChannel {
			title = i18n.T("chat.editChannel")
		}
		panel.Label(title)
		panel.Style(s.Width(s.Percent(92)), s.MaxWidth(540), s.Padding(20), s.Gap(10))
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Text(title).Style(
				s.FontSize(19), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text), s.Grow(1),
			)
			a.iconButton(iconClose, 32, a.closeGroupEditor)
		})
		ui.Column().Style(s.Width(s.Fill), s.Gap(3)).Children(func() {
			ui.Text(i18n.T("chat.groupTitle")).Style(profileLabel)
			ui.TextInput(a.groupTitle).
				MaxLength(128).
				Style(profileField).
				Label(i18n.T("chat.groupTitle")).
				Ref(&a.groupEl)
		})
		ui.Column().Style(s.Width(s.Fill), s.Gap(3)).Children(func() {
			ui.Text(i18n.T("chat.groupAbout")).Style(profileLabel)
			area := ui.TextArea(a.groupAbout).
				Lines(3, 6).
				Style(scheduleField)
			area.Label(i18n.T("chat.groupAbout"))
		})
		ui.Show(func() bool { return a.groupErr.Get() != "" }, func() {
			ui.Text(func() string { return a.groupErr.Get() }).Style(profileError)
		})
		ui.Row().Style(s.Width(s.Fill), s.Justify(s.End), s.Gap(8), s.PaddingTop(4)).Children(func() {
			ui.Button(i18n.T("common.cancel")).OnClick(a.closeGroupEditor)
			ui.PrimaryButton(i18n.T("common.save")).OnClick(a.saveGroupInfo)
		})
	})
}
