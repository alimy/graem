package appui

import (
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/i18n"
	"github.com/alimy/graem/internal/model"
	"github.com/alimy/graem/internal/theme"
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
			ui.Show(func() bool { return a.stickySender.Get() != nil }, func() {
				ui.Box().Style(
					s.Position(s.Absolute), s.Left(16), s.Top(func() float32 { return a.stickyTop.Get() }),
					s.Width(theme.AvatarMsg), s.Height(theme.AvatarMsg),
				).PassThrough(true).Label(func() string {
					if peer := a.stickySender.Get(); peer != nil {
						return peer.DisplayName()
					}
					return ""
				}).Children(func() {
					ui.Dynamic(func() {
						if peer := a.stickySender.Get(); peer != nil {
							a.avatarView(peer, theme.AvatarMsg)
						}
					})
				})
			})
		})
		a.composerView(key, peer)
	})
}

func (a *App) chatHeaderView(key model.PeerKey, peer *model.Peer, dialog *model.Dialog) {
	ui.Row().Style(chatHeader).Children(func() {
		ui.Show(func() bool { return a.isNarrow() }, func() {
			a.iconButtonElement(iconBack, 36, a.closeChat).Label(i18n.T("chat.back"))
		})
		ui.Box().Style(s.Width(theme.AvatarHeader), s.Height(theme.AvatarHeader)).
			Label(i18n.T("chat.info")).Tooltip(i18n.T("chat.info")).
			Focusable().Role(ui.RoleButton).
			Children(func() {
				a.avatarView(peer, theme.AvatarHeader)
			}).OnClick(a.openChatInfoDialog)
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(1)).Children(func() {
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
		})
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
				a.scrollToMessage(m.ID)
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
		a.stickySender.Set(nil)
		a.stickyTop.Set(0)
		return
	}
	first, last := a.msgList.Visible()
	if first < 0 {
		a.stickyDate.Set("")
		a.stickySender.Set(nil)
		a.stickyTop.Set(0)
		return
	}
	if first >= len(h.Rows) {
		first = len(h.Rows) - 1
	}
	if last > len(h.Rows) {
		last = len(h.Rows)
	}
	keep := make(map[string]bool, max(last-first, 0))
	for i := first; i < last; i++ {
		keep[h.Rows[i].Key] = true
	}
	for key := range a.rowElements {
		if !keep[key] {
			delete(a.rowElements, key)
		}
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

	viewport := a.msgList.Bounds()
	if viewport.H <= 0 {
		a.stickySender.Set(nil)
		a.stickyTop.Set(0)
		return
	}
	var sender *model.Peer
	stickyIndex := -1
	if peer := a.reg.Peer(model.PeerKey(a.selected.Peek())); peer != nil && (peer.IsGroup || peer.IsChannel) {
		end := last - 1
		for i := end; i >= first; i-- {
			row := h.Rows[i]
			m := row.Msg
			if m == nil && len(row.Album) > 0 {
				m = row.Album[0]
			}
			if m == nil || m.Service || m.Out {
				continue
			}
			key := m.From
			if key == "" {
				key = m.Peer
			}
			from := a.reg.Peer(key)
			if row.ShowAvatar {
				if from != nil {
					if r, ok := a.rowBounds(h, i); ok && r.Y+r.H > viewport.Y+viewport.H {
						sender = from
						stickyIndex = i
					}
				}
				break
			}
			sender = from
			stickyIndex = i
			break
		}
	}
	a.stickySender.Set(sender)
	if sender == nil || stickyIndex < 0 {
		a.stickyTop.Set(0)
		return
	}
	const bottomSkip = 6
	size := float32(theme.AvatarMsg)
	bottom := viewport.Y + viewport.H - bottomSkip
	if r, ok := a.rowBounds(h, stickyIndex); ok {
		if natural := r.Y + r.H - bottomSkip; natural < bottom {
			bottom = natural
		}
	}
	startIndex := stickyIndex
	for startIndex > first {
		group := h.Rows[startIndex].Group
		if group != model.GroupMiddle && group != model.GroupLast {
			break
		}
		startIndex--
	}
	groupTop := viewport.Y
	if r, ok := a.rowBounds(h, startIndex); ok {
		groupTop = r.Y
	}
	if bottom < groupTop+size {
		bottom = groupTop + size
	}
	top := bottom - size - viewport.Y
	if top < 0 {
		top = 0
	}
	a.stickyTop.Set(top)
}

func (a *App) rowBounds(h *model.History, index int) (ui.Rect, bool) {
	if h == nil || index < 0 || index >= len(h.Rows) {
		return ui.Rect{}, false
	}
	el := a.rowElements[h.Rows[index].Key]
	if !el.Valid() {
		return ui.Rect{}, false
	}
	r := el.Bounds()
	if r.H <= 0 {
		return ui.Rect{}, false
	}
	return r, true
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
		if r.Element().Valid() {
			a.rowElements[row.Key] = r.Element()
		}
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

func (a *App) messageRowLabel(row model.ChatRow) string {
	switch row.Kind {
	case model.RowDate:
		return i18n.DateLabel(row.Date, time.Now())
	case model.RowUnread:
		return i18n.T("chat.unread")
	case model.RowMessage:
		m := row.Msg
		if m == nil && len(row.Album) > 0 {
			m = row.Album[0]
		}
		if m == nil {
			return ""
		}
		if m.Service {
			return a.serviceText(m)
		}
		sender := ""
		if m.Out {
			sender = i18n.T("search.you")
		} else {
			key := m.From
			if key == "" {
				key = m.Peer
			}
			if from := a.reg.Peer(key); from != nil {
				from.Sig.Get()
				sender = from.DisplayName()
			}
		}
		parts := make([]string, 0, 3)
		if sender != "" {
			parts = append(parts, sender)
		}
		parts = append(parts, i18n.TimeLabel(m.Date, time.Now()))
		if preview := model.FirstLine(a.messagePreview(m), 120); preview != "" {
			parts = append(parts, preview)
		}
		return strings.Join(parts, ", ")
	default:
		return ""
	}
}

func (a *App) jumpContextBar(key model.PeerKey) {
	label := i18n.T("chat.jumpContext")
	if query := strings.TrimSpace(a.highlightQuery.Get()); query != "" {
		label = i18n.Tf("search.context", model.FirstLine(query, 60))
	}
	ui.Row().Style(
		s.Width(s.Fill), s.Height(36), s.PaddingX(12), s.Gap(8),
		s.Align(s.Center), s.Background(s.Palette.Background),
		s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border),
	).Children(func() {
		ui.Icon(iconSearch).Style(s.Width(14), s.Height(14), s.TextColor(s.Palette.TextMuted))
		ui.Text(label).Style(
			s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.SingleLine(true), s.Grow(1),
		)
		ui.Text(i18n.T("search.backToLatest")).Style(
			s.FontSize(12), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Accent),
			s.Cursor(s.CursorPointer),
		).OnClick(func() { a.returnToLatest(key) })
	})
}

