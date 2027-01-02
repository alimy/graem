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
)

func (a *App) openAudio(m *model.Message) {
	if m == nil || (m.Media.Kind != model.MediaVoice && m.Media.Kind != model.MediaAudio) ||
		m.Media.Location.Kind == model.LocationNone {
		return
	}
	if messageTTLExpired(m) {
		a.toast(i18n.T("chat.ttlExpired"))
		return
	}
	a.stopAudio()
	a.stopInlineAudio()
	a.audioQueue = a.audioQueueFor(m)
	a.audioQueueIndex = audioQueueIndex(a.audioQueue, m)
	a.audioMsg.Set(m)
	a.audioOpen.Set(true)
	a.scheduleTTLStop(m, func() bool {
		return a.audioOpen.Peek() && a.audioMsg.Peek() == m
	}, a.closeAudio)
	a.audioLoading.Set(true)
	a.audioErr.Set("")
	a.audioPos.Set(0)
	a.audioDuration.Set(0)
	loc := m.Media.Location
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
		defer cancel()
		data, err := a.downloadBytes(ctx, loc)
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
			player.SetSpeed(a.audioSpeed.Peek())
			player.SetPreservesPitch(true)
			player.SetVolume(a.volume.Peek())
			a.audioPlayer = player
			a.audioData = data
			a.audioDuration.Set(player.Duration().Seconds())
			a.audioLoading.Set(false)
			player.OnEnd(func() {
				a.postUI(func() {
					if a.audioMsg.Peek() != m || a.audioPlayer != player {
						return
					}
					a.advanceAudio(1)
				})
			})
			player.Play()
			a.tickAudio()
		})
	}()
}

func (a *App) audioQueueFor(m *model.Message) []*model.Message {
	if m == nil {
		return nil
	}
	h := a.reg.Histories[m.Peer]
	if h == nil {
		return []*model.Message{m}
	}
	queue := make([]*model.Message, 0, 8)
	for _, item := range h.Messages {
		if item != nil && item.Media.Kind == model.MediaAudio && item.Media.Location.Kind != model.LocationNone {
			queue = append(queue, item)
		}
	}
	if audioQueueIndex(queue, m) < 0 {
		return []*model.Message{m}
	}
	return queue
}

func audioQueueIndex(queue []*model.Message, m *model.Message) int {
	for i, item := range queue {
		if item == m || (item != nil && m != nil && item.Peer == m.Peer && item.ID == m.ID) {
			return i
		}
	}
	return -1
}

func (a *App) advanceAudio(delta int) {
	if len(a.audioQueue) == 0 {
		return
	}
	next := a.audioQueueIndex + delta
	if next < 0 || next >= len(a.audioQueue) {
		return
	}
	a.openAudio(a.audioQueue[next])
}

func (a *App) previousAudio() {
	a.advanceAudio(-1)
}

func (a *App) nextAudio() {
	a.advanceAudio(1)
}

func (a *App) stopAudio() {
	player := a.audioPlayer
	a.audioPlayer = nil
	if player != nil {
		player.Close()
	}
	a.audioData = nil
	a.audioSync = false
}

