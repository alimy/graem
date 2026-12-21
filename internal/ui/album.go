package appui

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/i18n"
	"github.com/alimy/graem/internal/model"
	"github.com/alimy/graem/internal/theme"
)

func (a *App) albumBubble(row model.ChatRow) {
	if len(row.Album) == 0 || row.Msg == nil {
		return
	}
	m := row.Msg
	out := m.Out
	bg, ink, link, date, tick := a.bubbleColors(out)
	justify := s.Start
	if out {
		justify = s.End
	}
	outer := s.Of(
		s.Width(s.Fill),
		s.PaddingTop(func() float32 { return bubbleTop(row.Group) * a.messageDensityScale() }),
		s.PaddingRight(16),
		s.PaddingBottom(func() float32 { return 6 * a.messageDensityScale() }),
		s.PaddingLeft(16),
	)
	ui.Row().Style(outer, s.Justify(justify), s.Align(s.End), s.Gap(7)).Children(func() {
		if !out {
			if row.ShowAvatar {
				ui.Dynamic(func() {
					from := a.reg.Peer(m.From)
					if from == nil {
						from = a.reg.Peer(m.Peer)
					}
					if from != nil && (a.stickySender.Get() == nil || a.stickySender.Get().Key != from.Key) {
						a.avatarView(from, theme.AvatarMsg)
					} else {
						ui.Box().Style(s.Width(theme.AvatarMsg), s.Height(theme.AvatarMsg))
					}
				})
			} else {
				ui.Box().Style(s.Width(theme.AvatarMsg), s.Height(theme.AvatarMsg))
			}
		}
		if row.Selecting {
			a.selectionCheck(row)
		}
		columnAlign := s.Start
		if out {
			columnAlign = s.End
		}
		content := ui.Column().Style(s.MaxWidth(theme.BubbleMaxWidth), s.MinWidth(0), s.Align(columnAlign))
		content.Children(func() {
			bubble := ui.Column().Style(
				s.MaxWidth(theme.BubbleMaxWidth),
				s.MinWidth(theme.BubbleMinWidth),
				s.PaddingY(func() float32 { return theme.BubblePadY * a.messageDensityScale() }),
				s.PaddingX(theme.BubblePadX),
				s.Radius(bubbleCorners(row.Group, out)),
				a.bubbleFill(out, bg),
				s.Shadow(s.BoxShadow{Y: 1, Blur: 2, Color: theme.BubbleShadow}),
			)
			if row.Group == model.GroupSingle || row.Group == model.GroupLast {
				bubble.Children(func() {
					a.bubbleTail(out, a.bubbleTailColor(out, bg))
				})
			}
			bubble.Children(func() {
				if row.ShowSender && !out {
					if name := a.albumSender(m); name != "" {
						ui.Text(name).Style(s.FontSize(13), s.FontWeight(s.Semibold), s.TextColor(link), s.SingleLine(true))
					}
				}
				a.albumGrid(row.Album)
				if caption := albumCaption(row.Album); caption != nil {
					ui.Dynamic(func() {
						a.messageText(caption, ink, link)
					})
				}
				a.messageFooter(row.Album[len(row.Album)-1], date, tick)
				if row.Selecting {
					ui.Box().Style(
						s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(0), s.Bottom(0),
						s.Cursor(s.CursorPointer),
					).OnClick(func() { a.toggleAlbumSelection(row.Peer.Key, row.Album) })
				}
			})
			bubble.ContextMenu(func(menu *ui.Menu) {
				styleMenu(menu)
				caption := albumCaption(row.Album)
				a.menuItem(menu, i18n.T("chat.copy"), iconCopy).Disabled(caption == nil).
					OnClick(func() { a.copyMessage(caption) })
				a.menuItem(menu, i18n.T("chat.copyLink"), iconLink).OnClick(func() { a.copyMessageLink(m) })
				if caption != nil && caption.Text != "" {
					label := i18n.T("chat.translate")
					if caption.Translation != "" && caption.ShowTranslation {
						label = i18n.T("chat.hideTranslation")
					}
					a.menuItem(menu, label, iconNetwork).OnClick(func() { a.translateInline(caption) })
					if caption.Translation != "" || caption.TranslationLoading {
						a.menuItem(menu, i18n.T("chat.translationWindow"), iconNetwork).
							OnClick(func() { a.openTranslation(caption) })
					}
					if caption.Translation != "" {
						a.menuItem(menu, i18n.T("chat.copyTranslation"), iconCopy).
							OnClick(func() { a.copyTranslation(caption) })
					}
				}
				a.menuItem(menu, i18n.T("chat.reply"), iconReply).OnClick(func() { a.replyToMessage(m) })
				if caption != nil && caption.Out && caption.ID > 0 {
					a.menuItem(menu, i18n.T("chat.edit"), iconEdit).OnClick(func() { a.editMessage(caption) })
				}
				a.menuItem(menu, i18n.T("chat.forward"), iconForward).OnClick(func() { a.openForwardMessages(row.Album) })
				ids := make([]int, 0, len(row.Album))
				for _, message := range row.Album {
					if message != nil && message.ID > 0 {
						ids = append(ids, message.ID)
					}
				}
				a.menuItem(menu, i18n.T("chat.saveToSaved"), iconBookmark).
					OnClick(func() { a.saveMessagesToSaved(row.Peer.Key, ids) })
				if !a.selecting(row.Peer.Key) {
					a.menuItem(menu, i18n.T("chat.select"), iconSelect).
						OnClick(func() { a.startAlbumSelection(row.Peer.Key, row.Album) })
				}
				reactionMsg := row.Album[len(row.Album)-1]
				if caption := albumCaption(row.Album); caption != nil {
					reactionMsg = caption
				}
				if reactionMsg != nil && reactionMsg.ID > 0 {
					a.menuSubmenu(menu, i18n.T("chat.react"), iconEmoji, func(sub *ui.Menu) {
						a.fillReactionMenu(sub, reactionMsg)
					})
				}
				menu.Separator()
				a.menuItem(menu, i18n.T("chat.delete"), iconDelete).Danger().
					IconColor(s.Palette.Danger).
					OnClick(func() { a.deleteAlbum(row.Album) })
			})
			reactionMsg := row.Album[len(row.Album)-1]
			if caption := albumCaption(row.Album); caption != nil {
				reactionMsg = caption
			}
			ui.Dynamic(func() {
				if reactionMsg != nil {
					reactionMsg.Rev.Get()
					a.translationBlock(reactionMsg, out)
				}
			})
			ui.Dynamic(func() {
				if reactionMsg != nil {
					reactionMsg.Rev.Get()
					a.reactionChips(reactionMsg, out, row.Selecting)
				}
			})
		})
	})
}

