package appui

import (
	"time"

	"github.com/alimy/graem/internal/config"
	"github.com/alimy/graem/internal/i18n"
	"github.com/alimy/graem/internal/model"
	"github.com/alimy/graem/internal/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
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
	photos := []*model.Message{m}
	if m.GroupedID != 0 {
		if h := a.reg.Histories[m.Peer]; h != nil {
			photos = photos[:0]
			for _, candidate := range h.Messages {
				if candidate == nil || candidate.Media.Kind != model.MediaPhoto || candidate.Media.Location.Kind == model.LocationNone {
					continue
				}
				if candidate.GroupedID != m.GroupedID {
					continue
				}
				photos = append(photos, candidate)
			}
			if len(photos) == 0 {
				photos = []*model.Message{m}
			}
		}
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