func (a *App) topLoaderRow(h *model.History) {
	if len(h.Messages) == 0 {
		ui.Row().Style(s.Width(s.Fill), s.Justify(s.Center), s.Padding(16)).Children(func() {
			ui.Show(func() bool { return h.Loading }, func() {
				ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
					ui.Spinner()
					ui.Text(i18n.T("chat.loadingOlder")).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
				})
			}, func() {
				ui.Text(i18n.T("chat.empty.title")).Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
			})
		})
		return
	}
	ui.Row().Style(s.Width(s.Fill), s.Justify(s.Center), s.Padding(8)).Children(func() {
		ui.Show(func() bool { return h.Loading }, func() {
			ui.Text(i18n.T("chat.loadingOlder")).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
		}, func() {
			ui.Show(func() bool { return !h.LoadedAll }, func() {
				ui.Text(i18n.T("chat.loadEarlier")).Style(s.FontSize(12), s.TextColor(s.Palette.Accent), s.Cursor(s.CursorPointer)).OnClick(a.loadOlder)
			}, func() {
				ui.Text(i18n.T("chat.noOlder")).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
			})
		})
	})
}

func (a *App) composerView(key model.PeerKey, peer *model.Peer) {
	ui.Column().Style(s.Width(s.Fill)).Children(func() {
		ui.Show(func() bool { return a.replyTo.Get() != nil || a.editing.Get() != nil }, func() {
			a.composerModeBar()
		})
		ui.Show(func() bool { return a.uploading.Get() }, func() {
			ui.Row().Style(s.Padding(2, 14), s.Gap(8), s.Align(s.Center)).Children(func() {
				ui.Spinner()
				ui.Text(i18n.T("chat.uploading")).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
			})
		})
		ui.Row().Style(composerBar).Children(func() {
			attach := a.iconButtonElement(iconAttach, 40, func() {
				a.attachOpen.Update(func(open bool) bool { return !open })
			})
			attach.Label(i18n.T("chat.attach"))
			attach.Style(s.Background(func() s.Color {
				if a.attachOpen.Get() {
					return s.Palette.SurfaceHover
				}
				return s.Transparent
			}))
			attach.OnHover(a.hoverAttach)
			ui.Popover(attach, a.attachOpen, func(panel ui.Element) {
				panel.OnHover(a.hoverAttachPanel)
				a.attachPanel(panel)
			})
			area := ui.TextArea(a.draft).
				Placeholder(i18n.T("chat.placeholder")).
				Lines(1, 8).
				OnChange(func() {
					a.service.SetTyping(peer, a.topicIDFor(peer))
					text := a.draft.Peek()
					a.drafts[key] = text
					if d := a.reg.Dialog(key); d != nil {
						d.Draft = text
						d.Touch()
					}
					if a.hooks.Store != nil {
						reply := 0
						if m := a.replyTo.Peek(); m != nil {
							reply = m.ID
						}
						a.hooks.Store.PersistDraft(key, text, nil, reply)
					}
					a.inlineQueryChanged(text)
				}).
				OnSubmit(a.send)
			area.Label(i18n.T("chat.messageField"))
			area.OnTextKey(func(ev ui.TextKey) bool {
				if ev.Key == ui.KeyUp && ev.Mods == 0 && strings.TrimSpace(a.draft.Peek()) == "" &&
					a.editing.Peek() == nil && a.replyTo.Peek() == nil {
					if last := a.lastEditableOutgoing(); last != nil {
						a.editMessage(last)
						return true
					}
				}
				if ev.Key == ui.KeyEscape && a.inlineOpen.Peek() {
					a.closeInline()
					return true
				}
				if ev.Key == ui.KeyEscape && (a.replyTo.Peek() != nil || a.editing.Peek() != nil) {
					a.cancelComposerMode()
					return true
				}
				if ev.Key == ui.KeyEnter && ev.Mods&ui.Shift == 0 {
					if a.sendOnEnter.Get() {
						a.send()
						return true
					}
				}
				return false
			})
			a.composerArea = area
			area.Style(composerField)
			area.Ref(&a.composer)
			ui.Popover(area.Element, a.inlineOpen, func(panel ui.Element) {
				a.inlinePanel(panel)
			}, ui.Placement{Side: ui.SideTop, Align: s.Start, Offset: 6})
			emoji := a.iconButtonElement(iconEmoji, 40, func() {
				a.emojiOpen.Update(func(open bool) bool { return !open })
			})
			emoji.Label(i18n.T("chat.emoji"))
			emoji.Style(s.Background(func() s.Color {
				if a.emojiOpen.Get() {
					return s.Palette.SurfaceHover
				}
				return s.Transparent
			}))
			emoji.OnHover(a.hoverEmoji)
			ui.Popover(emoji, a.emojiOpen, func(panel ui.Element) {
				panel.OnHover(a.hoverEmojiPanel)
				a.emojiPanel(panel)
			})
			send := ui.Button("").Style(sendButton).
				Label(i18n.T("chat.send")).
				Disabled(func() bool {
					return strings.TrimSpace(a.draft.Get()) == "" && a.editing.Get() == nil
				})
			send.Children(func() {
				ui.Box().Style(s.Width(24), s.Height(24), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
					ui.Icon(iconSendFill).Style(s.Width(21), s.Height(21), s.TextColor(theme.ServiceFG))
				})
			})
			send.OnClick(a.send)
		})
	})
}

