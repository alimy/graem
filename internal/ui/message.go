package appui

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/i18n"
	"github.com/alimy/graem/internal/model"
	"github.com/alimy/graem/internal/theme"
)

var reactionEmojis = []string{"👍", "❤️", "🔥", "🎉", "😢", "😮", "👎"}

func (a *App) fillReactionMenu(menu *ui.Menu, m *model.Message) {
	if m == nil {
		return
	}
	chosen := ""
	for _, reaction := range m.Reactions {
		if reaction.Chosen {
			chosen = reaction.Emoji
			break
		}
	}
	for _, emoji := range reactionEmojis {
		emoji := emoji
		menu.Item(emoji).Checked(chosen == emoji).OnClick(func() { a.toggleReaction(m, emoji, 0) })
	}
}

func (a *App) toggleReaction(m *model.Message, emoji string, documentID int64) {
	if m == nil || m.ID <= 0 {
		return
	}
	peer := a.reg.Peer(m.Peer)
	if peer == nil {
		return
	}
	chosenEmoji, chosenDocument := "", int64(0)
	for _, reaction := range m.Reactions {
		if reaction.Chosen {
			chosenEmoji, chosenDocument = reaction.Emoji, reaction.DocumentID
			break
		}
	}
	targetEmoji, targetDocument := emoji, documentID
	if chosenEmoji == emoji && chosenDocument == documentID {
		targetEmoji, targetDocument = "", 0
	}
	a.applyLocalReaction(m, targetEmoji, targetDocument)
	a.service.SendReaction(peer, m.ID, targetEmoji, targetDocument)
}

func sameReaction(reaction model.MessageReaction, emoji string, documentID int64) bool {
	return reaction.Emoji == emoji && reaction.DocumentID == documentID
}

func (a *App) applyLocalReaction(m *model.Message, emoji string, documentID int64) {
	if m == nil {
		return
	}
	next := make([]model.MessageReaction, 0, len(m.Reactions)+1)
	found := false
	for _, reaction := range m.Reactions {
		if reaction.Chosen && !sameReaction(reaction, emoji, documentID) {
			reaction.Count--
			reaction.Chosen = false
		}
		if sameReaction(reaction, emoji, documentID) {
			reaction.Count++
			reaction.Chosen = true
			found = true
		}
		if reaction.Count > 0 {
			next = append(next, reaction)
		}
	}
	if (emoji != "" || documentID != 0) && !found {
		next = append(next, model.MessageReaction{Emoji: emoji, DocumentID: documentID, Count: 1, Chosen: true})
	}
	m.Reactions = next
	m.Touch()
	if h := a.reg.Histories[m.Peer]; h != nil {
		h.Rebuild()
	}
	if a.hooks.Store != nil && a.cacheableMessage(m) {
		a.hooks.Store.PersistMessages(m.Peer, []*model.Message{m})
	}
}

func (a *App) reactionChips(m *model.Message, out bool, selecting bool) {
	if m == nil || len(m.Reactions) == 0 {
		return
	}
	a.customEmojiRev.Get()
	justify := s.Start
	if out {
		justify = s.End
	}
	ui.Row().Style(s.Width(s.Fill), s.Justify(justify), s.Gap(4), s.PaddingTop(3)).Children(func() {
		for _, reaction := range m.Reactions {
			reaction := reaction
			chip := ui.Row().Style(
				s.MinHeight(22), s.Padding(2, 7), s.Radius(11),
				s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(4),
				s.Cursor(func() s.CursorShape {
					if selecting {
						return s.CursorDefault
					}
					return s.CursorPointer
				}()),
				s.Background(func() s.Color {
					if reaction.Chosen {
						return theme.Accent.Alpha(0.16)
					}
					return s.Palette.Surface
				}),
				s.BorderWidth(1),
				s.BorderColor(func() s.Color {
					if reaction.Chosen {
						return theme.Accent
					}
					return s.Palette.Border
				}),
				s.Hover(s.Background(s.Palette.SurfaceHover)),
			).Label(func() string {
				label := reaction.Emoji
				if label == "" {
					label = i18n.T("chat.customReaction")
				}
				return i18n.Tf("chat.reactionCount", label, reaction.Count)
			}()).Children(func() {
				a.reactionEmojiView(reaction, 18)
				ui.Text(fmt.Sprint(reaction.Count)).Style(
					s.FontSize(11),
					s.TextColor(func() s.Color {
						if reaction.Chosen {
							return theme.Accent
						}
						return s.Palette.TextMuted
					}),
				)
			})
			if !selecting {
				chip.OnClick(func() { a.toggleReaction(m, reaction.Emoji, reaction.DocumentID) })
			}
		}
	})
}

func (a *App) saveMessagesToSaved(peerKey model.PeerKey, ids []int) {
	self := a.self()
	from := a.reg.Peer(peerKey)
	if self == nil || from == nil || len(ids) == 0 {
		return
	}
	a.service.ForwardMessages(self, from, ids)
	a.toast(i18n.T("chat.savedToSaved"))
}

