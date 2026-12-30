package appui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/i18n"
	"github.com/alimy/graem/internal/model"
)

func (a *App) openRestricted(peer *model.Peer) {
	if peer == nil || peer.Kind != model.PeerChannel || a.service == nil {
		return
	}
	a.restrictedPeer = peer.Key
	a.restrictedPeers.Set(nil)
	a.restrictedErr.Set("")
	a.restrictedOpen.Set(true)
	a.loadRestricted()
}

func (a *App) closeRestricted() {
	a.restrictedOpen.Set(false)
	a.restrictedLoading.Set(false)
}

func (a *App) loadRestricted() {
	peer := a.reg.Peer(a.restrictedPeer)
	if peer == nil || a.service == nil {
		return
	}
	a.restrictedLoading.Set(true)
	a.restrictedErr.Set("")
	go func() {
		peers, err := a.service.LoadRestrictedMembers(peer)
		a.postUI(func() {
			if a.restrictedPeer != peer.Key {
				return
			}
			a.restrictedLoading.Set(false)
			if err != nil {
				a.restrictedErr.Set(err.Error())
				return
			}
			a.applyPeers(peers, true)
			a.restrictedPeers.Set(peers)
		})
	}()
}

func (a *App) unbanMember(member *model.Peer) {
	peer := a.reg.Peer(a.restrictedPeer)
	if peer == nil || member == nil || a.service == nil {
		return
	}
	go func() {
		err := a.service.UnbanMember(peer, member)
		a.postUI(func() {
			if err != nil {
				a.toast(i18n.T("restricted.unbanFailed") + ": " + err.Error())
				return
			}
			current := a.restrictedPeers.Peek()
			out := make([]*model.Peer, 0, len(current))
			for _, item := range current {
				if item != nil && item.Key != member.Key {
					out = append(out, item)
				}
			}
			a.restrictedPeers.Set(out)
			member.Blocked = false
			member.Touch()
			a.toast(i18n.T("restricted.unbanned"))
		})
	}()
}

func (a *App) restrictedDialog() {
	ui.Dialog(a.restrictedOpen, func(panel ui.Element) {
		panel.Label(i18n.T("chat.restrictedMembers"))
		panel.Style(
			s.Width(s.Percent(92)), s.MaxWidth(460), s.Height(s.Percent(70)), s.MaxHeight(600),
			s.Padding(18), s.Gap(10),
		)
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Text(i18n.T("chat.restrictedMembers")).Style(
				s.FontSize(19), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text), s.Grow(1),
			)
			a.iconButton(iconClose, 32, a.closeRestricted)
		})
		ui.Dynamic(func() {
			a.restrictedLoading.Get()
			a.restrictedErr.Get()
			a.restrictedPeers.Get()
			switch {
			case a.restrictedLoading.Get():
				ui.Row().Style(s.Width(s.Fill), s.Height(140), s.Align(s.Center), s.Justify(s.Center), s.Gap(8)).Children(func() {
					ui.Spinner()
					ui.Text(i18n.T("chats.loading")).Style(searchHintText)
				})
			case a.restrictedErr.Get() != "":
				ui.Column().Style(s.Width(s.Fill), s.Height(140), s.Align(s.Center), s.Justify(s.Center), s.Gap(8)).Children(func() {
					ui.Text(i18n.T("restricted.failed")).Style(s.FontSize(12), s.TextColor(s.Palette.Danger))
					ui.Text(a.restrictedErr.Get()).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.MaxLines(2))
					ui.Button(i18n.T("stats.refresh")).Style(s.Height(28)).OnClick(a.loadRestricted)
				})
			default:
				peers := a.restrictedPeers.Get()
				if len(peers) == 0 {
					ui.Text(i18n.T("restricted.empty")).Style(searchHintText)
					return
				}
				ui.ScrollView().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(func() {
					ui.Column().Style(s.Width(s.Fill), s.Gap(2)).Children(func() {
						for _, member := range peers {
							member := member
							ui.Row().Style(
								s.Width(s.Fill), s.Padding(6, 10), s.Gap(10), s.Align(s.Center), s.Radius(8),
								s.Background(s.Palette.Surface),
							).Children(func() {
								a.avatarView(member, 34)
								ui.Text(func() string {
									member.Sig.Get()
									return member.DisplayName()
								}).Style(
									s.FontSize(13), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text),
									s.Grow(1), s.MinWidth(0), s.SingleLine(true),
								)
								ui.Button(i18n.T("restricted.unban")).Style(s.Height(28)).
									OnClick(func() { a.unbanMember(member) })
							})
						}
					})
				})
			}
		})
	})
}