func (a *App) composerModeBar() {
	ui.Row().Style(replyBar).Children(func() {
		ui.Box().Style(s.Width(2), s.Height(32), s.Radius(1), s.Background(theme.Accent))
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
			ui.Text(func() string {
				if a.editing.Get() != nil {
					return i18n.T("chat.editMessage")
				}
				if m := a.replyTo.Get(); m != nil {
					if from := a.reg.Peer(m.From); from != nil {
						return i18n.T("chat.replyTo") + " " + from.DisplayName()
					}
				}
				return i18n.T("chat.reply")
			}).Style(s.FontSize(12), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Accent), s.SingleLine(true))
			ui.Text(func() string {
				if m := a.editing.Get(); m != nil {
					return model.FirstLine(m.Text, 120)
				}
				if m := a.replyTo.Get(); m != nil {
					return model.FirstLine(a.messagePreview(m), 120)
				}
				return ""
			}).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
		})
		a.iconButton(iconClose, 32, a.cancelComposerMode)
	})
}

func (a *App) iconButton(icon *ui.SVG, size float32, onClick func()) {
	a.iconButtonElement(icon, size, onClick)
}

func (a *App) menuIconButton(icon *ui.SVG, size float32, build func(*ui.Menu)) ui.Element {
	el := ui.Box().Style(
		s.Width(size), s.Height(size), s.Radius(size/2),
		s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer),
		s.Background(s.Transparent), s.Hover(s.Background(s.Palette.SurfaceHover)),
		ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 90 * time.Millisecond}, Colors: true}),
	).Focusable().Role(ui.RoleMenuButton)
	if label := iconButtonLabel(icon); label != "" {
		el.Label(label).Tooltip(label)
	}
	el.Children(func() {
		ui.Icon(icon).Style(s.Width(19), s.Height(19), s.TextColor(s.Palette.TextMuted))
	})
	el.Menu(build)
	return el
}

