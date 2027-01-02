package appui

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/i18n"
	"github.com/alimy/graem/internal/model"
)

func (a *App) placeView(m *model.Message) {
	if m == nil {
		return
	}
	media := m.Media
	if media.Kind == model.MediaContact {
		a.contactPlaceView(media)
		return
	}
	icon := iconPin
	title := i18n.T("chat.location")
	subtitle := fmt.Sprintf("%.5f, %.5f", media.GeoLat, media.GeoLong)
	if media.Kind == model.MediaVenue {
		title = media.VenueTitle
		if title == "" {
			title = i18n.T("chat.venue")
		}
		subtitle = media.VenueAddress
		if subtitle == "" {
			subtitle = fmt.Sprintf("%.5f, %.5f", media.GeoLat, media.GeoLong)
		}
	}
	valid := !(media.GeoLat == 0 && media.GeoLong == 0)
	card := ui.Column().Style(
		s.Width(s.Fill), s.MaxWidth(340), s.Radius(10),
		s.Background(s.Palette.Surface), s.Overflow(s.Clip),
	)
	if valid {
		card.Style(s.Cursor(s.CursorPointer))
		card.OnClick(func() { a.openMapLocation(media.GeoLat, media.GeoLong) })
		card.Children(func() {
			a.mapPreviewView(media.GeoLat, media.GeoLong)
		})
	}
	card.Children(func() {
		ui.Row().Style(
			s.Width(s.Fill), s.MinHeight(54), s.Padding(8, 10), s.Gap(10),
			s.Direction(s.Horizontal), s.Align(s.Center),
		).Children(func() {
			ui.Box().Style(
				s.Width(36), s.Height(36), s.Radius(18),
				s.Background(s.Palette.Accent.Alpha(0.14)),
				s.Align(s.Center), s.Justify(s.Center),
			).Children(func() {
				ui.Icon(icon).Style(s.Width(18), s.Height(18), s.TextColor(s.Palette.Accent))
			})
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
				ui.Text(title).Style(s.FontSize(13), s.FontWeight(s.Semibold), s.SingleLine(true))
				if subtitle != "" {
					ui.Text(subtitle).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
				}
			})
		})
	})
}

func (a *App) contactPlaceView(media model.Media) {
	title := media.ContactName
	if title == "" {
		title = i18n.T("chat.contact")
	}
	ui.Row().Style(
		s.Width(s.Fill), s.MaxWidth(340), s.MinHeight(54), s.Padding(8, 10), s.Gap(10),
		s.Direction(s.Horizontal), s.Align(s.Center), s.Radius(8),
		s.Background(s.Palette.Surface), s.Cursor(s.CursorPointer),
		s.Hover(s.Background(s.Palette.SurfaceHover)),
	).Label(i18n.T("contacts.add")).Tooltip(i18n.T("contacts.add")).Children(func() {
		ui.Box().Style(
			s.Width(36), s.Height(36), s.Radius(18),
			s.Background(s.Palette.Accent.Alpha(0.14)),
			s.Align(s.Center), s.Justify(s.Center),
		).Children(func() {
			ui.Icon(iconUser).Style(s.Width(18), s.Height(18), s.TextColor(s.Palette.Accent))
		})
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
			ui.Text(title).Style(s.FontSize(13), s.FontWeight(s.Semibold), s.SingleLine(true))
			if media.ContactPhone != "" {
				ui.Text(media.ContactPhone).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
			}
		})
	}).OnClick(func() { a.openContactFromMedia(media) })
}

func (a *App) mapPreviewView(lat, lon float64) {
	ui.Box().Style(
		s.Width(s.Fill), s.Height(mapPreviewHeight),
		s.Background(s.Palette.SurfacePressed),
	).Children(func() {
		ui.Dynamic(func() {
			a.mapRev.Get()
			sig := a.mapPreview(lat, lon)
			if bitmap := sig.Get(); bitmap != nil {
				ui.Image(bitmap).Fit(ui.Cover).
					Style(s.Width(s.Fill), s.Height(s.Fill)).
					Label(i18n.T("chat.location"))
				return
			}
			ui.Box().Style(
				s.Width(s.Fill), s.Height(s.Fill),
				s.Align(s.Center), s.Justify(s.Center),
			).Children(func() {
				if a.mapPreviewFailed(lat, lon) {
					ui.Icon(iconPin).Style(s.Width(26), s.Height(26), s.TextColor(s.Palette.TextMuted))
					return
				}
				ui.Spinner()
			})
		})
		ui.Box().Style(
			s.Position(s.Absolute), s.Right(4), s.Bottom(4),
			s.Background(s.RGBA(255, 255, 255, 0.78)), s.Padding(2, 4), s.Radius(3),
		).Children(func() {
			ui.Text(mapAttribution).Style(
				s.FontSize(9), s.TextColor(s.RGBA(0, 0, 0, 0.72)),
			)
		})
	})
}
