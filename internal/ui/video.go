package appui

import (
	"context"
	"fmt"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	myvideo "github.com/egoist/mygo/ui/video"

	"github.com/alimy/graem/internal/config"
	"github.com/alimy/graem/internal/i18n"
	"github.com/alimy/graem/internal/model"
	"github.com/alimy/graem/internal/theme"
)

func (a *App) openVideo(m *model.Message) {
	if m == nil || m.Media.Kind != model.MediaVideo || m.Media.Location.Kind == model.LocationNone {
		return
	}
	if messageTTLExpired(m) {
		a.toast(i18n.T("chat.ttlExpired"))
		return
	}
	a.closePhotoViewer()
	a.stopVideo()
	a.videoMsg.Set(m)
	a.videoOpen.Set(true)
	a.scheduleTTLStop(m, func() bool {
		return a.videoOpen.Peek() && a.videoMsg.Peek() == m
	}, a.closeVideo)
	a.videoLoading.Set(true)
	a.videoErr.Set("")
	a.videoPos.Set(0)
	a.videoDuration.Set(0)
	if a.hooks.OpenWindow != nil {
		if a.videoWin == nil {
			a.videoWin = a.hooks.OpenWindow(WindowSpec{
				Title:    config.AppDisplay + " · " + i18n.T("chat.video"),
				Width:    960,
				Height:   640,
				OnClosed: a.videoWindowClosed,
			}, a.videoWindowView)
		} else {
			a.videoWin.Focus()
		}
	}
	loc := m.Media.Location
	stream, streamErr := a.startVideoStream(loc, m.Media.Size)
	go func() {
		var (
			player  *ui.VideoPlayer
			openErr error
			data    []byte
		)
		if streamErr == nil {
			player, openErr = myvideo.OpenURL(stream.url)
		} else {
			ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
			defer cancel()
			data, openErr = a.downloadBytes(ctx, loc)
			if openErr == nil && len(data) > 0 {
				player, openErr = myvideo.OpenData(data)
			}
		}
		if a.ctx == nil {
			stream.close()
			if player != nil {
				player.Close()
			}
			return
		}
		a.ctx.Post(func() {
			if !a.videoOpen.Peek() || a.videoMsg.Peek() != m {
				stream.close()
				if player != nil {
					go player.Close()
				}
				return
			}
			if openErr != nil || player == nil {
				stream.close()
				if player != nil {
					go player.Close()
				}
				a.videoLoading.Set(false)
				a.videoErr.Set(i18n.T("video.failed"))
				return
			}
			player.SetVolume(a.volume.Peek())
			player.SetRate(a.videoSpeed.Peek())
			a.videoPlayer = player
			a.videoStream = stream
			a.videoData = data
			a.videoDuration.Set(player.Duration().Seconds())
			a.videoLoading.Set(false)
			player.Play()
			a.tickVideo()
		})
	}()
}

func (a *App) stopVideo() {
	player := a.videoPlayer
	a.videoPlayer = nil
	stream := a.videoStream
	a.videoStream = nil
	a.videoData = nil
	a.videoSync = false
	stream.close()
	if player != nil {
		go player.Close()
	}
}

func (a *App) closeVideo() {
	a.videoOpen.Set(false)
	a.stopVideo()
	win := a.videoWin
	a.videoWin = nil
	a.videoCtx = nil
	if win != nil {
		win.Close()
	}
}

func (a *App) videoWindowClosed() {
	a.videoWin = nil
	a.videoCtx = nil
	a.videoOpen.Set(false)
	a.stopVideo()
}

func (a *App) tickVideo() {
	if a.ctx == nil || !a.videoOpen.Peek() {
		return
	}
	a.ctx.After(250*time.Millisecond, func() {
		if !a.videoOpen.Peek() {
			return
		}
		if p := a.videoPlayer; p != nil {
			a.videoSync = true
			a.videoPos.Set(p.Position().Seconds())
			if d := p.Duration(); d > 0 {
				a.videoDuration.Set(d.Seconds())
			}
			a.ctx.After(20*time.Millisecond, func() { a.videoSync = false })
		}
		a.tickVideo()
	})
}

func (a *App) toggleVideo() {
	p := a.videoPlayer
	if p == nil {
		return
	}
	if p.Playing() {
		p.Pause()
		return
	}
	p.Play()
}

