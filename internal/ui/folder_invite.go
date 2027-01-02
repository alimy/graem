package appui

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/i18n"
	"github.com/alimy/graem/internal/model"
)

func (a *App) openFolderInvite(slug string) {
	slug = strings.TrimSpace(slug)
	if slug == "" || !a.ready.Get() {
		return
	}
	if a.service == nil || !a.service.IsReady() {
		a.toast(i18n.T("auth.connecting"))
		return
	}
	a.folderInviteSlug = slug
	a.folderInvitePeers = nil
	a.folderInviteData.Set(nil)
	a.folderInviteErr.Set("")
	a.folderInviteJoining.Set(false)
	a.folderInviteLoading.Set(true)
	a.folderInviteOpen.Set(true)
	go func() {
		data, peers, err := a.service.CheckFolderInvite(slug)
		a.postUI(func() {
			if !a.folderInviteOpen.Peek() || a.folderInviteSlug != slug {
				return
			}
			a.folderInviteLoading.Set(false)
			if err != nil {
				a.folderInviteErr.Set(i18n.T("folder.inviteFailed") + ": " + err.Error())
				return
			}
			a.applyPeers(peers, true)
			a.folderInvitePeers = peers
			a.folderInviteData.Set(data)
		})
	}()
}

func (a *App) closeFolderInvite() {
	a.folderInviteOpen.Set(false)
	a.folderInviteLoading.Set(false)
	a.folderInviteJoining.Set(false)
	a.folderInviteErr.Set("")
	a.folderInviteData.Set(nil)
	a.folderInviteSlug = ""
	a.folderInvitePeers = nil
}

func (a *App) joinFolderInvite() {
	data := a.folderInviteData.Peek()
	slug := a.folderInviteSlug
	if data == nil || slug == "" || a.folderInviteLoading.Peek() || a.folderInviteJoining.Peek() {
		return
	}
	a.folderInviteJoining.Set(true)
	a.folderInviteErr.Set("")
	peers := append([]*model.Peer(nil), data.Peers...)
	go func() {
		err := a.service.JoinFolderInvite(slug, peers)
		a.postUI(func() {
			if !a.folderInviteOpen.Peek() || a.folderInviteSlug != slug {
				return
			}
			a.folderInviteJoining.Set(false)
			if err != nil {
				a.folderInviteErr.Set(i18n.T("folder.inviteJoinFailed") + ": " + err.Error())
				return
			}
			a.closeFolderInvite()
			a.toast(i18n.T("folder.inviteJoined"))
		})
	}()
}

func (a *App) folderInviteDialog() {
	ui.Dialog(a.folderInviteOpen, func(panel ui.Element) {
		panel.Label(i18n.T("folder.inviteTitle"))
		panel.Style(s.Width(420), s.MaxWidth(s.Percent(92)), s.Padding(18), s.Gap(12))
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Text(i18n.T("folder.inviteTitle")).Style(
				s.FontSize(19), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text), s.Grow(1),
			)
			a.iconButton(iconClose, 32, a.closeFolderInvite)
		})
		ui.Show(func() bool { return a.folderInviteLoading.Get() }, func() {
			ui.Row().Style(s.Width(s.Fill), s.Height(100), s.Align(s.Center), s.Justify(s.Center), s.Gap(8)).Children(func() {
				ui.Spinner()
				ui.Text(i18n.T("preview.loading")).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
			})
		}, func() {
			ui.Dynamic(func() {
				a.folderInviteErr.Get()
				data := a.folderInviteData.Get()
				if data == nil {
					return
				}
				title := data.Title
				if title == "" {
					title = i18n.T("folder.inviteTitle")
				}
				if data.Emoticon != "" {
					title = data.Emoticon + " " + title
				}
				ui.Text(title).Style(s.FontSize(16), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text))
				if data.Already {
					ui.Text(i18n.T("folder.inviteAlready")).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
				}
				if len(data.Peers) > 0 {
					ui.ScrollView().Style(s.Width(s.Fill), s.MaxHeight(180)).Children(func() {
						ui.Column().Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
							for _, peer := range data.Peers {
								name := string(peer.Key)
								peer.Sig.Get()
								name = peer.DisplayName()
								ui.Text(name).Style(s.FontSize(13), s.TextColor(s.Palette.Text), s.SingleLine(true))
							}
						})
					})
				}
			})
		})
		ui.Show(func() bool { return a.folderInviteErr.Get() != "" }, func() {
			ui.Text(func() string { return a.folderInviteErr.Get() }).Style(
				s.FontSize(12), s.TextColor(s.Palette.Danger), s.MaxLines(3),
			)
		})
		ui.Row().Style(s.Width(s.Fill), s.Justify(s.End), s.Gap(8)).Children(func() {
			ui.Button(i18n.T("common.cancel")).OnClick(a.closeFolderInvite)
			ui.PrimaryButton(i18n.T("folder.inviteJoin")).
				Disabled(func() bool {
					return a.folderInviteLoading.Get() || a.folderInviteJoining.Get() ||
						a.folderInviteData.Get() == nil
				}).
				OnClick(a.joinFolderInvite)
		})
	})
}
