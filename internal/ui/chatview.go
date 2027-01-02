package appui

import (
	"time"

	"github.com/alimy/graem/internal/i18n"
	"github.com/alimy/graem/internal/model"
	"github.com/alimy/graem/internal/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	chatPage   = s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Background))
	chatHeader = s.Of(
		s.Height(theme.HeaderHeight), s.PaddingX(12),
		s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(10),
		s.Background(s.Palette.Background),
	)
	chatName   = s.Of(s.FontSize(13), s.FontWeight(s.Semibold), s.SingleLine(true))
	chatStatus = s.Of(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
	headerRule = s.Of(s.Height(1), s.Background(s.Palette.Border))
	iconBtn    = s.Of(
		s.Width(36), s.Height(36), s.Radius(18), s.Align(s.Center), s.Justify(s.Center),
		s.Cursor(s.CursorPointer), s.Background(s.Transparent),
		s.Hover(s.Background(s.Palette.SurfaceHover)),
	)
	composerBar = s.Of(
		s.Width(s.Fill), s.MinHeight(60), s.Padding(8, 10),
		s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8),
		s.Background(s.Palette.Background),
		s.BorderWidth(1, 0, 0, 0), s.BorderColor(s.Palette.Border),
	)
	composerField = s.Of(
		s.Width(s.Fill), s.MinHeight(theme.ComposerMinHeight), s.MaxHeight(theme.ComposerMaxHeight),
		s.Padding(9, 14), s.FontSize(13), s.Radius(10),
		s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
	)
	sendButton = s.Of(
		s.Width(theme.ComposerButton), s.Height(theme.ComposerButton),
		s.Radius(theme.ComposerButton/2), s.Padding(0), s.Gap(0),
		s.Background(theme.Accent), s.BorderWidth(0),
		s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true),
		s.Hover(s.Background(theme.AccentHover)),
		s.Pressed(s.Background(theme.AccentPressed)),
		ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 90 * time.Millisecond}, Colors: true}),
	)
	composerActionButton = s.Of(s.Height(36), s.PaddingX(20))
	composerFormatBar    = s.Of(
		s.Width(s.Fill), s.Height(36), s.PaddingX(12), s.Gap(4),
		s.Direction(s.Horizontal), s.Align(s.Center),
		s.Background(s.Palette.Background),
		s.BorderWidth(1, 0, 0, 0), s.BorderColor(s.Palette.Border),
	)
	composerFormatButton = s.Of(
		s.MinWidth(28), s.Height(24), s.PaddingX(6), s.Radius(5),
		s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer),
		s.Background(s.Transparent), s.Hover(s.Background(s.Palette.SurfaceHover)),
	)
	replyBar = s.Of(
		s.Width(s.Fill), s.Height(49), s.Padding(6, 10),
		s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8),
		s.Background(s.Palette.Surface),
		s.BorderWidth(1, 0, 0, 0), s.BorderColor(s.Palette.Border),
	)
	datePill = s.Of(
		s.Padding(theme.DatePillPadY, theme.DatePillPadX),
		s.Radius(6), s.Background(theme.ServiceBG),
		s.FontSize(13), s.FontWeight(s.Semibold), s.TextColor(theme.ServiceFG),
		s.Align(s.Center),
	)
	unreadLine = s.Of(s.FontSize(12), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Accent))
	emptyTitle = s.Of(s.FontSize(20), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text))
)

func (a *App) chatArea() {
	ui.Box().Style(chatPage).Children(func() {
		ui.DynamicOn(func() string { return a.selected.Get() }, func(key string) {
			if key == "" {
				a.emptyChat()
				return
			}
			a.chatWithPeer(model.PeerKey(key))
		})
	})
}

func (a *App) emptyChat() {
	ui.ZStack().Style(chatPage).Children(func() {
		ui.Show(func() bool { return a.chatWallpaper.Get() != nil }, func() {
			ui.Image(a.chatWallpaper.Get()).Fit(ui.Cover).Style(s.Width(s.Fill), s.Height(s.Fill))
		}, func() {
			ui.Box().Style(
				s.Width(s.Fill), s.Height(s.Fill),
				s.Dynamic(func() s.Attr { return ui.GradientFill(theme.ChatGradientNamed(a.chatBackground.Get())) }),
			)
		})
		ui.Column().Style(chatPage, s.Align(s.Center), s.Justify(s.Center), s.Gap(8)).Children(func() {
			ui.Box().Style(s.Width(84), s.Height(84), s.Radius(42), s.Background(s.Palette.Background.Alpha(0.7)), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
				ui.Text("G").Style(s.FontSize(40), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Accent))
			})
			ui.Text(i18n.T("chat.empty.title")).Style(emptyTitle)
			ui.Text(i18n.T("chat.empty.subtitle")).Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
		})
	})
}

