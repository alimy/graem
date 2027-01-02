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
	if peer == nil || peer.Kind != model.PeerChannel {
		return
	}
	a.membersPeer = peer.Key
	a.members.Set(nil)
	a.membersCount.Set(0)
	a.membersLoading.Set(true)
	a.membersQuery.Set("")
	a.membersCanManage.Set(false)
	a.membersInviteUser.Set("")
	a.membersInviteBusy.Set(false)
	a.membersInviteErr.Set("")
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

func (a *App) OnMembers(peer model.PeerKey, members []*model.Peer, count int, canManage bool) {
	if peer == a.searchFromPeer {
		a.searchFromList.Set(members)
		a.searchFromLoading.Set(false)
	}
	if peer != a.membersPeer {
		return
	}
	a.members.Set(members)
	a.membersCount.Set(count)
	a.membersCanManage.Set(canManage)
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
	a.setInfoOpen(false)
	a.narrowChat.Set(true)
	if a.selected.Peek() != string(member.Key) {
		a.rememberChatForBack()
		a.chatBackPreserve = true
	}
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
		ui.Show(func() bool { return a.membersCanManage.Get() }, func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Gap(6), s.Align(s.Center)).Children(func() {
					ui.TextInput(a.membersInviteUser).
						Placeholder(i18n.T("chat.inviteMemberPlaceholder")).
						OnSubmit(a.inviteMemberByUsername).
						Style(searchDialogField).
						Label(i18n.T("chat.inviteMemberPlaceholder"))
					ui.PrimaryButton(i18n.T("chat.inviteMember")).
						Style(s.Height(32), s.NoShrink(true)).
						Disabled(func() bool {
							return a.membersInviteBusy.Get() || strings.TrimSpace(a.membersInviteUser.Get()) == ""
						}).
						OnClick(a.inviteMemberByUsername)
				})
				ui.Row().Style(s.Width(s.Fill), s.Justify(s.Start)).Children(func() {
					ui.Button(i18n.T("chat.inviteFromContacts")).Style(s.Height(28), s.FontSize(11)).
						OnClick(a.openInviteContacts)
				})
				ui.Show(func() bool { return a.membersInviteErr.Get() != "" }, func() {
					ui.Text(func() string { return a.membersInviteErr.Get() }).Style(
						s.FontSize(12), s.TextColor(s.Palette.Danger),
					)
				})
			})
		})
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
				switch {
				case member.IsCreator:
					return i18n.T("chat.roleOwner")
				case member.IsAdmin && member.AdminRank != "":
					return member.AdminRank
				case member.IsAdmin:
					return i18n.T("chat.roleAdmin")
				case member.Username != "":
					return "@" + member.Username
				default:
					return member.Phone
				}
			}).Style(memberSub)
		})
	})
	row.OnClick(func() { a.openMember(member) })
	row.ContextMenu(func(menu *ui.Menu) {
		styleMenu(menu)
		if self := a.reg.Self; self != nil && member.Key == self.Key {
			return
		}
		peer := a.reg.Peer(a.membersPeer)
		if peer != nil && peer.IsCreator && !member.IsCreator {
			a.menuItem(menu, i18n.T("chat.transferOwner"), iconInfo).OnClick(func() { a.openTransfer(member) })
			menu.Separator()
		}
		if peer != nil && a.membersCanManage.Get() && !member.IsCreator {
			if member.IsAdmin {
				a.menuItem(menu, i18n.T("chat.editAdmin"), iconEdit).OnClick(func() { a.openAdminEditor(member) })
				a.menuItem(menu, i18n.T("chat.dismissAdmin"), iconDelete).Danger().
					OnClick(func() { a.dismissAdmin(member) })
			} else {
				a.menuItem(menu, i18n.T("chat.promote"), iconUser).OnClick(func() { a.openAdminEditor(member) })
				a.menuSubmenu(menu, i18n.T("chat.restrictMember"), iconLock, func(sub *ui.Menu) {
					for _, option := range []struct {
						label    string
						duration time.Duration
					}{
						{i18n.T("chat.restrict10m"), 10 * time.Minute},
						{i18n.T("chat.restrict1h"), time.Hour},
						{i18n.T("chat.restrict1d"), 24 * time.Hour},
						{i18n.T("chat.restrict1w"), 7 * 24 * time.Hour},
						{i18n.T("chat.restrictForever"), 0},
					} {
						opt := option
						sub.Item(opt.label).OnClick(func() { a.restrictMember(member, opt.duration) })
					}
				})
			}
			menu.Separator()
		}
		a.menuItem(menu, i18n.T("chat.removeMember"), iconDelete).Danger().
			IconColor(s.Palette.Danger).
			OnClick(func() { a.removeMember(member) })
	})
}

