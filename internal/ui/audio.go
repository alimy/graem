package appui

import (
	"bytes"
	"context"
	"fmt"
	"time"

	"github.com/egoist/mygo/audio"
	_ "github.com/egoist/mygo/audio/aac"
	_ "github.com/egoist/mygo/audio/aiff"
	_ "github.com/egoist/mygo/audio/flac"
	_ "github.com/egoist/mygo/audio/mp3"
	_ "github.com/egoist/mygo/audio/mp4"
	_ "github.com/egoist/mygo/audio/vorbis"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/i18n"
	"github.com/alimy/graem/internal/model"
	"github.com/alimy/graem/internal/theme"
)

func (a *App) openAudio(m *model.Message) {
	if m == nil || (m.Media.Kind != model.MediaVoice && m.Media.Kind != model.MediaAudio) ||
		m.Media.Location.Kind == model.LocationNone {
		return
	}
	a.stopAudio()
	a.audioMsg.Set(m)
	a.audioOpen.Set(true)
	a.audioLoading.Set(true)
	a.audioErr.Set("")
	a.audioPos.Set(0)
	a.audioDuration.Set(0)
	loc := m.Media.Location
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
		defer cancel()
		data, err := a.service.Download(ctx, loc)
		if a.ctx == nil {
			return
		}
		if err == nil && len(data) > 0 {
			if wav, transcodeErr := transcodeOggOpus(data); transcodeErr == nil {
				data = wav
			}
		}
		a.ctx.Post(func() {
			if !a.audioOpen.Peek() || a.audioMsg.Peek() != m {
				return
			}
			if err != nil || len(data) == 0 {
				a.audioLoading.Set(false)
				a.audioErr.Set(i18n.T("audio.failed"))
				return
			}
			player, openErr := audio.OpenStream(bytes.NewReader(data))
			if openErr != nil {
				a.audioLoading.Set(false)
				a.audioErr.Set(i18n.T("audio.failed"))
				return
			}
			a.audioPlayer = player
			a.audioData = data
			a.audioDuration.Set(player.Duration().Seconds())
			a.audioLoading.Set(false)
			player.Play()
			a.tickAudio()
		})
	}()
}

func (a *App) stopAudio() {
	if a.audioPlayer != nil {
		a.audioPlayer.Close()
		a.audioPlayer = nil
	}
	a.audioData = nil
	a.audioSync = false
}

func (a *App) closeAudio() {
	a.audioOpen.Set(false)
	a.stopAudio()
}

func (a *App) tickAudio() {
	if a.ctx == nil || !a.audioOpen.Peek() {
		return
	}
	a.ctx.After(250*time.Millisecond, func() {
		if !a.audioOpen.Peek() {
			return
		}
		if p := a.audioPlayer; p != nil {
			a.audioSync = true
			a.audioPos.Set(p.Position().Seconds())
			if d := p.Duration(); d > 0 {
				a.audioDuration.Set(d.Seconds())
			}
			a.ctx.After(20*time.Millisecond, func() { a.audioSync = false })
		}
		a.tickAudio()
	})
}

func (a *App) toggleAudio() {
	p := a.audioPlayer
	if p == nil {
		return
	}
	if p.Playing() {
		p.Pause()
		return
	}
	p.Play()
}

func (a *App) audioViewer() {
	ui.Watch(func() bool { return a.audioOpen.Get() }, func(open, _ bool) {
		if !open {
			a.stopAudio()
		}
	})
	ui.Watch(func() float64 { return a.audioPos.Get() }, func(pos, _ float64) {
		if a.audioSync || a.audioPlayer == nil {
			return
		}
		a.audioPlayer.Seek(time.Duration(pos * float64(time.Second)))
	})
	ui.Dialog(a.audioOpen, func(panel ui.Element) {
		panel.Label(i18n.T("chat.audio"))
		panel.Style(s.Width(s.Percent(92)), s.MaxWidth(460), s.Padding(20), s.Gap(12))
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Text(func() string { return a.audioTitle() }).Style(
				s.FontSize(19), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text), s.Grow(1),
			)
			a.iconButton(iconClose, 32, a.closeAudio)
		})
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(12)).Children(func() {
			ui.Box().Style(
				s.Width(52), s.Height(52), s.Radius(26), s.Align(s.Center), s.Justify(s.Center),
				s.Background(s.Palette.Accent.Alpha(0.14)),
			).Children(func() {
				ui.Icon(iconVolume).Style(s.Width(24), s.Height(24), s.TextColor(s.Palette.Accent))
			})
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
				ui.Text(func() string { return a.audioTitle() }).Style(s.FontSize(14), s.FontWeight(s.Semibold), s.SingleLine(true))
				ui.Text(func() string {
					m := a.audioMsg.Peek()
					if m == nil {
						return ""
					}
					if peer := a.reg.Peer(m.Peer); peer != nil {
						peer.Sig.Get()
						return peer.DisplayName()
					}
					return ""
				}).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
			})
		})
		ui.Show(func() bool { return a.audioLoading.Get() }, func() {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
				ui.Spinner()
				ui.Text(i18n.T("audio.loading")).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
			})
		}, func() {
			ui.Show(func() bool { return a.audioErr.Get() != "" }, func() {
				ui.Text(func() string { return a.audioErr.Get() }).Style(s.FontSize(12), s.TextColor(s.Palette.Danger))
			}, func() {
				a.audioControls()
			})
		})
	})
}

func (a *App) audioTitle() string {
	m := a.audioMsg.Peek()
	if m == nil {
		return ""
	}
	if m.Media.Kind == model.MediaVoice {
		return i18n.T("chat.voice")
	}
	if m.Media.Title != "" {
		return m.Media.Title
	}
	return i18n.T("chat.audio")
}

func (a *App) audioControls() {
	ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(10)).Children(func() {
		play := ui.Box().Style(
			s.Width(32), s.Height(32), s.Radius(16), s.Align(s.Center), s.Justify(s.Center),
			s.Cursor(s.CursorPointer), s.Background(s.Palette.Accent),
		)
		play.Children(func() {
			ui.Dynamic(func() {
				icon := iconPlay
				if p := a.audioPlayer; p != nil && p.Playing() {
					icon = iconPause
				}
				ui.Icon(icon).Style(s.Width(16), s.Height(16), s.TextColor(theme.ServiceFG))
			})
		})
		play.OnClick(a.toggleAudio)
		hi := 1.0
		if m := a.audioMsg.Peek(); m != nil && m.Media.Duration > 0 {
			hi = float64(m.Media.Duration)
		} else if d := a.audioDuration.Peek(); d > 0 {
			hi = d
		}
		ui.Slider(a.audioPos, 0, hi).Style(s.Grow(1), s.MinWidth(80))
		ui.Text(func() string {
			return fmt.Sprintf("%s / %s",
				model.DurationLabel(int(a.audioPos.Get())),
				model.DurationLabel(int(a.audioDuration.Get())))
		}).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
	})
}