func (a *App) messageBubble(row model.ChatRow) {
	m := row.Msg
	if m == nil {
		return
	}
	if m.Service {
		a.serviceBubble(m)
		return
	}
	if len(row.Album) > 1 {
		a.albumBubble(row)
		return
	}

	out := m.Out
	bg, ink, link, date, tick := a.bubbleColors(out)
	if m.Media.Kind == model.MediaSticker {
		date = s.Palette.Text.Alpha(0.7)
		tick = date
	}
	outer := s.Of(
		s.Width(s.Fill),
		s.PaddingTop(func() float32 { return bubbleTop(row.Group) * a.messageDensityScale() }),
		s.PaddingRight(16),
		s.PaddingBottom(func() float32 { return 6 * a.messageDensityScale() }),
		s.PaddingLeft(16),
	)
	justify := s.Start
	if out {
		justify = s.End
	}
	ui.Row().Style(outer, s.Justify(justify), s.Align(s.End), s.Gap(7)).Children(func() {
		if !out {
			if row.ShowAvatar {
				ui.Dynamic(func() {
					var from *model.Peer
					if from = a.reg.Peer(m.From); from == nil {
						from = a.reg.Peer(m.Peer)
					}
					if from != nil {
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
			)
			if tail := row.Group == model.GroupSingle || row.Group == model.GroupLast; tail {
				if m.Media.Kind != model.MediaSticker {
					bubble.Children(func() {
						a.bubbleTail(out, a.bubbleTailColor(out, bg))
					})
				}
			}
			if m.Media.Kind == model.MediaSticker {
				bubble.Style(s.Background(s.Transparent), s.Padding(0), s.MinWidth(0))
			} else {
				bubble.Style(
					a.bubbleFill(out, bg),
					s.Shadow(s.BoxShadow{Y: 1, Blur: 2, Color: theme.BubbleShadow}),
				)
			}
			bubble.Children(func() {
				ui.Dynamic(func() {
					m.Rev.Get()
					a.messageBody(m, row, ink, link, date, tick)
				})
				if row.Selecting {
					ui.Box().Style(
						s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(0), s.Bottom(0),
						s.Cursor(s.CursorPointer),
					).OnClick(func() { a.toggleSelection(m.Peer, m.ID) })
				}
			})
			bubble.OnClick(func() {
				if row.Selecting {
					a.toggleSelection(m.Peer, m.ID)
				}
			})
			bubble.ContextMenu(func(menu *ui.Menu) {
				styleMenu(menu)
				if m.Media.Kind == model.MediaPhoto && m.Media.Location.Kind != model.LocationNone {
					a.menuItem(menu, i18n.T("chat.viewPhoto"), iconPhoto).OnClick(func() { a.openPhoto(m) })
				}
				if m.Media.Kind == model.MediaVideo && m.Media.Location.Kind != model.LocationNone {
					a.menuItem(menu, i18n.T("chat.viewVideo"), iconPlay).OnClick(func() { a.openVideo(m) })
				}
				if m.Media.Location.Kind != model.LocationNone {
					a.menuItem(menu, i18n.T("chat.saveAs"), iconDownload).OnClick(func() { a.downloadMedia(m) })
				}
				if m.Media.Kind == model.MediaVoice || m.Media.Kind == model.MediaAudio {
					a.menuItem(menu, i18n.T("chat.audioPlayer"), iconVolume).OnClick(func() { a.openAudio(m) })
				}
				if m.Media.Kind == model.MediaPhoto || m.Media.Kind == model.MediaVideo {
					menu.Separator()
				}
				a.menuItem(menu, i18n.T("chat.copy"), iconCopy).Disabled(m.Text == "").
					OnClick(func() { a.copyMessage(m) })
				if m.ID > 0 {
					a.menuItem(menu, i18n.T("chat.copyLink"), iconLink).OnClick(func() { a.copyMessageLink(m) })
				}
				if m.Text != "" {
					label := i18n.T("chat.translate")
					if m.Translation != "" && m.ShowTranslation {
						label = i18n.T("chat.hideTranslation")
					}
					a.menuItem(menu, label, iconNetwork).OnClick(func() { a.translateInline(m) })
					if m.Translation != "" || m.TranslationLoading {
						a.menuItem(menu, i18n.T("chat.translationWindow"), iconNetwork).
							OnClick(func() { a.openTranslation(m) })
					}
					if m.Translation != "" {
						a.menuItem(menu, i18n.T("chat.copyTranslation"), iconCopy).
							OnClick(func() { a.copyTranslation(m) })
					}
				}
				a.menuItem(menu, i18n.T("chat.reply"), iconReply).OnClick(func() { a.replyToMessage(m) })
				if m.ReplyToID > 0 {
					a.menuItem(menu, i18n.T("chat.goToReply"), iconNext).OnClick(func() { a.goToReply(m) })
				}
				if !m.Service && m.ID > 0 {
					a.menuItem(menu, i18n.T("chat.forward"), iconForward).OnClick(func() { a.openForward(m) })
					a.menuItem(menu, i18n.T("chat.saveToSaved"), iconBookmark).
						OnClick(func() { a.saveMessagesToSaved(m.Peer, []int{m.ID}) })
					if !a.selecting(m.Peer) {
						a.menuItem(menu, i18n.T("chat.select"), iconSelect).
							OnClick(func() { a.startSelection(m.Peer, m.ID) })
					}
				}
				if m.Out && m.ID > 0 {
					a.menuItem(menu, i18n.T("chat.edit"), iconEdit).OnClick(func() { a.editMessage(m) })
				}
				if !m.Service && m.ID > 0 {
					a.menuSubmenu(menu, i18n.T("chat.react"), iconEmoji, func(sub *ui.Menu) {
						a.fillReactionMenu(sub, m)
					})
				}
				if m.Pinned {
					a.menuItem(menu, i18n.T("chat.unpin"), iconPin).OnClick(func() { a.pinMessage(m) })
				} else {
					a.menuItem(menu, i18n.T("chat.pin"), iconPin).OnClick(func() { a.pinMessage(m) })
				}
				menu.Separator()
				a.menuItem(menu, i18n.T("chat.delete"), iconDelete).Danger().
					IconColor(s.Palette.Danger).
					OnClick(func() { a.deleteMessage(m) })
			})
			ui.Dynamic(func() {
				m.Rev.Get()
				a.translationBlock(m, out)
			})
			ui.Dynamic(func() {
				m.Rev.Get()
				a.reactionChips(m, out, row.Selecting)
			})
		})
	})
}

func (a *App) serviceBubble(m *model.Message) {
	ui.Row().Style(s.Width(s.Fill), s.Justify(s.Center), s.Padding(8, 16)).Children(func() {
		ui.Row().Style(
			s.Padding(theme.DatePillPadY, theme.DatePillPadX), s.Radius(6),
			s.Background(theme.ServiceBG), s.Align(s.Center), s.Gap(4),
		).Children(func() {
			if icon := serviceActionIcon(m); icon != nil {
				ui.Icon(icon).Style(s.Width(13), s.Height(13), s.TextColor(theme.ServiceFG))
			}
			ui.RichText(func() { a.serviceRuns(m) }).Style(
				s.FontSize(13), s.FontWeight(s.Semibold), s.TextColor(theme.ServiceFG),
			)
		})
	})
}

func serviceActionIcon(m *model.Message) *ui.SVG {
	switch m.ServiceAction.Kind {
	case model.ServiceActionPinMessage:
		return iconPin
	case model.ServiceActionChatEditPhoto, model.ServiceActionChatDeletePhoto:
		return iconPhoto
	case model.ServiceActionPhoneCall, model.ServiceActionGroupCall, model.ServiceActionGroupCallScheduled:
		return iconPhone
	case model.ServiceActionHistoryClear:
		return iconDelete
	case model.ServiceActionChatAddUser, model.ServiceActionChatJoinedByLink,
		model.ServiceActionChatJoinedByRequest, model.ServiceActionChatJoinedViaCommunity:
		return iconUser
	case model.ServiceActionGiftPremium, model.ServiceActionGiftStars, model.ServiceActionGiftTon:
		return iconHeart
	case model.ServiceActionChatDeleteUser:
		return iconLogout
	case model.ServiceActionChatCreate, model.ServiceActionChannelCreate,
		model.ServiceActionChatMigrateTo, model.ServiceActionChannelMigrateFrom:
		return iconInfo
	default:
		return nil
	}
}

func (a *App) messageBody(m *model.Message, row model.ChatRow, ink, link, date, tick s.Color) {
	if row.ShowSender && !m.Out {
		from := a.reg.Peer(m.From)
		name := ""
		color := link
		if from != nil {
			from.Sig.Get()
			name = from.DisplayName()
			color = theme.PeerColor(string(from.Key))
		}
		if m.PostAuthor != "" {
			name = m.PostAuthor
		}
		if name != "" {
			ui.Text(name).Style(s.FontSize(13), s.FontWeight(s.Semibold), s.TextColor(color), s.SingleLine(true))
		}
	}
	if m.FwdFrom != "" {
		ui.Text(i18n.T("chat.forwarded")+" "+m.FwdFrom).Style(s.FontSize(12), s.FontWeight(s.Semibold), s.TextColor(date), s.SingleLine(true))
	}
	if m.ReplyToID > 0 {
		a.replyHeader(m, ink, link, date)
	}
	if m.Media.Kind != model.MediaNone && m.Media.Kind != model.MediaWebPage {
		a.messageMedia(m)
	}
	if m.Text != "" {
		a.messageText(m, ink, link)
	}
	if m.Media.Kind == model.MediaWebPage {
		a.webPageCard(m, ink, link, date)
	}
	a.messageFooter(m, date, tick)
}

func (a *App) replyHeader(m *model.Message, ink, link, date s.Color) {
	h := a.reg.Histories[m.Peer]
	var replied *model.Message
	if h != nil {
		replied = h.MessageByID(m.ReplyToID)
	}
	name := ""
	text := i18n.T("chat.messageDeleted")
	if replied != nil {
		if from := a.reg.Peer(replied.From); from != nil {
			name = from.DisplayName()
		}
		text = model.FirstLine(a.messagePreview(replied), 100)
	}
	if name == "" {
		name = a.peerName(m.Peer)
	}
	ui.Row().Style(s.Width(s.Fill), s.Gap(6), s.Padding(2, 0, 6, 0), s.Align(s.Center)).Children(func() {
		ui.Box().Style(s.Width(2), s.Height(30), s.Radius(1), s.Background(link))
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(1)).Children(func() {
			ui.Text(name).Style(s.FontSize(12), s.FontWeight(s.Semibold), s.TextColor(link), s.SingleLine(true))
			ui.Text(text).Style(s.FontSize(12), s.TextColor(date), s.SingleLine(true))
		})
	}).OnClick(func() {
		a.scrollToMessage(m.ReplyToID)
	})
}

func (a *App) goToReply(m *model.Message) {
	if m == nil || m.ReplyToID <= 0 {
		return
	}
	if h := a.reg.Histories[m.Peer]; h != nil && h.MessageByID(m.ReplyToID) != nil {
		a.scrollToMessage(m.ReplyToID)
		return
	}
	if peer := a.reg.Peer(m.Peer); peer != nil {
		a.startHistoryAt(peer, m.ReplyToID)
	}
}

func (a *App) scrollToMessage(id int) {
	if a.msgList == nil || id <= 0 {
		return
	}
	h := a.currentHistory()
	if h == nil {
		return
	}
	for i, row := range h.Rows {
		if row.Msg != nil && row.Msg.ID == id {
			a.msgList.ScrollTo(i, s.Center)
			return
		}
		for _, m := range row.Album {
			if m != nil && m.ID == id {
				a.msgList.ScrollTo(i, s.Center)
				return
			}
		}
	}
}

func (a *App) peerName(key model.PeerKey) string {
	if p := a.reg.Peer(key); p != nil {
		return p.DisplayName()
	}
	return ""
}

func (a *App) messageFooter(m *model.Message, date, tick s.Color) {
	ui.Row().Style(s.Width(s.Fill), s.Justify(s.End), s.Align(s.Center), s.Gap(3), s.PaddingTop(2)).Children(func() {
		if m.Pinned {
			ui.Icon(iconPin).Style(s.Width(12), s.Height(12), s.TextColor(date))
		}
		if !m.EditDate.IsZero() {
			ui.Text(i18n.T("chat.edited")).Style(s.FontSize(11), s.TextColor(date))
		}
		if m.TTLPeriod > 0 {
			label := i18n.T("chat.ttlBadge")
			ui.Icon(iconTTL).Label(label).Tooltip(label).Style(s.Width(12), s.Height(12), s.TextColor(date))
		}
		ui.Text(i18n.ClockLabel(m.Date)).Style(s.FontSize(11), s.TextColor(date))
		if m.Out {
			switch m.State {
			case model.StatePending:
				ui.Icon(iconClock).Style(s.Width(13), s.Height(13), s.TextColor(date))
			case model.StateFailed:
				ui.Text("!").Style(s.FontSize(12), s.FontWeight(s.Bold), s.TextColor(s.Palette.Danger))
			case model.StateRead:
				ui.Icon(iconChecks).Style(s.Width(15), s.Height(13), s.TextColor(tick))
			default:
				ui.Icon(iconCheck).Style(s.Width(13), s.Height(13), s.TextColor(date))
			}
		}
	})
}

func (a *App) messageMedia(m *model.Message) {
	media := m.Media
	switch media.Kind {
	case model.MediaPhoto:
		a.photoViewWithCaption(m, m.Text, a.autoDownloadAllowed(a.reg.Peer(m.Peer), media), func() { a.openPhoto(m) })
	case model.MediaSticker:
		a.stickerView(m)
	case model.MediaGif:
		a.gifView(m)
	case model.MediaPoll:
		a.pollView(m)
	case model.MediaTodo:
		a.todoView(m)
	case model.MediaDice:
		a.diceView(m)
	case model.MediaGame:
		a.gameView(m)
	case model.MediaInvoice:
		a.invoiceView(m)
	case model.MediaGiveaway, model.MediaGiveawayResults:
		a.giveawayView(m)
	case model.MediaStory:
		a.storyView(m)
	case model.MediaPaidMedia:
		a.paidMediaView(m)
	case model.MediaGeo, model.MediaVenue, model.MediaContact:
		a.placeView(m)
	case model.MediaVideo, model.MediaVoice, model.MediaAudio, model.MediaFile:
		a.documentView(m)
	case model.MediaUnsupported:
		ui.Text(i18n.T("chat.unsupported")).Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
	}
}

func (a *App) diceView(m *model.Message) {
	media := m.Media
	emoji := media.DiceEmoticon
	if emoji == "" {
		emoji = "🎲"
	}
	ui.Column().Style(s.Align(s.Center), s.Justify(s.Center), s.Width(96), s.Height(96), s.Gap(2)).Children(func() {
		ui.Text(emoji).Style(s.FontSize(62), s.TextAlign(s.Center))
		if media.DiceValue > 0 {
			ui.Text(fmt.Sprint(media.DiceValue)).Style(
				s.FontSize(12), s.FontWeight(s.Semibold), s.TextColor(s.Palette.TextMuted), s.TextAlign(s.Center),
			)
		}
	})
}

func (a *App) gameView(m *model.Message) {
	media := m.Media
	_, ink, link, date, _ := a.bubbleColors(m.Out)
	ui.Box().Style(
		s.Width(s.Fill), s.Padding(8), s.Radius(8), s.Background(ink.Alpha(0.06)),
	).Label(i18n.T("chat.game")).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(9), s.Align(s.Start)).Children(func() {
			thumb := media
			if media.Thumb.Kind != model.LocationNone {
				thumb.Location = media.Thumb
				ui.Box().Style(s.Width(72), s.Height(72), s.Radius(6), s.Overflow(s.Clip)).Children(func() {
					a.photoImageView(thumb, 72, 72, true, nil)
				})
			}
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
				ui.Text(media.Title).Style(s.FontSize(13), s.FontWeight(s.Semibold), s.TextColor(ink), s.MaxLines(2))
				if media.Description != "" {
					ui.Text(media.Description).Style(s.FontSize(12), s.TextColor(date), s.MaxLines(3))
				}
				ui.Text(i18n.T("chat.gameHint")).Style(s.FontSize(11), s.TextColor(link))
			})
		})
	})
}

