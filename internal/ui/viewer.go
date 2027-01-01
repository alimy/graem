package appui

import (
	"fmt"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/config"
	"github.com/alimy/graem/internal/i18n"
	"github.com/alimy/graem/internal/model"
	"github.com/alimy/graem/internal/theme"
)

const viewerHeaderHeight float32 = 54

var viewerZoomSteps = []float32{1, 1.5, 2, 3, 4}

func (a *App) openPhoto(m *model.Message) {
	if m == nil || m.Media.Kind != model.MediaPhoto || m.Media.Location.Kind == model.LocationNone {
		return
	}
	if messageTTLExpired(m) {
		a.toast(i18n.T("chat.ttlExpired"))
		return
	}
	photos := make([]*model.Message, 0, 4)
	if h := a.reg.Histories[m.Peer]; h != nil {
		for _, candidate := range h.Messages {
			if candidate == nil || candidate.Media.Kind != model.MediaPhoto || candidate.Media.Location.Kind == model.LocationNone {
				continue
			}
			if m.GroupedID != 0 && candidate.GroupedID != m.GroupedID {
				continue
			}
			photos = append(photos, candidate)
		}
	}
	if len(photos) == 0 {
		photos = []*model.Message{m}
	}
	index := 0
	for i, candidate := range photos {
		if candidate == m || (candidate.ID == m.ID && candidate.Peer == m.Peer) {
			index = i
			break
		}
	}
	a.showPhotoViewer(photos, index)
}

func (a *App) showPhotoViewer(photos []*model.Message, index int) {
	a.closeVideo()
	a.viewerPhotos = photos
	a.viewerShow(index)
	a.viewerOpen.Set(true)
	if a.hooks.OpenWindow != nil {
		if a.photoWin == nil {
			a.photoWin = a.hooks.OpenWindow(WindowSpec{
				Title:    config.AppDisplay + " · " + i18n.T("viewer.photo"),
				Width:    960,
				Height:   720,
				OnClosed: a.photoWindowClosed,
			}, a.photoWindowView)
		} else {
			a.photoWin.Focus()
		}
	}
}

func (a *App) closePhotoViewer() {
	a.viewerGen++
	a.viewerOpen.Set(false)
	win := a.photoWin
	a.photoWin = nil
	a.viewerCtx = nil
	if win != nil {
		win.Close()
	}
}

func (a *App) photoWindowClosed() {
	a.photoWin = nil
	a.viewerOpen.Set(false)
	a.viewerCtx = nil
}

func (a *App) viewerShow(index int) {
	if len(a.viewerPhotos) == 0 {
		return
	}
	if index < 0 {
		index = 0
	}
	if index >= len(a.viewerPhotos) {
		index = len(a.viewerPhotos) - 1
	}
	a.viewerIndex.Set(index)
	a.viewerCount.Set(len(a.viewerPhotos))
	a.viewerMsg.Set(a.viewerPhotos[index])
	a.viewerZoom.Set(1)
	a.resetViewerScroll()
	m := a.viewerPhotos[index]
	a.viewerGen++
	gen := a.viewerGen
	a.scheduleTTLStop(m, func() bool {
		return gen == a.viewerGen && a.viewerOpen.Peek() && a.viewerMsg.Peek() == m
	}, a.closePhotoViewer)
	a.scheduleStoryAdvance(m, gen)
}

func (a *App) viewerPrev() {
	a.viewerShow(a.viewerIndex.Peek() - 1)
}

func (a *App) viewerNext() {
	a.viewerShow(a.viewerIndex.Peek() + 1)
}

func (a *App) viewerZoomIn() {
	current := a.viewerZoom.Peek()
	for _, step := range viewerZoomSteps {
		if step > current+0.01 {
			a.viewerZoom.Set(step)
			a.centerViewerScroll()
			return
		}
	}
}

func (a *App) viewerZoomOut() {
	current := a.viewerZoom.Peek()
	for i := len(viewerZoomSteps) - 1; i >= 0; i-- {
		if viewerZoomSteps[i] < current-0.01 {
			a.viewerZoom.Set(viewerZoomSteps[i])
			a.centerViewerScroll()
			return
		}
	}
}

func (a *App) viewerResetZoom() {
	a.viewerZoom.Set(1)
	a.resetViewerScroll()
}

