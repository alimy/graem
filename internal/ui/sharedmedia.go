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

func (a *App) openSharedMedia(peer *model.Peer) {
	if peer == nil {
		return
	}
	a.sharedPeer = peer
	a.sharedFilter.Set(model.SearchFilterMedia)
	a.sharedItems.Set(nil)
	a.sharedOffset = 0
	a.sharedDone.Set(false)
	a.sharedErr.Set("")
	a.sharedLoading.Set(false)
	a.sharedGen++
	a.sharedOpen.Set(true)
	a.loadSharedMedia(true)
}

func (a *App) closeSharedMedia() {
	a.sharedOpen.Set(false)
	a.sharedPeer = nil
	a.sharedItems.Set(nil)
	a.sharedGen++
	a.sharedLoading.Set(false)
}

func (a *App) setSharedFilter(filter model.SearchFilter) {
	if a.sharedFilter.Peek() == filter && len(a.sharedItems.Peek()) > 0 {
		return
	}
	a.sharedFilter.Set(filter)
	a.loadSharedMedia(true)
}

func (a *App) loadSharedMedia(reset bool) {
	peer := a.sharedPeer
	if peer == nil {
		return
	}
	filter := a.sharedFilter.Peek()
	if reset {
		a.sharedGen++
		a.sharedItems.Set(nil)
		a.sharedOffset = 0
		a.sharedDone.Set(false)
		a.sharedLoading.Set(false)
	}
	if a.sharedLoading.Peek() {
		return
	}
	gen := a.sharedGen
	offset := a.sharedOffset
	a.sharedLoading.Set(true)
	a.sharedErr.Set("")
	go func() {
		messages, done, err := a.service.LoadSharedMedia(peer, filter, offset)
		a.postUI(func() {
			if gen != a.sharedGen || a.sharedPeer != peer {
				return
			}
			a.sharedLoading.Set(false)
			if err != nil {
				a.sharedErr.Set(err.Error())
				return
			}
			items := messages
			if !reset {
				items = append(a.sharedItems.Peek(), messages...)
			}
			a.sharedItems.Set(items)
			if len(messages) > 0 {
				a.sharedOffset = messages[len(messages)-1].ID
			} else {
				done = true
			}
			a.sharedDone.Set(done)
		})
	}()
}

func (a *App) loadMoreSharedMedia() {
	if a.sharedDone.Peek() || a.sharedLoading.Peek() {
		return
	}
	a.loadSharedMedia(false)
}

func (a *App) sharedMediaDialog() {
	ui.Dialog(a.sharedOpen, func(panel ui.Element) {
		panel.Label(i18n.T("chat.sharedMedia"))
		panel.Style(
			s.Width(s.Percent(92)), s.MaxWidth(760),
			s.Height(s.Percent(84)), s.MaxHeight(760),
			s.Padding(16), s.Gap(10),
		)
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(1)).Children(func() {
				ui.Text(i18n.T("chat.sharedMedia")).Style(
					s.FontSize(19), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text),
				)
				ui.Text(func() string {
					if a.sharedPeer == nil {
						return ""
					}
					return a.sharedPeer.DisplayName()
				}).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
			})
			a.iconButton(iconClose, 32, a.closeSharedMedia)
		})
		ui.Dynamic(func() {
			ui.Row().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
				a.sharedTab(model.SearchFilterMedia, i18n.T("shared.media"))
				a.sharedTab(model.SearchFilterFiles, i18n.T("shared.files"))
				a.sharedTab(model.SearchFilterLinks, i18n.T("shared.links"))
				a.sharedTab(model.SearchFilterVoice, i18n.T("shared.voice"))
				a.sharedTab(model.SearchFilterAudio, i18n.T("shared.audio"))
			})
		})
		ui.Box().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(func() {
			ui.Dynamic(func() { a.sharedMediaBody() })
		})
	})
}

func (a *App) sharedTab(filter model.SearchFilter, label string) {
	selected := a.sharedFilter.Get() == filter
	bg := s.Palette.Surface
	fg := s.Palette.TextMuted
	if selected {
		bg = s.Palette.Accent.Alpha(0.16)
		fg = s.Palette.Accent
	}
	tab := ui.Box().Style(
		s.Height(30), s.PaddingX(12), s.Radius(15), s.Align(s.Center), s.Justify(s.Center),
		s.Background(bg), s.Cursor(s.CursorPointer), s.Hover(s.Background(s.Palette.SurfaceHover)),
	).Children(func() {
		ui.Text(label).Style(s.FontSize(12), s.FontWeight(s.Medium), s.TextColor(fg))
	})
	tab.Label(label).Role(ui.RoleButton)
	tab.OnClick(func() { a.setSharedFilter(filter) })
}