func (a *App) paidMediaView(m *model.Message) {
	media := m.Media
	_, ink, link, date, _ := a.bubbleColors(m.Out)
	status := i18n.Tf("paid.unlock", media.PaidStars)
	if media.PaidUnlocked {
		status = i18n.T("paid.unlocked")
	}
	ui.Box().Style(
		s.Width(s.Fill), s.Padding(10), s.Radius(8), s.Background(ink.Alpha(0.06)),
	).Label(i18n.T("chat.paidMedia")).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(9)).Children(func() {
			ui.Icon(iconLock).Style(s.Width(24), s.Height(24), s.TextColor(link))
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
				ui.Text(i18n.T("chat.paidMedia")).Style(s.FontSize(13), s.FontWeight(s.Semibold), s.TextColor(ink), s.SingleLine(true))
				ui.Text(status).Style(s.FontSize(12), s.TextColor(link), s.SingleLine(true))
				if media.PaidCount > 1 {
					ui.Text(i18n.Tf("paid.items", media.PaidCount)).Style(s.FontSize(11), s.TextColor(date))
				}
			})
		})
	})
}

func (a *App) storyView(m *model.Message) {
	media := m.Media
	_, ink, link, date, _ := a.bubbleColors(m.Out)
	title := i18n.T("chat.story")
	if media.StoryMention {
		title = i18n.T("chat.storyMention")
	}
	peer := a.reg.Peer(media.StoryPeer)
	name := ""
	if peer != nil {
		peer.Sig.Get()
		name = peer.DisplayName()
	}
	card := ui.Box().Style(
		s.Width(s.Fill), s.Padding(9), s.Radius(8), s.Background(ink.Alpha(0.06)),
		s.Cursor(s.CursorPointer), s.Hover(s.Background(ink.Alpha(0.1))),
	).Label(title)
	if peer != nil {
		if media.StoryID > 0 {
			card.OnClick(func() { a.openStory(peer, media.StoryID) })
		} else {
			card.OnClick(func() { a.openServicePeer(peer.Key) })
		}
	}
	card.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(9)).Children(func() {
			if peer != nil {
				ui.Box().Style(s.Width(42), s.Height(42), s.Radius(21), s.Overflow(s.Clip)).Children(func() {
					a.avatarView(peer, 42)
				})
			} else {
				ui.Icon(iconInfo).Style(s.Width(28), s.Height(28), s.TextColor(date))
			}
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
				ui.Text(title).Style(s.FontSize(13), s.FontWeight(s.Semibold), s.TextColor(ink), s.SingleLine(true))
				if name != "" {
					ui.Text(name).Style(s.FontSize(12), s.TextColor(link), s.SingleLine(true))
				}
				if media.StoryID > 0 {
					ui.Text(fmt.Sprintf("#%d", media.StoryID)).Style(s.FontSize(11), s.TextColor(date), s.SingleLine(true))
				}
			})
		})
	})
}

