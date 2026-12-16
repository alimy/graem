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
	icon := iconPin
	title := i18n.T("chat.location")
	subtitle := fmt.Sprintf("%.5f, %.5f", media.GeoLat, media.GeoLong)
	switch media.Kind {
	case model.MediaVenue:
		title = media.VenueTitle
		if title == "" {
			title = i18n.T("chat.venue")
		}
		subtitle = media.VenueAddress
		if subtitle == "" {
			subtitle = fmt.Sprintf("%.5f, %.5f", media.GeoLat, media.GeoLong)
		}
	case model.MediaContact:
		icon = iconUser
		title = media.ContactName
		if title == "" {
			title = i18n.T("chat.contact")
		}
		subtitle = media.ContactPhone
	}
	ui.Row().Style(
		s.Width(s.Fill), s.MaxWidth(340), s.MinHeight(54), s.Padding(8, 10), s.Gap(10),
		s.Direction(s.Horizontal), s.Align(s.Center), s.Radius(8),
		s.Background(s.Palette.Surface),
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
}
