package appui

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/i18n"
	"github.com/alimy/graem/internal/model"
)

func (a *App) openReactionList(m *model.Message) {
	if m == nil || m.ID <= 0 {
		return
	}
	peer := a.reg.Peer(m.Peer)
	if peer == nil {
		return
	}
	a.reactionPeer = peer
	a.reactionMsg = m
	a.reactionUsers.Set(nil)
	a.reactionErr.Set("")
	a.reactionLoading.Set(true)
	a.reactionOpen.Set(true)
	go func() {
		users, err := a.service.LoadReactionList(peer, m.ID)
		post := func(fn func()) {
			if a.ctx != nil {
				a.ctx.Post(fn)
				return
			}
			fn()
		}
		post(func() {
			if !a.reactionOpen.Peek() || a.reactionMsg != m {
				return
			}
			a.reactionLoading.Set(false)
			if err != nil {
				a.reactionErr.Set(err.Error())
				return
			}
			for _, user := range users {
				if user.Peer != nil && user.Peer.Sig == nil {
					user.Peer.Sig = ui.NewSignal(0)
				}
			}
			a.reactionUsers.Set(users)
		})
	}()
}

func (a *App) closeReactionList() {
	a.reactionOpen.Set(false)
	a.reactionUsers.Set(nil)
	a.reactionErr.Set("")
	a.reactionLoading.Set(false)
	a.reactionMsg = nil
	a.reactionPeer = nil
}

func (a *App) reactionUsersDialog() {
	ui.Dialog(a.reactionOpen, func(panel ui.Element) {
		panel.Label(i18n.T("chat.reactions"))
		panel.Style(
			s.Width(s.Percent(92)), s.MaxWidth(440),
			s.Height(s.Percent(72)), s.MaxHeight(620),
			s.Padding(16), s.Gap(8),
		)
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Icon(iconEmoji).Style(s.Width(18), s.Height(18), s.TextColor(s.Palette.TextMuted))
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(1)).Children(func() {
				ui.Text(i18n.T("chat.reactions")).Style(
					s.FontSize(18), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text),
				)
				ui.Text(func() string {
					if a.reactionMsg == nil {
						return ""
					}
					return model.FirstLine(a.messagePreview(a.reactionMsg), 120)
				}).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
			})
			a.iconButton(iconClose, 32, a.closeReactionList)
		})
		ui.Show(func() bool { return a.reactionLoading.Get() }, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(8)).Children(func() {
				ui.Spinner()
				ui.Text(i18n.T("chat.reactionsLoading")).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
			})
		}, func() {
			ui.Show(func() bool { return a.reactionErr.Get() != "" }, func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(6)).Children(func() {
					ui.Text(i18n.T("chat.reactionsFailed")).Style(s.FontSize(12), s.TextColor(s.Palette.Danger))
					ui.Text(func() string { return a.reactionErr.Get() }).Style(
						s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.MaxLines(2), s.MaxWidth(320),
					)
				})
			}, func() {
				ui.Dynamic(func() {
					users := a.reactionUsers.Get()
					if len(users) == 0 {
						ui.Text(i18n.T("chat.reactionsEmpty")).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
						return
					}
					ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
						ui.Column().Style(s.Width(s.Fill), s.Gap(2)).Children(func() {
							for _, user := range users {
								a.reactionUsersRow(user)
							}
						})
					})
				})
			})
		})
	})
}

func (a *App) reactionUsersRow(user model.ReactionUser) {
	peer := user.Peer
	label := i18n.T("chat.reactions")
	if peer != nil {
		label = peer.DisplayName()
	}
	row := ui.Row().Style(
		s.Width(s.Fill), s.MinHeight(48), s.Padding(4, 8), s.Gap(10),
		s.Direction(s.Horizontal), s.Align(s.Center), s.Radius(6),
		s.Hover(s.Background(s.Palette.SurfaceHover)),
	)
	if peer != nil {
		row.Style(s.Cursor(s.CursorPointer))
	}
	row.Children(func() {
		if peer != nil {
			a.avatarView(peer, 34)
		} else {
			ui.Box().Style(s.Width(34), s.Height(34), s.Radius(17), s.Background(s.Palette.Surface))
		}
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(1)).Children(func() {
			name := string(peer.Key)
			if peer != nil {
				peer.Sig.Get()
				name = peer.DisplayName()
			}
			ui.Text(name).Style(s.FontSize(13), s.FontWeight(s.Medium), s.SingleLine(true))
			ui.Text(i18n.TimeLabel(user.Date, time.Now())).Style(
				s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.SingleLine(true),
			)
		})
		a.reactionEmojiView(model.MessageReaction{Emoji: user.Emoji, DocumentID: user.DocumentID}, 22)
	})
	row.Label(label)
	if peer != nil {
		row.OnClick(func() {
			a.closeReactionList()
			a.openServicePeer(peer.Key)
		})
	}
}
