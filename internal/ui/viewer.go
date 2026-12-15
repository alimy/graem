package appui

import (
	"fmt"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/i18n"
	"github.com/alimy/graem/internal/model"
)

const viewerHeaderHeight float32 = 54

var viewerZoomSteps = []float32{1, 1.5, 2, 3, 4}

func (a *App) openPhoto(m *model.Message) {
	if m == nil || m.Media.Kind != model.MediaPhoto || m.Media.Location.Kind == model.LocationNone {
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
	a.viewerPhotos = photos
	a.viewerOpen.Set(true)
	a.viewerShow(index)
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

func (a *App) resetViewerScroll() {
	if a.ctx == nil {
		return
	}
	a.ctx.After(10*time.Millisecond, func() {
		a.viewerScroll.ScrollTo(0, 0)
	})
}

func (a *App) centerViewerScroll() {
	a.centerViewerScrollTry(0)
}

func (a *App) centerViewerScrollTry(attempt int) {
	if a.ctx == nil {
		return
	}
	a.ctx.After(16*time.Millisecond, func() {
		maxX, maxY := a.viewerScroll.MaxX(), a.viewerScroll.MaxY()
		if maxX <= 0 && maxY <= 0 && attempt < 4 {
			a.centerViewerScrollTry(attempt + 1)
			return
		}
		a.viewerScroll.ScrollTo(maxX/2, maxY/2)
	})
}

func (a *App) viewerArea() (float32, float32) {
	if a.ctx == nil {
		return 800, 500
	}
	size := a.ctx.Size().Get()
	width := max(size.Width, 320)
	height := max(size.Height-viewerHeaderHeight, 240)
	return width, height
}

func (a *App) viewerBitmap(m *model.Message) *ui.Bitmap {
	if a.media == nil || m == nil || m.Media.Location.Kind == model.LocationNone {
		return nil
	}
	return a.media.Get(m.Media.Location, 1600).Get()
}

func (a *App) viewer() {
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
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Gap(0)).Children(func() {
			a.viewerHeader()
			ui.Box().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(func() {
				a.viewerCanvas()
			})
		})
	})
}

func (a *App) viewerHeader() {
	white := s.RGBA(255, 255, 255, 0.95)
	muted := s.RGBA(255, 255, 255, 0.62)
	ui.Row().Style(
		s.Width(s.Fill), s.Height(viewerHeaderHeight), s.PaddingX(14), s.Gap(8),
		s.Align(s.Center),
		s.Background(s.RGBA(0, 0, 0, 0.55)),
		s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.RGBA(255, 255, 255, 0.12)),
	).Children(func() {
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
				subtitle := model.DateLabel(m.Date, time.Now()) + " " + model.ClockLabel(m.Date)
				if total := a.viewerCount.Get(); total > 0 {
					subtitle += fmt.Sprintf("  ·  %d / %d", a.viewerIndex.Get()+1, total)
				}
				return subtitle
			}).Style(s.FontSize(12), s.TextColor(muted), s.SingleLine(true))
		})
		a.viewerNavButton(iconBack, i18n.T("viewer.previous"), a.viewerPrev)
		a.viewerNavButton(iconNext, i18n.T("viewer.next"), a.viewerNext)
		ui.Text(func() string {
			return fmt.Sprintf("%.0f%%", a.viewerZoom.Get()*100)
		}).Style(s.FontSize(12), s.TextColor(muted), s.Width(40), s.TextAlign(s.Center))
		a.viewerTextButton("−", i18n.T("viewer.zoomOut"), a.viewerZoomOut)
		a.viewerTextButton("+", i18n.T("viewer.zoomIn"), a.viewerZoomIn)
		a.viewerIconButton(iconDownload, i18n.T("viewer.download"), a.viewerSave)
		a.viewerIconButton(iconClose, i18n.T("viewer.close"), func() {
			a.viewerOpen.Set(false)
		})
	})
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
		).Children(func() {
			ui.Box().Style(
				s.Width(canvasW), s.Height(canvasH),
				s.Align(s.Center), s.Justify(s.Center),
			).Children(func() {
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