func (a *App) closeAudio() {
	a.audioOpen.Set(false)
	a.stopAudio()
	a.audioQueue = nil
	a.audioQueueIndex = 0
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

func (a *App) seekAudioRelative(delta float64) {
	p := a.audioPlayer
	if p == nil {
		return
	}
	duration := p.Duration().Seconds()
	pos := p.Position().Seconds() + delta
	if duration > 0 {
		pos = max(0, min(pos, duration))
	} else if pos < 0 {
		pos = 0
	}
	a.audioSync = true
	a.audioPos.Set(pos)
	a.audioSync = false
	p.Seek(time.Duration(pos * float64(time.Second)))
	if !p.Playing() {
		p.Play()
	}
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
		panel.OverlayShortcut(0, ui.KeySpace, a.toggleAudio)
		panel.OverlayShortcut(0, ui.KeyLeft, func() { a.seekAudioRelative(-5) })
		panel.OverlayShortcut(0, ui.KeyRight, func() { a.seekAudioRelative(5) })
		panel.OverlayShortcut(0, ui.KeyEscape, a.closeAudio)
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
				ui.Icon(icon).Style(s.Width(16), s.Height(16), s.TextColor(s.Palette.AccentText))
			})
		})
		play.OnClick(a.toggleAudio)
		if len(a.audioQueue) > 1 {
			a.iconButtonElement(iconBack, 24, a.previousAudio).Label(i18n.T("audio.previous"))
			a.iconButtonElement(iconNext, 24, a.nextAudio).Label(i18n.T("audio.next"))
		}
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
		ui.Dynamic(func() {
			ui.MenuButton(audioSpeedLabel(a.audioSpeed.Get()), a.audioSpeedMenu).
				Label(i18n.T("audio.speed")).
				Style(s.Height(24), s.PaddingX(4), s.FontSize(11))
		})
		ui.Dynamic(func() {
			ui.MenuButton(volumeLabel(a.volume.Get()), a.volumeMenu).
				Label(i18n.T("audio.volume")).
				Style(s.Height(24), s.PaddingX(4), s.FontSize(11))
		})
	})
}

func (a *App) setAudioSpeed(speed float64) {
	switch speed {
	case 0.5, 1, 1.5, 2:
	default:
		speed = 1
	}
	a.audioSpeed.Set(speed)
	if a.inlineAudioPlayer != nil {
		a.inlineAudioPlayer.SetSpeed(speed)
	}
	if a.audioPlayer != nil {
		a.audioPlayer.SetSpeed(speed)
	}
	a.cfg.AudioSpeed = speed
	if a.hooks.SaveConfig != nil {
		_ = a.hooks.SaveConfig()
	}
}

func (a *App) setVolume(volume float64) {
	if volume < 0 {
		volume = 0
	}
	if volume > 1 {
		volume = 1
	}
	a.volume.Set(volume)
	if a.inlineAudioPlayer != nil {
		a.inlineAudioPlayer.SetVolume(volume)
	}
	if a.audioPlayer != nil {
		a.audioPlayer.SetVolume(volume)
	}
	if a.videoPlayer != nil {
		a.videoPlayer.SetVolume(volume)
	}
	a.cfg.Volume = volume
	if a.hooks.SaveConfig != nil {
		_ = a.hooks.SaveConfig()
	}
}

func volumeLabel(volume float64) string {
	return fmt.Sprintf("%d%%", int(volume*100+0.5))
}

func (a *App) volumeMenu(m *ui.Menu) {
	styleMenu(m)
	for _, volume := range []float64{0, 0.25, 0.5, 0.75, 1} {
		value := volume
		m.Item(volumeLabel(value)).Radio(a.volume.Peek() == value).
			OnClick(func() { a.setVolume(value) })
	}
}

func audioSpeedLabel(speed float64) string {
	if speed == 1 {
		return "1x"
	}
	return fmt.Sprintf("%.1fx", speed)
}

func (a *App) audioSpeedMenu(m *ui.Menu) {
	styleMenu(m)
	for _, speed := range []float64{0.5, 1, 1.5, 2} {
		value := speed
		m.Item(audioSpeedLabel(value)).Radio(a.audioSpeed.Peek() == value).
			OnClick(func() { a.setAudioSpeed(value) })
	}
}

func audioMessageKey(m *model.Message) string {
	if m == nil {
		return ""
	}
	return fmt.Sprintf("%s:%d", m.Peer, m.ID)
}

func (a *App) toggleInlineAudio(m *model.Message, start float64) {
	if m == nil || (m.Media.Kind != model.MediaVoice && m.Media.Kind != model.MediaAudio) ||
		m.Media.Location.Kind == model.LocationNone {
		return
	}
	key := audioMessageKey(m)
	if a.inlineAudioKey.Peek() == key {
		if a.inlineAudioLoading.Peek() {
			return
		}
		if p := a.inlineAudioPlayer; p != nil {
			if p.Playing() {
				p.Pause()
				a.inlineAudioPlaying.Set(false)
			} else {
				p.Play()
				a.inlineAudioPlaying.Set(true)
			}
			return
		}
	}
	a.startInlineAudio(m, start)
}

