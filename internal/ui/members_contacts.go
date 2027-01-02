package appui

import (
	"sort"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/i18n"
	"github.com/alimy/graem/internal/model"
)

func (a *App) openInviteContacts() {
	if a.membersInviteBusy.Peek() || !a.membersCanManage.Peek() {
		return
	}
	if a.service == nil || !a.service.IsReady() {
		a.toast(i18n.T("auth.connecting"))
		return
	}
	a.inviteContactsQuery.Set("")
	a.inviteContactsSel.Set(map[model.PeerKey]bool{})
	a.inviteContactsBusy.Set(false)
	a.inviteContactsErr.Set("")
	a.inviteContactsOpen.Set(true)
}

func (a *App) closeInviteContacts() {
	if a.inviteContactsBusy.Peek() {
		return
	}
	a.inviteContactsOpen.Set(false)
	a.inviteContactsQuery.Set("")
	a.inviteContactsSel.Set(map[model.PeerKey]bool{})
	a.inviteContactsErr.Set("")
}

func (a *App) invitableContacts() []*model.Peer {
	query := strings.ToLower(strings.TrimSpace(a.inviteContactsQuery.Get()))
	out := make([]*model.Peer, 0, len(a.reg.Peers))
	for _, peer := range a.reg.Peers {
		if peer == nil || peer.Kind != model.PeerUser || peer.IsSelf || peer.IsBot || !peer.IsContact {
			continue
		}
		if query != "" {
			name := strings.ToLower(peer.DisplayName())
			if !strings.Contains(name, query) &&
				!strings.Contains(strings.ToLower(peer.Username), query) &&
				!strings.Contains(strings.ToLower(peer.Phone), query) {
				continue
			}
		}
		out = append(out, peer)
	}
	sort.SliceStable(out, func(i, j int) bool {
		return strings.ToLower(out[i].DisplayName()) < strings.ToLower(out[j].DisplayName())
	})
	return out
}

func (a *App) toggleInviteContact(peer *model.Peer) {
	if peer == nil {
		return
	}
	a.inviteContactsSel.Update(func(current map[model.PeerKey]bool) map[model.PeerKey]bool {
		next := make(map[model.PeerKey]bool, len(current)+1)
		for key, on := range current {
			next[key] = on
		}
		next[peer.Key] = !next[peer.Key]
		return next
	})
}

func (a *App) confirmInviteContacts() {
	if a.inviteContactsBusy.Peek() {
		return
	}
	peer := a.reg.Peer(a.membersPeer)
	if peer == nil || a.service == nil {
		return
	}
	selected := a.inviteContactsSel.Peek()
	members := make([]*model.Peer, 0, len(selected))
	for _, contact := range a.invitableContacts() {
		if selected[contact.Key] {
			members = append(members, contact)
		}
	}
	if len(members) == 0 {
		return
	}
	a.inviteContactsBusy.Set(true)
	a.inviteContactsErr.Set("")
	go func() {
		err := a.service.InviteMembers(peer, members)
		a.postUI(func() {
			a.inviteContactsBusy.Set(false)
			if err != nil {
				a.inviteContactsErr.Set(i18n.T("chat.inviteContactsFailed") + ": " + err.Error())
				return
			}
			a.inviteContactsOpen.Set(false)
			a.inviteContactsQuery.Set("")
			a.inviteContactsSel.Set(map[model.PeerKey]bool{})
			a.toast(i18n.Tf("chat.membersInvited", len(members)))
			a.membersLoading.Set(true)
			a.service.LoadMembers(peer)
		})
	}()
}

func (a *App) inviteContactsDialog() {
	ui.Dialog(a.inviteContactsOpen, func(panel ui.Element) {
		panel.Label(i18n.T("chat.inviteContactsTitle"))
		panel.Style(
			s.Width(s.Percent(92)), s.MaxWidth(480),
			s.Height(s.Percent(68)), s.MaxHeight(600),
			s.Padding(18), s.Gap(10),
		)
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Text(i18n.T("chat.inviteContactsTitle")).Style(
				s.FontSize(19), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text), s.Grow(1),
			)
			a.iconButton(iconClose, 32, a.closeInviteContacts)
		})
		ui.TextInput(a.inviteContactsQuery).
			Placeholder(i18n.T("chat.inviteContactsSearch")).
			Style(forwardField).
			Label(i18n.T("chat.inviteContactsSearch"))
		ui.List(func() []*model.Peer { return a.invitableContacts() },
			func(p *model.Peer) string {
				if p == nil {
					return ""
				}
				return string(p.Key)
			},
			func(p *model.Peer, _ ui.ListRow) { a.inviteContactRow(p) }).
			EstimatedRowHeight(56).
			RowStyle(s.Of(s.Width(s.Fill), s.Height(56))).
			Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).
			Label(i18n.T("chat.inviteContactsTitle")).
			Children(func() {
				ui.Box().Style(s.Width(s.Fill), s.Padding(20), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
					ui.Text(i18n.T("chat.inviteContactsEmpty")).Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
				})
			})
		ui.Show(func() bool { return a.inviteContactsErr.Get() != "" }, func() {
			ui.Text(func() string { return a.inviteContactsErr.Get() }).Style(
				s.FontSize(12), s.TextColor(s.Palette.Danger), s.MaxLines(3),
			)
		})
		ui.Row().Style(s.Width(s.Fill), s.Justify(s.End), s.Gap(8)).Children(func() {
			ui.Button(i18n.T("common.cancel")).OnClick(a.closeInviteContacts)
			ui.PrimaryButton(func() string {
				return i18n.Tf("chat.inviteSelected", len(a.inviteContactsSel.Get()))
			}).Disabled(func() bool {
				return a.inviteContactsBusy.Get() || len(a.inviteContactsSel.Get()) == 0
			}).OnClick(a.confirmInviteContacts)
		})
	})
}

func (a *App) inviteContactRow(peer *model.Peer) {
	if peer == nil {
		return
	}
	ui.Row().Style(forwardRowStyle).Children(func() {
		ui.Dynamic(func() {
			on := a.inviteContactsSel.Get()[peer.Key]
			ui.Box().Style(
				s.Width(20), s.Height(20), s.Radius(5), s.Align(s.Center), s.Justify(s.Center),
				s.BorderWidth(1), s.BorderColor(func() s.Color {
					if on {
						return s.Palette.Accent
					}
					return s.Palette.Border
				}),
				s.Background(func() s.Color {
					if on {
						return s.Palette.Accent
					}
					return s.Transparent
				}),
			).Children(func() {
				if on {
					ui.Icon(iconCheck).Style(s.Width(14), s.Height(14), s.TextColor(s.Palette.AccentText))
				}
			})
		})
		ui.Box().Style(s.Width(36), s.Height(36), s.Radius(18)).Children(func() {
			a.avatarView(peer, 36)
		})
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
			ui.Text(func() string {
				peer.Sig.Get()
				return peer.DisplayName()
			}).Style(forwardName)
			sub := peer.Username
			if sub != "" {
				sub = "@" + sub
			}
			if peer.Phone != "" {
				if sub != "" {
					sub += " · "
				}
				sub += peer.Phone
			}
			if sub != "" {
				ui.Text(sub).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
			}
		})
	}).OnClick(func() { a.toggleInviteContact(peer) })
}