func (a *App) chatWithPeer(key model.PeerKey) {
	peer := a.reg.Peer(key)
	if peer == nil {
		a.emptyChat()
		return
	}
	dialog := a.reg.Dialog(key)
	ui.Column().Style(chatPage).Children(func() {
		a.chatHeaderView(key, peer, dialog)
		ui.Box().Style(headerRule)
		ui.Show(func() bool {
			peer.Sig.Get()
			return peer.IsForum
		}, func() {
			a.topicBar()
		})
		a.selectionBarView(key)
		ui.Show(func() bool {
			if h := a.reg.Histories[key]; h != nil {
				h.RowsSig.Get()
				return !h.Selecting
			}
			return true
		}, func() {
			a.pinnedBar(key)
		})
		ui.Show(func() bool { return a.jumpContext.Get() == key }, func() {
			a.jumpContextBar(key)
		})
		ui.ZStack().Style(s.Grow(1), s.MinHeight(0)).Children(func() {
			ui.Show(func() bool { return a.chatWallpaper.Get() != nil }, func() {
				ui.Image(a.chatWallpaper.Get()).Fit(ui.Cover).Style(s.Width(s.Fill), s.Height(s.Fill))
			}, func() {
				ui.Box().Style(
					s.Width(s.Fill), s.Height(s.Fill),
					s.Dynamic(func() s.Attr { return ui.GradientFill(theme.ChatGradientNamed(a.chatBackground.Get())) }),
				)
			})
			ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
				a.messageListView(key)
			})
			ui.Show(func() bool { return a.stickyDate.Get() != "" }, func() {
				ui.Row().Style(
					s.Position(s.Absolute), s.Top(6), s.Left(0), s.Right(0), s.Justify(s.Center),
				).PassThrough(true).Children(func() {
					ui.Text(func() string { return a.stickyDate.Get() }).Style(datePill)
				})
			})
		})
		a.composerView(key, peer)
	})
}

func (a *App) chatHeaderView(key model.PeerKey, peer *model.Peer, dialog *model.Dialog) {
	ui.Row().Style(chatHeader).Children(func() {
		ui.Show(func() bool { return a.chatBackCount.Get() > 0 || a.isNarrow() }, func() {
			a.iconButtonElement(iconBack, 36, a.backToPreviousChat).Label(i18n.T("chat.back"))
		})
		ui.Box().Style(s.Width(theme.AvatarHeader), s.Height(theme.AvatarHeader)).
			Label(i18n.T("chat.info")).Tooltip(i18n.T("chat.info")).
			Focusable().Role(ui.RoleButton).
			Children(func() {
				a.avatarView(peer, theme.AvatarHeader)
			}).OnClick(a.openChatInfoDialog)
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(1), s.Cursor(s.CursorPointer)).Children(func() {
			ui.Text(func() string {
				peer.Sig.Get()
				return peer.DisplayName()
			}).Style(chatName)
			ui.Text(func() string {
				a.tick.Get()
				peer.Sig.Get()
				if dialog != nil {
					dialog.Sig.Get()
				}
				return a.statusText(peer, dialog)
			}).Style(chatStatus)
		}).OnClick(a.openChatInfoDialog)
		if peer.IsBot && (peer.BotMenuURL != "" || peer.BotMenuCommands) {
			ui.Dynamic(func() {
				peer.Sig.Get()
				if peer.BotMenuURL == "" && !peer.BotMenuCommands {
					return
				}
				label := peer.BotMenuText
				if label == "" {
					label = i18n.T("chat.menu")
				}
				ui.Button(label).Style(s.Height(30), s.PaddingX(10), s.FontSize(12)).
					OnClick(func() {
						if peer.BotMenuURL != "" {
							a.openWebApp(peer.BotMenuURL)
							return
						}
						a.draft.Set("/")
						a.commandQueryChanged("/")
						a.focusComposer()
					})
			})
		}
		if peer.Kind == model.PeerUser && !peer.IsSelf {
			a.iconButtonElement(iconPhone, 36, func() { a.startCall(peer) }).Label(i18n.T("chat.call"))
		}
		a.iconButtonElement(iconSearch, 36, a.openChatSearch).Label(i18n.T("chat.search"))
		side := a.iconButtonElement(iconSidebar, 36, a.toggleInfoPanel)
		side.Label(i18n.T("chat.info"))
		side.Style(s.Background(func() s.Color {
			if a.infoOpen.Get() {
				return s.Palette.SurfaceHover
			}
			return s.Transparent
		}))
		a.menuIconButton(iconMore, 36, func(m *ui.Menu) {
			styleMenu(m)
			if dialog != nil {
				a.menuItem(m, i18n.T("chat.search"), iconSearch).Shortcut(ui.Ctrl, ui.KeyF).OnClick(a.openChatSearch)
				m.Separator()
				a.menuItem(m, i18n.T("chat.export"), iconExport).OnClick(a.openExportChat)
				a.menuSubmenu(m, i18n.T("chat.notifications.mute"), iconMute, func(m *ui.Menu) {
					a.notificationMenu(m, dialog)
				})
				a.menuItem(m, i18n.T("chat.notifications.settings"), iconBell).
					OnClick(func() { a.openNotifySettings(dialog) })
				m.Separator()
				if dialog.FolderID == 1 {
					a.menuItem(m, i18n.T("chats.unarchiveChat"), iconArchive).OnClick(func() { a.archiveDialog(dialog) })
				} else {
					a.menuItem(m, i18n.T("chats.archiveChat"), iconArchive).OnClick(func() { a.archiveDialog(dialog) })
				}
				a.menuItem(m, i18n.T("chat.scheduledMessages"), iconClock).OnClick(a.openScheduledMessages)
				a.menuItem(m, i18n.T("chat.schedule"), iconClock).OnClick(a.openSchedule)
				a.menuItem(m, i18n.T("chats.clearHistory"), iconDelete).OnClick(func() { a.clearHistory(dialog) })
				a.menuItem(m, i18n.T("chats.deleteChat"), iconDelete).
					IconColor(s.Palette.Danger).Danger().
					OnClick(func() { a.deleteChat(dialog) })
			}
		}).Label(i18n.T("menu.options"))
	})
}