func (a *App) albumSender(m *model.Message) string {
	name := ""
	if from := a.reg.Peer(m.From); from != nil {
		from.Sig.Get()
		name = from.DisplayName()
	}
	if m.PostAuthor != "" {
		name = m.PostAuthor
	}
	return name
}

func (a *App) albumGrid(messages []*model.Message) {
	cols := 2
	cellW, cellH := float32(200), float32(170)
	switch {
	case len(messages) == 2:
		cols = 2
	case len(messages) == 3:
		cols = 3
		cellW, cellH = 134, 150
	default:
		cols = 2
		cellW, cellH = 200, 146
	}
	shown := messages
	if len(shown) > 4 {
		shown = shown[:4]
	}
	for i := 0; i < len(shown); i += cols {
		end := min(i+cols, len(shown))
		ui.Row().Style(s.Width(s.Fill), s.Gap(2)).Children(func() {
			for j, m := range shown[i:end] {
				extra := 0
				if len(messages) > len(shown) && i+j == len(shown)-1 {
					extra = len(messages) - len(shown)
				}
				a.albumCell(m, cellW, cellH, extra)
			}
		})
	}
}

func (a *App) albumCell(m *model.Message, width, height float32, extra int) {
	display := m.Media
	video := m.Media.Kind == model.MediaVideo
	if video && m.Media.Thumb.Kind != model.LocationNone {
		display.Location = m.Media.Thumb
	}
	open := func() { a.openPhoto(m) }
	label := i18n.T("chat.photo")
	if video {
		open = func() { a.openVideo(m) }
		label = i18n.T("chat.video")
		a.maybeAutoDownload(m)
	}
	cell := ui.Box().Style(
		s.Width(width), s.Height(height), s.Radius(10), s.Overflow(s.Clip),
		s.Cursor(s.CursorPointer),
	).Label(label).OnClick(open)
	auto := true
	if !video {
		auto = a.autoDownloadAllowed(a.reg.Peer(m.Peer), m.Media)
	}
	cell.Children(func() {
		a.photoView(display, width, height, auto, nil)
		if video {
			ui.Box().Style(
				s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(0), s.Bottom(0),
				s.Align(s.Center), s.Justify(s.Center),
			).Children(func() {
				ui.Box().Style(
					s.Width(40), s.Height(40), s.Radius(20),
					s.Background(s.RGBA(0, 0, 0, 0.45)),
					s.Align(s.Center), s.Justify(s.Center),
				).Children(func() {
					ui.Icon(iconPlay).Style(s.Width(22), s.Height(22), s.TextColor(s.RGB(255, 255, 255)))
				})
			})
			if m.Media.Duration > 0 {
				ui.Text(model.DurationLabel(m.Media.Duration)).Style(
					s.Position(s.Absolute), s.Right(6), s.Bottom(6),
					s.FontSize(11), s.TextColor(s.RGB(255, 255, 255)),
					s.Background(s.RGBA(0, 0, 0, 0.45)), s.Padding(2, 6), s.Radius(5),
				)
			}
		}
		if extra > 0 {
			ui.Box().Style(
				s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(0), s.Bottom(0),
				s.Background(s.RGBA(0, 0, 0, 0.45)), s.Align(s.Center), s.Justify(s.Center),
			).Children(func() {
				ui.Text(fmt.Sprintf("+%d", extra)).Style(s.FontSize(20), s.FontWeight(s.Semibold), s.TextColor(s.RGB(255, 255, 255)))
			})
		}
	})
}