func (a *App) iconButtonElement(icon *ui.SVG, size float32, onClick func()) ui.Element {
	el := ui.Box().Style(
		s.Width(size), s.Height(size), s.Radius(size/2),
		s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer),
		s.Background(s.Transparent), s.Hover(s.Background(s.Palette.SurfaceHover)),
		ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 90 * time.Millisecond}, Colors: true}),
	).Focusable().Role(ui.RoleButton)
	if label := iconButtonLabel(icon); label != "" {
		el.Label(label).Tooltip(label)
	}
	return el.Children(func() {
		ui.Icon(icon).Style(s.Width(20), s.Height(20), s.TextColor(s.Palette.TextMuted))
	}).OnClick(onClick)
}

func iconButtonLabel(icon *ui.SVG) string {
	switch icon {
	case iconClose:
		return i18n.T("common.close")
	case iconBack:
		return i18n.T("chat.back")
	case iconSearch:
		return i18n.T("chat.search")
	case iconMenu:
		return i18n.T("menu.main")
	case iconMore:
		return i18n.T("common.more")
	case iconSidebar:
		return i18n.T("chat.info")
	case iconSend:
		return i18n.T("chat.send")
	case iconAttach:
		return i18n.T("chat.attach")
	case iconEmoji:
		return i18n.T("chat.emoji")
	case iconMute:
		return i18n.T("chat.notifications.mute")
	case iconVolume:
		return i18n.T("chat.audio")
	case iconPlay:
		return i18n.T("common.play")
	case iconPause:
		return i18n.T("common.pause")
	case iconDownload:
		return i18n.T("common.download")
	case iconDelete:
		return i18n.T("common.delete")
	case iconEdit:
		return i18n.T("common.edit")
	case iconUser:
		return i18n.T("common.user")
	case iconSettings:
		return i18n.T("menu.settings")
	case iconPhoto:
		return i18n.T("chat.photo")
	case iconPin:
		return i18n.T("chat.pin")
	case iconReply:
		return i18n.T("chat.reply")
	case iconForward:
		return i18n.T("chat.forward")
	case iconCopy:
		return i18n.T("chat.copy")
	case iconFile:
		return i18n.T("menu.files")
	case iconDown:
		return i18n.T("common.scrollDown")
	default:
		return ""
	}
}