func (a *App) memberByKey(key model.PeerKey) *model.Peer {
	for _, member := range a.members.Peek() {
		if member != nil && member.Key == key {
			return member
		}
	}
	return nil
}

func (a *App) openAdminEditor(member *model.Peer) {
	peer := a.reg.Peer(a.membersPeer)
	if peer == nil || member == nil || member.IsCreator || !a.membersCanManage.Peek() {
		return
	}
	if !a.service.IsReady() {
		a.toast(i18n.T("auth.connecting"))
		return
	}
	a.promotePeer = peer.Key
	a.promoteMember = member.Key
	a.promoteEditing = member.IsAdmin
	rights := model.DefaultAdminRights()
	if member.IsAdmin {
		rights = member.AdminRights
	}
	a.promoteRank.Set(member.AdminRank)
	a.promoteChange.Set(rights.ChangeInfo)
	a.promoteDelete.Set(rights.DeleteMessages)
	a.promoteBan.Set(rights.BanUsers)
	a.promoteInvite.Set(rights.InviteUsers)
	a.promotePin.Set(rights.PinMessages)
	a.promoteCall.Set(rights.ManageCall)
	a.promotePost.Set(rights.PostMessages)
	a.promoteEdit.Set(rights.EditMessages)
	a.promoteAddAdmins.Set(rights.AddAdmins)
	a.promoteAnonymous.Set(rights.Anonymous)
	a.promoteTopics.Set(rights.ManageTopics)
	a.promotePostStories.Set(rights.PostStories)
	a.promoteEditStories.Set(rights.EditStories)
	a.promoteDelStories.Set(rights.DeleteStories)
	a.promoteDirect.Set(rights.ManageDirectMessages)
	a.promoteRanks.Set(rights.ManageRanks)
	a.promoteLinked.Set(rights.ManageLinkedPeers)
	a.promoteWelcome.Set(rights.ManageWelcomeMessages)
	a.promoteOpen.Set(true)
}

func (a *App) closeAdminEditor() {
	a.promoteOpen.Set(false)
}

func (a *App) saveAdminEditor() {
	member := a.memberByKey(a.promoteMember)
	peer := a.reg.Peer(a.promotePeer)
	if member == nil || peer == nil {
		a.promoteOpen.Set(false)
		return
	}
	if !a.service.IsReady() {
		a.toast(i18n.T("auth.connecting"))
		return
	}
	rights := member.AdminRights
	rights.ChangeInfo = a.promoteChange.Peek()
	rights.DeleteMessages = a.promoteDelete.Peek()
	rights.BanUsers = a.promoteBan.Peek()
	rights.InviteUsers = a.promoteInvite.Peek()
	rights.PinMessages = a.promotePin.Peek()
	rights.ManageCall = a.promoteCall.Peek()
	rights.PostMessages = a.promotePost.Peek()
	rights.EditMessages = a.promoteEdit.Peek()
	rights.AddAdmins = a.promoteAddAdmins.Peek()
	rights.Anonymous = a.promoteAnonymous.Peek()
	rights.ManageTopics = a.promoteTopics.Peek()
	rights.PostStories = a.promotePostStories.Peek()
	rights.EditStories = a.promoteEditStories.Peek()
	rights.DeleteStories = a.promoteDelStories.Peek()
	rights.ManageDirectMessages = a.promoteDirect.Peek()
	rights.ManageRanks = a.promoteRanks.Peek()
	rights.ManageLinkedPeers = a.promoteLinked.Peek()
	rights.ManageWelcomeMessages = a.promoteWelcome.Peek()
	rights.Other = true
	a.service.PromoteMember(peer, member, rights, a.promoteRank.Peek())
	a.promoteOpen.Set(false)
}

