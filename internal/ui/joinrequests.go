package appui

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/i18n"
	"github.com/alimy/graem/internal/model"
)

var (
	joinRowStyle = s.Of(
		s.Width(s.Fill), s.MinHeight(68), s.Padding(8, 12),
		s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(10),
		s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border),
	)
	joinAbout = s.Of(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
)

func (a *App) openJoinRequests(peer *model.Peer) {
	if peer == nil || !peer.IsChannel {
		return
	}
	a.joinPeer = peer.Key
	a.joinRequests.Set(nil)
	a.joinCount.Set(0)
	a.joinLoading.Set(true)
	a.joinOpen.Set(true)
	a.service.LoadJoinRequests(peer)
}

func (a *App) closeJoinRequests() {
	a.joinOpen.Set(false)
}

func (a *App) OnJoinRequests(peer model.PeerKey, requests []model.JoinRequest, count int) {
	if peer != a.joinPeer {
		return
	}
	peers := make([]*model.Peer, 0, len(requests))
	for _, request := range requests {
		if request.User != nil {
			peers = append(peers, request.User)
		}
	}
	if len(peers) > 0 {
		a.OnPeers(peers)
	}
	a.joinRequests.Set(requests)
	a.joinCount.Set(count)
	a.joinLoading.Set(false)
}

func (a *App) OnJoinRequestResolved(peer, user model.PeerKey, approved bool) {
	if peer != a.joinPeer {
		return
	}
	current := a.joinRequests.Peek()
	out := make([]model.JoinRequest, 0, len(current))
	for _, request := range current {
		if request.User != nil && request.User.Key != user {
			out = append(out, request)
		}
	}
	a.joinRequests.Set(out)
	if count := a.joinCount.Peek(); count > 0 {
		a.joinCount.Set(count - 1)
	}
	if approved {
		a.toast(i18n.T("chat.joinApproved"))
	} else {
		a.toast(i18n.T("chat.joinDeclined"))
	}
}

func (a *App) resolveJoinRequest(request model.JoinRequest, approve bool) {
	peer := a.reg.Peer(a.joinPeer)
	if peer == nil || request.User == nil {
		return
	}
	a.service.ResolveJoinRequest(peer, request.User, approve)
}

func (a *App) joinDialog() {
	ui.Dialog(a.joinOpen, func(panel ui.Element) {
		panel.Label(i18n.T("chat.joinRequests"))
		panel.Style(
			s.Width(s.Percent(92)), s.MaxWidth(500),
			s.Height(s.Percent(70)), s.MaxHeight(620),
			s.Padding(18), s.Gap(10),
		)
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(1)).Children(func() {
				ui.Text(i18n.T("chat.joinRequests")).Style(
					s.FontSize(19), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text),
				)
				ui.Text(func() string {
					if count := a.joinCount.Get(); count > 0 {
						return i18n.Tf("chat.joinCount", count)
					}
					return ""
				}).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
			})
			a.iconButton(iconClose, 32, a.closeJoinRequests)
		})
		ui.Box().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(func() {
			ui.Show(func() bool { return a.joinLoading.Get() }, func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(8)).Children(func() {
					ui.Spinner()
					ui.Text(i18n.T("chats.loading")).Style(searchHintText)
				})
			}, func() {
				ui.Show(func() bool { return len(a.joinRequests.Get()) == 0 }, func() {
					ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
						ui.Text(i18n.T("chat.noJoinRequests")).Style(searchHintText)
					})
				}, func() {
					ui.List(func() []model.JoinRequest { return a.joinRequests.Get() },
						func(request model.JoinRequest) string {
							if request.User == nil {
								return ""
							}
							return string(request.User.Key)
						},
						func(request model.JoinRequest, _ ui.ListRow) {
							a.joinRequestRow(request)
						}).
						EstimatedRowHeight(68).
						RowStyle(s.Of(s.Width(s.Fill), s.MinHeight(68))).
						Style(s.Width(s.Fill), s.Height(s.Fill)).
						Label(i18n.T("chat.joinRequests"))
				})
			})
		})
	})
}

func (a *App) joinRequestRow(request model.JoinRequest) {
	if request.User == nil {
		return
	}
	ui.Row().Style(joinRowStyle).Children(func() {
		a.avatarView(request.User, 36)
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
			ui.Text(func() string {
				request.User.Sig.Get()
				return request.User.DisplayName()
			}).Style(memberName)
			if request.About != "" {
				ui.Text(request.About).Style(joinAbout)
			}
			ui.Text(func() string {
				if request.Date.IsZero() {
					return ""
				}
				return model.DateLabel(request.Date, time.Now())
			}).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
		})
		a.iconButtonElement(iconCheck, 30, func() { a.resolveJoinRequest(request, true) }).
			Label(i18n.T("chat.acceptJoin"))
		a.iconButtonElement(iconClose, 30, func() { a.resolveJoinRequest(request, false) }).
			Label(i18n.T("chat.declineJoin"))
	})
}