func (a *App) giveawayView(m *model.Message) {
	media := m.Media
	_, ink, link, date, _ := a.bubbleColors(m.Out)
	label := i18n.T("chat.giveaway")
	if media.Kind == model.MediaGiveawayResults {
		label = i18n.T("chat.giveawayResults")
	}
	ui.Box().Style(
		s.Width(s.Fill), s.Padding(10), s.Radius(8), s.Background(ink.Alpha(0.06)),
	).Children(func() {
		ui.Text(label).Style(s.FontSize(11), s.FontWeight(s.Semibold), s.TextColor(link), s.SingleLine(true))
		if media.Kind == model.MediaGiveawayResults {
			ui.Text(i18n.Tf("giveaway.winners", media.GiveawayWinners)).Style(
				s.FontSize(13), s.FontWeight(s.Semibold), s.TextColor(ink), s.SingleLine(true),
			)
			if media.GiveawayUnclaimed > 0 {
				ui.Text(i18n.Tf("giveaway.unclaimed", media.GiveawayUnclaimed)).Style(s.FontSize(12), s.TextColor(date))
			}
			if media.GiveawayRefunded {
				ui.Text(i18n.T("giveaway.refunded")).Style(s.FontSize(12), s.TextColor(date))
			}
			return
		}
		if media.GiveawayStars > 0 {
			ui.Text(i18n.Tf("giveaway.stars", media.GiveawayStars)).Style(
				s.FontSize(14), s.FontWeight(s.Semibold), s.TextColor(ink), s.SingleLine(true),
			)
		} else {
			ui.Text(i18n.Tf("giveaway.premium", media.GiveawayQuantity, media.GiveawayMonths)).Style(
				s.FontSize(14), s.FontWeight(s.Semibold), s.TextColor(ink), s.SingleLine(true),
			)
		}
		if media.Description != "" {
			ui.Text(media.Description).Style(s.FontSize(12), s.TextColor(date), s.MaxLines(3))
		}
		if !media.GiveawayUntil.IsZero() {
			ui.Text(i18n.Tf("giveaway.ends", i18n.DateLabel(media.GiveawayUntil, time.Now()))).Style(
				s.FontSize(11), s.TextColor(date),
			)
		}
		if media.GiveawayOnlyNew {
			ui.Text(i18n.T("giveaway.onlyNew")).Style(s.FontSize(11), s.TextColor(date))
		}
	})
}