func (a *App) viewerToggleZoom() {
	if a.viewerZoom.Peek() > 1.01 {
		a.viewerResetZoom()
		return
	}
	a.viewerZoom.Set(2)
	a.centerViewerScroll()
}

func (a *App) viewerWheelZoom(dy float32) {
	if dy < 0 {
		a.viewerZoomIn()
		return
	}
	if dy > 0 {
		a.viewerZoomOut()
	}
}

func (a *App) resetViewerScroll() {
	ctx := a.viewerContext()
	if ctx == nil {
		return
	}
	ctx.After(10*time.Millisecond, func() {
		a.viewerScroll.ScrollTo(0, 0)
	})
}

func (a *App) viewerContext() *ui.Context {
	if a.viewerCtx != nil {
		return a.viewerCtx
	}
	return a.ctx
}

func (a *App) centerViewerScroll() {
	a.centerViewerScrollTry(0)
}

func (a *App) centerViewerScrollTry(attempt int) {
	ctx := a.viewerContext()
	if ctx == nil {
		return
	}
	ctx.After(16*time.Millisecond, func() {
		maxX, maxY := a.viewerScroll.MaxX(), a.viewerScroll.MaxY()
		if maxX <= 0 && maxY <= 0 && attempt < 4 {
			a.centerViewerScrollTry(attempt + 1)
			return
		}
		a.viewerScroll.ScrollTo(maxX/2, maxY/2)
	})
}

func (a *App) viewerArea() (float32, float32) {
	ctx := a.viewerContext()
	if ctx == nil {
		return 800, 500
	}
	size := ctx.Size().Get()
	width := max(size.Width, 320)
	height := max(size.Height, 240)
	return width, height
}

func (a *App) viewerBitmap(m *model.Message) *ui.Bitmap {
	if a.media == nil || m == nil || m.Media.Location.Kind == model.LocationNone {
		return nil
	}
	return a.media.Get(m.Media.Location, 1600).Get()
}

func (a *App) openLivePhoto(m *model.Message) {
	if m == nil || !m.Media.HasLiveVideo || m.Media.LiveVideo.Kind == model.LocationNone {
		return
	}
	copyMsg := *m
	copyMsg.Media = model.Media{
		Kind:         model.MediaVideo,
		Location:     m.Media.LiveVideo,
		Size:         m.Media.LiveSize,
		Width:        m.Media.Width,
		Height:       m.Media.Height,
		Duration:     m.Media.LiveDuration,
		Spoiler:      m.Media.Spoiler,
		HasLiveVideo: true,
	}
	a.openVideo(&copyMsg)
}

func (a *App) viewer() {
	if a.hooks.OpenWindow != nil {
		return
	}
	ui.DialogBase(a.viewerOpen, func(backdrop, panel ui.Element) {
		backdrop.Style(s.Background(s.RGBA(0, 0, 0, 0.92)))
		panel.Style(
			s.Width(s.Fill), s.Height(s.Fill),
			s.Background(s.RGBA(0, 0, 0, 0.96)),
			s.Padding(0), s.Gap(0),
		)
		panel.OverlayShortcut(0, ui.KeyLeft, a.viewerPrev)
		panel.OverlayShortcut(0, ui.KeyRight, a.viewerNext)
		panel.OverlayShortcut(0, ui.KeyEqual, a.viewerZoomIn)
		panel.OverlayShortcut(ui.Shift, ui.KeyEqual, a.viewerZoomIn)
		panel.OverlayShortcut(0, ui.KeyMinus, a.viewerZoomOut)
		panel.OverlayShortcut(0, ui.Key0, a.viewerResetZoom)
		panel.OverlayShortcut(ui.Ctrl, ui.KeyS, a.viewerSave)
		panel.OverlayShortcut(0, ui.KeyF11, a.togglePhotoFullscreen)
		a.viewerContent()
	})
}

