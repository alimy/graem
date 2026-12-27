package appui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/i18n"
	"github.com/alimy/graem/internal/model"
)

func (a *App) inlineAudioView(m *model.Message) {
	key := audioMessageKey(m)
	voice := m.Media.Kind == model.MediaVoice
	title := m.Media.Title
	if voice || title == "" {
		if voice {
			title = i18n.T("chat.voice")
		} else {
			title = i18n.T("chat.audio")
		}
	}
	_, ink, link, date, _ := a.bubbleColors(m.Out)
	ui.Row().Style(s.Gap(10), s.Align(s.Center), s.Padding(2, 0, 4, 0), s.MaxWidth(360)).Children(func() {
		play := ui.Box().Style(
			s.Width(38), s.Height(38), s.Radius(19), s.Align(s.Center), s.Justify(s.Center),
			s.Cursor(s.CursorPointer), s.Background(link.Alpha(0.13)),
			s.Hover(s.Background(link.Alpha(0.2))),
		).Label(func() string {
			switch {
			case a.inlineAudioKey.Get() == key && a.inlineAudioLoading.Get():
				return i18n.T("audio.loading")
			case a.inlineAudioKey.Get() == key && a.inlineAudioPlaying.Get():
				return i18n.T("audio.pause")
			default:
				return i18n.T("audio.play")
			}
		})
		play.Children(func() {
			ui.Dynamic(func() {
				active := a.inlineAudioKey.Get() == key
				switch {
				case active && a.inlineAudioLoading.Get():
					ui.Spinner().Style(s.Width(16), s.Height(16), s.TextColor(link))
				case active && a.inlineAudioPlaying.Get():
					ui.Icon(iconPause).Style(s.Width(17), s.Height(17), s.TextColor(link))
				default:
					ui.Icon(iconPlay).Style(s.Width(17), s.Height(17), s.TextColor(link))
				}
			})
		})
		play.OnClick(func() { a.toggleInlineAudio(m, 0) })
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(3)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
				ui.Text(title).Style(
					s.FontSize(13), s.FontWeight(s.Semibold), s.TextColor(ink), s.SingleLine(true), s.Grow(1),
				)
				ui.Dynamic(func() {
					ui.MenuButton(audioSpeedLabel(a.audioSpeed.Get()), a.audioSpeedMenu).
						Label(i18n.T("audio.speed")).
						Style(s.Height(20), s.PaddingX(3), s.FontSize(10))
				})
				ui.Text(func() string {
					duration := float64(m.Media.Duration)
					if a.inlineAudioKey.Get() == key {
						if d := a.inlineAudioDur.Get(); d > 0 {
							duration = d
						}
					}
					return model.DurationLabel(int(duration))
				}).Style(s.FontSize(11), s.TextColor(date), s.SingleLine(true))
			})
			a.inlineAudioProgress(m, voice, link, date)
			ui.Show(func() bool {
				return a.inlineAudioKey.Get() == key && a.inlineAudioErr.Get() != ""
			}, func() {
				ui.Text(func() string { return a.inlineAudioErr.Get() }).Style(
					s.FontSize(11), s.TextColor(s.Palette.Danger), s.MaxLines(2),
				)
			})
		})
	})
}

func (a *App) inlineAudioProgress(m *model.Message, voice bool, link, date s.Color) {
	key := audioMessageKey(m)
	var width float32
	ui.Dynamic(func() {
		fraction := 0.0
		if a.inlineAudioKey.Get() == key {
			duration := a.inlineAudioDur.Get()
			if duration <= 0 {
				duration = float64(m.Media.Duration)
			}
			if duration > 0 {
				fraction = a.inlineAudioPos.Get() / duration
			}
		}
		fraction = max(0, min(fraction, 1))
		ui.Box().Style(
			s.Width(s.Fill), s.Height(24), s.Cursor(s.CursorPointer),
		).Label(i18n.T("audio.seek")).Draw(func(p *ui.Painter, r ui.Rect) {
			width = r.W
			if voice {
				a.drawVoiceBars(p, r, m.ID, m.Media.Waveform, float32(fraction), link, date)
				return
			}
			y := r.Y + r.H/2 - 2
			p.Fill(ui.Rect{X: r.X, Y: y, W: r.W, H: 4}, date.Alpha(0.28), 2)
			if fraction > 0 {
				p.Fill(ui.Rect{X: r.X, Y: y, W: r.W * float32(fraction), H: 4}, link, 2)
			}
		}).OnPointer(func(ev ui.PointerEvent) {
			if ev.Button != 0 || (ev.Kind != ui.PointerPress && ev.Kind != ui.PointerMove) || width <= 0 {
				return
			}
			duration := float64(m.Media.Duration)
			active := a.inlineAudioKey.Peek() == key
			if active {
				if d := a.inlineAudioDur.Peek(); d > 0 {
					duration = d
				}
			}
			if duration <= 0 {
				return
			}
			f := float64(max(0, min(ev.X/width, 1)))
			if !active {
				if ev.Kind == ui.PointerPress {
					a.startInlineAudio(m, f*duration)
				}
				return
			}
			if a.inlineAudioLoading.Peek() {
				return
			}
			a.seekInlineAudio(m, f*duration)
		})
	})
}

func (a *App) drawVoiceBars(p *ui.Painter, r ui.Rect, id int, waveform []uint8, progress float32, link, date s.Color) {
	const step = 4.0
	count := max(int(r.W/step), 8)
	barW := max((r.W-float32(count-1)*2)/float32(count), 1.5)
	for i := 0; i < count; i++ {
		x := r.X + float32(i)*step
		h := 3 + voiceBarHeight(id, i, waveform, count)*(r.H-6)
		color := date.Alpha(0.42)
		if (float32(i)+1)/float32(count) <= progress {
			color = link
		}
		p.Fill(ui.Rect{X: x, Y: r.Y + (r.H-h)/2, W: barW, H: h}, color, barW/2)
	}
}

func voiceBarHeight(id, index int, waveform []uint8, count int) float32 {
	if len(waveform) > 0 && count > 0 {
		start := index * len(waveform) / count
		end := (index + 1) * len(waveform) / count
		if end <= start {
			end = min(start+1, len(waveform))
		}
		var peak uint8
		for _, value := range waveform[start:end] {
			if value > peak {
				peak = value
			}
		}
		return 0.12 + 0.88*float32(min(peak, 31))/31
	}
	x := uint32(id)*2654435761 + uint32(index)*2246822519
	x ^= x >> 13
	x *= 1274126177
	x ^= x >> 16
	return 0.2 + 0.8*float32(x&0xff)/255
}