func (a *App) sharedMediaBody() {
	loading := a.sharedLoading.Get()
	items := a.sharedItems.Get()
	if loading && len(items) == 0 {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(8)).Children(func() {
			ui.Spinner()
			ui.Text(i18n.T("preview.loading")).Style(searchHintText)
		})
		return
	}
	if errText := a.sharedErr.Get(); errText != "" && len(items) == 0 {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(6)).Children(func() {
			ui.Text(i18n.T("shared.loadFailed")).Style(s.FontSize(13), s.TextColor(s.Palette.Danger))
			ui.Text(errText).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.MaxLines(2))
		})
		return
	}
	if len(items) == 0 {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			ui.Text(i18n.T("shared.empty")).Style(searchHintText)
		})
		return
	}
	filter := a.sharedFilter.Get()
	if filter == model.SearchFilterMedia {
		a.sharedMediaGrid(items)
		return
	}
	a.sharedMediaList(filter, items)
}

func (a *App) sharedMediaGrid(items []*model.Message) {
	ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
			for i := 0; i < len(items); i += 4 {
				rowItems := items[i:min(i+4, len(items))]
				ui.Row().Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
					for _, message := range rowItems {
						a.sharedMediaCell(message)
					}
				})
			}
			a.sharedLoadMore()
		})
	})
}

func (a *App) sharedMediaCell(message *model.Message) {
	media := message.Media
	location := media.Thumb
	if media.Kind == model.MediaPhoto {
		location = media.Location
	}
	cell := ui.Box().Style(
		s.Grow(1), s.MaxWidth(220), s.Height(124), s.Radius(8), s.Overflow(s.Clip),
		s.Background(s.Palette.Surface), s.Cursor(s.CursorPointer),
	).Label(i18n.T("chat.sharedMedia"))
	if media.Kind == model.MediaVideo {
		cell.OnClick(func() { a.openVideo(message) })
	} else {
		cell.OnClick(func() { a.openPhoto(message) })
	}
	cell.Children(func() {
		if location.Kind == model.LocationNone || a.media == nil {
			icon := iconPhoto
			if media.Kind == model.MediaVideo {
				icon = iconPlay
			}
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
				ui.Icon(icon).Style(s.Width(26), s.Height(26), s.TextColor(s.Palette.TextMuted))
			})
		} else {
			ui.Dynamic(func() {
				if bitmap := a.media.Get(location, 400).Get(); bitmap != nil {
					ui.Image(bitmap).Fit(ui.Cover).Style(s.Width(s.Fill), s.Height(s.Fill))
				} else {
					ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
						ui.Spinner()
					})
				}
			})
		}
		if media.Kind == model.MediaVideo {
			ui.Row().Style(
				s.Position(s.Absolute), s.Left(0), s.Right(0), s.Bottom(0),
				s.Height(28), s.PaddingX(8), s.Align(s.Center), s.Gap(4),
				s.Background(s.RGBA(0, 0, 0, 0.45)),
			).Children(func() {
				ui.Icon(iconPlay).Style(s.Width(14), s.Height(14), s.TextColor(s.RGB(255, 255, 255)))
				if media.Duration > 0 {
					ui.Text(model.DurationLabel(media.Duration)).Style(s.FontSize(11), s.TextColor(s.RGB(255, 255, 255)))
				}
			})
		}
	})
}

func (a *App) sharedMediaList(filter model.SearchFilter, items []*model.Message) {
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Gap(6)).Children(func() {
		if errText := a.sharedErr.Get(); errText != "" {
			ui.Text(errText).Style(s.FontSize(11), s.TextColor(s.Palette.Danger), s.MaxLines(1))
		}
		ui.List(func() []*model.Message { return items },
			func(message *model.Message) string { return sharedMessageKey(message) },
			func(message *model.Message, _ ui.ListRow) {
				switch filter {
				case model.SearchFilterLinks:
					a.sharedLinkRow(message)
				case model.SearchFilterVoice, model.SearchFilterAudio:
					a.sharedAudioRow(message)
				default:
					a.sharedFileRow(message)
				}
			}).
			EstimatedRowHeight(62).
			RowStyle(s.Of(s.Width(s.Fill), s.MinHeight(58))).
			Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).
			Label(i18n.T("chat.sharedMedia"))
		a.sharedLoadMore()
	})
}

func (a *App) sharedLoadMore() {
	if a.sharedDone.Get() {
		return
	}
	ui.Row().Style(s.Width(s.Fill), s.Height(36), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
		if a.sharedLoading.Get() {
			ui.Spinner()
			return
		}
		ui.Button(i18n.T("shared.loadMore")).OnClick(a.loadMoreSharedMedia)
	})
}

