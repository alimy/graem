package appui

import (
	"fmt"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/i18n"
	"github.com/alimy/graem/internal/model"
)

func (a *App) openChatPreview(peer *model.Peer) {
	if peer == nil {
		return
	}
	a.previewTarget = peer
	a.previewInviteHash = ""
	a.preview.Set(nil)
	a.previewErr.Set("")
	a.previewJoining.Set(false)
	a.previewLoading.Set(true)
	a.previewOpen.Set(true)
	go func() {
		data, err := a.service.LoadPeerPreview(peer)
		a.postUI(func() {
			a.previewLoading.Set(false)
			if err != nil {
				if peer != nil {
					a.preview.Set(&model.PeerPreview{
						Peer:        a.reg.UpsertPeer(peer),
						Title:       peer.DisplayName(),
						Unavailable: true,
					})
					return
				}
				a.previewErr.Set(err.Error())
				return
			}
			if data != nil && data.Peer != nil {
				data.Peer = a.reg.UpsertPeer(data.Peer)
				for _, message := range data.Messages {
					a.rememberMessagePeer(message)
				}
			}
			a.preview.Set(data)
		})
	}()
}

func (a *App) openInvitePreview(hash string) {
	if hash == "" {
		return
	}
	a.previewTarget = nil
	a.previewInviteHash = hash
	a.preview.Set(nil)
	a.previewErr.Set("")
	a.previewJoining.Set(false)
	a.previewLoading.Set(true)
	a.previewOpen.Set(true)
	go func() {
		data, err := a.service.CheckInvite(hash)
		a.postUI(func() {
			a.previewLoading.Set(false)
			if err != nil {
				a.previewErr.Set(err.Error())
				return
			}
			if data != nil && data.Peer != nil {
				data.Peer = a.reg.UpsertPeer(data.Peer)
			}
			a.preview.Set(data)
		})
	}()
}

func (a *App) closeChatPreview() {
	a.previewOpen.Set(false)
	a.previewLoading.Set(false)
	a.previewJoining.Set(false)
	a.preview.Set(nil)
	a.previewErr.Set("")
	a.previewInviteHash = ""
	a.previewTarget = nil
}