func albumCaption(messages []*model.Message) *model.Message {
	for _, m := range messages {
		if m != nil && m.Text != "" {
			return m
		}
	}
	return nil
}

func (a *App) startAlbumSelection(peer model.PeerKey, album []*model.Message) {
	h := a.reg.Histories[peer]
	if h == nil || len(album) == 0 {
		return
	}
	ids := make([]int, 0, len(album))
	for _, m := range album {
		if m != nil && m.ID > 0 {
			ids = append(ids, m.ID)
		}
	}
	h.StartSelectionIDs(ids)
}

func (a *App) toggleAlbumSelection(peer model.PeerKey, album []*model.Message) {
	h := a.reg.Histories[peer]
	if h == nil || !h.Selecting {
		return
	}
	ids := make([]int, 0, len(album))
	for _, m := range album {
		if m != nil && m.ID > 0 {
			ids = append(ids, m.ID)
		}
	}
	h.ToggleSelectionIDs(ids)
	if len(h.Selected) == 0 {
		h.ClearSelection()
	}
}

func (a *App) deleteAlbum(album []*model.Message) {
	if len(album) == 0 || album[0] == nil {
		return
	}
	peer := album[0].Peer
	ids := make([]int, 0, len(album))
	for _, m := range album {
		if m != nil && m.ID > 0 {
			ids = append(ids, m.ID)
		}
	}
	if len(ids) == 0 {
		return
	}
	a.confirm(i18n.T("chat.confirmDelete"), i18n.T("chat.confirmDeleteDetail"), func() {
		a.deleteSelectedNow(peer, ids)
	})
}