func (a *App) pinnedMessage(key model.PeerKey) *model.Message {
	h := a.reg.Histories[key]
	if h == nil {
		return nil
	}
	for i := len(h.Messages) - 1; i >= 0; i-- {
		if h.Messages[i].Pinned {
			return h.Messages[i]
		}
	}
	return nil
}

func (a *App) pinnedBar(key model.PeerKey) {
	ui.Show(func() bool {
		if h := a.reg.Histories[key]; h != nil {
			h.RowsSig.Get()
		}
		return a.pinnedMessage(key) != nil
	}, func() {
		ui.Row().Style(
			s.Width(s.Fill), s.Height(40), s.PaddingX(12), s.Gap(8), s.Align(s.Center),
			s.Background(s.Palette.Surface),
			s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border),
		).Children(func() {
			ui.Icon(iconPin).Style(s.Width(16), s.Height(16), s.TextColor(s.Palette.Accent))
			ui.Text(func() string {
				m := a.pinnedMessage(key)
				if m == nil {
					return ""
				}
				m.Rev.Get()
				return model.FirstLine(a.messagePreview(m), 120)
			}).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.SingleLine(true), s.Grow(1))
			a.iconButton(iconMore, 28, func() {
				if peer := a.reg.Peer(key); peer != nil {
					a.openPinnedList(peer)
				}
			})
			a.iconButton(iconClose, 28, func() {
				if m := a.pinnedMessage(key); m != nil {
					a.pinMessage(m)
					if h := a.reg.Histories[key]; h != nil {
						h.Rebuild()
					}
				}
			})
		}).OnClick(func() {
			if m := a.pinnedMessage(key); m != nil {
				a.jumpToMessage(key, m.ID)
			}
		})
	})
}

func (a *App) statusText(peer *model.Peer, dialog *model.Dialog) string {
	if a.ready.Get() && !a.connected.Get() {
		return i18n.T("auth.connecting")
	}
	if typing := a.reg.TypingText(peer.Key, time.Now()); typing != "" {
		if peer.IsGroup || peer.IsChannel {
			return typing + " " + i18n.T("chat.typing")
		}
		return i18n.T("chat.typing")
	}
	switch {
	case peer.IsGroup:
		if peer.Members > 0 {
			return i18n.Tf("chat.members", peer.Members)
		}
		return ""
	case peer.IsChannel:
		if peer.Members > 0 {
			return i18n.Tf("chat.subscribers", peer.Members)
		}
		return ""
	case peer.Online:
		return i18n.T("chat.online")
	case !peer.LastSeen.IsZero():
		return i18n.T("chat.lastSeenRecently")
	case !peer.IsBot:
		return i18n.T("chat.lastSeenRecently")
	default:
		return ""
	}
}