func (a *App) photoWindowView() {
	c := ui.Current()
	a.viewerCtx = c
	theme.ApplyAccent(c, a.cfg.Theme, a.cloudAccent())
	a.applyMotion(c)
	c.SetZoom(float32(a.cfg.UIScale))
	ui.Shortcut(0, ui.KeyEscape, a.closePhotoViewer)
	ui.Shortcut(0, ui.KeyLeft, a.viewerPrev)
	ui.Shortcut(0, ui.KeyRight, a.viewerNext)
	ui.Shortcut(0, ui.KeyEqual, a.viewerZoomIn)
	ui.Shortcut(ui.Shift, ui.KeyEqual, a.viewerZoomIn)
	ui.Shortcut(0, ui.KeyMinus, a.viewerZoomOut)
	ui.Shortcut(0, ui.Key0, a.viewerResetZoom)
	ui.Shortcut(ui.Ctrl, ui.KeyS, a.viewerSave)
	ui.Shortcut(0, ui.KeyF11, a.togglePhotoFullscreen)
	a.viewerContent()
}

func (a *App) viewerContent() {
	ui.ZStack().Style(
		s.Width(s.Fill), s.Height(s.Fill),
		s.Background(s.RGBA(0, 0, 0, 0.96)),
	).Children(func() {
		ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			a.viewerCanvas()
		})
		ui.Box().Style(
			s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(0),
		).Children(func() {
			a.viewerHeader()
		})
		ui.Box().Style(
			s.Position(s.Absolute), s.Left(0), s.Right(0), s.Bottom(74),
		).PassThrough(true).Children(func() {
			a.viewerStoryAreas()
		})
		ui.Box().Style(
			s.Position(s.Absolute), s.Top(0), s.Bottom(0), s.Left(14), s.Width(52),
			s.Align(s.Center), s.Justify(s.Center),
		).Children(func() {
			a.viewerSideNav(true)
		})
		ui.Box().Style(
			s.Position(s.Absolute), s.Top(0), s.Bottom(0), s.Right(14), s.Width(52),
			s.Align(s.Center), s.Justify(s.Center),
		).Children(func() {
			a.viewerSideNav(false)
		})
		a.viewerBottomBar()
	})
}

func (a *App) viewerSideNav(previous bool) {
	ui.Dynamic(func() {
		count := a.viewerCount.Get()
		index := a.viewerIndex.Get()
		visible := count > 1 && ((previous && index > 0) || (!previous && index < count-1))
		if !visible {
			return
		}
		icon := iconNext
		label := i18n.T("viewer.next")
		onClick := a.viewerNext
		if previous {
			icon = iconBack
			label = i18n.T("viewer.previous")
			onClick = a.viewerPrev
		}
		ui.Box().Style(
			s.Width(46), s.Height(46), s.Radius(23),
			s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer),
			s.Background(s.RGBA(0, 0, 0, 0.45)),
			s.Hover(s.Background(s.RGBA(255, 255, 255, 0.18))),
			s.BorderWidth(1), s.BorderColor(s.RGBA(255, 255, 255, 0.14)),
		).Label(label).Tooltip(label).Focusable().Role(ui.RoleButton).Children(func() {
			ui.Icon(icon).Style(s.Width(22), s.Height(22), s.TextColor(s.RGBA(255, 255, 255, 0.95)))
		}).OnClick(onClick)
	})
}