func (a *App) videoViewer() {
	if a.hooks.OpenWindow != nil {
		return
	}
	ui.DialogBase(a.videoOpen, func(backdrop, panel ui.Element) {
		backdrop.Style(s.Background(s.RGBA(0, 0, 0, 0.92)))
		panel.Style(
			s.Width(s.Fill), s.Height(s.Fill), s.Padding(0), s.Gap(0),
			s.Background(s.RGBA(0, 0, 0, 0.96)),
		)
		panel.OverlayShortcut(0, ui.KeySpace, a.toggleVideo)
		panel.OverlayShortcut(0, ui.KeyF11, a.toggleVideoFullscreen)
		a.videoViewerContent()
	})
}

func (a *App) videoWindowView() {
	c := ui.Current()
	a.videoCtx = c
	theme.ApplyAccent(c, a.cfg.Theme, a.cloudAccent())
	a.applyMotion(c)
	c.SetZoom(float32(a.cfg.UIScale))
	ui.Shortcut(0, ui.KeyEscape, a.closeVideo)
	ui.Shortcut(0, ui.KeySpace, a.toggleVideo)
	ui.Shortcut(0, ui.KeyF11, a.toggleVideoFullscreen)
	a.videoViewerContent()
}

func (a *App) videoViewerContent() {
	ui.Watch(func() bool { return a.videoOpen.Get() }, func(open, _ bool) {
		if !open {
			a.stopVideo()
		}
	})
	ui.Watch(func() float64 { return a.videoPos.Get() }, func(pos, _ float64) {
		if a.videoSync || a.videoPlayer == nil {
			return
		}
		a.videoPlayer.Seek(time.Duration(pos * float64(time.Second)))
	})
	ui.ZStack().Style(
		s.Width(s.Fill), s.Height(s.Fill),
		s.Background(s.RGBA(0, 0, 0, 0.96)),
	).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Gap(0)).Children(func() {
			ui.Box().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0), s.Background(s.RGBA(0, 0, 0, 0.96))).
				Label(i18n.T("chat.video")).
				OnPointer(func(ev ui.PointerEvent) {
					if ev.Kind == ui.PointerPress && ev.Button == 0 && ev.Clicks == 2 {
						a.toggleVideoFullscreen()
					}
				}).Children(func() {
				ui.Show(func() bool { return a.videoLoading.Get() }, func() {
					ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(8)).Children(func() {
						ui.Spinner()
						ui.Text(i18n.T("video.loading")).Style(s.FontSize(13), s.TextColor(s.RGBA(255, 255, 255, 0.7)))
					})
				}, func() {
					ui.Show(func() bool { return a.videoErr.Get() != "" }, func() {
						ui.Column().Style(
							s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(8),
						).Children(func() {
							ui.Text(func() string { return a.videoErr.Get() }).Style(s.FontSize(13), s.TextColor(s.RGBA(255, 255, 255, 0.75)))
							ui.Button(i18n.T("common.retry")).Style(s.Height(30), s.FontSize(12)).OnClick(func() {
								if m := a.videoMsg.Peek(); m != nil {
									a.closeVideo()
									a.openVideo(m)
								}
							})
						})
					}, func() {
						ui.Dynamic(func() {
							a.videoLoading.Get()
							if p := a.videoPlayer; p != nil {
								ui.Video(p).Fit(ui.Contain).Style(s.Width(s.Fill), s.Height(s.Fill))
							}
						})
					})
				})
			})
			a.videoControls()
		})
		ui.Box().Style(
			s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(0),
		).Children(func() {
			a.videoHeader()
		})
	})
}

