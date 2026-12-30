package appui

import (
	"strings"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/i18n"
	"github.com/alimy/graem/internal/model"
)

func (a *App) openGroupEditor(peer *model.Peer) {
	if peer == nil || (!peer.IsGroup && !peer.IsChannel) {
		return
	}
	if !a.service.IsReady() {
		a.toast(i18n.T("auth.connecting"))
		return
	}
	a.groupPeer = peer.Key
	a.groupTitle.Set(peer.Title)
	a.groupAbout.Set(peer.Bio)
	a.groupSlowMode.Set(0)
	a.groupSlowOrig = 0
	a.groupErr.Set("")
	a.groupEditOpen.Set(true)
	if peer.IsGroup {
		a.loadGroupSettings(peer)
	}
	if a.ctx != nil {
		a.ctx.After(50*time.Millisecond, func() {
			if a.groupEl.Valid() {
				a.groupEl.Focus()
			}
		})
	}
}

func (a *App) closeGroupEditor() {
	a.groupEditOpen.Set(false)
}

func (a *App) changeGroupPhoto() {
	peer := a.reg.Peer(a.groupPeer)
	if peer == nil || !a.service.IsReady() {
		return
	}
	peerKey := a.groupPeer
	ctx := a.ctx
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Title: i18n.T("profile.changePhoto"),
			Filters: []mygo.FileFilter{{
				Name:       "Images",
				Extensions: []string{"jpg", "jpeg", "png", "webp"},
				MIMETypes:  []string{"image/*"},
			}},
		})
		if err != nil || len(paths) == 0 {
			return
		}
		ctx.Post(func() { a.openCropEditor(paths[0], peerKey, false) })
	}()
}

func (a *App) uploadGroupPhoto(path string) {
	a.uploadGroupPhotoFor(a.groupPeer, path)
}

func (a *App) uploadGroupPhotoFor(peerKey model.PeerKey, path string) {
	peer := a.reg.Peer(peerKey)
	if peer == nil || path == "" {
		return
	}
	a.service.UploadPeerPhoto(peer, path)
	a.toast(i18n.T("profile.uploading"))
}

func (a *App) saveGroupInfo() {
	title := strings.TrimSpace(a.groupTitle.Peek())
	if title == "" {
		a.groupErr.Set(i18n.T("chat.titleRequired"))
		return
	}
	peer := a.reg.Peer(a.groupPeer)
	if peer == nil {
		a.groupErr.Set(i18n.T("chat.editFailed"))
		return
	}
	a.service.EditPeerInfo(peer, title, a.groupAbout.Peek())
	if peer.IsGroup {
		perms := a.groupPermissions()
		slow := a.groupSlowMode.Peek()
		orig := a.groupSlowOrig
		key := peer.Key
		go func() {
			if err := a.service.SaveGroupPermissions(peer, perms); err != nil {
				a.postUI(func() { a.toast(i18n.T("chat.groupSettingsFailed")) })
				return
			}
			if peer.Kind == model.PeerChannel && slow != orig {
				if err := a.service.SetSlowMode(peer, slow); err != nil {
					a.postUI(func() {
						if a.groupPeer == key {
							a.toast(i18n.T("chat.groupSettingsFailed"))
						}
					})
				}
			}
		}()
	}
	a.groupEditOpen.Set(false)
}

var groupSlowOptions = []int{0, 10, 30, 60, 300, 900, 3600}

func groupSlowLabel(seconds int) string {
	switch seconds {
	case 10:
		return i18n.T("chat.slowMode.10s")
	case 30:
		return i18n.T("chat.slowMode.30s")
	case 60:
		return i18n.T("chat.slowMode.1m")
	case 300:
		return i18n.T("chat.slowMode.5m")
	case 900:
		return i18n.T("chat.slowMode.15m")
	case 3600:
		return i18n.T("chat.slowMode.1h")
	default:
		return i18n.T("chat.slowMode.off")
	}
}

func (a *App) loadGroupSettings(peer *model.Peer) {
	if peer == nil || a.service == nil || a.groupPermsLoading.Peek() {
		return
	}
	key := peer.Key
	a.groupPermsLoading.Set(true)
	go func() {
		perms, slow, err := a.service.LoadGroupSettings(peer)
		a.postUI(func() {
			a.groupPermsLoading.Set(false)
			if err != nil || a.groupPeer != key || !a.groupEditOpen.Peek() {
				return
			}
			a.setGroupPermissions(perms)
			a.groupSlowMode.Set(slow)
			a.groupSlowOrig = slow
		})
	}()
}

func (a *App) groupPermissions() model.GroupPermissions {
	return model.GroupPermissions{
		SendMessages: a.groupPerm[0].Peek(),
		SendMedia:    a.groupPerm[1].Peek(),
		SendStickers: a.groupPerm[2].Peek(),
		SendGifs:     a.groupPerm[3].Peek(),
		SendInline:   a.groupPerm[4].Peek(),
		EmbedLinks:   a.groupPerm[5].Peek(),
		SendPolls:    a.groupPerm[6].Peek(),
		ChangeInfo:   a.groupPerm[7].Peek(),
		InviteUsers:  a.groupPerm[8].Peek(),
		PinMessages:  a.groupPerm[9].Peek(),
		ManageTopics: a.groupPerm[10].Peek(),
	}
}

