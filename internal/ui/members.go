package appui

import (
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/i18n"
	"github.com/alimy/graem/internal/model"
)

var (
	memberRowStyle = s.Of(
		s.Width(s.Fill), s.Height(54), s.Padding(8, 12),
		s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(10),
		s.Hover(s.Background(s.Palette.SurfaceHover)),
		s.Cursor(s.CursorPointer),
	)
	memberName = s.Of(s.FontSize(13), s.FontWeight(s.Semibold), s.SingleLine(true), s.Grow(1))
	memberSub  = s.Of(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
)

func (a *App) openMembers(peer *model.Peer) {
	if peer == nil || !peer.IsChannel {
		return
	}
	a.membersPeer = peer.Key
	a.members.Set(nil)
	a.membersCount.Set(0)
	a.membersLoading.Set(true)
	a.membersQuery.Set("")
	a.membersOpen.Set(true)
	a.service.LoadMembers(peer)
	if a.ctx != nil {
		a.ctx.After(50*time.Millisecond, func() {
			if a.membersEl.Valid() {
				a.membersEl.Focus()
			}
		})
	}
}

func (a *App) closeMembers() {
	a.membersOpen.Set(false)
}

func (a *App) OnMembers(peer model.PeerKey, members []*model.Peer, count int) {
	if peer != a.membersPeer {
		return
	}
	a.members.Set(members)
	a.membersCount.Set(count)
	a.membersLoading.Set(false)
}

func (a *App) filteredMembers() []*model.Peer {
	members := a.members.Get()
	query := strings.ToLower(strings.TrimSpace(a.membersQuery.Get()))
	if query == "" {
		return members
	}
	out := make([]*model.Peer, 0, len(members))
	for _, member := range members {
		if member == nil {
			continue
		}
		if strings.Contains(strings.ToLower(member.DisplayName()), query) ||
			strings.Contains(strings.ToLower(member.Username), query) {
			out = append(out, member)
		}
	}
	return out
}

func (a *App) removeMember(member *model.Peer) {
	peer := a.reg.Peer(a.membersPeer)
	if peer == nil || member == nil {
		return
	}
	a.confirmAction(i18n.T("chat.removeMember"), i18n.T("chat.removeMemberDetail"), i18n.T("common.delete"), func() {
		a.removeMemberNow(peer, member)
	})
}

func (a *App) removeMemberNow(peer, member *model.Peer) {
	if peer == nil || member == nil {
		return
	}
	a.service.RemoveMember(peer, member)
}

func (a *App) OnMemberRemoved(peer, member model.PeerKey) {
	if peer != a.membersPeer {
		return
	}
	current := a.members.Peek()
	out := make([]*model.Peer, 0, len(current))
	for _, candidate := range current {
		if candidate != nil && candidate.Key != member {
			out = append(out, candidate)
		}
	}
	a.members.Set(out)
	if count := a.membersCount.Peek(); count > 0 {
		a.membersCount.Set(count - 1)
	}
	a.toast(i18n.T("chat.memberRemoved"))
}

func (a *App) openMember(member *model.Peer) {
	if member == nil {
		return
	}
	a.membersOpen.Set(false)
	a.infoOpen.Set(false)
	a.narrowChat.Set(true)
	a.selected.Set(string(member.Key))
}

func (a *App) membersDialog() {
	ui.Dialog(a.membersOpen, func(panel ui.Element) {
		panel.Label(i18n.T("chat.membersList"))
		panel.Style(
			s.Width(s.Percent(92)), s.MaxWidth(480),
			s.Height(s.Percent(70)), s.MaxHeight(620),
			s.Padding(18), s.Gap(10),
		)
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(1)).Children(func() {
				ui.Text(i18n.T("chat.membersList")).Style(
					s.FontSize(19), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text),
				)
				ui.Text(func() string {
					if count := a.membersCount.Get(); count > 0 {
						return i18n.Tf("chat.members", count)
					}
					return ""
				}).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
			})
			a.iconButton(iconClose, 32, a.closeMembers)
		})
		ui.TextInput(a.membersQuery).
			Placeholder(i18n.T("chat.searchMembers")).
			Style(searchDialogField).
			Label(i18n.T("chat.searchMembers")).
			Ref(&a.membersEl)
		ui.Box().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(func() {
			ui.Show(func() bool { return a.membersLoading.Get() }, func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(8)).Children(func() {
					ui.Spinner()
					ui.Text(i18n.T("chats.loading")).Style(searchHintText)
				})
			}, func() {
				ui.List(func() []*model.Peer { return a.filteredMembers() },
					func(member *model.Peer) string {
						if member == nil {
							return ""
						}
						return string(member.Key)
					},
					func(member *model.Peer, _ ui.ListRow) {
						a.memberRow(member)
					}).
					EstimatedRowHeight(54).
					RowStyle(s.Of(s.Width(s.Fill), s.Height(54))).
					Style(s.Width(s.Fill), s.Height(s.Fill)).
					Label(i18n.T("chat.membersList")).
					Children(func() {
						ui.Text(i18n.T("chats.noResults")).Style(searchHintText)
					})
			})
		})
	})
}

func (a *App) memberRow(member *model.Peer) {
	if member == nil {
		return
	}
	row := ui.Row().Style(memberRowStyle)
	row.Children(func() {
		a.avatarView(member, 36)
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
			ui.Text(func() string {
				member.Sig.Get()
				return member.DisplayName()
			}).Style(memberName)
			ui.Text(func() string {
				member.Sig.Get()
				if member.Username != "" {
					return "@" + member.Username
				}
				return member.Phone
			}).Style(memberSub)
		})
	})
	row.OnClick(func() { a.openMember(member) })
	row.ContextMenu(func(menu *ui.Menu) {
		if self := a.reg.Self; self != nil && member.Key == self.Key {
			return
		}
		menu.Item(i18n.T("chat.removeMember")).Danger().OnClick(func() { a.removeMember(member) })
	})
}
