package appui

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	"github.com/egoist/mygo"

	"github.com/alimy/graem/internal/i18n"
	"github.com/alimy/graem/internal/model"
	"github.com/alimy/graem/internal/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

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
			).Focusable().Role(ui.RoleGroup).Label(a.messageRowLabel(row))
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
				if m.Sponsored {
					a.openSponsoredMessage(m)
					return
				}
				if row.Selecting {
					a.toggleSelection(m.Peer, m.ID)
				}
			})
			bubble.ContextMenu(func(menu *ui.Menu) {
				styleMenu(menu)
				if m.Sponsored {
					a.menuItem(menu, i18n.T("chat.sponsoredOpen"), iconNext).OnClick(func() { a.openSponsoredMessage(m) })
					a.menuItem(menu, i18n.T("chat.sponsoredHide"), iconClose).OnClick(func() { a.hideSponsoredMessage(m) })
					return
				}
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
				if m.Media.Kind == model.MediaVoice {
					label := i18n.T("chat.transcribe")
					if m.ShowTranscript && m.Transcript != "" {
						label = i18n.T("chat.hideTranscript")
					}
					a.menuItem(menu, label, iconInfo).OnClick(func() { a.toggleVoiceTranscript(m) })
				}
				if m.Media.Kind == model.MediaContact && (m.Media.ContactPhone != "" || m.Media.ContactName != "") {
					a.menuItem(menu, i18n.T("contacts.add"), iconUser).OnClick(func() { a.openContactFromMedia(m.Media) })
				}
				if m.Media.Kind == model.MediaPoll && m.Media.Poll != nil && m.Media.Poll.Public && m.Media.Poll.Total > 0 {
					a.menuItem(menu, i18n.T("chat.poll.viewVoters"), iconChart).OnClick(func() { a.openPollVoters(m) })
				}
				if m.Media.StoryMention && m.Media.StoryID > 0 {
					a.menuItem(menu, i18n.T("story.view"), iconPlay).OnClick(func() {
						if peer := a.reg.Peer(m.Peer); peer != nil {
							a.openStory(peer, m.Media.StoryID)
						}
					})
				}
				if m.Media.Kind == model.MediaPhoto || m.Media.Kind == model.MediaVideo {
					menu.Separator()
				}
				a.menuItem(menu, i18n.T("chat.copy"), iconCopy).Disabled(m.Text == "").
					OnClick(func() { a.copyMessage(m) })
				if m.ID > 0 {
					a.menuItem(menu, i18n.T("chat.copyLink"), iconLink).OnClick(func() { a.copyMessageLink(m) })
				}
				if m.Text != "" && m.ID > 0 {
					summaryLabel := i18n.T("chat.summarize")
					if m.ShowSummary && m.Summary != "" {
						summaryLabel = i18n.T("chat.hideSummary")
					}
					a.menuItem(menu, summaryLabel, iconSparkles).OnClick(func() { a.toggleMessageSummary(m) })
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
				if m.From != "" && (a.reg.Self == nil || m.From != a.reg.Self.Key) {
					a.menuItem(menu, i18n.T("chat.openProfile"), iconUser).OnClick(func() { a.openServicePeer(m.From) })
				}
				a.menuItem(menu, i18n.T("chat.reply"), iconReply).OnClick(func() { a.replyToMessage(m) })
				if m.ReplyToID > 0 {
					a.menuItem(menu, i18n.T("chat.goToReply"), iconNext).OnClick(func() { a.goToReply(m) })
				}
				if !m.Service && m.ID > 0 && m.Peer.Kind() == model.PeerChannel {
					a.menuItem(menu, i18n.T("chat.comments"), iconReply).OnClick(func() { a.openComments(m) })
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
				if m.Out && m.State == model.StateFailed {
					a.menuItem(menu, i18n.T("common.retry"), iconSend).OnClick(func() { a.retryMessage(m) })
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
				a.transcriptBlock(m, out)
				a.summaryBlock(m, out)
			})
			ui.Dynamic(func() {
				m.Rev.Get()
				a.reactionChips(m, out, row.Selecting)
			})
		})
	})
}