func (a *App) invoiceView(m *model.Message) {
	media := m.Media
	_, ink, link, date, _ := a.bubbleColors(m.Out)
	label := i18n.T("chat.invoice")
	if media.ReceiptMsgID > 0 {
		label = i18n.T("chat.receipt")
	}
	ui.Box().Style(
		s.Width(s.Fill), s.Padding(10), s.Radius(8), s.Background(ink.Alpha(0.06)),
	).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Text(label).Style(s.FontSize(11), s.FontWeight(s.Semibold), s.TextColor(link), s.SingleLine(true), s.Grow(1))
			ui.Text(invoiceAmount(media.Currency, media.TotalAmount)).Style(
				s.FontSize(13), s.FontWeight(s.Semibold), s.TextColor(ink), s.SingleLine(true),
			)
		})
		ui.Text(media.Title).Style(s.FontSize(13), s.FontWeight(s.Semibold), s.TextColor(ink), s.MaxLines(2))
		if media.Description != "" {
			ui.Text(media.Description).Style(s.FontSize(12), s.TextColor(date), s.MaxLines(3))
		}
		if media.InvoiceTest {
			ui.Text(i18n.T("chat.invoiceTest")).Style(s.FontSize(11), s.TextColor(date))
		}
	})
}

func invoiceAmount(currency string, amount int64) string {
	if currency == "" {
		return fmt.Sprint(amount)
	}
	if strings.EqualFold(currency, "XTR") {
		return "⭐ " + fmt.Sprint(amount)
	}
	return fmt.Sprintf("%.2f %s", float64(amount)/100, currency)
}

func (a *App) photoView(media model.Media, maxW, maxH float32, auto bool, onClick func()) {
	w, h := photoDisplaySize(media, maxW, maxH, 0, 0)
	a.photoImageView(media, w, h, auto, onClick)
}

func (a *App) photoViewWithCaption(m *model.Message, caption string, auto bool, onClick func()) {
	media := m.Media
	minW := photoCaptionMinWidth(caption)
	w, h := photoDisplaySize(media, theme.BubbleContentMaxWidth, 430, max(minW, 200), 100)
	a.spoilerPhotoViewCorners(m, media, w, h, auto, onClick, [4]float32{12, 12, 12, 12})
}

func photoDisplaySize(media model.Media, maxW, maxH, minW, minH float32) (float32, float32) {
	w, h := media.Width, media.Height
	if w <= 0 || h <= 0 {
		w, h = 320, 220
	}
	fw, fh := float32(w), float32(h)
	if maxW > 0 && fw > maxW {
		fh = fh * maxW / fw
		fw = maxW
	}
	if maxH > 0 && fh > maxH {
		fw = fw * maxH / fh
		fh = maxH
	}
	if minW > 0 && fw < minW {
		fw = minW
	}
	if minH > 0 && fh < minH {
		fh = minH
	}
	if maxW > 0 && fw > maxW {
		fw = maxW
	}
	if maxH > 0 && fh > maxH {
		fh = maxH
	}
	return fw, fh
}

