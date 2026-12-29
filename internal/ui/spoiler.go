package appui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/i18n"
	"github.com/alimy/graem/internal/model"
)

func (a *App) spoilerPhotoViewCorners(m *model.Message, media model.Media, w, h float32, auto bool, onClick func(), corners [4]float32) {
	if m == nil || !media.Spoiler {
		a.photoImageViewCorners(media, w, h, auto, onClick, corners)
		return
	}
	ui.Box().Style(
		s.Width(w), s.Height(h),
		s.Radius(corners[0], corners[1], corners[2], corners[3]),
		s.Overflow(s.Clip), s.Background(s.Palette.Surface),
	).Children(func() {
		ui.Dynamic(func() {
			m.Rev.Get()
			if m.MediaRevealed {
				a.photoImageViewCorners(media, w, h, auto, onClick, corners)
				return
			}
			label := i18n.T("chat.spoiler")
			ui.Box().Style(
				s.Width(s.Fill), s.Height(s.Fill), s.Cursor(s.CursorPointer),
				s.Background(s.Palette.Surface),
			).Label(label).Tooltip(label).Focusable().Role(ui.RoleButton).OnClick(func() {
				m.MediaRevealed = true
				m.Touch()
				a.maybeAutoDownload(m)
			}).Children(func() {
				ui.Box().Style(
					s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(0), s.Bottom(0),
					s.Background(s.Palette.Surface),
				).Blur(18).Children(func() {
					ui.Dynamic(func() {
						if a.media == nil {
							return
						}
						preview := media.Thumb
						if preview.Kind == model.LocationNone {
							preview = media.Location
						}
						if bitmap := a.media.Get(preview, 160).Get(); bitmap != nil {
							a.photoBitmapView(bitmap, w, h)
						}
					})
				})
				ui.Box().Style(
					s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(0), s.Bottom(0),
					s.Align(s.Center), s.Justify(s.Center),
					s.Background(s.RGBA(0, 0, 0, 0.18)),
				).Children(func() {
					ui.Text(label).Style(
						s.FontSize(11), s.FontWeight(s.Semibold),
						s.TextColor(s.RGB(255, 255, 255)),
						s.Background(s.RGBA(0, 0, 0, 0.55)),
						s.Padding(3, 9), s.Radius(10),
					)
				})
			})
		})
	})
}
