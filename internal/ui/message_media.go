package appui

import (
	"fmt"
	"strings"
	"time"

	"github.com/alimy/graem/internal/i18n"
	"github.com/alimy/graem/internal/model"
	"github.com/alimy/graem/internal/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (a *App) giftServiceBubble(m *model.Message) {
	price := ""
	action := m.ServiceAction
	if action.GiftAmount > 0 && action.GiftCurrency != "" {
		if action.GiftCurrency == "TON" {
			price = fmt.Sprintf("%.4f TON", float64(action.GiftAmount)/1e9)
		} else {
			price = invoiceAmount(action.GiftCurrency, action.GiftAmount)
		}
	}
	ui.Row().Style(s.Width(s.Fill), s.Justify(s.Center), s.Padding(8, 16)).Children(func() {
		card := ui.Row().Style(
			s.Padding(8, 12), s.Radius(12), s.Background(theme.ServiceBG),
			s.Align(s.Center), s.Gap(9), s.MaxWidth(theme.BubbleMaxWidth),
		).Focusable().Role(ui.RoleGroup).Label(a.serviceText(m))
		card.ContextMenu(func(menu *ui.Menu) { a.serviceContextMenu(menu, m) })
		card.Children(func() {
			ui.Box().Style(
				s.Width(32), s.Height(32), s.Radius(16),
				s.Background(s.Palette.Accent.Alpha(0.2)),
				s.Align(s.Center), s.Justify(s.Center),
			).Children(func() {
				ui.Icon(iconHeart).Style(s.Width(17), s.Height(17), s.TextColor(s.Palette.Accent))
			})
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(1)).Children(func() {
				ui.RichText(func() { a.serviceRuns(m) }).Style(
					s.FontSize(13), s.FontWeight(s.Semibold), s.TextColor(theme.ServiceFG),
				)
				if price != "" {
					ui.Text(i18n.Tf("gift.paidWith", price)).Style(
						s.FontSize(11), s.TextColor(theme.ServiceFG),
					)
				}
			})
		})
	})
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
			icon := iconLock
			if media.PaidUnlocked {
				icon = iconCheck
			}
			ui.Icon(icon).Style(s.Width(24), s.Height(24), s.TextColor(link))
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
				ui.Text(i18n.T("chat.paidMedia")).Style(s.FontSize(13), s.FontWeight(s.Semibold), s.TextColor(ink), s.SingleLine(true))
				ui.Text(status).Style(s.FontSize(12), s.TextColor(link), s.SingleLine(true))
				if media.PaidCount > 1 {
					ui.Text(i18n.Tf("paid.items", media.PaidCount)).Style(s.FontSize(11), s.TextColor(date))
				}
			})
		})
		if !media.PaidUnlocked && media.PaidStars > 0 && m.ID > 0 && !m.Out {
			ui.Row().Style(s.Width(s.Fill), s.Justify(s.End), s.PaddingTop(6)).Children(func() {
				ui.Button(i18n.T("paid.unlockAction")).Style(s.Height(28), s.Radius(8)).
					OnClick(func() { a.unlockPaidMedia(m) })
			})
		}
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
		if media.ReceiptMsgID == 0 && m.ID > 0 && !m.Out {
			ui.Row().Style(s.Width(s.Fill), s.Justify(s.End), s.PaddingTop(6)).Children(func() {
				ui.Button(i18n.T("invoice.pay")).Style(s.Height(28), s.Radius(8)).
					OnClick(func() { a.payInvoice(m) })
			})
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
				if errText := a.media.LoadError(media.Location, 900).Get(); errText != "" {
					ui.Column().Style(
						s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(6),
					).PassThrough(true).Children(func() {
						ui.Text(i18n.T("viewer.failed")).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.MaxLines(2))
					})
					return
				}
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
		if media.HasLiveVideo {
			ui.Box().Style(
				s.Position(s.Absolute), s.Top(6), s.Left(6),
				s.Padding(2, 6), s.Radius(8), s.Align(s.Center), s.Justify(s.Center),
				s.Background(s.RGBA(0, 0, 0, 0.55)),
			).PassThrough(true).Label(i18n.T("viewer.liveBadge")).Children(func() {
				ui.Row().Style(s.Gap(3), s.Align(s.Center)).Children(func() {
					ui.Icon(iconPlay).Style(s.Width(10), s.Height(10), s.TextColor(s.RGBA(255, 255, 255, 0.95)))
					ui.Text(i18n.T("viewer.liveBadge")).Style(s.FontSize(9), s.FontWeight(s.Semibold), s.TextColor(s.RGBA(255, 255, 255, 0.95)))
				})
			})
		}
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
	ui.Box().Style(s.Width(size), s.Height(size)).Label(i18n.T("chat.sticker")).Role(ui.RoleImage).Children(func() {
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
			switch media.Kind {
			case model.MediaVideo:
				onClick = func() { a.openVideo(m) }
			case model.MediaFile:
				onClick = func() { a.downloadMedia(m) }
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
	row := ui.Row().Style(s.Gap(8), s.Align(s.Center), s.Padding(2, 0, 4, 0), s.MaxWidth(360))
	switch media.Kind {
	case model.MediaVideo:
		row.Style(s.Cursor(s.CursorPointer))
		row.OnClick(func() { a.openVideo(m) })
	case model.MediaFile:
		row.Style(s.Cursor(s.CursorPointer))
		row.OnClick(func() { a.downloadMedia(m) })
	}
	row.Children(func() {
		play := ui.Box().Style(s.Width(38), s.Height(38), s.Radius(19), s.Background(s.Palette.Accent.Alpha(0.14)), s.Align(s.Center), s.Justify(s.Center))
		switch media.Kind {
		case model.MediaVoice, model.MediaAudio:
			play.Style(s.Cursor(s.CursorPointer))
			play.OnClick(func() { a.openAudio(m) })
		case model.MediaVideo:
			play.Style(s.Cursor(s.CursorPointer))
			play.Label(i18n.T("chat.video"))
			play.OnClick(func() { a.openVideo(m) })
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
	a.openLink(raw)
}