type emojiCategory struct {
	key    string
	label  string
	symbol string
	emojis []string
}

var emojiCategories = []emojiCategory{
	{
		key: "smileys", label: "emoji.smileys", symbol: "😀",
		emojis: []string{
			"😀", "😁", "😂", "🤣", "😊", "😍", "😘", "😎",
			"🤔", "😅", "😭", "😡", "😉", "😋", "🤗", "🤩",
			"🥳", "😴", "🤯", "😱", "😇", "🙂", "🙃", "😐",
			"😴", "🤤", "😷", "🤒", "🥶", "🥵", "😳", "🥺",
		},
	},
	{
		key: "people", label: "emoji.people", symbol: "👍",
		emojis: []string{
			"👍", "👎", "👏", "🙏", "👌", "🤝", "💪", "🙌",
			"👋", "🤞", "✌️", "🤟", "👊", "🫶", "🤙", "☝️",
			"👆", "👇", "👈", "👉", "✋", "🤚", "🖐️", "🖖",
			"🤲", "👐", "🫰", "🤌", "🫵", "🙋", "🙆", "🙅",
		},
	},
	{
		key: "nature", label: "emoji.nature", symbol: "🐶",
		emojis: []string{
			"🐶", "🐱", "🐭", "🐹", "🐰", "🦊", "🐻", "🐼",
			"🐨", "🐯", "🦁", "🐮", "🐷", "🐸", "🐵", "🦄",
			"🐔", "🐧", "🐦", "🦋", "🐝", "🐢", "🐬", "🐳",
			"🌳", "🌲", "🌴", "🌵", "🌷", "🌹", "🌻", "🌺",
		},
	},
	{
		key: "food", label: "emoji.food", symbol: "☕",
		emojis: []string{
			"☕", "🍕", "🍔", "🍟", "🌮", "🍣", "🍎", "🍌",
			"🍓", "🍇", "🍉", "🍰", "🎂", "🍺", "🍷", "🥤",
			"🍩", "🍪", "🍫", "🍿", "🥗", "🍜", "🍚", "🍤",
			"🧁", "🍦", "🍭", "🍬", "🍯", "🥐", "🥖", "🧀",
		},
	},
	{
		key: "activity", label: "emoji.activity", symbol: "⚽",
		emojis: []string{
			"⚽", "🏀", "🏈", "🎾", "🏐", "🎮", "🎯", "🎧",
			"🎸", "🎹", "🎤", "🏆", "🥇", "🎉", "🎨", "🎬",
			"🎳", "🏓", "🏸", "🥊", "🛹", "🎲", "🎰", "🧩",
		},
	},
	{
		key: "travel", label: "emoji.travel", symbol: "🚀",
		emojis: []string{
			"🚀", "✈️", "🚗", "🚕", "🚌", "🚲", "🚂", "🛫",
			"🏖️", "🌍", "🗺️", "🏔️", "🌋", "🏕️", "🏠", "🏢",
			"🗼", "🏰", "⛵", "🚁", "🚢", "🚉", "🛤️", "🌅",
		},
	},
	{
		key: "objects", label: "emoji.objects", symbol: "💡",
		emojis: []string{
			"💬", "📎", "📷", "🎵", "💡", "📱", "💻", "⌚",
			"🎁", "🔑", "📚", "✏️", "📝", "📌", "📁", "🔒",
			"🔔", "🔋", "💎", "🛒", "🧸", "🪄", "🏷️", "📊",
		},
	},
	{
		key: "symbols", label: "emoji.symbols", symbol: "❤️",
		emojis: []string{
			"❤️", "🔥", "✨", "💯", "✅", "❌", "⚠️", "❗",
			"❓", "⭐", "🌙", "☀️", "💤", "💥", "💫", "♻️",
			"🆗", "🆕", "🔴", "🟠", "🟡", "🟢", "🔵", "🟣",
		},
	},
}

