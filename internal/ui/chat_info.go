package appui

import (
	"fmt"

	"github.com/alimy/graem/internal/i18n"
	"github.com/alimy/graem/internal/model"
	"github.com/alimy/graem/internal/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (a *App) infoView() {
	peer := a.selectedPeer()
	if peer == nil {
		ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Background))
		return
	}
	dialog := a.selectedDialog()
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Background)).Children(func() {
		ui.Row().Style(settingsHeader, s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border)).Children(func() {
			a.iconButton(iconBack, 34, func() { a.setInfoOpen(false) })
			ui.Text(i18n.T("chat.info")).Style(s.FontSize(16), s.FontWeight(s.Semibold), s.Grow(1))
		})
		ui.ScrollView().Style(s.Grow(1)).Children(func() {
			a.infoContent(peer, dialog, false)
		})
	})
}

func (a *App) openChatInfoDialog() {
	if a.selectedPeer() == nil {
		return
	}
	a.infoDialogOpen.Set(true)
}

func (a *App) chatInfoDialog() {
	ui.Dialog(a.infoDialogOpen, func(panel ui.Element) {
		panel.Label(i18n.T("chat.info"))
		panel.Style(
			s.Width(s.Percent(92)), s.MaxWidth(440),
			s.Height(s.Percent(82)), s.MaxHeight(680),
			s.Padding(14), s.Gap(8),
		)
		peer := a.selectedPeer()
		if peer == nil {
			return
		}
		dialog := a.selectedDialog()
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Text(i18n.T("chat.info")).Style(s.FontSize(18), s.FontWeight(s.Semibold), s.Grow(1))
			a.iconButton(iconClose, 32, func() { a.infoDialogOpen.Set(false) })
		})
		ui.ScrollView().Style(s.Grow(1), s.MinHeight(0)).Children(func() {
			a.infoContent(peer, dialog, true)
		})
	})
}