func (a *App) sharedFileRow(message *model.Message) {
	media := message.Media
	icon := iconFile
	name := media.FileName
	sub := model.SizeLabel(media.Size)
	if media.Kind == model.MediaVideo {
		icon = iconPlay
		name = i18n.T("chat.video")
		sub = model.DurationLabel(media.Duration)
	}
	if name == "" {
		name = i18n.T("chat.file")
	}
	row := ui.Row().Style(sharedRowStyle).Children(func() {
		a.sharedIcon(icon)
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(1)).Children(func() {
			ui.Text(name).Style(s.FontSize(13), s.FontWeight(s.Semibold), s.SingleLine(true))
			ui.Text(sub+" · "+sharedDate(message)).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
		})
		a.iconButtonElement(iconDownload, 30, func() { a.downloadMedia(message) }).
			Label(i18n.T("chat.download"))
	})
	row.OnClick(func() {
		if media.Kind == model.MediaVideo {
			a.openVideo(message)
			return
		}
		a.downloadMedia(message)
	})
}

func (a *App) sharedLinkRow(message *model.Message) {
	link := sharedMessageLink(message)
	title := message.Media.Title
	if title == "" {
		title = link
	}
	host := displayWebHost(link)
	if host == "" {
		host = link
	}
	row := ui.Row().Style(sharedRowStyle).Children(func() {
		a.sharedIcon(iconLink)
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(1)).Children(func() {
			ui.Text(title).Style(s.FontSize(13), s.FontWeight(s.Semibold), s.SingleLine(true))
			ui.Text(host+" · "+sharedDate(message)).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
		})
		a.iconButtonElement(iconExport, 30, func() { a.openWebPage(link) }).
			Label(i18n.T("shared.open"))
	})
	row.OnClick(func() { a.openWebPage(link) })
}

func (a *App) sharedAudioRow(message *model.Message) {
	media := message.Media
	name := media.Title
	if name == "" {
		name = media.FileName
	}
	if name == "" {
		name = i18n.T("chat.audio")
	}
	sub := model.DurationLabel(media.Duration)
	if sub == "" {
		sub = model.SizeLabel(media.Size)
	}
	row := ui.Row().Style(sharedRowStyle).Children(func() {
		a.sharedIcon(iconPlay)
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(1)).Children(func() {
			ui.Text(name).Style(s.FontSize(13), s.FontWeight(s.Semibold), s.SingleLine(true))
			ui.Text(sub+" · "+sharedDate(message)).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
		})
		a.iconButtonElement(iconDownload, 30, func() { a.downloadMedia(message) }).
			Label(i18n.T("chat.download"))
	})
	row.OnClick(func() { a.openAudio(message) })
}

func (a *App) sharedIcon(icon *ui.SVG) {
	ui.Box().Style(
		s.Width(38), s.Height(38), s.Radius(19), s.Align(s.Center), s.Justify(s.Center),
		s.Background(s.Palette.Accent.Alpha(0.14)),
	).Children(func() {
		ui.Icon(icon).Style(s.Width(18), s.Height(18), s.TextColor(s.Palette.Accent))
	})
}

var sharedRowStyle = s.Of(
	s.Width(s.Fill), s.MinHeight(58), s.PaddingX(6), s.Gap(9),
	s.Direction(s.Horizontal), s.Align(s.Center),
	s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border),
)

func sharedMeta(parts ...string) string {
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		if part != "" {
			out = append(out, part)
		}
	}
	return strings.Join(out, " · ")
}

func sharedMessageKey(message *model.Message) string {
	if message == nil {
		return ""
	}
	return fmt.Sprintf("%s:%d", message.Peer, message.ID)
}

func sharedDate(message *model.Message) string {
	if message == nil || message.Date.IsZero() {
		return ""
	}
	return i18n.DateLabel(message.Date, time.Now())
}

func sharedMessageLink(message *model.Message) string {
	if message == nil {
		return ""
	}
	if message.Media.URL != "" {
		return message.Media.URL
	}
	runes := []rune(message.Text)
	for _, entity := range message.Entities {
		if entity.Kind != model.EntityLink {
			continue
		}
		if entity.URL != "" {
			return entity.URL
		}
		if entity.Offset >= 0 && entity.Length > 0 && entity.Offset+entity.Length <= len(runes) {
			return string(runes[entity.Offset : entity.Offset+entity.Length])
		}
	}
	for _, field := range strings.Fields(message.Text) {
		if strings.HasPrefix(field, "http://") || strings.HasPrefix(field, "https://") {
			return strings.TrimRight(field, ".,);]")
		}
	}
	return ""
}