func (a *App) dismissAdmin(member *model.Peer) {
	peer := a.reg.Peer(a.membersPeer)
	if peer == nil || member == nil {
		return
	}
	a.confirmAction(i18n.T("chat.dismissAdmin"), i18n.T("chat.dismissAdminDetail"), i18n.T("common.delete"), func() {
		a.demoteAdminNow(peer, member)
	})
}

func (a *App) demoteAdminNow(peer, member *model.Peer) {
	if peer == nil || member == nil {
		return
	}
	a.service.DemoteMember(peer, member)
}

func (a *App) OnMemberPromoted(peer, member model.PeerKey, rights model.AdminRights, rank string) {
	if peer != a.membersPeer {
		return
	}
	if m := a.memberByKey(member); m != nil {
		m.IsAdmin = true
		m.AdminRights = rights
		m.AdminRank = rank
		m.Touch()
	}
	a.toast(i18n.T("chat.promoted"))
}

func (a *App) OnMemberDemoted(peer, member model.PeerKey) {
	if peer != a.membersPeer {
		return
	}
	if m := a.memberByKey(member); m != nil {
		m.IsAdmin = false
		m.AdminRights = model.AdminRights{}
		m.AdminRank = ""
		m.Touch()
	}
	a.toast(i18n.T("chat.demoted"))
}

func (a *App) promoteDialog() {
	ui.Dialog(a.promoteOpen, func(panel ui.Element) {
		title := i18n.T("chat.promoteTitle")
		if a.promoteEditing {
			title = i18n.T("chat.adminRightsTitle")
		}
		panel.Label(title)
		panel.Style(s.Width(s.Percent(92)), s.MaxWidth(460), s.Padding(20), s.Gap(10))
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Text(title).Style(
				s.FontSize(19), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text), s.Grow(1),
			)
			a.iconButton(iconClose, 32, a.closeAdminEditor)
		})
		if member := a.memberByKey(a.promoteMember); member != nil {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(10), s.Padding(4, 0)).Children(func() {
				a.avatarView(member, 40)
				ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(1)).Children(func() {
					ui.Text(func() string {
						member.Sig.Get()
						return member.DisplayName()
					}).Style(s.FontSize(14), s.FontWeight(s.Semibold), s.SingleLine(true))
					ui.Text(func() string {
						member.Sig.Get()
						if member.Username != "" {
							return "@" + member.Username
						}
						return member.Phone
					}).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
				})
			})
		}
		peer := a.reg.Peer(a.promotePeer)
		ui.Text(i18n.T("chat.rightsSection")).Style(profileLabel)
		ui.ScrollView().Style(s.Width(s.Fill), s.MaxHeight(330)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(8), s.Padding(0, 4)).Children(func() {
				ui.Checkbox(a.promoteChange, i18n.T("chat.rightsChangeInfo"))
				if peer != nil && peer.IsChannel {
					ui.Checkbox(a.promotePost, i18n.T("chat.rightsPostMessages"))
					ui.Checkbox(a.promoteEdit, i18n.T("chat.rightsEditMessages"))
				}
				ui.Checkbox(a.promoteDelete, i18n.T("chat.rightsDelete"))
				ui.Checkbox(a.promoteBan, i18n.T("chat.rightsBanUsers"))
				ui.Checkbox(a.promoteInvite, i18n.T("chat.rightsInviteUsers"))
				ui.Checkbox(a.promotePin, i18n.T("chat.rightsPinMessages"))
				if peer != nil && peer.IsForum {
					ui.Checkbox(a.promoteTopics, i18n.T("chat.rightsTopics"))
				}
				ui.Checkbox(a.promoteCall, i18n.T("chat.rightsManageCall"))
				ui.Checkbox(a.promoteAddAdmins, i18n.T("chat.rightsAddAdmins"))
				ui.Checkbox(a.promoteAnonymous, i18n.T("chat.rightsAnonymous"))
				if peer != nil && peer.Kind == model.PeerChannel {
					ui.Checkbox(a.promotePostStories, i18n.T("chat.rightsPostStories"))
					ui.Checkbox(a.promoteEditStories, i18n.T("chat.rightsEditStories"))
					ui.Checkbox(a.promoteDelStories, i18n.T("chat.rightsDeleteStories"))
					ui.Checkbox(a.promoteDirect, i18n.T("chat.rightsDirectMessages"))
					ui.Checkbox(a.promoteLinked, i18n.T("chat.rightsLinkedPeers"))
				}
				ui.Checkbox(a.promoteRanks, i18n.T("chat.rightsRanks"))
				ui.Checkbox(a.promoteWelcome, i18n.T("chat.rightsWelcome"))
			})
		})
		ui.Column().Style(s.Width(s.Fill), s.Gap(3)).Children(func() {
			ui.Text(i18n.T("chat.adminRank")).Style(profileLabel)
			ui.TextInput(a.promoteRank).
				Placeholder(i18n.T("chat.roleAdmin")).
				MaxLength(16).
				Style(profileField).
				Label(i18n.T("chat.adminRank"))
		})
		ui.Row().Style(s.Width(s.Fill), s.Justify(s.End), s.Gap(8), s.PaddingTop(4)).Children(func() {
			ui.Button(i18n.T("common.cancel")).OnClick(a.closeAdminEditor)
			label := i18n.T("chat.promote")
			if a.promoteEditing {
				label = i18n.T("common.save")
			}
			ui.PrimaryButton(label).OnClick(a.saveAdminEditor)
		})
	})
}

