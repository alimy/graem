package appui

import (
	"fmt"
	"path/filepath"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/i18n"
)

func (a *App) uploadPreviewDialog() {
	ui.Dialog(a.uploadPreviewOpen, func(panel ui.Element) {
		panel.Label(i18n.T("chat.uploadPreview.title"))
		panel.Style(s.Width(440), s.MaxWidth(s.Percent(92)), s.Padding(18), s.Gap(12))
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Text(i18n.T("chat.uploadPreview.title")).Style(
				s.FontSize(19), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text), s.Grow(1),
			)
			a.iconButton(iconClose, 32, a.closeUploadPreview)
		})
		ui.ScrollView().Style(s.Width(s.Fill), s.MaxHeight(220)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
				limit := len(a.uploadPreviewPaths)
				if limit > 6 {
					limit = 6
				}
				for i := 0; i < limit; i++ {
					ui.Row().Style(
						s.Width(s.Fill), s.Align(s.Center), s.Gap(8), s.Padding(8, 10),
						s.Radius(8), s.Background(s.Palette.Surface),
					).Children(func() {
						ui.Icon(iconFile).Style(s.Width(18), s.Height(18), s.TextColor(s.Palette.TextMuted))
						ui.Text(filepath.Base(a.uploadPreviewPaths[i])).Style(
							s.FontSize(13), s.TextColor(s.Palette.Text), s.SingleLine(true), s.Grow(1), s.MinWidth(0),
						)
						if a.uploadPreviewAudio {
							ui.Text(i18n.T("chat.attach.music")).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
						}
					})
				}
				if extra := len(a.uploadPreviewPaths) - limit; extra > 0 {
					ui.Text(fmt.Sprintf("+%d", extra)).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
				}
			})
		})
		ui.Column().Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
			ui.Text(i18n.T("chat.uploadPreview.caption")).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
			area := ui.TextArea(a.uploadPreviewCaption).
				Placeholder(i18n.T("chat.uploadPreview.captionPlaceholder")).
				MaxLength(1024).
				Lines(1, 3)
			area.Style(
				s.Width(s.Fill), s.MinHeight(44), s.Padding(8, 10), s.FontSize(13), s.Radius(6),
				s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
			)
			area.Label(i18n.T("chat.uploadPreview.caption"))
		})
		ui.Row().Style(s.Width(s.Fill), s.Justify(s.End), s.Gap(8)).Children(func() {
			ui.Button(i18n.T("common.cancel")).OnClick(a.closeUploadPreview)
			ui.PrimaryButton(i18n.T("chat.uploadPreview.send")).OnClick(a.confirmUploadPreview)
		})
	})
}
