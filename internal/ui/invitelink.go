package appui

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/i18n"
	"github.com/alimy/graem/internal/model"
)

var inviteRowStyle = s.Of(
	s.Width(s.Fill), s.MinHeight(88), s.Padding(8, 10), s.Gap(4),
	s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border),
)

func (a *App) openInviteLinkDialog(peer *model.Peer) {
	if peer == nil || (!peer.IsGroup && !peer.IsChannel) {
		return
	}
	a.inviteLinkPeer = peer
	a.inviteLinks.Set(nil)
	a.inviteLinkErr.Set("")
	a.inviteFormOpen.Set(false)
	a.inviteEditing.Set("")
	a.inviteTitle.Set("")
	a.inviteLimit.Set("")
	a.inviteDays.Set("")
	a.inviteBusy.Set(false)
	a.inviteAllAdmins.Set(false)
	a.inviteRequest.Set(false)
	a.inviteLinkOpen.Set(true)
	a.loadInviteLinks()
}

func (a *App) loadInviteLinks() {
	peer := a.inviteLinkPeer
	if peer == nil {
		return
	}
	a.inviteLinkLoading.Set(true)
	allAdmins := a.inviteAllAdmins.Peek()
	go func() {
		links, err := a.service.LoadInviteLinks(peer, allAdmins)
		a.postUI(func() {
			if a.inviteLinkPeer != peer {
				return
			}
			a.inviteLinkLoading.Set(false)
			if err != nil {
				a.inviteLinkErr.Set(err.Error())
				return
			}
			a.inviteLinkErr.Set("")
			a.inviteLinks.Set(links)
		})
	}()
}

func (a *App) closeInviteLinkDialog() {
	a.inviteLinkOpen.Set(false)
	a.inviteLinkLoading.Set(false)
	a.inviteLinkErr.Set("")
	a.inviteLinks.Set(nil)
	a.inviteFormOpen.Set(false)
	a.inviteEditing.Set("")
	a.inviteBusy.Set(false)
	a.inviteAllAdmins.Set(false)
	a.inviteRequest.Set(false)
	a.inviteLinkPeer = nil
}

func (a *App) showInviteForm(invite *model.ExportedInvite) {
	a.inviteFormOpen.Set(true)
	if invite == nil {
		a.inviteEditing.Set("")
		a.inviteTitle.Set("")
		a.inviteLimit.Set("")
		a.inviteDays.Set("")
		a.inviteRequest.Set(false)
		return
	}
	a.inviteEditing.Set(invite.Link)
	a.inviteTitle.Set(invite.Title)
	if invite.UsageLimit > 0 {
		a.inviteLimit.Set(strconv.Itoa(invite.UsageLimit))
	} else {
		a.inviteLimit.Set("")
	}
	a.inviteDays.Set("")
	a.inviteRequest.Set(invite.RequestNeeded)
}

func (a *App) closeInviteForm() {
	a.inviteFormOpen.Set(false)
	a.inviteEditing.Set("")
	a.inviteTitle.Set("")
	a.inviteLimit.Set("")
	a.inviteDays.Set("")
	a.inviteRequest.Set(false)
}

func (a *App) saveInviteForm() {
	peer := a.inviteLinkPeer
	if peer == nil || a.inviteBusy.Peek() {
		return
	}
	title := strings.TrimSpace(a.inviteTitle.Peek())
	limit := inviteLimitValue(a.inviteLimit.Peek())
	link := a.inviteEditing.Peek()
	days := inviteLimitValue(a.inviteDays.Peek())
	a.inviteBusy.Set(true)
	a.inviteLinkErr.Set("")
	if link != "" {
		go func() {
			_, err := a.service.EditInviteLink(peer, link, title, limit, false)
			a.postUI(func() {
				a.inviteBusy.Set(false)
				if err != nil {
					a.inviteLinkErr.Set(err.Error())
					return
				}
				a.closeInviteForm()
				a.toast(i18n.T("chat.inviteSaved"))
				a.loadInviteLinks()
			})
		}()
		return
	}
	expire := time.Time{}
	if days > 0 {
		expire = time.Now().Add(time.Duration(days) * 24 * time.Hour)
	}
	requestNeeded := a.inviteRequest.Peek()
	go func() {
		invite, err := a.service.CreateInviteLink(peer, title, limit, expire, requestNeeded)
		a.postUI(func() {
			a.inviteBusy.Set(false)
			if err != nil {
				a.inviteLinkErr.Set(err.Error())
				return
			}
			a.closeInviteForm()
			a.copyInviteLink(invite.Link)
			a.loadInviteLinks()
		})
	}()
}