func (a *App) infoContent(peer *model.Peer, dialog *model.Dialog, compact bool) {
	size, padding := float32(theme.AvatarInfo), float32(16)
	if compact {
		size, padding = 84, 8
	}
	ui.Column().Style(s.Width(s.Fill), s.Align(s.Center), s.Padding(padding), s.Gap(8)).Children(func() {
		a.avatarView(peer, size)
		ui.Text(func() string { peer.Sig.Get(); return peer.DisplayName() }).Style(s.FontSize(19), s.FontWeight(s.Semibold), s.TextAlign(s.Center))
		ui.Text(func() string {
			a.tick.Get()
			peer.Sig.Get()
			if d := a.reg.Dialog(peer.Key); d != nil {
				d.Sig.Get()
			}
			return a.statusText(peer, a.reg.Dialog(peer.Key))
		}).Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted), s.TextAlign(s.Center))
		ui.Dynamic(func() {
			peer.Sig.Get()
			ui.Button(i18n.T("chat.sharedMedia")).OnClick(func() { a.openSharedMedia(peer) })
			if peer.IsGroup || peer.IsChannel {
				ui.Button(i18n.T("common.edit")).OnClick(func() { a.openGroupEditor(peer) })
				ui.Button(i18n.T("chat.inviteLinks")).OnClick(func() { a.openInviteLinkDialog(peer) })
				if peer.Kind == model.PeerChannel {
					ui.Button(i18n.T("chat.adminLog")).OnClick(func() { a.openAdminLog(peer) })
					ui.Button(i18n.T("chat.stats")).OnClick(func() { a.openStats(peer) })
					ui.Button(i18n.T("chat.boosts")).OnClick(func() { a.openBoosts(peer) })
					ui.Button(i18n.T("chat.similarChannels")).OnClick(func() { a.openRelated(peer, "similar") })
					ui.Button(i18n.T("chat.restrictedMembers")).OnClick(func() { a.openRestricted(peer) })
				}
				if peer.IsChannel {
					ui.Button(i18n.T("chat.membersList")).OnClick(func() { a.openMembers(peer) })
					ui.Button(i18n.T("chat.joinRequests")).OnClick(func() { a.openJoinRequests(peer) })
					if peer.LinkedChatID != 0 {
						ui.Button(i18n.T("chat.discussion")).OnClick(func() { a.openDiscussion(peer) })
					}
				}
				return
			}
			if peer.IsSelf {
				ui.Button(i18n.T("story.addAction")).OnClick(a.openStoryPostDialog)
				ui.Button(i18n.T("story.archiveOpen")).OnClick(a.openStoryArchive)
				return
			}
			if peer.Kind != model.PeerUser {
				return
			}
			ui.Button(i18n.T("chat.sendMessage")).OnClick(func() { a.openLinkedPeer(peer, 0) })
			ui.Button(i18n.T("chat.commonChats")).OnClick(func() { a.openRelated(peer, "common") })
			ui.Button(i18n.T("chat.call")).OnClick(func() { a.startCall(peer) })
			ui.Button(i18n.T("story.add")).OnClick(func() { a.openPeerStories(peer) })
			if peer.Username != "" {
				ui.Button(i18n.T("contacts.copyUsername")).OnClick(func() { a.copyContactValue("@" + peer.Username) })
				ui.Button(i18n.T("contacts.copyLink")).OnClick(func() { a.copyContactLink(peer) })
				ui.Button(i18n.T("chat.qrCode")).OnClick(func() { a.openContactQR(peer) })
			}
			if peer.Phone != "" {
				ui.Button(i18n.T("contacts.copyPhone")).OnClick(func() { a.copyContactValue(peer.Phone) })
			}
			if peer.Blocked {
				ui.Button(i18n.T("contacts.unblock")).OnClick(func() { a.toggleBlockPeer(peer) })
			} else {
				ui.Button(i18n.T("contacts.block")).OnClick(func() { a.toggleBlockPeer(peer) })
			}
			if peer.IsContact {
				ui.Button(i18n.T("contacts.edit")).OnClick(func() { a.openContactEditor(peer) })
				ui.Button(i18n.T("contacts.delete")).OnClick(func() { a.deleteContact(peer) })
				ui.Button(i18n.T("contacts.report")).OnClick(func() { a.reportPeer(peer) })
				return
			}
			ui.Button(i18n.T("contacts.add")).OnClick(func() { a.openContactEditor(peer) })
			ui.Button(i18n.T("contacts.report")).OnClick(func() { a.reportPeer(peer) })
		})
		ui.Row().Style(s.Width(s.Fill), s.Justify(s.Center), s.Gap(10), s.Padding(12, 0)).Children(func() {
			a.infoAction(iconMute, func() {
				if dialog != nil {
					a.openNotifySettings(dialog)
				}
			})
			a.infoAction(iconSearch, a.openChatSearch)
			a.infoAction(iconDelete, func() {
				if dialog != nil {
					a.deleteChat(dialog)
				}
			})
		})
		ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(s.Palette.Border), s.MarginY(10))
		ui.Dynamic(func() {
			peer.Sig.Get()
			if peer.Phone != "" {
				a.infoRow(i18n.T("settings.phone"), peer.Phone)
			}
			if peer.Username != "" {
				a.infoRow(i18n.T("settings.username"), "@"+peer.Username)
			}
			if peer.Bio != "" {
				a.infoRow(i18n.T("settings.bio"), peer.Bio)
			}
			if peer.Note != "" {
				a.infoRow(i18n.T("contacts.note"), peer.Note)
			}
			if peer.Members > 0 {
				a.infoRow(i18n.T("chat.members"), fmt.Sprint(peer.Members))
			}
			if peer.IsCloseFriend {
				a.infoRow(i18n.T("settings.closeFriends"), i18n.T("settings.closeFriendsOn"))
			}
			if dialog != nil {
				dialog.Sig.Get()
				a.infoRow(i18n.T("chat.messagesCount"), fmt.Sprint(len(a.historyMessages(peer.Key))))
				a.infoRow(i18n.T("chat.unread"), fmt.Sprint(dialog.Unread))
			}
			if peer.IsBot && len(peer.BotCommands) > 0 {
				ui.Text(i18n.T("chat.botCommands")).Style(
					s.FontSize(12), s.FontWeight(s.Semibold), s.TextColor(s.Palette.TextMuted), s.MarginTop(8),
				)
				for _, cmd := range peer.BotCommands {
					a.infoRow("/"+cmd.Command, cmd.Description)
				}
			}
			if peer.IsBot && peer.BotPrivacyURL != "" {
				ui.Row().Style(s.Width(s.Fill), s.Justify(s.Center), s.Padding(6, 0)).Children(func() {
					ui.Button(i18n.T("chat.botPrivacyPolicy")).Style(s.Height(30)).
						OnClick(func() { a.openBotPrivacyPolicy(peer) })
				})
			}
		})
	})
}