func (a *App) chatPreviewDialog() {
	ui.Dialog(a.previewOpen, func(panel ui.Element) {
		panel.Label(i18n.T("preview.title"))
		panel.Style(
			s.Width(s.Percent(92)), s.MaxWidth(460),
			s.Height(s.Percent(82)), s.MaxHeight(680),
			s.Padding(16), s.Gap(8),
		)
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Text(i18n.T("preview.title")).Style(
				s.FontSize(18), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text), s.Grow(1),
			)
			a.iconButton(iconClose, 32, a.closeChatPreview)
		})
		ui.Dynamic(func() {
			a.previewLoading.Get()
			a.previewErr.Get()
			a.previewJoining.Get()
			if a.previewLoading.Get() {
				ui.Row().Style(s.Width(s.Fill), s.Height(220), s.Align(s.Center), s.Justify(s.Center), s.Gap(8)).Children(func() {
					ui.Spinner()
					ui.Text(i18n.T("preview.loading")).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
				})
				return
			}
			if errText := a.previewErr.Get(); errText != "" {
				ui.Column().Style(s.Width(s.Fill), s.Height(220), s.Align(s.Center), s.Justify(s.Center), s.Gap(8)).Children(func() {
					ui.Text(i18n.T("preview.error")).Style(s.FontSize(12), s.TextColor(s.Palette.Danger))
					ui.Text(errText).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.MaxLines(2), s.MaxWidth(400))
					ui.Button(i18n.T("common.retry")).Style(s.Height(28)).OnClick(func() {
						if a.previewInviteHash != "" {
							a.openInvitePreview(a.previewInviteHash)
							return
						}
						a.openChatPreview(a.previewTarget)
					})
				})
				return
			}
			data := a.preview.Get()
			if data == nil || (data.Peer == nil && data.Title == "" && data.InviteHash == "") {
				ui.Column().Style(s.Width(s.Fill), s.Height(180), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
					ui.Text(i18n.T("preview.empty")).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
				})
				return
			}
			peer := data.Peer
			title := data.Title
			username := ""
			if peer != nil {
				peer.Sig.Get()
				title = peer.DisplayName()
				username = peer.Username
			}
			ui.ScrollView().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.Gap(8), s.Padding(4)).Children(func() {
					ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(12)).Children(func() {
						if peer != nil {
							a.avatarView(peer, 72)
						} else if data.Photo.Location.Kind != model.LocationNone {
							a.photoImageView(data.Photo, 72, 72, true, nil)
						} else {
							ui.Box().Style(s.Width(72), s.Height(72), s.Radius(36), s.Background(s.Palette.SurfacePressed), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
								ui.Text(firstRune(title)).Style(s.FontSize(24), s.FontWeight(s.Semibold), s.TextColor(s.Palette.TextMuted))
							})
						}
						ui.Column().Style(s.Grow(1), s.Gap(2), s.MinWidth(0)).Children(func() {
							ui.Text(title).Style(
								s.FontSize(19), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text), s.SingleLine(true),
							)
							if username != "" {
								ui.Text("@"+username).Style(s.FontSize(12), s.TextColor(s.Palette.Accent))
							}
							if data.Members > 0 {
								ui.Text(i18n.Tf("preview.members", data.Members)).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
							}
						})
					})
					if strings.TrimSpace(data.About) != "" {
						ui.Text(data.About).Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted), s.MaxLines(5))
					}
					if data.RequestNeeded {
						ui.Text(i18n.T("preview.requestNeeded")).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
					}
					if data.Unavailable {
						ui.Text(i18n.T("preview.unavailable")).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
					}
					if len(data.Messages) > 0 {
						ui.Text(i18n.T("preview.recent")).Style(settingsSectionTitle)
						for _, message := range data.Messages {
							ui.Row().Style(s.Width(s.Fill), s.Gap(6), s.Padding(4, 8)).Children(func() {
								ui.Text(i18n.ClockLabel(message.Date)).Style(
									s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.Width(42),
								)
								ui.Text(a.messagePreview(message)).Style(
									s.FontSize(12), s.TextColor(s.Palette.Text), s.MaxLines(2), s.Grow(1),
								)
							})
						}
					}
				})
			})
			ui.Row().Style(s.Width(s.Fill), s.Justify(s.End), s.Gap(8), s.PaddingTop(4)).Children(func() {
				ui.Button(i18n.T("common.cancel")).OnClick(a.closeChatPreview)
				if peer != nil && a.reg.Dialog(peer.Key) != nil {
					ui.PrimaryButton(i18n.T("preview.open")).OnClick(func() {
						a.closeChatPreview()
						a.openChat(peer.Key)
					})
				} else if !data.Unavailable && (data.InviteHash != "" || (peer != nil && peer.Kind == model.PeerChannel)) {
					ui.PrimaryButton(func() string {
						if a.previewJoining.Get() {
							return i18n.T("preview.joining")
						}
						if data.RequestNeeded {
							return i18n.T("preview.requestJoin")
						}
						return i18n.T("preview.join")
					}).OnClick(a.joinPreviewPeer)
				} else {
					ui.Text(i18n.T("preview.cannotJoin")).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
				}
			})
		})
	})
}

func (a *App) joinPreviewPeer() {
	if a.previewJoining.Peek() {
		return
	}
	data := a.preview.Peek()
	if data == nil {
		return
	}
	peer := data.Peer
	inviteHash := data.InviteHash
	a.previewJoining.Set(true)
	a.previewErr.Set("")
	go func() {
		var err error
		if inviteHash != "" {
			var joined *model.Peer
			joined, err = a.service.JoinInvite(inviteHash)
			if joined != nil {
				peer = joined
			}
		} else {
			if peer == nil {
				err = fmt.Errorf("no peer")
			} else {
				err = a.service.JoinPeer(peer)
			}
		}
		a.postUI(func() {
			a.previewJoining.Set(false)
			if err != nil {
				a.previewErr.Set(err.Error())
				return
			}
			a.closeChatPreview()
			if peer != nil {
				peer = a.reg.UpsertPeer(peer)
				a.ensurePreviewDialog(peer)
				a.openChat(peer.Key)
				a.toast(i18n.T("preview.joined"))
			} else if inviteHash != "" {
				a.toast(i18n.T("preview.requestSent"))
			}
		})
	}()
}

func firstRune(value string) string {
	for _, r := range value {
		return string(r)
	}
	return "?"
}

func (a *App) ensurePreviewDialog(peer *model.Peer) {
	if peer == nil || a.reg.Dialog(peer.Key) != nil {
		return
	}
	dialog := model.NewDialog(peer)
	a.reg.Dialogs = append(a.reg.Dialogs, dialog)
	a.reg.SortDialogs()
	a.reg.DialogsSig.Set(a.reg.Dialogs)
}
