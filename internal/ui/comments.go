package appui

import (
	"fmt"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/i18n"
	"github.com/alimy/graem/internal/model"
)

func (a *App) openComments(m *model.Message) {
	if m == nil || m.Peer.Kind() != model.PeerChannel || m.ID <= 0 || a.service == nil {
		return
	}
	a.commentsPeer = m.Peer
	a.commentsMsgID = m.ID
	a.commentsPost.Set(m)
	a.commentsData.Set(nil)
	a.commentsErr.Set("")
	a.commentsDraft.Set("")
	a.commentsOpen.Set(true)
	a.loadComments()
}

func (a *App) closeComments() {
	a.commentsOpen.Set(false)
	a.commentsGen++
	a.commentsLoading.Set(false)
	a.commentsPost.Set(nil)
}

func (a *App) loadComments() {
	peer := a.reg.Peer(a.commentsPeer)
	if peer == nil || a.commentsMsgID <= 0 || a.service == nil {
		return
	}
	a.commentsGen++
	gen := a.commentsGen
	msgID := a.commentsMsgID
	a.commentsLoading.Set(true)
	a.commentsErr.Set("")
	go func() {
		data, peers, err := a.service.LoadComments(peer, msgID)
		a.postUI(func() {
			if gen != a.commentsGen || a.commentsPeer != peer.Key {
				return
			}
			a.commentsLoading.Set(false)
			if err != nil {
				a.commentsErr.Set(err.Error())
				return
			}
			a.applyPeers(peers, true)
			a.commentsData.Set(data)
		})
	}()
}

func (a *App) sendComment() {
	text := strings.TrimSpace(a.commentsDraft.Peek())
	data := a.commentsData.Peek()
	if text == "" || data == nil || data.DiscussionPeer == nil || data.RootID <= 0 || a.service == nil {
		return
	}
	peer := data.DiscussionPeer
	id := a.service.SendText(peer, text, data.RootID, 0)
	pending := model.NewMessage()
	pending.ID = -int(id)
	pending.RandomID = id
	pending.Peer = peer.Key
	pending.From = a.commentsPeer
	if self := a.self(); self != nil {
		pending.From = self.Key
	}
	pending.Date = time.Now()
	pending.Text = text
	pending.Out = true
	pending.ReplyToID = data.RootID
	pending.State = model.StatePending
	data.Messages = append(data.Messages, pending)
	data.Total = len(data.Messages)
	a.commentsData.Update(func(*model.Comments) *model.Comments { return data })
	a.commentsDraft.Set("")
	gen := a.commentsGen
	peerKey := a.commentsPeer
	msgID := a.commentsMsgID
	if a.ctx != nil {
		a.ctx.After(time.Second, func() {
			if a.commentsOpen.Peek() && gen == a.commentsGen && a.commentsPeer == peerKey && a.commentsMsgID == msgID {
				a.loadComments()
			}
		})
	}
}