func (a *App) viewerBottomBar() {
	muted := s.RGBA(255, 255, 255, 0.65)
	ui.Row().Style(
		s.Position(s.Absolute), s.Left(0), s.Right(0), s.Bottom(10), s.Height(56),
		s.Justify(s.Center), s.Align(s.Center),
	).Children(func() {
		ui.Row().Style(
			s.Padding(5, 12), s.Radius(24), s.Gap(4), s.Align(s.Center),
			s.Background(s.RGBA(0, 0, 0, 0.55)),
			s.BorderWidth(1), s.BorderColor(s.RGBA(255, 255, 255, 0.14)),
		).Children(func() {
			ui.Dynamic(func() {
				a.viewerZoom.Get()
				ui.Text(fmt.Sprintf("%.0f%%", a.viewerZoom.Get()*100)).Style(
					s.FontSize(12), s.TextColor(muted), s.Width(40), s.TextAlign(s.Center),
				)
			})
			a.viewerTextButton("−", i18n.T("viewer.zoomOut"), a.viewerZoomOut)
			a.viewerTextButton("+", i18n.T("viewer.zoomIn"), a.viewerZoomIn)
			a.viewerTextButton("1:1", i18n.T("viewer.resetZoom"), a.viewerResetZoom)
			ui.Dynamic(func() {
				m := a.viewerMsg.Get()
				if m == nil || m.Media.Kind != model.MediaPhoto || !m.Media.HasLiveVideo {
					return
				}
				a.viewerIconButton(iconPlay, i18n.T("viewer.playLive"), func() { a.openLivePhoto(m) })
			})
			ui.Box().Style(s.Width(1), s.Height(20), s.Background(s.RGBA(255, 255, 255, 0.16)))
			ui.Dynamic(func() {
				m := a.viewerMsg.Get()
				if m == nil || m.StoryID <= 0 {
					return
				}
				a.viewerMenuButton(iconEmoji, i18n.T("story.react"), func(menu *ui.Menu) {
					styleMenu(menu)
					for _, emoji := range a.reactionEmojiChoices() {
						emoji := emoji
						menu.Item(emoji).OnClick(func() { a.reactToStory(m, emoji) })
					}
				})
				a.viewerMenuButton(iconMore, i18n.T("common.more"), func(menu *ui.Menu) {
					styleMenu(menu)
					a.menuItem(menu, i18n.T("story.copyLink"), iconLink).OnClick(func() { a.copyStoryLink(m) })
					if self := a.reg.Self; self == nil || m.Peer != self.Key {
						a.menuItem(menu, i18n.T("story.hideStories"), iconEye).OnClick(func() { a.hidePeerStories(m) })
						a.menuItem(menu, i18n.T("story.report"), iconInfo).OnClick(func() { a.reportStory(m) })
					}
				})
				if self := a.reg.Self; self != nil && m.Peer == self.Key {
					a.viewerIconButton(iconDelete, i18n.T("story.delete"), func() {
						a.confirmAction(i18n.T("story.delete"), i18n.T("story.deleteConfirm"), i18n.T("story.delete"), func() {
							a.deleteStoryNow(m)
							a.closePhotoViewer()
						})
					})
				}
			})
			if a.hooks.OpenWindow != nil {
				a.viewerIconButton(iconMaximize, i18n.T("viewer.fullscreen"), a.togglePhotoFullscreen)
			}
			a.viewerIconButton(iconDownload, i18n.T("viewer.download"), a.viewerSave)
			a.viewerIconButton(iconClose, i18n.T("viewer.close"), a.closePhotoViewer)
		})
	})
}

func (a *App) viewerStoryAreas() {
	ui.Show(func() bool {
		m := a.viewerMsg.Get()
		return m != nil && (len(m.StoryAreas) > 0 || (m.StoryID > 0 && m.Text != ""))
	}, func() {
		ui.Dynamic(func() {
			m := a.viewerMsg.Get()
			if m == nil {
				return
			}
			ui.Column().Style(
				s.Width(s.Fill), s.Padding(12, 20, 26, 20), s.Gap(10), s.Align(s.Center),
			).Children(func() {
				if m.StoryID > 0 && m.Text != "" {
					ui.Box().Style(
						s.MaxWidth(560), s.Padding(10, 14), s.Radius(14),
						s.Background(s.RGBA(0, 0, 0, 0.55)),
						ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 120 * time.Millisecond}, Colors: true}),
					).Children(func() {
						a.messageText(m, s.RGBA(255, 255, 255, 0.95), s.RGBA(221, 251, 76, 0.95))
					})
				}
				if len(m.StoryAreas) > 0 {
					ui.Row().Style(s.Width(s.Fill), s.Justify(s.Center), s.Align(s.Center), s.Gap(8)).Children(func() {
						for _, area := range m.StoryAreas {
							area := area
							bg := s.RGBA(0, 0, 0, 0.55)
							hover := s.RGBA(0, 0, 0, 0.72)
							ui.Box().Style(
								s.Padding(8, 14), s.Radius(16), s.Background(bg), s.Hover(s.Background(hover)),
								s.BorderWidth(1), s.BorderColor(s.RGBA(255, 255, 255, 0.22)),
								s.Cursor(s.CursorPointer),
							).Focusable().Role(ui.RoleButton).Label(storyAreaSummary(area)).Children(func() {
								ui.Text(storyAreaSummary(area)).Style(
									s.FontSize(12), s.FontWeight(s.Semibold), s.TextColor(s.RGBA(255, 255, 255, 0.95)),
									s.SingleLine(true),
								)
							}).OnClick(func() { a.activateStoryArea(m, area) })
						}
					})
				}
			})
		})
	})
}