func photoCaptionMinWidth(text string) float32 {
	maxLine := 0
	for _, line := range strings.Split(strings.TrimSpace(text), "\n") {
		if count := len([]rune(line)); count > maxLine {
			maxLine = count
		}
	}
	if maxLine == 0 {
		return 0
	}
	width := float32(maxLine)*7.5 + 24
	return max(200, min(width, theme.BubbleContentMaxWidth))
}

func (a *App) photoImageView(media model.Media, w, h float32, auto bool, onClick func()) {
	a.photoImageViewCorners(media, w, h, auto, onClick, [4]float32{12, 12, 12, 12})
}

func (a *App) photoImageViewCorners(media model.Media, w, h float32, auto bool, onClick func(), corners [4]float32) {
	if media.Location.Kind == model.LocationNone {
		ui.Text(i18n.T("chat.photo")).Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
		return
	}
	box := ui.Box().Style(
		s.Width(w), s.Height(h), s.Radius(corners[0], corners[1], corners[2], corners[3]),
		s.Overflow(s.Clip), s.Background(s.Palette.Surface),
	)
	if onClick != nil {
		box.Label(i18n.T("viewer.photo"))
		box.Style(s.Cursor(s.CursorPointer))
		box.OnClick(onClick)
	}
	box.Children(func() {
		ui.Dynamic(func() {
			if a.media == nil {
				return
			}
			var sig *ui.Signal[*ui.Bitmap]
			if auto {
				sig = a.media.Get(media.Location, 900)
			} else {
				sig = a.media.GetLazy(media.Location, 900)
			}
			if bitmap := sig.Get(); bitmap != nil {
				a.photoBitmapView(bitmap, w, h)
			} else if auto {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
					ui.Spinner()
				})
			} else {
				ui.Column().Style(
					s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center),
					s.Gap(6), s.Cursor(s.CursorPointer),
					s.Background(s.Palette.Surface),
					s.Hover(s.Background(s.Palette.SurfaceHover)),
				).Children(func() {
					ui.Icon(iconDownload).Style(s.Width(22), s.Height(22), s.TextColor(s.Palette.TextMuted))
					ui.Text(i18n.T("chat.photo")).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
				}).OnClick(func() {
					a.media.Request(media.Location, 900)
				})
			}
		})
	})
}

func (a *App) photoBitmapView(bitmap *ui.Bitmap, w, h float32) {
	iw, ih := bitmap.Size()
	if iw <= 0 || ih <= 0 || w <= 0 || h <= 0 {
		ui.Image(bitmap).Fit(ui.Cover).Style(s.Width(s.Fill), s.Height(s.Fill))
		return
	}
	imageRatio := float32(iw) / float32(ih)
	boxRatio := w / h
	if imageRatio > boxRatio*1.03 || imageRatio < boxRatio*0.97 {
		ui.ZStack().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			ui.Image(bitmap).Fit(ui.Cover).Style(
				s.Width(s.Fill), s.Height(s.Fill), s.Opacity(0.28),
			)
			ui.Image(bitmap).Fit(ui.Contain).Style(s.Width(s.Fill), s.Height(s.Fill))
		})
		return
	}
	ui.Image(bitmap).Fit(ui.Cover).Style(s.Width(s.Fill), s.Height(s.Fill))
}

func (a *App) staticStickerView(media model.Media) {
	a.staticStickerViewSize(media, 180)
}

func (a *App) staticStickerViewSize(media model.Media, size float32) {
	placeholder := i18n.T("chat.sticker")
	if size < 40 {
		placeholder = "✦"
	}
	ui.Box().Style(s.Width(size), s.Height(size)).Children(func() {
		ui.Dynamic(func() {
			if a.media == nil {
				ui.Text(placeholder).Style(s.FontSize(min(size*0.7, 13)), s.TextColor(s.Palette.TextMuted))
				return
			}
			location := media.Thumb
			if location.Kind == model.LocationNone && strings.HasPrefix(strings.ToLower(media.MimeType), "image/") {
				location = media.Location
			}
			if location.Kind == model.LocationNone {
				ui.Text(placeholder).Style(s.FontSize(min(size*0.7, 13)), s.TextColor(s.Palette.TextMuted))
				return
			}
			sig := a.media.Get(location, int(size*2))
			if bitmap := sig.Get(); bitmap != nil {
				ui.Image(bitmap).Fit(ui.Contain).Style(s.Width(size), s.Height(size))
			} else {
				ui.Column().Style(s.Width(size), s.Height(size), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
					ui.Spinner()
				})
			}
		})
	})
}