func (a *App) commentsDialog() {
	ui.Dialog(a.commentsOpen, func(panel ui.Element) {
		panel.Label(i18n.T("chat.comments"))
		panel.Style(
			s.Width(s.Percent(92)), s.MaxWidth(560), s.Height(s.Percent(82)), s.MaxHeight(680),
			s.Padding(16), s.Gap(8),
		)
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Text(i18n.T("chat.comments")).Style(
				s.FontSize(19), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text), s.Grow(1),
			)
			ui.Dynamic(func() {
				data := a.commentsData.Get()
				if data == nil || data.DiscussionPeer == nil {
					return
				}
				ui.Button(i18n.T("chat.discussion")).Style(s.Height(28)).OnClick(func() {
					a.closeComments()
					a.openServicePeer(data.DiscussionPeer.Key)
				})
			})
			a.iconButton(iconClose, 32, a.closeComments)
		})
		ui.Dynamic(func() {
			post := a.commentsPost.Get()
			if post != nil {
				ui.Column().Style(s.Width(s.Fill), s.Gap(2), s.Padding(10), s.Radius(8), s.Background(s.Palette.Surface)).Children(func() {
					ui.Text(i18n.T("chat.comments.post")).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
					text := post.Text
					if text == "" {
						text = a.messagePreview(post)
					}
					ui.Text(text).Style(s.FontSize(12), s.TextColor(s.Palette.Text), s.MaxLines(2))
				})
			}
		})
		ui.Dynamic(func() {
			a.commentsLoading.Get()
			a.commentsErr.Get()
			a.commentsData.Get()
			switch {
			case a.commentsLoading.Get():
				ui.Row().Style(s.Width(s.Fill), s.Height(160), s.Align(s.Center), s.Justify(s.Center), s.Gap(8)).Children(func() {
					ui.Spinner()
					ui.Text(i18n.T("chats.loading")).Style(searchHintText)
				})
			case a.commentsErr.Get() != "":
				ui.Column().Style(s.Width(s.Fill), s.Height(160), s.Align(s.Center), s.Justify(s.Center), s.Gap(8)).Children(func() {
					ui.Text(i18n.T("comments.failed")).Style(s.FontSize(12), s.TextColor(s.Palette.Danger))
					ui.Text(a.commentsErr.Get()).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.MaxLines(2))
					ui.Button(i18n.T("stats.refresh")).Style(s.Height(28)).OnClick(a.loadComments)
				})
			default:
				data := a.commentsData.Get()
				if data == nil || len(data.Messages) == 0 {
					ui.Text(i18n.T("comments.empty")).Style(searchHintText)
					return
				}
				ui.ScrollView().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(func() {
					ui.Column().Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
						for _, comment := range data.Messages {
							a.commentRow(comment)
						}
					})
				})
			}
		})
		ui.Dynamic(func() {
			data := a.commentsData.Get()
			if data == nil || data.DiscussionPeer == nil {
				return
			}
			ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
				ui.Row().Style(s.Grow(1)).Children(func() {
					ui.TextInput(a.commentsDraft).
						Placeholder(i18n.T("comments.placeholder")).
						OnSubmit(a.sendComment).
						Style(profileField).
						Label(i18n.T("comments.placeholder"))
				})
				ui.PrimaryButton(i18n.T("chat.send")).
					Disabled(func() bool { return strings.TrimSpace(a.commentsDraft.Get()) == "" }).
					OnClick(a.sendComment)
			})
		})
	})
}

func (a *App) commentRow(comment *model.Message) {
	if comment == nil {
		return
	}
	peer := a.reg.Peer(comment.From)
	name := fmt.Sprintf("#%d", comment.From.ID())
	if peer != nil {
		peer.Sig.Get()
		name = peer.DisplayName()
	}
	ui.Row().Style(
		s.Width(s.Fill), s.Gap(8), s.Padding(6, 8), s.Radius(8),
		s.Hover(s.Background(s.Palette.SurfaceHover)), s.Cursor(s.CursorPointer),
	).Children(func() {
		if peer != nil {
			a.avatarView(peer, 30)
		}
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(6)).Children(func() {
				ui.Text(name).Style(s.FontSize(12), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text), s.SingleLine(true))
				ui.Text(i18n.DateLabel(comment.Date, time.Now())).Style(s.FontSize(10), s.TextColor(s.Palette.TextMuted))
				if comment.State == model.StatePending {
					ui.Text(i18n.T("chat.sending")).Style(s.FontSize(10), s.TextColor(s.Palette.TextMuted))
				}
			})
			ui.Text(comment.Text).Style(s.FontSize(13), s.TextColor(s.Palette.Text), s.MaxLines(4))
		})
	}).OnClick(func() {
		if comment.From != "" && (a.reg.Self == nil || comment.From != a.reg.Self.Key) {
			a.closeComments()
			a.openServicePeer(comment.From)
		}
	})
}