func (a *App) startInlineAudio(m *model.Message, start float64) {
	a.stopInlineAudio()
	if a.audioOpen.Peek() {
		a.closeAudio()
	}
	key := audioMessageKey(m)
	a.inlineAudioGen++
	gen := a.inlineAudioGen
	a.inlineAudioKey.Set(key)
	a.inlineAudioLoading.Set(true)
	a.inlineAudioPlaying.Set(false)
	a.inlineAudioErr.Set("")
	a.inlineAudioPos.Set(start)
	a.inlineAudioDur.Set(float64(m.Media.Duration))
	loc := m.Media.Location
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
		defer cancel()
		data, err := a.downloadBytes(ctx, loc)
		if err == nil && len(data) > 0 {
			if wav, transcodeErr := transcodeOggOpus(data); transcodeErr == nil {
				data = wav
			}
		}
		if a.ctx == nil {
			return
		}
		a.ctx.Post(func() {
			if a.inlineAudioGen != gen || a.inlineAudioKey.Peek() != key {
				return
			}
			if err != nil || len(data) == 0 {
				a.inlineAudioLoading.Set(false)
				a.inlineAudioErr.Set(i18n.T("audio.failed"))
				return
			}
			player, openErr := audio.OpenStream(bytes.NewReader(data))
			if openErr != nil {
				a.inlineAudioLoading.Set(false)
				a.inlineAudioErr.Set(i18n.T("audio.failed"))
				return
			}
			player.SetSpeed(a.audioSpeed.Peek())
			player.SetPreservesPitch(true)
			player.SetVolume(a.volume.Peek())
			a.inlineAudioPlayer = player
			a.inlineAudioData = data
			dur := player.Duration().Seconds()
			if dur > 0 {
				a.inlineAudioDur.Set(dur)
			}
			if start > 0 && dur > 0 {
				if start >= dur {
					start = 0
				}
				player.Seek(time.Duration(start * float64(time.Second)))
				a.inlineAudioPos.Set(start)
			}
			a.inlineAudioLoading.Set(false)
			player.Play()
			a.inlineAudioPlaying.Set(true)
			a.tickInlineAudio(gen)
		})
	}()
}

func (a *App) stopInlineAudio() {
	a.inlineAudioGen++
	if a.inlineAudioPlayer != nil {
		a.inlineAudioPlayer.Close()
		a.inlineAudioPlayer = nil
	}
	a.inlineAudioData = nil
	a.inlineAudioKey.Set("")
	a.inlineAudioLoading.Set(false)
	a.inlineAudioPlaying.Set(false)
	a.inlineAudioErr.Set("")
	a.inlineAudioPos.Set(0)
	a.inlineAudioDur.Set(0)
}

func (a *App) seekInlineAudio(m *model.Message, seconds float64) {
	if a.inlineAudioKey.Peek() != audioMessageKey(m) {
		return
	}
	if p := a.inlineAudioPlayer; p != nil {
		dur := p.Duration().Seconds()
		if dur > 0 {
			seconds = max(0, min(seconds, dur))
		}
		a.inlineAudioSync = true
		a.inlineAudioPos.Set(seconds)
		a.inlineAudioSync = false
		p.Seek(time.Duration(seconds * float64(time.Second)))
		if !p.Playing() {
			p.Play()
			a.inlineAudioPlaying.Set(true)
		}
		return
	}
	a.inlineAudioPos.Set(seconds)
}

func (a *App) tickInlineAudio(gen int) {
	if a.ctx == nil {
		return
	}
	a.ctx.After(200*time.Millisecond, func() {
		if gen != a.inlineAudioGen || a.inlineAudioKey.Peek() == "" {
			return
		}
		if p := a.inlineAudioPlayer; p != nil {
			dur := p.Duration().Seconds()
			if dur > 0 {
				a.inlineAudioDur.Set(dur)
			}
			pos := p.Position().Seconds()
			if dur > 0 && pos >= dur-0.05 {
				pos = dur
			}
			a.inlineAudioSync = true
			a.inlineAudioPos.Set(pos)
			a.inlineAudioSync = false
			a.inlineAudioPlaying.Set(p.Playing())
		}
		a.tickInlineAudio(gen)
	})
}