func (a *App) startStickyTicker() {
	if a.ctx == nil {
		return
	}
	a.ctx.After(50*time.Millisecond, func() {
		a.updateStickyOverlay()
		a.startStickyTicker()
	})
}

func (a *App) updateStickyOverlay() {
	h := a.currentHistory()
	if h == nil || a.msgList == nil || len(h.Rows) == 0 {
		a.stickyDate.Set("")
		return
	}
	first, _ := a.msgList.Visible()
	if first < 0 || first >= len(h.Rows) {
		a.stickyDate.Set("")
		return
	}
	date := ""
	if h.Rows[first].Kind != model.RowDate {
		for i := first; i >= 0; i-- {
			row := h.Rows[i]
			if row.Kind == model.RowDate {
				date = i18n.DateLabel(row.Date, time.Now())
				break
			}
		}
	}
	a.stickyDate.Set(date)
}

func (a *App) messageListView(key model.PeerKey) {
	h := a.reg.EnsureHistory(key)
	if h == nil {
		return
	}
	if a.reg.Histories[key] == nil {
		a.reg.Histories[key] = h
	}
	ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		list := ui.List(h.RowsSig, func(row model.ChatRow) string { return row.Key }, func(row model.ChatRow, r ui.ListRow) {
			a.messageRow(h, row, r)
		}).
			EstimatedRowHeight(58).
			Overscan(10).
			FollowEnd().
			RowStyle(s.Of(s.Width(s.Fill))).
			Style(s.Width(s.Fill), s.Height(s.Fill))
		a.msgList = list
		ui.Show(func() bool {
			return list.Valid() && !list.AtEnd() && a.jumpContext.Get() != key
		}, func() {
			ui.Box().Style(
				s.Position(s.Absolute), s.Right(18), s.Bottom(18),
				s.Width(44), s.Height(44), s.Radius(22),
				s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
				s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer),
				s.Hover(s.Background(s.Palette.SurfaceHover)),
			).Label(i18n.T("common.scrollDown")).Tooltip(i18n.T("common.scrollDown")).
				Focusable().Role(ui.RoleButton).
				Children(func() {
					ui.Icon(iconDown).Style(s.Width(20), s.Height(20), s.TextColor(s.Palette.TextMuted))
				}).OnClick(func() {
				list.ScrollToEnd()
			})
		})
	})
}

func (a *App) messageRow(h *model.History, row model.ChatRow, r ui.ListRow) {
	if r.Element().Valid() {
		if label := a.messageRowLabel(row); label != "" {
			r.Element().Label(label)
		}
	}
	switch row.Kind {
	case model.RowTop:
		a.topLoaderRow(h)
	case model.RowDate:
		ui.Row().Style(s.Width(s.Fill), s.Justify(s.Center), s.Padding(10, 0, 4, 0)).Children(func() {
			ui.Text(i18n.DateLabel(row.Date, time.Now())).Style(datePill)
		})
	case model.RowUnread:
		ui.Row().Style(s.Width(s.Fill), s.Justify(s.Center), s.Padding(8)).Children(func() {
			ui.Text(i18n.T("chat.unread")).Style(unreadLine)
		})
	case model.RowMessage:
		a.messageBubble(row)
	}
}

func (a *App) bubbleTail(out bool, color s.Color) {
	ui.Box().Style(
		s.Position(s.Absolute), s.Width(10), s.Height(12), s.Bottom(-6),
	).PassThrough(true).Style(func() s.Attr {
		if out {
			return s.Of(s.Right(-4))
		}
		return s.Of(s.Left(-4))
	}()).Draw(func(p *ui.Painter, r ui.Rect) {
		path := &ui.Path{}
		if out {
			path.MoveTo(r.X, r.Y)
			path.LineTo(r.X+r.W*0.62, r.Y)
			path.LineTo(r.X+r.W, r.Y+r.H)
			path.QuadTo(r.X+r.W*0.35, r.Y+r.H*0.68, r.X, r.Y+r.H*0.5)
		} else {
			path.MoveTo(r.X+r.W, r.Y)
			path.LineTo(r.X+r.W*0.38, r.Y)
			path.LineTo(r.X, r.Y+r.H)
			path.QuadTo(r.X+r.W*0.65, r.Y+r.H*0.68, r.X+r.W, r.Y+r.H*0.5)
		}
		path.Close()
		p.FillPath(path, color)
	})
}