func (a *App) openDiscussion(peer *model.Peer) {
	if peer == nil || peer.LinkedChatID == 0 {
		return
	}
	a.openServicePeer(model.ChannelKey(peer.LinkedChatID))
}

func (a *App) historyMessages(key model.PeerKey) []*model.Message {
	if h := a.reg.Histories[key]; h != nil {
		return h.Messages
	}
	return nil
}

func (a *App) infoAction(icon *ui.SVG, onClick func()) {
	ui.Box().Style(
		s.Width(58), s.Height(52), s.Radius(10), s.Gap(2),
		s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer),
		s.Background(s.Palette.Surface), s.Hover(s.Background(s.Palette.SurfaceHover)),
	).Children(func() {
		ui.Icon(icon).Style(s.Width(20), s.Height(20), s.TextColor(s.Palette.TextMuted))
	}).OnClick(onClick)
}

func (a *App) infoRow(label, value string) {
	ui.Column().Style(s.Width(s.Fill), s.Padding(8, 4), s.Gap(2)).Children(func() {
		ui.Text(label).Style(s.FontSize(12), s.TextColor(s.Palette.Accent))
		ui.Text(value).Selectable().Style(s.FontSize(14), s.TextColor(s.Palette.Text))
	})
}

func (a *App) chatBackgroundRow(name, label string) {
	ui.Row().Style(settingsRowStyle).Children(func() {
		ui.Text(label).Style(settingsLabel)
		ui.Show(func() bool { return a.chatBackground.Get() == name }, func() {
			ui.Icon(iconCheck).Style(s.Width(17), s.Height(17), s.TextColor(s.Palette.Accent))
		})
	}).OnClick(func() {
		a.setChatBackground(name)
	})
}

func (a *App) scaleRow(scale float64, label string) {
	ui.Row().Style(settingsRowStyle).Children(func() {
		ui.Text(label).Style(settingsLabel)
		ui.Show(func() bool { return a.uiScale.Get() == scale }, func() {
			ui.Icon(iconCheck).Style(s.Width(17), s.Height(17), s.TextColor(s.Palette.Accent))
		})
	}).OnClick(func() {
		a.setUIScale(scale)
	})
}

func (a *App) fontScaleRow(scale float64, label string) {
	ui.Row().Style(settingsRowStyle).Children(func() {
		ui.Text(label).Style(settingsLabel)
		ui.Show(func() bool { return a.messageFontScale.Get() == scale }, func() {
			ui.Icon(iconCheck).Style(s.Width(17), s.Height(17), s.TextColor(s.Palette.Accent))
		})
	}).OnClick(func() {
		a.setMessageFontScale(scale)
	})
}

func (a *App) densityRow(density, label string) {
	ui.Row().Style(settingsRowStyle).Children(func() {
		ui.Text(label).Style(settingsLabel)
		ui.Show(func() bool { return a.messageDensity.Get() == density }, func() {
			ui.Icon(iconCheck).Style(s.Width(17), s.Height(17), s.TextColor(s.Palette.Accent))
		})
	}).OnClick(func() {
		a.setMessageDensity(density)
	})
}

func (a *App) openBotPrivacyPolicy(peer *model.Peer) {
	if peer == nil || peer.BotPrivacyURL == "" {
		return
	}
	a.openLink(peer.BotPrivacyURL)
}

func (a *App) openSupportLink(raw string) {
	if raw == "" {
		return
	}
	a.openLink(raw)
}