func (a *App) documentView(m *model.Message) {
	a.maybeAutoDownload(m)
	media := m.Media
	if media.Thumb.Kind != model.LocationNone && (media.Kind == model.MediaVideo || media.Kind == model.MediaFile) && media.Width > 0 && media.Height > 0 {
		ui.Box().Style(s.Width(300), s.Height(200)).Children(func() {
			var onClick func()
			if media.Kind == model.MediaVideo {
				onClick = func() { a.openVideo(m) }
			}
			a.spoilerPhotoViewCorners(m, model.Media{
				Location: media.Thumb, Width: media.Width, Height: media.Height, Spoiler: media.Spoiler,
			}, 300, 200, true, onClick, [4]float32{12, 12, 12, 12})
			ui.Dynamic(func() {
				m.Rev.Get()
				if media.Spoiler && !m.MediaRevealed {
					return
				}
				ui.Row().Style(
					s.Position(s.Absolute), s.Left(0), s.Right(0), s.Bottom(0),
					s.Height(28), s.PaddingX(8), s.Align(s.Center), s.Gap(4),
					s.Background(s.RGBA(0, 0, 0, 0.45)),
				).Children(func() {
					ui.Icon(iconPlay).Style(s.Width(14), s.Height(14), s.TextColor(s.RGB(255, 255, 255)))
					if media.Duration > 0 {
						ui.Text(model.DurationLabel(media.Duration)).Style(s.FontSize(12), s.TextColor(s.RGB(255, 255, 255)))
					}
				})
			})
		})
		return
	}
	if media.Kind == model.MediaVoice || media.Kind == model.MediaAudio {
		a.inlineAudioView(m)
		return
	}
	icon := iconFile
	name := media.FileName
	if name == "" {
		name = i18n.T("chat.file")
	}
	sub := model.SizeLabel(media.Size)
	switch media.Kind {
	case model.MediaVideo:
		icon = iconPlay
		name = i18n.T("chat.video")
		sub = model.DurationLabel(media.Duration)
	}
	ui.Row().Style(s.Gap(8), s.Align(s.Center), s.Padding(2, 0, 4, 0), s.MaxWidth(360)).Children(func() {
		play := ui.Box().Style(s.Width(38), s.Height(38), s.Radius(19), s.Background(s.Palette.Accent.Alpha(0.14)), s.Align(s.Center), s.Justify(s.Center))
		if media.Kind == model.MediaVoice || media.Kind == model.MediaAudio {
			play.Style(s.Cursor(s.CursorPointer))
			play.OnClick(func() { a.openAudio(m) })
		}
		play.Children(func() {
			ui.Icon(icon).Style(s.Width(19), s.Height(19), s.TextColor(s.Palette.Accent))
		})
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(1)).Children(func() {
			ui.Text(name).Style(s.FontSize(13), s.FontWeight(s.Semibold), s.SingleLine(true))
			ui.Text(sub).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
		})
		a.iconButton(iconDownload, 32, func() { a.downloadMedia(m) })
	})
}

func (a *App) webPageCard(m *model.Message, ink, link, date s.Color) {
	media := m.Media
	card := ui.Box().Style(
		s.Width(s.Fill), s.Padding(8), s.Radius(8), s.Background(ink.Alpha(0.06)),
		s.Cursor(s.CursorPointer), s.Hover(s.Background(ink.Alpha(0.1))),
	).Label(i18n.T("chat.webpage"))
	if media.URL != "" {
		card.OnClick(func() { a.openWebPage(media.URL) })
	}
	card.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(9), s.Align(s.Start)).Children(func() {
			thumb := media
			if media.Thumb.Kind != model.LocationNone {
				thumb.Location = media.Thumb
				thumb.Height, thumb.Width = int(64), int(64)
				ui.Box().Style(s.Width(64), s.Height(64), s.Radius(6), s.Overflow(s.Clip)).Children(func() {
					a.photoImageView(thumb, 64, 64, true, nil)
				})
			}
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
				site := media.SiteName
				if site == "" {
					site = displayWebHost(media.URL)
				}
				if site != "" {
					ui.Text(strings.ToUpper(site)).Style(
						s.FontSize(10), s.FontWeight(s.Semibold), s.TextColor(link), s.SingleLine(true),
					)
				}
				if media.Title != "" {
					ui.Text(media.Title).Style(s.FontSize(13), s.FontWeight(s.Semibold), s.TextColor(ink), s.MaxLines(2))
				}
				if media.Description != "" {
					ui.Text(media.Description).Style(s.FontSize(12), s.TextColor(date), s.MaxLines(3))
				}
				if media.WebPageType != "" && media.Title == "" && media.Description == "" {
					ui.Text(media.URL).Style(s.FontSize(11), s.TextColor(link), s.SingleLine(true))
				}
			})
		})
	})
}

func displayWebHost(raw string) string {
	host := raw
	if i := strings.Index(host, "://"); i >= 0 {
		host = host[i+3:]
	}
	if i := strings.IndexByte(host, '/'); i >= 0 {
		host = host[:i]
	}
	return host
}

func (a *App) openWebPage(raw string) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return
	}
	if _, _, _, ok := parseTelegramLink(raw); ok {
		a.openTelegramLink(raw)
		return
	}
	_ = mygo.Shell.OpenExternal(raw)
}

func (a *App) bubbleColors(out bool) (bg, ink, link, date, tick s.Color) {
	if out {
		if colors, ok := a.cloudMessageColors(); ok {
			if cloudBubbleLight(colors) {
				return theme.OutBubble, theme.CloudLightText, theme.CloudLightLink, theme.CloudLightDate, theme.CloudLightTick
			}
			return theme.OutBubble, theme.CloudDarkText, theme.CloudDarkLink, theme.CloudDarkDate, theme.CloudDarkTick
		}
		return theme.OutBubble, theme.OutText, theme.OutLink, theme.OutDate, theme.Tick
	}
	return theme.InBubble, theme.InText, theme.InLink, theme.InDate, theme.Tick
}

func (a *App) effectiveDark() bool {
	if a.ctx != nil {
		return a.ctx.Theme().Dark
	}
	return a.cfg.Theme == "dark"
}

func cloudBubbleLight(colors []int) bool {
	minBlack, minWhite := math.MaxFloat64, math.MaxFloat64
	for i := 0; i < len(colors) && i < 2; i++ {
		value := colors[i]
		l := relativeLuminance(uint8(value>>16), uint8(value>>8), uint8(value))
		minWhite = min(minWhite, 1.05/(l+0.05))
		minBlack = min(minBlack, (l+0.05)/0.05)
	}
	return minBlack >= minWhite
}

func relativeLuminance(r, g, b uint8) float64 {
	channel := func(v uint8) float64 {
		c := float64(v) / 255
		if c <= 0.04045 {
			return c / 12.92
		}
		return math.Pow((c+0.055)/1.055, 2.4)
	}
	return 0.2126*channel(r) + 0.7152*channel(g) + 0.0722*channel(b)
}

func bubbleTop(group model.GroupPosition) float32 {
	switch group {
	case model.GroupMiddle, model.GroupLast:
		return 0
	default:
		return 2
	}
}