func (a *App) viewerHeader() {
	white := s.RGBA(255, 255, 255, 0.95)
	muted := s.RGBA(255, 255, 255, 0.62)
	ui.Row().Style(
		s.Width(s.Fill), s.Height(viewerHeaderHeight), s.PaddingX(18), s.Gap(8),
		s.Align(s.Center),
		s.Background(s.Transparent),
	).DragWindow().Children(func() {
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(1)).Children(func() {
			ui.Text(func() string {
				m := a.viewerMsg.Get()
				if m == nil {
					return ""
				}
				if name := a.peerName(m.Peer); name != "" {
					return name
				}
				return i18n.T("viewer.photo")
			}).Style(s.FontSize(14), s.FontWeight(s.Semibold), s.TextColor(white), s.SingleLine(true))
			ui.Text(func() string {
				m := a.viewerMsg.Get()
				if m == nil {
					return ""
				}
				subtitle := i18n.DateLabel(m.Date, time.Now()) + " " + i18n.ClockLabel(m.Date)
				if total := a.viewerCount.Get(); total > 0 {
					subtitle += fmt.Sprintf("  ·  %d / %d", a.viewerIndex.Get()+1, total)
				}
				return subtitle
			}).Style(s.FontSize(12), s.TextColor(muted), s.SingleLine(true))
		})
	})
}

func (a *App) copyStoryLink(m *model.Message) {
	peer := a.reg.Peer(m.Peer)
	if peer == nil || m.StoryID <= 0 || a.service == nil {
		return
	}
	go func() {
		link, err := a.service.ExportStoryLink(peer, m.StoryID)
		a.postUI(func() {
			if err != nil || link == "" {
				a.toast(i18n.T("story.linkFailed"))
				return
			}
			if a.ctx != nil {
				a.ctx.WriteClipboard(link)
			}
			a.toast(i18n.T("story.linkCopied"))
		})
	}()
}

func (a *App) hidePeerStories(m *model.Message) {
	peer := a.reg.Peer(m.Peer)
	if peer == nil || a.service == nil {
		return
	}
	go func() {
		err := a.service.SetPeerStoriesHidden(peer, true)
		a.postUI(func() {
			if err != nil {
				a.toast(i18n.T("story.hideFailed"))
				return
			}
			a.toast(i18n.T("story.hidden"))
		})
	}()
}

func (a *App) reportStory(m *model.Message) {
	peer := a.reg.Peer(m.Peer)
	if peer == nil || m.StoryID <= 0 || a.service == nil {
		return
	}
	a.confirmAction(i18n.T("story.report"), i18n.T("story.reportConfirm"), i18n.T("story.report"), func() {
		go func() {
			err := a.service.ReportStory(peer, m.StoryID, "")
			a.postUI(func() {
				if err != nil {
					a.toast(i18n.T("story.reportFailed"))
					return
				}
				a.toast(i18n.T("story.reported"))
			})
		}()
	})
}

func (a *App) reactToStory(m *model.Message, emoji string) {
	if m == nil || m.StoryID <= 0 || emoji == "" || a.service == nil {
		return
	}
	a.recordRecentReaction(emoji)
	peer := a.reg.Peer(m.Peer)
	if peer == nil {
		return
	}
	go func() {
		err := a.service.SendStoryReaction(peer, m.StoryID, emoji)
		a.postUI(func() {
			if err != nil {
				a.toast(i18n.T("story.reactFailed"))
				return
			}
			a.toast(i18n.T("story.reacted"))
		})
	}()
}

func (a *App) viewerSave() {
	if m := a.viewerMsg.Peek(); m != nil {
		a.downloadMedia(m)
	}
}