func (a *App) emojiPanel(panel ui.Element) {
	panel.Style(
		s.Width(300), s.Padding(8), s.Gap(6), s.Radius(8),
		s.Background(theme.MenuBG), s.BorderWidth(1), s.BorderColor(theme.MenuBorder),
	)
	ui.Row().Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
		a.emojiTabButton("emoji", i18n.T("emoji.tab"))
		a.emojiTabButton("stickers", i18n.T("stickers.tab"))
		a.emojiTabButton("gifs", i18n.T("gifs.tab"))
	})
	ui.DynamicOn(func() string { return a.emojiTab.Get() }, func(tab string) {
		if tab == "stickers" {
			a.stickerPanel()
			return
		}
		if tab == "gifs" {
			a.gifPanel()
			return
		}
		ui.Row().Style(s.Width(s.Fill), s.Gap(2)).Children(func() {
			for i, category := range emojiCategories {
				index := i
				symbol := category.symbol
				ui.Box().Style(
					s.Grow(1), s.Height(30), s.Radius(6),
					s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer),
					s.Background(func() s.Color {
						if a.emojiCategory.Get() == index {
							return s.Palette.SurfacePressed
						}
						return s.Transparent
					}),
					s.Hover(s.Background(s.Palette.SurfaceHover)),
				).Label(i18n.T(category.label)).Children(func() {
					ui.Text(symbol).Style(s.FontSize(16))
				}).OnClick(func() { a.emojiCategory.Set(index) })
			}
		})
		ui.Dynamic(func() {
			category := emojiCategories[a.emojiCategory.Get()]
			for i := 0; i < len(category.emojis); i += 8 {
				ui.Row().Style(s.Width(s.Fill)).Children(func() {
					for _, emoji := range category.emojis[i:min(i+8, len(category.emojis))] {
						e := emoji
						ui.Box().Style(
							s.Width(33), s.Height(33), s.Radius(6),
							s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer),
							s.Hover(s.Background(s.Palette.SurfaceHover)),
						).Children(func() {
							ui.Text(e).Style(s.FontSize(20))
						}).OnClick(func() {
							a.insertEmoji(e)
						})
					}
				})
			}
		})
	})
}

func (a *App) emojiTabButton(tab, label string) {
	ui.Box().Style(
		s.Grow(1), s.Height(30), s.Radius(6),
		s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer),
		s.Background(func() s.Color {
			if a.emojiTab.Get() == tab {
				return s.Palette.SurfacePressed
			}
			return s.Transparent
		}),
		s.Hover(s.Background(s.Palette.SurfaceHover)),
	).Children(func() {
		ui.Text(label).Style(s.FontSize(12), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text))
	}).OnClick(func() {
		a.emojiTab.Set(tab)
		if tab == "stickers" {
			a.openStickerTab()
		}
		if tab == "gifs" {
			a.openGifTab()
		}
	})
}

func (a *App) insertEmoji(emoji string) {
	a.emojiOpen.Set(false)
	if a.composerArea != nil && a.composerArea.Valid() {
		start, end := a.composerArea.TextSelection()
		a.composerArea.ReplaceText(start, end, emoji)
	}
	a.focusComposer()
}
