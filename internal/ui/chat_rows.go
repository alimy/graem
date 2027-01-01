package appui

import (
	"strings"
	"time"

	"github.com/alimy/graem/internal/i18n"
	"github.com/alimy/graem/internal/model"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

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
		if m.Sponsored && m.SponsoredData != nil {
			label := i18n.T("chat.sponsored")
			if m.SponsoredData.Recommended {
				label = i18n.T("chat.recommended")
			}
			preview := model.FirstLine(a.messagePreview(m), 120)
			if preview != "" {
				return label + ", " + preview
			}
			return label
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
				from.Sig.Peek()
				sender = from.DisplayName()
			}
		}
		parts := make([]string, 0, 3)
		if sender != "" {
			parts = append(parts, sender)
		}
		parts = append(parts, i18n.TimeLabel(m.Date, time.Now()))
		mediaLabel := a.mediaAccessibilityLabel(m)
		preview := model.FirstLine(a.messagePreview(m), 120)
		if mediaLabel != "" && mediaLabel != preview {
			parts = append(parts, mediaLabel)
		}
		if preview != "" {
			parts = append(parts, preview)
		}
		return strings.Join(parts, ", ")
	default:
		return ""
	}
}

func (a *App) mediaAccessibilityLabel(m *model.Message) string {
	if m == nil || m.Media.Kind == model.MediaNone {
		return ""
	}
	switch m.Media.Kind {
	case model.MediaPhoto:
		return i18n.T("chat.photo")
	case model.MediaVideo:
		return i18n.T("chat.video")
	case model.MediaVoice:
		return i18n.T("chat.voice")
	case model.MediaAudio:
		return i18n.T("chat.audio")
	case model.MediaSticker:
		return i18n.T("chat.sticker")
	case model.MediaGif:
		return i18n.T("chat.gif")
	case model.MediaFile:
		return i18n.T("chat.file")
	case model.MediaWebPage:
		return i18n.T("chat.webpage")
	case model.MediaPoll:
		return i18n.T("chat.poll.anonymous")
	case model.MediaTodo:
		return i18n.T("chat.todo")
	case model.MediaDice:
		return i18n.T("chat.dice")
	case model.MediaGame:
		return i18n.T("chat.game")
	case model.MediaInvoice:
		return i18n.T("chat.invoice")
	case model.MediaGiveaway:
		return i18n.T("chat.giveaway")
	case model.MediaGiveawayResults:
		return i18n.T("chat.giveawayResults")
	case model.MediaStory:
		return i18n.T("chat.story")
	case model.MediaPaidMedia:
		return i18n.T("chat.paidMedia")
	case model.MediaGeo:
		return i18n.T("chat.location")
	case model.MediaVenue:
		return i18n.T("chat.venue")
	case model.MediaContact:
		return i18n.T("chat.contact")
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