func (a *App) revokeInviteLink(invite model.ExportedInvite) {
	peer := a.inviteLinkPeer
	if peer == nil || a.inviteBusy.Peek() || invite.Link == "" {
		return
	}
	a.inviteBusy.Set(true)
	a.inviteLinkErr.Set("")
	go func() {
		_, err := a.service.EditInviteLink(peer, invite.Link, invite.Title, invite.UsageLimit, true)
		a.postUI(func() {
			a.inviteBusy.Set(false)
			if err != nil {
				a.inviteLinkErr.Set(err.Error())
				return
			}
			a.toast(i18n.T("chat.inviteRevoked"))
			a.loadInviteLinks()
		})
	}()
}

func (a *App) deleteInviteLink(invite model.ExportedInvite) {
	peer := a.inviteLinkPeer
	if peer == nil || invite.Link == "" {
		return
	}
	a.confirmAction(i18n.T("chat.inviteDelete"), i18n.T("chat.inviteDeleteHint"), i18n.T("common.delete"), func() {
		a.inviteBusy.Set(true)
		a.inviteLinkErr.Set("")
		go func() {
			err := a.service.DeleteInviteLink(peer, invite.Link)
			a.postUI(func() {
				a.inviteBusy.Set(false)
				if err != nil {
					a.inviteLinkErr.Set(err.Error())
					return
				}
				a.toast(i18n.T("chat.inviteDeleted"))
				a.loadInviteLinks()
			})
		}()
	})
}

func (a *App) openInviteLinkQR(invite model.ExportedInvite) {
	if invite.Link == "" {
		return
	}
	a.openQRText(invite.Link)
}

func (a *App) copyInviteLink(link string) {
	if link == "" {
		return
	}
	if a.ctx != nil {
		a.ctx.WriteClipboard(link)
	}
	a.toast(i18n.T("chat.inviteCopied"))
}

func inviteLimitValue(text string) int {
	value, err := strconv.Atoi(strings.TrimSpace(text))
	if err != nil || value < 0 {
		return 0
	}
	return value
}

func inviteMeta(invite model.ExportedInvite) string {
	parts := make([]string, 0, 4)
	if invite.Permanent {
		parts = append(parts, i18n.T("chat.invitePrimary"))
	}
	if invite.RequestNeeded {
		parts = append(parts, i18n.T("chat.inviteApproval"))
	}
	if invite.UsageLimit > 0 {
		parts = append(parts, i18n.Tf("chat.inviteUses", invite.Usage, invite.UsageLimit))
	} else if invite.Usage > 0 {
		parts = append(parts, i18n.Tf("chat.inviteUsed", invite.Usage))
	}
	if !invite.ExpireDate.IsZero() {
		parts = append(parts, i18n.Tf("chat.inviteExpires", i18n.DateLabel(invite.ExpireDate, time.Now())))
	}
	return strings.Join(parts, " · ")
}

func (a *App) inviteLinkDialog() {
	ui.Dialog(a.inviteLinkOpen, func(panel ui.Element) {
		panel.Label(i18n.T("chat.inviteLinks"))
		panel.Style(
			s.Width(s.Percent(92)), s.MaxWidth(560),
			s.Height(s.Percent(76)), s.MaxHeight(680),
			s.Padding(18), s.Gap(10),
		)
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(1)).Children(func() {
				ui.Text(i18n.T("chat.inviteLinks")).Style(
					s.FontSize(19), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text),
				)
				ui.Text(func() string {
					if a.inviteLinkPeer == nil {
						return ""
					}
					return a.inviteLinkPeer.DisplayName()
				}).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
			})
			if a.inviteBusy.Get() {
				ui.Spinner()
			}
			a.iconButtonElement(iconPlus, 32, func() { a.showInviteForm(nil) }).
				Label(i18n.T("chat.inviteNew"))
			a.iconButton(iconClose, 32, a.closeInviteLinkDialog)
		})
		a.inviteAllAdminsRow()
		ui.Show(func() bool { return a.inviteFormOpen.Get() }, func() {
			a.inviteForm()
		})
		ui.Show(func() bool { return a.inviteLinkErr.Get() != "" }, func() {
			ui.Text(func() string { return a.inviteLinkErr.Get() }).
				Style(s.FontSize(11), s.TextColor(s.Palette.Danger), s.MaxLines(2))
		})
		ui.Box().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(func() {
			ui.Show(func() bool {
				return a.inviteLinkLoading.Get() && len(a.inviteLinks.Get()) == 0
			}, func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(8)).Children(func() {
					ui.Spinner()
					ui.Text(i18n.T("preview.loading")).Style(searchHintText)
				})
			}, func() {
				ui.Show(func() bool { return len(a.inviteLinks.Get()) == 0 }, func() {
					ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
						ui.Text(i18n.T("chat.inviteNone")).Style(searchHintText)
					})
				}, func() {
					ui.List(func() []model.ExportedInvite { return a.inviteLinks.Get() },
						func(invite model.ExportedInvite) string { return invite.Link },
						func(invite model.ExportedInvite, _ ui.ListRow) {
							a.inviteLinkRow(invite)
						}).
						EstimatedRowHeight(96).
						RowStyle(s.Of(s.Width(s.Fill), s.MinHeight(88))).
						Style(s.Width(s.Fill), s.Height(s.Fill)).
						Label(i18n.T("chat.inviteLinks"))
				})
			})
		})
	})
}