func (a *App) viewerCanvas() {
	ui.Dynamic(func() {
		msg := a.viewerMsg.Get()
		if msg == nil {
			return
		}
		bitmap := a.viewerBitmap(msg)
		if bitmap == nil {
			ui.Column().Style(
				s.Width(s.Fill), s.Height(s.Fill),
				s.Align(s.Center), s.Justify(s.Center), s.Gap(8),
			).Children(func() {
				ui.Spinner()
				ui.Text(i18n.T("viewer.photo")).Style(s.FontSize(12), s.TextColor(s.RGBA(255, 255, 255, 0.62)))
			})
			return
		}
		naturalW, naturalH := bitmap.Size()
		if naturalW <= 0 || naturalH <= 0 {
			return
		}
		areaW, areaH := a.viewerArea()
		availW := max(areaW-48, 120)
		availH := max(areaH-48, 120)
		scale := min(availW/float32(naturalW), availH/float32(naturalH))
		if scale > 1 {
			scale = 1
		}
		zoom := a.viewerZoom.Get()
		width := float32(naturalW) * scale * zoom
		height := float32(naturalH) * scale * zoom
		canvasW := max(width+48, areaW)
		canvasH := max(height+48, areaH)
		ui.Box().TrackScroll(a.viewerScroll).Style(
			s.Width(s.Fill), s.Height(s.Fill),
			s.Overflow(s.ScrollBoth), s.Background(s.Transparent),
		).OnScroll(func(ev ui.ScrollEvent) bool {
			if ev.Mods&(ui.Cmd|ui.Ctrl) != 0 {
				a.viewerWheelZoom(ev.DY)
				return true
			}
			return false
		}).Children(func() {
			ui.Box().Style(
				s.Width(canvasW), s.Height(canvasH),
				s.Align(s.Center), s.Justify(s.Center),
			).OnPointer(func(ev ui.PointerEvent) {
				if ev.Kind == ui.PointerPress && ev.Button == 0 && ev.Clicks == 2 {
					a.viewerToggleZoom()
				}
			}).Children(func() {
				ui.Image(bitmap).Fit(ui.Contain).
					Style(s.Width(width), s.Height(height)).
					Label(i18n.T("viewer.photo"))
			})
		})
	})
}

func (a *App) viewerNavButton(icon *ui.SVG, label string, onClick func()) {
	a.viewerButton(label, func() {
		ui.Icon(icon).Style(s.Width(20), s.Height(20), s.TextColor(s.RGBA(255, 255, 255, 0.92)))
	}, onClick)
}

func (a *App) viewerTextButton(text, label string, onClick func()) {
	a.viewerButton(label, func() {
		ui.Text(text).Style(s.FontSize(20), s.FontWeight(s.Medium), s.TextColor(s.RGBA(255, 255, 255, 0.92)))
	}, onClick)
}

func (a *App) viewerMenuButton(icon *ui.SVG, label string, build func(*ui.Menu)) {
	el := ui.Box().Label(label).Tooltip(label).Style(
		s.Width(34), s.Height(34), s.Radius(17),
		s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer),
		s.Background(s.Transparent),
		s.Hover(s.Background(s.RGBA(255, 255, 255, 0.12))),
	).Focusable().Role(ui.RoleMenuButton)
	el.Children(func() {
		ui.Icon(icon).Style(s.Width(19), s.Height(19), s.TextColor(s.RGBA(255, 255, 255, 0.92)))
	})
	el.Menu(build)
}

func (a *App) viewerIconButton(icon *ui.SVG, label string, onClick func()) {
	a.viewerButton(label, func() {
		ui.Icon(icon).Style(s.Width(19), s.Height(19), s.TextColor(s.RGBA(255, 255, 255, 0.92)))
	}, onClick)
}

func (a *App) viewerButton(label string, content func(), onClick func()) {
	ui.Box().Label(label).Style(
		s.Width(34), s.Height(34), s.Radius(17),
		s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer),
		s.Background(s.Transparent),
		s.Hover(s.Background(s.RGBA(255, 255, 255, 0.12))),
	).Children(content).OnClick(onClick)
}

type fullScreenWindow interface {
	ToggleFullScreen()
}

func (a *App) togglePhotoFullscreen() {
	if w, ok := a.photoWin.(fullScreenWindow); ok && w != nil {
		w.ToggleFullScreen()
	}
}

func (a *App) toggleVideoFullscreen() {
	if w, ok := a.videoWin.(fullScreenWindow); ok && w != nil {
		w.ToggleFullScreen()
	}
}

func (a *App) scheduleStoryAdvance(m *model.Message, gen int) {
	if m == nil || m.StoryID <= 0 || a.viewerIndex.Peek()+1 >= len(a.viewerPhotos) {
		return
	}
	ctx := a.viewerContext()
	if ctx == nil {
		return
	}
	ctx.After(5*time.Second, func() {
		if gen != a.viewerGen || !a.viewerOpen.Peek() || a.viewerMsg.Peek() != m {
			return
		}
		if a.viewerIndex.Peek()+1 < a.viewerCount.Peek() {
			a.viewerNext()
		}
	})
}