func parseInviteUsernames(raw string) []string {
	fields := strings.FieldsFunc(raw, func(r rune) bool {
		return r == ',' || r == ';' || r == '\n' || r == '\r' || r == '\t' || r == ' '
	})
	seen := map[string]bool{}
	var out []string
	for _, field := range fields {
		name := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(field), "@"))
		if name == "" {
			continue
		}
		key := strings.ToLower(name)
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, name)
	}
	return out
}

func (a *App) inviteMemberByUsername() {
	peer := a.reg.Peer(a.membersPeer)
	usernames := parseInviteUsernames(a.membersInviteUser.Get())
	if peer == nil || len(usernames) == 0 || a.membersInviteBusy.Get() {
		return
	}
	if !a.service.IsReady() {
		a.toast(i18n.T("auth.connecting"))
		return
	}
	a.membersInviteBusy.Set(true)
	a.membersInviteErr.Set("")
	go func() {
		var failed []string
		invited := 0
		var firstErr error
		for _, username := range usernames {
			if err := a.service.InviteMemberByUsername(peer, username); err != nil {
				failed = append(failed, username)
				if firstErr == nil {
					firstErr = err
				}
				continue
			}
			invited++
		}
		a.postUI(func() {
			a.membersInviteBusy.Set(false)
			if invited > 0 {
				a.membersLoading.Set(true)
				a.service.LoadMembers(peer)
			}
			if len(failed) > 0 {
				a.membersInviteUser.Set(strings.Join(failed, ", "))
				message := i18n.T("chat.inviteMemberFailed")
				if len(usernames) > 1 {
					message = i18n.Tf("chat.inviteMemberFailedCount", len(failed))
				}
				if firstErr != nil {
					message += ": " + firstErr.Error()
				}
				a.membersInviteErr.Set(message)
				return
			}
			a.membersInviteUser.Set("")
			if invited == 1 {
				a.toast(i18n.T("chat.memberInvited"))
			} else {
				a.toast(i18n.Tf("chat.membersInvited", invited))
			}
		})
	}()
}

func (a *App) restrictMember(member *model.Peer, duration time.Duration) {
	peer := a.reg.Peer(a.membersPeer)
	if peer == nil || member == nil || member.IsCreator || !a.membersCanManage.Peek() {
		return
	}
	if !a.service.IsReady() {
		a.toast(i18n.T("auth.connecting"))
		return
	}
	var until time.Time
	if duration > 0 {
		until = time.Now().Add(duration)
	}
	go func() {
		err := a.service.RestrictMember(peer, member, until)
		a.postUI(func() {
			if err != nil {
				a.toast(i18n.T("chat.restrictMemberFailed") + ": " + err.Error())
				return
			}
			member.Blocked = true
			member.Touch()
			a.toast(i18n.T("chat.memberRestricted"))
		})
	}()
}