func (a *App) setGroupPermissions(perms model.GroupPermissions) {
	values := []bool{
		perms.SendMessages, perms.SendMedia, perms.SendStickers, perms.SendGifs,
		perms.SendInline, perms.EmbedLinks, perms.SendPolls, perms.ChangeInfo,
		perms.InviteUsers, perms.PinMessages, perms.ManageTopics,
	}
	for i, v := range values {
		a.groupPerm[i].Set(v)
	}
}

func (a *App) groupPermissionLabels() [11]string {
	return [11]string{
		i18n.T("chat.perm.sendMessages"), i18n.T("chat.perm.sendMedia"),
		i18n.T("chat.perm.sendStickers"), i18n.T("chat.perm.sendGifs"),
		i18n.T("chat.perm.sendInline"), i18n.T("chat.perm.embedLinks"),
		i18n.T("chat.perm.sendPolls"), i18n.T("chat.perm.changeInfo"),
		i18n.T("chat.perm.inviteUsers"), i18n.T("chat.perm.pinMessages"),
		i18n.T("chat.perm.manageTopics"),
	}
}

func (a *App) OnPeerInfo(peer model.PeerKey, title, about string) {
	p := a.reg.Peer(peer)
	if p == nil {
		return
	}
	p.Title = title
	p.Bio = about
	p.Touch()
	if d := a.reg.Dialog(peer); d != nil {
		d.Touch()
	}
	if a.hooks.Store != nil {
		a.hooks.Store.PersistPeers([]*model.Peer{p})
	}
}

func (a *App) groupEditDialog() {
	ui.Dialog(a.groupEditOpen, func(panel ui.Element) {
		title := i18n.T("chat.editGroup")
		if self := a.reg.Peer(a.groupPeer); self != nil && self.IsChannel {
			title = i18n.T("chat.editChannel")
		}
		panel.Label(title)
		panel.Style(s.Width(s.Percent(92)), s.MaxWidth(540), s.Padding(20), s.Gap(10))
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Text(title).Style(
				s.FontSize(19), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text), s.Grow(1),
			)
			a.iconButton(iconClose, 32, a.closeGroupEditor)
		})
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(14), s.PaddingBottom(4)).Children(func() {
			ui.Dynamic(func() {
				if peer := a.reg.Peer(a.groupPeer); peer != nil {
					peer.Sig.Get()
					a.avatarView(peer, 64)
				}
			})
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
				ui.Text(func() string {
					if peer := a.reg.Peer(a.groupPeer); peer != nil {
						peer.Sig.Get()
						return peer.DisplayName()
					}
					return ""
				}).Style(s.FontSize(15), s.FontWeight(s.Semibold), s.SingleLine(true))
			})
			ui.Button(i18n.T("profile.changePhoto")).OnClick(a.changeGroupPhoto)
		})
		ui.Column().Style(s.Width(s.Fill), s.Gap(3)).Children(func() {
			ui.Text(i18n.T("chat.groupTitle")).Style(profileLabel)
			ui.TextInput(a.groupTitle).
				MaxLength(128).
				Style(profileField).
				Label(i18n.T("chat.groupTitle")).
				Ref(&a.groupEl)
		})
		ui.Column().Style(s.Width(s.Fill), s.Gap(3)).Children(func() {
			ui.Text(i18n.T("chat.groupAbout")).Style(profileLabel)
			area := ui.TextArea(a.groupAbout).
				Lines(3, 6).
				Style(scheduleField)
			area.Label(i18n.T("chat.groupAbout"))
		})
		ui.Show(func() bool {
			peer := a.reg.Peer(a.groupPeer)
			return peer != nil && peer.IsGroup
		}, func() {
			ui.Text(i18n.T("chat.defaultPermissions")).Style(profileLabel)
			ui.Dynamic(func() {
				a.groupPermsLoading.Get()
				if a.groupPermsLoading.Get() {
					ui.Row().Style(s.Width(s.Fill), s.Height(40), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
						ui.Spinner()
					})
					return
				}
				labels := a.groupPermissionLabels()
				ui.Column().Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
					for i := range a.groupPerm {
						ui.Checkbox(a.groupPerm[i], labels[i])
					}
				})
			})
			if peer := a.reg.Peer(a.groupPeer); peer != nil && peer.Kind == model.PeerChannel {
				ui.Row().Style(settingsRowStyle).Children(func() {
					ui.Text(i18n.T("chat.slowMode")).Style(settingsLabel)
					ui.Dynamic(func() {
						slow := a.groupSlowMode.Get()
						ui.MenuButton(groupSlowLabel(slow), func(m *ui.Menu) {
							styleMenu(m)
							for _, option := range groupSlowOptions {
								option := option
								m.Item(groupSlowLabel(option)).Radio(slow == option).
									OnClick(func() { a.groupSlowMode.Set(option) })
							}
						})
					})
				})
			}
		})
		ui.Show(func() bool { return a.groupErr.Get() != "" }, func() {
			ui.Text(func() string { return a.groupErr.Get() }).Style(profileError)
		})
		ui.Row().Style(s.Width(s.Fill), s.Justify(s.End), s.Gap(8), s.PaddingTop(4)).Children(func() {
			ui.Button(i18n.T("common.cancel")).OnClick(a.closeGroupEditor)
			ui.PrimaryButton(i18n.T("common.save")).OnClick(a.saveGroupInfo)
		})
	})
}