func (a *App) videoHeader() {
	ui.Row().Style(
		s.Width(s.Fill), s.Height(54), s.PaddingX(14), s.Gap(10), s.Align(s.Center),
		s.Background(s.Transparent),
	).DragWindow().Children(func() {
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(1)).Children(func() {
			ui.Text(func() string {
				m := a.videoMsg.Peek()
				if m == nil {
					return ""
				}
				if peer := a.reg.Peer(m.Peer); peer != nil {
					peer.Sig.Get()
					return peer.DisplayName()
				}
				return i18n.T("chat.video")
			}).Style(s.FontSize(13), s.FontWeight(s.Semibold), s.TextColor(s.RGBA(255, 255, 255, 0.95)), s.SingleLine(true))
			ui.Text(func() string {
				m := a.videoMsg.Peek()
				if m == nil {
					return ""
				}
				return i18n.DateLabel(m.Date, time.Now()) + " · " + i18n.ClockLabel(m.Date)
			}).Style(s.FontSize(11), s.TextColor(s.RGBA(255, 255, 255, 0.6)))
		})
		if a.hooks.OpenWindow != nil {
			ui.Dynamic(func() {
				if a.videoPlayer == nil {
					return
				}
				ui.Box().Style(
					s.Width(34), s.Height(34), s.Radius(17), s.Align(s.Center), s.Justify(s.Center),
					s.Cursor(s.CursorPointer), s.Background(s.RGBA(255, 255, 255, 0.12)),
				).Label(i18n.T("video.pip")).Children(func() {
					ui.Text("PiP").Style(s.FontSize(10), s.FontWeight(s.Semibold), s.TextColor(s.RGBA(255, 255, 255, 0.95)))
				}).OnClick(func() {
					if p := a.videoPlayer; p != nil {
						p.TogglePictureInPicture()
					}
				})
			})
			ui.Box().Style(
				s.Width(34), s.Height(34), s.Radius(17), s.Align(s.Center), s.Justify(s.Center),
				s.Cursor(s.CursorPointer), s.Background(s.RGBA(255, 255, 255, 0.12)),
			).Label(i18n.T("viewer.fullscreen")).Children(func() {
				ui.Icon(iconMaximize).Style(s.Width(18), s.Height(18), s.TextColor(s.RGBA(255, 255, 255, 0.95)))
			}).OnClick(a.toggleVideoFullscreen)
		}
		ui.Box().Style(
			s.Width(34), s.Height(34), s.Radius(17), s.Align(s.Center), s.Justify(s.Center),
			s.Cursor(s.CursorPointer), s.Background(s.RGBA(255, 255, 255, 0.12)),
		).Children(func() {
			ui.Icon(iconClose).Style(s.Width(18), s.Height(18), s.TextColor(s.RGBA(255, 255, 255, 0.95)))
		}).OnClick(a.closeVideo)
	})
}

func (a *App) videoControls() {
	ui.Row().Style(
		s.Width(s.Fill), s.Height(54), s.PaddingX(14), s.Gap(10), s.Align(s.Center),
		s.Background(s.RGBA(0, 0, 0, 0.55)),
	).Children(func() {
		play := ui.Box().Style(
			s.Width(32), s.Height(32), s.Radius(16), s.Align(s.Center), s.Justify(s.Center),
			s.Cursor(s.CursorPointer), s.Background(s.RGBA(255, 255, 255, 0.14)),
		)
		play.Children(func() {
			ui.Dynamic(func() {
				icon := iconPlay
				if p := a.videoPlayer; p != nil && p.Playing() {
					icon = iconPause
				}
				ui.Icon(icon).Style(s.Width(17), s.Height(17), s.TextColor(s.RGBA(255, 255, 255, 0.95)))
			})
		})
		play.OnClick(a.toggleVideo)
		hi := 1.0
		if m := a.videoMsg.Peek(); m != nil && m.Media.Duration > 0 {
			hi = float64(m.Media.Duration)
		} else if d := a.videoDuration.Peek(); d > 0 {
			hi = d
		}
		ui.Slider(a.videoPos, 0, hi).Style(s.Grow(1), s.MinWidth(80))
		ui.Text(func() string {
			return fmt.Sprintf("%s / %s",
				model.DurationLabel(int(a.videoPos.Get())),
				model.DurationLabel(int(a.videoDuration.Get())))
		}).Style(s.FontSize(11), s.TextColor(s.RGBA(255, 255, 255, 0.65)))
		ui.Dynamic(func() {
			a.videoSpeed.Get()
			ui.MenuButton(audioSpeedLabel(a.videoSpeed.Get()), a.videoSpeedMenu).
				Label(i18n.T("video.speed")).
				Style(s.Height(24), s.PaddingX(4), s.FontSize(11), s.TextColor(s.RGBA(255, 255, 255, 0.8)))
		})
		ui.Dynamic(func() {
			ui.MenuButton(volumeLabel(a.volume.Get()), a.volumeMenu).
				Label(i18n.T("audio.volume")).
				Style(s.Height(24), s.PaddingX(4), s.FontSize(11), s.TextColor(s.RGBA(255, 255, 255, 0.8)))
		})
	})
}

func (a *App) setVideoSpeed(speed float64) {
	switch speed {
	case 0.5, 1, 1.5, 2:
	default:
		speed = 1
	}
	a.videoSpeed.Set(speed)
	if a.videoPlayer != nil {
		a.videoPlayer.SetRate(speed)
	}
	a.cfg.VideoSpeed = speed
	if a.hooks.SaveConfig != nil {
		_ = a.hooks.SaveConfig()
	}
}

func (a *App) videoSpeedMenu(m *ui.Menu) {
	styleMenu(m)
	for _, speed := range []float64{0.5, 1, 1.5, 2} {
		value := speed
		m.Item(audioSpeedLabel(value)).Radio(a.videoSpeed.Peek() == value).
			OnClick(func() { a.setVideoSpeed(value) })
	}
}