func (a *App) serviceBubble(m *model.Message) {
	switch m.ServiceAction.Kind {
	case model.ServiceActionGiftPremium, model.ServiceActionGiftStars, model.ServiceActionGiftTon:
		a.giftServiceBubble(m)
		return
	}
	ui.Row().Style(s.Width(s.Fill), s.Justify(s.Center), s.Padding(8, 16)).Children(func() {
		pill := ui.Row().Style(
			s.Padding(theme.DatePillPadY, theme.DatePillPadX), s.Radius(6),
			s.Background(theme.ServiceBG), s.Align(s.Center), s.Gap(4),
		).Focusable().Role(ui.RoleGroup).Label(a.serviceText(m))
		pill.Children(func() {
			if icon := serviceActionIcon(m); icon != nil {
				ui.Icon(icon).Style(s.Width(13), s.Height(13), s.TextColor(theme.ServiceFG))
			}
			ui.RichText(func() { a.serviceRuns(m) }).Style(
				s.FontSize(13), s.FontWeight(s.Semibold), s.TextColor(theme.ServiceFG),
			)
		})
		pill.ContextMenu(func(menu *ui.Menu) { a.serviceContextMenu(menu, m) })
	})
}

func (a *App) serviceContextMenu(menu *ui.Menu, m *model.Message) {
	styleMenu(menu)
	a.menuItem(menu, i18n.T("chat.copy"), iconCopy).
		OnClick(func() { a.copyMessage(m) })
	if m.ID > 0 {
		a.menuItem(menu, i18n.T("chat.copyLink"), iconLink).
			OnClick(func() { a.copyMessageLink(m) })
	}
	if m.ServiceAction.Kind == model.ServiceActionPhoneCall {
		if peer := a.reg.Peer(m.Peer); peer != nil && peer.Kind == model.PeerUser && !peer.IsSelf {
			a.menuItem(menu, i18n.T("chat.callBack"), iconPhone).
				OnClick(func() { a.startCall(peer) })
		}
	}
	menu.Separator()
	a.menuItem(menu, i18n.T("chat.delete"), iconDelete).Danger().
		IconColor(s.Palette.Danger).
		OnClick(func() { a.deleteMessage(m) })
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
	if m.Sponsored && m.SponsoredData != nil {
		a.sponsoredMessageBody(m, ink, link, date, tick)
		return
	}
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
	if m.ViaBot != "" {
		ui.Text(func() string {
			name := ""
			if bot := a.reg.Peer(m.ViaBot); bot != nil {
				bot.Sig.Get()
				if bot.Username != "" {
					name = "@" + bot.Username
				} else {
					name = bot.DisplayName()
				}
			}
			if name == "" {
				return ""
			}
			return i18n.Tf("chat.viaBot", name)
		}).Style(s.FontSize(11), s.TextColor(date), s.SingleLine(true))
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
	if len(m.Buttons) > 0 {
		a.messageButtons(m, ink, link)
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
			ui.Row().Style(s.Align(s.Center), s.Gap(2)).Children(func() {
				ui.Icon(iconTTL).Label(label).Tooltip(label).Style(s.Width(12), s.Height(12), s.TextColor(date))
				ui.Text(func() string {
					a.tick.Get()
					m.Rev.Get()
					return ttlCountdownLabel(m, time.Now())
				}).Style(s.FontSize(11), s.TextColor(date))
			})
		}
		if m.Views > 0 {
			label := i18n.T("chat.views")
			ui.Row().Style(s.Align(s.Center), s.Gap(2)).Children(func() {
				ui.Icon(iconEye).Label(label).Tooltip(label).Style(s.Width(13), s.Height(13), s.TextColor(date))
				ui.Text(compactCount(m.Views)).Style(s.FontSize(11), s.TextColor(date))
			})
		}
		if m.Forwards > 0 {
			label := i18n.T("chat.forwards")
			ui.Row().Style(s.Align(s.Center), s.Gap(2)).Children(func() {
				ui.Icon(iconForward).Label(label).Tooltip(label).Style(s.Width(12), s.Height(12), s.TextColor(date))
				ui.Text(compactCount(m.Forwards)).Style(s.FontSize(11), s.TextColor(date))
			})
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
		a.textRuns(m, m.Text, m.Entities, ink, link, highlight)
	}).Selectable().Style(
		s.FontSize(func() float32 { return 13 * float32(a.messageFontScale.Get()) }),
		s.LineHeight(1.32), s.TextColor(ink),
	)
}

