package appui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/i18n"
	"github.com/alimy/graem/internal/model"
)

func (a *App) openBlockedUsers() {
	a.blockedOpen.Set(true)
	if a.service != nil {
		a.service.LoadBlockedPeers()
	}
}

func (a *App) closeBlockedUsers() {
	a.blockedOpen.Set(false)
}

func (a *App) blockedPeers() []*model.Peer {
	a.blockedRev.Get()
	out := make([]*model.Peer, 0)
	for _, peer := range a.reg.Peers {
		if peer != nil && peer.Blocked {
			out = append(out, peer)
		}
	}
	return out
}

func (a *App) blockedUsersDialog() {
	ui.Dialog(a.blockedOpen, func(panel ui.Element) {
		panel.Label(i18n.T("settings.blockedUsers"))
		panel.Style(
			s.Width(s.Percent(92)), s.MaxWidth(460), s.Height(s.Percent(70)), s.MaxHeight(600),
			s.Padding(18), s.Gap(10),
		)
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(1)).Children(func() {
				ui.Text(i18n.T("settings.blockedUsers")).Style(
					s.FontSize(19), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text),
				)
				ui.Text(i18n.T("settings.blockedHint")).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
			})
			a.iconButton(iconClose, 32, a.closeBlockedUsers)
		})
		ui.Dynamic(func() {
			peers := a.blockedPeers()
			if len(peers) == 0 {
				ui.Text(i18n.T("settings.blockedEmpty")).Style(searchHintText)
				return
			}
			ui.ScrollView().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.Gap(2)).Children(func() {
					for _, peer := range peers {
						peer := peer
						ui.Row().Style(
							s.Width(s.Fill), s.Padding(6, 10), s.Gap(10), s.Align(s.Center), s.Radius(8),
							s.Background(s.Palette.Surface),
						).Children(func() {
							a.avatarView(peer, 34)
							ui.Text(func() string { peer.Sig.Get(); return peer.DisplayName() }).Style(
								s.FontSize(13), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text),
								s.Grow(1), s.MinWidth(0), s.SingleLine(true),
							)
							ui.Button(i18n.T("contacts.unblock")).Style(s.Height(28)).
								OnClick(func() { a.toggleBlockPeer(peer) })
						})
					}
				})
			})
		})
	})
}