func (a *App) setInviteAllAdmins(all bool) {
	if a.inviteAllAdmins.Peek() == all {
		return
	}
	a.inviteAllAdmins.Set(all)
	a.loadInviteLinks()
}

func (a *App) inviteAllAdminsRow() {
	row := ui.Row().Style(
		s.Width(s.Fill), s.Height(26), s.Align(s.Center), s.Gap(6), s.Cursor(s.CursorPointer),
	).Children(func() {
		ui.Show(func() bool { return a.inviteAllAdmins.Get() }, func() {
			ui.Icon(iconCheck).Style(s.Width(14), s.Height(14), s.TextColor(s.Palette.Accent))
		}, func() {
			ui.Box().Style(s.Width(14), s.Height(14), s.Radius(3), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
		})
		ui.Text(i18n.T("chat.inviteAllAdmins")).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
	})
	row.OnClick(func() { a.setInviteAllAdmins(!a.inviteAllAdmins.Peek()) })
}

func (a *App) inviteForm() {
	title := i18n.T("chat.inviteNew")
	if a.inviteEditing.Get() != "" {
		title = i18n.T("chat.inviteEdit")
	}
	ui.Column().Style(
		s.Width(s.Fill), s.Padding(10), s.Gap(8), s.Radius(8),
		s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
	).Children(func() {
		ui.Text(title).Style(s.FontSize(14), s.FontWeight(s.Semibold))
		ui.Column().Style(s.Width(s.Fill), s.Gap(3)).Children(func() {
			ui.Text(i18n.T("chat.inviteName")).Style(profileLabel)
			ui.TextInput(a.inviteTitle).
				MaxLength(32).
				Style(profileField).
				Label(i18n.T("chat.inviteName"))
		})
		ui.Row().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(3)).Children(func() {
				ui.Text(i18n.T("chat.inviteLimit")).Style(profileLabel)
				ui.TextInput(a.inviteLimit).
					MaxLength(6).
					Style(profileField).
					Label(i18n.T("chat.inviteLimit"))
			})
			if a.inviteEditing.Get() == "" {
				ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(3)).Children(func() {
					ui.Text(i18n.T("chat.inviteDays")).Style(profileLabel)
					ui.TextInput(a.inviteDays).
						MaxLength(6).
						Style(profileField).
						Label(i18n.T("chat.inviteDays"))
				})
			}
		})
		if a.inviteEditing.Get() == "" {
			ui.Checkbox(a.inviteRequest, i18n.T("chat.inviteApproval")).Label(i18n.T("chat.inviteApproval"))
		}
		ui.Row().Style(s.Width(s.Fill), s.Justify(s.End), s.Gap(8)).Children(func() {
			ui.Button(i18n.T("common.cancel")).OnClick(a.closeInviteForm)
			ui.PrimaryButton(i18n.T("common.save")).OnClick(a.saveInviteForm)
		})
	})
}

func (a *App) inviteLinkRow(invite model.ExportedInvite) {
	ui.Column().Style(inviteRowStyle).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(6)).Children(func() {
			ui.Text(a.inviteLinkTitle(invite)).Style(
				s.FontSize(13), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text),
				s.Grow(1), s.SingleLine(true),
			)
		})
		ui.Text(invite.Link).Selectable().Style(
			s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.Font("monospace"), s.SingleLine(true),
		)
		if meta := inviteMeta(invite); meta != "" {
			ui.Text(meta).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
		}
		ui.Row().Style(s.Width(s.Fill), s.Justify(s.End), s.Gap(2)).Children(func() {
			a.iconButtonElement(iconCopy, 28, func() { a.copyInviteLink(invite.Link) }).
				Label(i18n.T("chat.copyInvite"))
			a.iconButtonElement(iconQR, 28, func() { a.openInviteLinkQR(invite) }).
				Label(i18n.T("chat.qrCode"))
			a.iconButtonElement(iconEdit, 28, func() { a.showInviteForm(&invite) }).
				Label(i18n.T("chat.inviteEdit"))
			if !invite.Permanent {
				a.iconButtonElement(iconClose, 28, func() { a.revokeInviteLink(invite) }).
					Label(i18n.T("chat.inviteRevoke"))
				a.iconButtonElement(iconDelete, 28, func() { a.deleteInviteLink(invite) }).
					Label(i18n.T("common.delete"))
			}
		})
	})
}

func (a *App) inviteLinkTitle(invite model.ExportedInvite) string {
	if invite.Title != "" {
		return invite.Title
	}
	if invite.Permanent {
		return i18n.T("chat.invitePrimary")
	}
	return fmt.Sprintf("%s…", invite.Link)
}