func (a *App) textRuns(m *model.Message, text string, entities []model.Entity, ink, link s.Color, highlight string) {
	if text == "" {
		return
	}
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
	sort.SliceStable(converted, func(i, j int) bool {
		if converted[i].Offset != converted[j].Offset {
			return converted[i].Offset < converted[j].Offset
		}
		return converted[i].Length < converted[j].Length
	})
	active := make([]model.Entity, 0, 8)
	nextEntity := 0
	for i := 0; i+1 < len(uniq); i++ {
		start, end := uniq[i], uniq[i+1]
		if start >= end {
			continue
		}
		kept := active[:0]
		for _, e := range active {
			if e.Offset+e.Length > start {
				kept = append(kept, e)
			}
		}
		active = kept
		for nextEntity < len(converted) && converted[nextEntity].Offset <= start {
			e := converted[nextEntity]
			nextEntity++
			if e.Offset+e.Length > start {
				active = append(active, e)
			}
		}
		chunk := text[start:end]
		var (
			bold, italic, underline, strike, code, spoiler bool
			isLink, mention, hashtag, email, phone         bool
			linkURL                                        string
			mentionUserID                                  int64
			customEmojiID                                  int64
		)
		for _, e := range active {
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
				isLink = true
				linkURL = e.URL
			case model.EntityMention:
				mention = true
				mentionUserID = e.UserID
			case model.EntityHashtag:
				hashtag = true
			case model.EntityEmail:
				email = true
			case model.EntityPhone:
				phone = true
			case model.EntityCustomEmoji:
				customEmojiID = e.UserID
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
		hiddenSpoiler := spoiler && (m == nil || !m.SpoilersRevealed)
		if hiddenSpoiler {
			st = s.Of(st, s.TextColor(s.Palette.TextMuted), s.TextBackground(ink.Alpha(0.1)), s.Cursor(s.CursorPointer))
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
		revealSpoiler := func(el ui.Element) ui.Element {
			if hiddenSpoiler && m != nil {
				el.Label(i18n.T("chat.spoilerHint")).Tooltip(i18n.T("chat.spoilerHint")).Role(ui.RoleButton).
					OnClick(func() { m.SpoilersRevealed = true; m.Touch() })
			}
			return el
		}
		if customEmojiID != 0 {
			a.inlineCustomEmoji(customEmojiID, chunk, highlighted)
		} else if isLink || linkURL != "" {
			target := linkURL
			if target == "" {
				target = chunk
			}
			el := ui.Link(chunk, target)
			if hiddenSpoiler && m != nil {
				el.Style(st, s.Underline(true))
				revealSpoiler(el)
			} else {
				el.Style(st, s.TextColor(link), s.Underline(true))
				el.OnClick(func() { a.openLink(target) })
			}
		} else if email {
			target := "mailto:" + chunk
			el := ui.Link(chunk, target)
			if hiddenSpoiler && m != nil {
				el.Style(st, s.Underline(true))
				revealSpoiler(el)
			} else {
				el.Style(st, s.TextColor(link), s.Underline(true))
				el.OnClick(func() { a.openLink(target) })
			}
		} else if phone {
			target := "tel:" + chunk
			el := ui.Link(chunk, target)
			if hiddenSpoiler && m != nil {
				el.Style(st, s.Underline(true))
				revealSpoiler(el)
			} else {
				el.Style(st, s.TextColor(link), s.Underline(true))
				el.OnClick(func() { a.openLink(target) })
			}
		} else if mention {
			target := ""
			if mentionUserID != 0 {
				target = "tg://user?id=" + fmt.Sprint(mentionUserID)
			} else if strings.HasPrefix(chunk, "@") {
				target = "https://t.me/" + strings.TrimPrefix(chunk, "@")
			}
			el := ui.Link(chunk, target)
			if hiddenSpoiler && m != nil {
				el.Style(st)
				revealSpoiler(el)
			} else {
				el.Style(st, s.TextColor(link))
				userID := mentionUserID
				el.OnClick(func() { a.openMention(chunk, userID) })
			}
		} else if hashtag {
			el := ui.Link(chunk, "")
			if hiddenSpoiler && m != nil {
				el.Style(st)
				revealSpoiler(el)
			} else {
				el.Style(st, s.TextColor(link))
				text := chunk
				el.OnClick(func() { a.openHashtagSearch(text) })
			}
		} else {
			el := ui.Text(chunk).Style(st)
			revealSpoiler(el)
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

func (a *App) messageButtons(m *model.Message, ink, link s.Color) {
	ui.Column().Style(s.Width(s.Fill), s.Gap(4), s.PaddingTop(4)).Children(func() {
		for _, row := range m.Buttons {
			row := row
			ui.Row().Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
				for _, button := range row {
					button := button
					el := ui.Button(button.Text).Style(
						s.Grow(1), s.Height(28), s.MinWidth(0), s.Radius(6),
						s.FontSize(12),
					)
					el.OnClick(func() { a.pressMessageButton(m, button) })
				}
			})
		}
	})
}

func (a *App) pressMessageButton(m *model.Message, button model.MessageButton) {
	if button.CopyText != "" {
		a.ctx.WriteClipboard(button.CopyText)
		a.toast(i18n.T("contacts.copied"))
		return
	}
	if button.SendText != "" {
		peer := a.reg.Peer(m.Peer)
		if peer == nil || a.service == nil {
			return
		}
		a.service.SendText(peer, button.SendText, m.ID, a.topicIDFor(peer))
		return
	}
	if button.WebApp && button.URL != "" {
		a.openWebApp(button.URL)
		return
	}
	if button.URL != "" {
		a.openLink(button.URL)
		return
	}
	if len(button.Callback) == 0 || m.ID <= 0 || a.service == nil {
		return
	}
	peer := a.reg.Peer(m.Peer)
	if peer == nil {
		return
	}
	msgID := m.ID
	data := append([]byte(nil), button.Callback...)
	go func() {
		message, url, err := a.service.PressBotButton(peer, msgID, data)
		a.postUI(func() {
			if err != nil {
				a.toast(i18n.T("contacts.reportFailed"))
				return
			}
			if url != "" {
				a.openWebApp(url)
				return
			}
			if message != "" {
				a.toast(message)
			}
		})
	}()
}

func (a *App) openWebApp(raw string) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return
	}
	if !ui.SafeToOpen(raw) {
		a.toast(i18n.T("chat.linkUnsupported"))
		return
	}
	if a.webWin != nil {
		a.webWin.Focus()
		return
	}
	if a.hooks.OpenWebWindow != nil {
		a.webWin = a.hooks.OpenWebWindow(WebWindowSpec{
			Title:    i18n.T("webapp.title"),
			URL:      raw,
			Width:    900,
			Height:   650,
			OnClosed: func() { a.webWin = nil },
		})
		return
	}
	_ = mygo.Shell.OpenExternal(raw)
}

func compactCount(n int) string {
	if n < 0 {
		n = 0
	}
	switch {
	case n >= 1_000_000:
		return fmt.Sprintf("%.1fM", float64(n)/1_000_000)
	case n >= 1_000:
		return fmt.Sprintf("%.1fK", float64(n)/1_000)
	default:
		return fmt.Sprint(n)
	}
}

func messageTTLDeadline(m *model.Message) (time.Time, bool) {
	if m == nil || m.TTLPeriod <= 0 || m.Date.IsZero() {
		return time.Time{}, false
	}
	return m.Date.Add(time.Duration(m.TTLPeriod) * time.Second), true
}

func messageTTLExpired(m *model.Message) bool {
	deadline, ok := messageTTLDeadline(m)
	return ok && !time.Now().Before(deadline)
}

func (a *App) scheduleTTLStop(m *model.Message, check func() bool, stop func()) {
	deadline, ok := messageTTLDeadline(m)
	if !ok || a.ctx == nil {
		return
	}
	remaining := time.Until(deadline)
	if remaining <= 0 {
		stop()
		return
	}
	a.ctx.After(remaining+10*time.Millisecond, func() {
		if check() {
			stop()
		}
	})
}

func ttlCountdownLabel(m *model.Message, now time.Time) string {
	if m == nil || m.TTLPeriod <= 0 {
		return ""
	}
	remaining := m.Date.Add(time.Duration(m.TTLPeriod) * time.Second).Sub(now)
	if remaining <= 0 {
		return model.DurationLabel(0)
	}
	return model.DurationLabel(int(remaining.Seconds()))
}
