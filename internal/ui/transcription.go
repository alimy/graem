package appui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/i18n"
	"github.com/alimy/graem/internal/model"
	"github.com/alimy/graem/internal/theme"
)

func (a *App) toggleVoiceTranscript(m *model.Message) {
	if m == nil || m.ID <= 0 || m.Media.Kind != model.MediaVoice {
		return
	}
	if m.Transcript != "" && !m.TranscriptLoading {
		m.ShowTranscript = !m.ShowTranscript
		m.Touch()
		if h := a.reg.Histories[m.Peer]; h != nil {
			h.Rebuild()
		}
		return
	}
	if m.TranscriptLoading {
		return
	}
	peer := a.reg.Peer(m.Peer)
	if peer == nil || a.service == nil {
		return
	}
	m.TranscriptLoading = true
	m.TranscriptErr = ""
	m.ShowTranscript = true
	m.Touch()
	if h := a.reg.Histories[m.Peer]; h != nil {
		h.Rebuild()
	}
	go func() {
		text, err := a.service.TranscribeVoice(peer, m.ID)
		post := func(fn func()) {
			if a.ctx != nil {
				a.ctx.Post(fn)
				return
			}
			fn()
		}
		post(func() {
			m.TranscriptLoading = false
			if err != nil {
				m.TranscriptErr = err.Error()
				m.ShowTranscript = true
			} else {
				m.Transcript = text
				m.ShowTranscript = true
				m.TranscriptErr = ""
			}
			m.Touch()
			if h := a.reg.Histories[m.Peer]; h != nil {
				h.Rebuild()
			}
			if err != nil {
				a.toast(i18n.T("chat.transcribeFailed"))
			}
		})
	}()
}

func (a *App) transcriptBlock(m *model.Message, out bool) {
	if m == nil || m.Media.Kind != model.MediaVoice {
		return
	}
	if !m.ShowTranscript && !m.TranscriptLoading && m.Transcript == "" {
		return
	}
	align := s.Start
	if out {
		align = s.End
	}
	ui.Column().Style(s.Width(s.Fill), s.Align(align), s.PaddingTop(3)).Children(func() {
		ui.Column().Style(
			s.MaxWidth(theme.BubbleMaxWidth),
			s.Padding(7, 10), s.Radius(8), s.Gap(3),
			s.Background(s.Palette.Surface),
			s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(4)).Children(func() {
				ui.Text(i18n.T("chat.transcript")).Style(
					s.FontSize(10), s.FontWeight(s.Semibold), s.TextColor(s.Palette.TextMuted), s.Grow(1),
				)
				ui.Icon(iconClose).Style(
					s.Width(12), s.Height(12), s.TextColor(s.Palette.TextMuted), s.Cursor(s.CursorPointer),
				).OnClick(func() {
					m.ShowTranscript = false
					m.Touch()
					if h := a.reg.Histories[m.Peer]; h != nil {
						h.Rebuild()
					}
				})
			})
			if m.TranscriptLoading {
				ui.Row().Style(s.Align(s.Center), s.Gap(6)).Children(func() {
					ui.Spinner().Style(s.Width(14), s.Height(14))
					ui.Text(i18n.T("chat.transcribing")).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
				})
				return
			}
			if m.TranscriptErr != "" {
				ui.Text(m.TranscriptErr).Style(s.FontSize(11), s.TextColor(s.Palette.Danger), s.MaxLines(2))
				return
			}
			if m.Transcript != "" {
				ui.Text(m.Transcript).Selectable().Style(
					s.FontSize(13), s.LineHeight(1.35), s.TextColor(s.Palette.Text),
				)
			}
		})
	})
}
