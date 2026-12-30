package appui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/i18n"
	"github.com/alimy/graem/internal/model"
)

func (a *App) openRelated(peer *model.Peer, kind string) {
	if peer == nil || a.service == nil {
		return
	}
	a.relatedPeer = peer.Key
	a.relatedKind = kind
	if kind == "similar" {
		a.relatedTitle = i18n.T("chat.similarChannels")
	} else {
		a.relatedTitle = i18n.T("chat.commonChats")
	}
	a.relatedPeers.Set(nil)
	a.relatedErr.Set("")
	a.relatedOpen.Set(true)
	a.loadRelated()
}

func (a *App) closeRelated() {
	a.relatedOpen.Set(false)
	a.relatedGen++
	a.relatedLoading.Set(false)
}

func (a *App) loadRelated() {
	peer := a.reg.Peer(a.relatedPeer)
	if peer == nil || a.service == nil {
		return
	}
	a.relatedGen++
	gen := a.relatedGen
	kind := a.relatedKind
	a.relatedLoading.Set(true)
	a.relatedErr.Set("")
	go func() {
		var (
			peers []*model.Peer
			err   error
		)
		if kind == "similar" {
			peers, err = a.service.LoadSimilarChannels(peer)
		} else {
			peers, err = a.service.LoadCommonChats(peer)
		}
		a.postUI(func() {
			if gen != a.relatedGen || a.relatedPeer != peer.Key {
				return
			}
			a.relatedLoading.Set(false)
			if err != nil {
				a.relatedErr.Set(err.Error())
				return
			}
			a.applyPeers(peers, true)
			a.relatedPeers.Set(peers)
		})
	}()
}

func (a *App) relatedDialog() {
	ui.Dialog(a.relatedOpen, func(panel ui.Element) {
		panel.Label(a.relatedTitle)
		panel.Style(
			s.Width(s.Percent(92)), s.MaxWidth(480), s.Height(s.Percent(72)), s.MaxHeight(620),
			s.Padding(18), s.Gap(10),
		)
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Text(a.relatedTitle).Style(
				s.FontSize(19), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text), s.Grow(1),
			)
			a.iconButton(iconClose, 32, a.closeRelated)
		})
		ui.Dynamic(func() {
			a.relatedLoading.Get()
			a.relatedErr.Get()
			a.relatedPeers.Get()
			switch {
			case a.relatedLoading.Get():
				ui.Row().Style(s.Width(s.Fill), s.Height(150), s.Align(s.Center), s.Justify(s.Center), s.Gap(8)).Children(func() {
					ui.Spinner()
					ui.Text(i18n.T("chats.loading")).Style(searchHintText)
				})
			case a.relatedErr.Get() != "":
				ui.Column().Style(s.Width(s.Fill), s.Height(150), s.Align(s.Center), s.Justify(s.Center), s.Gap(8)).Children(func() {
					ui.Text(i18n.T("related.failed")).Style(s.FontSize(12), s.TextColor(s.Palette.Danger))
					ui.Text(a.relatedErr.Get()).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.MaxLines(2))
				})
			default:
				peers := a.relatedPeers.Get()
				if len(peers) == 0 {
					ui.Text(i18n.T("related.empty")).Style(searchHintText)
					return
				}
				ui.ScrollView().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(func() {
					ui.Column().Style(s.Width(s.Fill), s.Gap(2)).Children(func() {
						for _, peer := range peers {
							a.relatedRow(peer)
						}
					})
				})
			}
		})
	})
}

func (a *App) relatedRow(peer *model.Peer) {
	if peer == nil {
		return
	}
	ui.Row().Style(
		s.Width(s.Fill), s.Padding(8, 10), s.Gap(10), s.Align(s.Center), s.Radius(8),
		s.Hover(s.Background(s.Palette.SurfaceHover)), s.Cursor(s.CursorPointer),
	).Children(func() {
		a.avatarView(peer, 38)
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
			ui.Text(func() string { peer.Sig.Get(); return peer.DisplayName() }).Style(
				s.FontSize(13), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text), s.SingleLine(true),
			)
			ui.Text(func() string {
				peer.Sig.Get()
				if peer.Username != "" {
					return "@" + peer.Username
				}
				if peer.Members > 0 {
					return i18n.Tf("chat.members", peer.Members)
				}
				return ""
			}).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
		})
	}).OnClick(func() {
		a.closeRelated()
		a.openServicePeer(peer.Key)
	})
}