func bubbleCorners(group model.GroupPosition, out bool) (float32, float32, float32, float32) {
	const big, small float32 = theme.BubbleRadius, theme.BubbleSmall
	tl, tr, br, bl := big, big, big, big
	attachedTop := group == model.GroupMiddle || group == model.GroupLast
	attachedBottom := group == model.GroupFirst || group == model.GroupMiddle
	tail := group == model.GroupSingle || group == model.GroupLast
	if attachedTop {
		if out {
			tr = small
		} else {
			tl = small
		}
	}
	if attachedBottom {
		if out {
			br = small
		} else {
			bl = small
		}
	}
	if tail {
		if out {
			br = 0
		} else {
			bl = 0
		}
	}
	return tl, tr, br, bl
}

func (a *App) messageText(m *model.Message, ink, link s.Color) {
	highlight := ""
	if m.Peer == a.highlightPeer.Get() {
		highlight = a.highlightQuery.Get()
	}
	ui.RichText(func() {
		a.textRuns(m.Text, m.Entities, ink, link, highlight)
	}).Selectable().Style(
		s.FontSize(func() float32 { return 13 * float32(a.messageFontScale.Get()) }),
		s.LineHeight(1.32), s.TextColor(ink),
	)
}

func (a *App) textRuns(text string, entities []model.Entity, ink, link s.Color, highlight string) {
	if text == "" {
		return
	}
	a.customEmojiRev.Get()
	if len(entities) == 0 && highlight == "" {
		ui.Text(text)
		return
	}
	bounds := []int{0, len(text)}
	var matches []int
	if highlight != "" {
		lowerText, lowerQuery := strings.ToLower(text), strings.ToLower(highlight)
		for from := 0; lowerQuery != "" && from < len(lowerText); {
			index := strings.Index(lowerText[from:], lowerQuery)
			if index < 0 {
				break
			}
			index += from
			end := index + len(lowerQuery)
			if end > len(text) {
				break
			}
			matches = append(matches, index, end)
			bounds = append(bounds, index, end)
			from = end
		}
	}
	converted := make([]model.Entity, 0, len(entities))
	for _, e := range entities {
		start := utf16ToByte(text, e.Offset)
		end := utf16ToByte(text, e.Offset+e.Length)
		if start < 0 || end <= start || end > len(text) {
			continue
		}
		e.Offset, e.Length = start, end
		converted = append(converted, e)
		bounds = append(bounds, start, end)
	}
	sort.Ints(bounds)
	uniq := bounds[:0]
	for _, b := range bounds {
		if len(uniq) == 0 || uniq[len(uniq)-1] != b {
			uniq = append(uniq, b)
		}
	}
	for i := 0; i+1 < len(uniq); i++ {
		start, end := uniq[i], uniq[i+1]
		if start >= end {
			continue
		}
		chunk := text[start:end]
		var (
			bold, italic, underline, strike, code, spoiler bool
			linkURL                                        string
			mention                                        bool
			customEmojiID                                  int64
		)
		for _, e := range converted {
			if e.Offset <= start && e.Length >= end {
				switch e.Kind {
				case model.EntityBold:
					bold = true
				case model.EntityItalic:
					italic = true
				case model.EntityUnderline:
					underline = true
				case model.EntityStrike:
					strike = true
				case model.EntityCode, model.EntityPre:
					code = true
				case model.EntityBlockquote:
					italic = true
				case model.EntitySpoiler:
					spoiler = true
				case model.EntityLink:
					linkURL = e.URL
				case model.EntityMention, model.EntityHashtag:
					mention = true
				case model.EntityCustomEmoji:
					customEmojiID = e.UserID
				}
			}
		}
		st := s.Of()
		if bold {
			st = s.Of(st, s.FontWeight(s.Bold))
		}
		if italic {
			st = s.Of(st, s.Italic(true))
		}
		if underline {
			st = s.Of(st, s.Underline(true))
		}
		if strike {
			st = s.Of(st, s.Strikethrough(true))
		}
		if code {
			st = s.Of(st, s.Font("monospace"), s.TextBackground(ink.Alpha(0.07)), s.FontSize(12))
		}
		if spoiler {
			st = s.Of(st, s.TextColor(s.Palette.TextMuted), s.TextBackground(ink.Alpha(0.1)))
		}
		highlighted := false
		for j := 0; j+1 < len(matches); j += 2 {
			if matches[j] <= start && matches[j+1] >= end {
				highlighted = true
				break
			}
		}
		if highlighted {
			st = s.Of(st, s.TextBackground(theme.SearchHighlight))
		}
		if customEmojiID != 0 {
			a.inlineCustomEmoji(customEmojiID, chunk, highlighted)
		} else if linkURL != "" {
			el := ui.Link(chunk, linkURL).Style(st, s.TextColor(link), s.Underline(true))
			if _, _, _, ok := parseTelegramLink(linkURL); ok {
				el.OnClick(func() { a.openTelegramLink(linkURL) })
			}
		} else if mention {
			ui.Text(chunk).Style(st, s.TextColor(link))
		} else {
			ui.Text(chunk).Style(st)
		}
	}
}

func (a *App) inlineCustomEmoji(documentID int64, fallback string, highlighted bool) {
	box := ui.Box().Style(
		s.Width(18), s.Height(18), s.Radius(3),
		s.Align(s.Center), s.Justify(s.Center),
	).Label(fallback)
	if highlighted {
		box.Style(s.Background(theme.SearchHighlight))
	}
	box.Children(func() {
		a.reactionEmojiView(model.MessageReaction{DocumentID: documentID, Emoji: fallback}, 18)
	})
}

func utf16ToByte(s string, u16 int) int {
	if u16 <= 0 {
		return 0
	}
	units := 0
	for i, r := range s {
		if units >= u16 {
			return i
		}
		if r > 0xFFFF {
			units += 2
		} else {
			units++
		}
	}
	return len(s)
}
