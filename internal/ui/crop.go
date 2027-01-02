package appui

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"math"
	"os"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	xdraw "golang.org/x/image/draw"

	"github.com/alimy/graem/internal/i18n"
	"github.com/alimy/graem/internal/model"
)

const (
	cropViewport = 320.0
	cropOutput   = 512
	cropMaxZoom  = 3.0
)

func (a *App) openCropEditor(path string, peer model.PeerKey, profile bool) {
	a.startCropEditor(path, peer, profile, false)
}

func (a *App) openStoryCropEditor(path string) {
	a.startCropEditor(path, "", false, true)
}

func (a *App) openFreeCropEditor(path string, done func(string)) {
	a.startCropEditorWith(path, "", false, false, true, done)
}

func (a *App) startCropEditor(path string, peer model.PeerKey, profile, story bool) {
	a.startCropEditorWith(path, peer, profile, story, false, nil)
}

func (a *App) startCropEditorWith(path string, peer model.PeerKey, profile, story, free bool, done func(string)) {
	if path == "" {
		return
	}
	a.cropGen++
	gen := a.cropGen
	a.cropPeer = peer
	a.cropProfile = profile
	a.cropStory = story
	a.cropFree = free
	a.cropDone = done
	a.cropInSettings.Set(profile && a.hooks.OpenWindow != nil)
	a.cropImage = nil
	a.cropBitmap.Set(nil)
	a.cropZoom.Set(1)
	a.cropPan.Set(ui.Point{})
	a.cropFilter.Set(0)
	a.cropBrightness.Set(0)
	a.cropContrast.Set(100)
	a.cropDebounce++
	a.cropRev++
	a.cropErr.Set("")
	a.cropBusy.Set(false)
	a.cropLoading.Set(true)
	a.cropOpen.Set(true)
	go func() {
		data, err := os.ReadFile(path)
		var img image.Image
		if err == nil {
			if cfg, _, cfgErr := image.DecodeConfig(bytes.NewReader(data)); cfgErr == nil &&
				(cfg.Width <= 0 || cfg.Height <= 0 || int64(cfg.Width)*int64(cfg.Height) > 80_000_000) {
				err = errors.New(i18n.T("crop.failed"))
			}
		}
		if err == nil {
			img, _, err = image.Decode(bytes.NewReader(data))
		}
		a.postUI(func() {
			if gen != a.cropGen || !a.cropOpen.Peek() {
				return
			}
			a.cropLoading.Set(false)
			if err != nil || img == nil {
				a.cropErr.Set(i18n.T("crop.failed"))
				return
			}
			a.cropImage = img
			a.cropBitmap.Set(ui.NewBitmap(img))
		})
	}()
}

func (a *App) closeCropEditor() {
	a.cropOpen.Set(false)
	a.cropLoading.Set(false)
	a.cropBusy.Set(false)
	a.cropErr.Set("")
	a.cropImage = nil
	a.cropBitmap.Set(nil)
	a.cropFree = false
	a.cropDone = nil
	a.cropRev++
	a.cropGen++
}

func (a *App) applyCrop() {
	img := a.cropImage
	if img == nil || a.cropBusy.Peek() {
		return
	}
	bounds := img.Bounds()
	viewW, viewH := a.cropViewDims()
	rect := cropSourceRectFor(bounds.Dx(), bounds.Dy(), viewW, viewH, a.cropZoom.Peek(), a.cropPan.Peek())
	if rect.Empty() {
		return
	}
	rect = rect.Add(bounds.Min)
	peer := a.cropPeer
	profile := a.cropProfile
	story := a.cropStory
	free := a.cropFree
	done := a.cropDone
	adjust := a.cropAdjust()
	outW, outH := cropOutput, cropOutput
	if story {
		outW, outH = 540, 960
	} else if free {
		outW, outH = rect.Dx(), rect.Dy()
		if max(outW, outH) > 1600 {
			scale := 1600.0 / float64(max(outW, outH))
			outW = max(int(math.Round(float64(outW)*scale)), 1)
			outH = max(int(math.Round(float64(outH)*scale)), 1)
		}
	}
	a.cropBusy.Set(true)
	a.cropErr.Set("")
	go func() {
		dst := image.NewRGBA(image.Rect(0, 0, outW, outH))
		draw.Draw(dst, dst.Bounds(), &image.Uniform{C: color.White}, image.Point{}, draw.Src)
		xdraw.CatmullRom.Scale(dst, dst.Bounds(), img, rect, draw.Over, nil)
		applyCropAdjustments(dst, adjust)
		prefix := "graem-avatar-*.jpg"
		if story {
			prefix = "graem-story-*.jpg"
		}
		file, err := os.CreateTemp("", prefix)
		if err == nil {
			err = jpeg.Encode(file, dst, &jpeg.Options{Quality: 90})
			if closeErr := file.Close(); err == nil {
				err = closeErr
			}
		}
		path := ""
		if file != nil {
			path = file.Name()
		}
		a.postUI(func() {
			a.cropBusy.Set(false)
			if err != nil || path == "" {
				a.cropErr.Set(i18n.T("crop.failed"))
				return
			}
			a.closeCropEditor()
			if free && done != nil {
				done(path)
				return
			}
			if story {
				a.storyPostPath.Set(path)
				a.loadStoryPostPreview(path)
				if a.cfg != nil {
					a.cfg.StoryDraftPath = path
					if a.hooks.SaveConfig != nil {
						_ = a.hooks.SaveConfig()
					}
				}
				return
			}
			if profile {
				a.uploadProfilePhoto(path)
				return
			}
			a.uploadGroupPhotoFor(peer, path)
		})
	}()
}

func (a *App) rotateCropImage(clockwise bool) {
	if a.cropImage == nil || a.cropLoading.Peek() || a.cropBusy.Peek() {
		return
	}
	a.previewCrop(func(img image.Image) image.Image {
		return rotateCropImage(img, clockwise)
	})
}

func (a *App) flipCropImage() {
	if a.cropImage == nil || a.cropLoading.Peek() || a.cropBusy.Peek() {
		return
	}
	a.previewCrop(flipCropImage)
}

func (a *App) setCropFilter(mode int) {
	if a.cropImage == nil || a.cropFilter.Peek() == mode || a.cropLoading.Peek() || a.cropBusy.Peek() {
		return
	}
	a.cropFilter.Set(mode)
	a.previewCrop(nil)
}

func (a *App) previewCrop(mutate func(image.Image) image.Image) {
	img := a.cropImage
	if img == nil {
		return
	}
	adjust := a.cropAdjust()
	a.cropRev++
	rev := a.cropRev
	a.cropLoading.Set(true)
	go func() {
		next := img
		if mutate != nil {
			next = mutate(next)
		}
		out := next
		if adjust != (cropAdjustment{}) {
			out = adjustCropImage(next, adjust)
		}
		bitmap := ui.NewBitmap(out)
		a.postUI(func() {
			if rev != a.cropRev || !a.cropOpen.Peek() {
				return
			}
			if mutate != nil {
				a.cropImage = next
				a.cropZoom.Set(1)
				a.cropPan.Set(ui.Point{})
			}
			a.cropBitmap.Set(bitmap)
			a.cropLoading.Set(false)
		})
	}()
}

func (a *App) cropAdjust() cropAdjustment {
	return cropAdjustment{
		Mode:       a.cropFilter.Peek(),
		Brightness: a.cropBrightness.Peek(),
		Contrast:   a.cropContrast.Peek(),
	}
}

func (a *App) scheduleCropPreview() {
	if a.cropImage == nil || a.cropLoading.Peek() || a.cropBusy.Peek() {
		return
	}
	a.cropDebounce++
	seq := a.cropDebounce
	if a.ctx == nil {
		a.previewCrop(nil)
		return
	}
	a.ctx.After(120*time.Millisecond, func() {
		if seq != a.cropDebounce || !a.cropOpen.Peek() || a.cropLoading.Peek() || a.cropBusy.Peek() {
			return
		}
		a.previewCrop(nil)
	})
}

func rotateCropImage(img image.Image, clockwise bool) image.Image {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	dst := image.NewRGBA(image.Rect(0, 0, h, w))
	for y := 0; y < w; y++ {
		for x := 0; x < h; x++ {
			if clockwise {
				dst.Set(x, y, img.At(b.Min.X+y, b.Min.Y+h-1-x))
			} else {
				dst.Set(x, y, img.At(b.Min.X+w-1-y, b.Min.Y+x))
			}
		}
	}
	return dst
}

func flipCropImage(img image.Image) image.Image {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			dst.Set(x, y, img.At(b.Min.X+w-1-x, b.Min.Y+y))
		}
	}
	return dst
}

type cropAdjustment struct {
	Mode       int
	Brightness float64
	Contrast   float64
}

func filterCropImage(img image.Image, mode int) image.Image {
	return adjustCropImage(img, cropAdjustment{Mode: mode, Contrast: 100})
}

func adjustCropImage(img image.Image, adjust cropAdjustment) image.Image {
	if adjust == (cropAdjustment{}) {
		return img
	}
	b := img.Bounds()
	dst := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	draw.Draw(dst, dst.Bounds(), img, b.Min, draw.Src)
	applyCropAdjustments(dst, adjust)
	return dst
}

func applyCropAdjustments(img *image.RGBA, adjust cropAdjustment) {
	if img == nil {
		return
	}
	if adjust.Brightness == 0 && adjust.Contrast == 100 && adjust.Mode == 0 {
		return
	}
	contrast := adjust.Contrast / 100
	if contrast <= 0 {
		contrast = 1
	}
	brightness := adjust.Brightness * 2.55
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			r, g, bl, a := img.RGBAAt(x, y).RGBA()
			r8, g8, b8 := float64(r>>8), float64(g>>8), float64(bl>>8)
			var nr, ng, nb float64
			switch adjust.Mode {
			case 1:
				v := 0.299*r8 + 0.587*g8 + 0.114*b8
				nr, ng, nb = v, v, v
			case 2:
				nr = 0.393*r8 + 0.769*g8 + 0.189*b8
				ng = 0.349*r8 + 0.686*g8 + 0.168*b8
				nb = 0.272*r8 + 0.534*g8 + 0.131*b8
			default:
				nr, ng, nb = r8, g8, b8
			}
			if contrast != 1 {
				nr = (nr-128)*contrast + 128
				ng = (ng-128)*contrast + 128
				nb = (nb-128)*contrast + 128
			}
			if brightness != 0 {
				nr += brightness
				ng += brightness
				nb += brightness
			}
			img.SetRGBA(x, y, color.RGBA{
				R: clampCropChannel(nr),
				G: clampCropChannel(ng),
				B: clampCropChannel(nb),
				A: uint8(a >> 8),
			})
		}
	}
}

func applyCropFilter(img *image.RGBA, mode int) {
	applyCropAdjustments(img, cropAdjustment{Mode: mode, Contrast: 100})
}

func clampCropChannel(v float64) uint8 {
	if v < 0 {
		return 0
	}
	if v > 255 {
		return 255
	}
	return uint8(math.Round(v))
}

func (a *App) cropViewDims() (float32, float32) {
	if a.cropStory {
		return 216, 384
	}
	if a.cropFree {
		if img := a.cropImage; img != nil {
			bounds := img.Bounds()
			w, h := bounds.Dx(), bounds.Dy()
			if w > 0 && h > 0 {
				const maxSide = 300.0
				if w >= h {
					return maxSide, maxSide * float32(h) / float32(w)
				}
				return maxSide * float32(w) / float32(h), maxSide
			}
		}
		return 300, 225
	}
	return cropViewport, cropViewport
}

func cropSourceRect(width, height int, viewport, zoom float64, pan ui.Point) image.Rectangle {
	return cropSourceRectFor(width, height, float32(viewport), float32(viewport), zoom, pan)
}

func cropSourceRectFor(width, height int, viewW, viewH float32, zoom float64, pan ui.Point) image.Rectangle {
	if width <= 0 || height <= 0 || viewW <= 0 || viewH <= 0 {
		return image.Rectangle{}
	}
	zoom = math.Max(1, math.Min(zoom, cropMaxZoom))
	vw, vh := float64(viewW), float64(viewH)
	cover := math.Max(vw/float64(width), vh/float64(height))
	scale := cover * zoom
	srcW := vw / scale
	srcH := vh / scale
	maxX := math.Max((float64(width)*scale-vw)/2, 0)
	maxY := math.Max((float64(height)*scale-vh)/2, 0)
	panX := math.Max(-maxX, math.Min(float64(pan.X), maxX))
	panY := math.Max(-maxY, math.Min(float64(pan.Y), maxY))
	x := (float64(width)-srcW)/2 - panX/scale
	y := (float64(height)-srcH)/2 - panY/scale
	x = math.Max(0, math.Min(x, float64(width)-srcW))
	y = math.Max(0, math.Min(y, float64(height)-srcH))
	left := int(math.Round(x))
	top := int(math.Round(y))
	w := int(math.Round(srcW))
	h := int(math.Round(srcH))
	if w < 1 {
		w = 1
	}
	if h < 1 {
		h = 1
	}
	if left+w > width {
		left = width - w
	}
	if top+h > height {
		top = height - h
	}
	if left < 0 {
		left = 0
	}
	if top < 0 {
		top = 0
	}
	return image.Rect(left, top, left+w, top+h)
}

func cropDisplaySize(width, height int, zoom float64) (float32, float32) {
	return cropDisplaySizeFor(width, height, cropViewport, cropViewport, zoom)
}

func cropDisplaySizeFor(width, height int, viewW, viewH float32, zoom float64) (float32, float32) {
	if width <= 0 || height <= 0 {
		return viewW, viewH
	}
	zoom = math.Max(1, math.Min(zoom, cropMaxZoom))
	cover := math.Max(float64(viewW)/float64(width), float64(viewH)/float64(height))
	scale := cover * zoom
	return float32(float64(width) * scale), float32(float64(height) * scale)
}

func (a *App) cropDialog() {
	ui.Dialog(a.cropOpen, func(panel ui.Element) {
		panel.Label(i18n.T("crop.title"))
		panel.Style(s.Width(s.Percent(92)), s.MaxWidth(420), s.Padding(18), s.Gap(10))
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Text(i18n.T("crop.title")).Style(
				s.FontSize(18), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text), s.Grow(1),
			)
			a.iconButton(iconClose, 32, a.closeCropEditor)
		})
		ui.Dynamic(func() {
			a.cropBitmap.Get()
			viewW, viewH := a.cropViewDims()
			ui.Box().Style(
				s.Width(viewW), s.Height(viewH), s.Radius(10), s.Overflow(s.Clip),
				s.Background(s.RGBA(0, 0, 0, 0.9)), s.AlignSelf(s.Center),
			).Children(func() {
				ui.Show(func() bool { return a.cropLoading.Get() }, func() {
					ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(8)).Children(func() {
						ui.Spinner()
						ui.Text(i18n.T("preview.loading")).Style(s.FontSize(12), s.TextColor(s.RGBA(255, 255, 255, 0.7)))
					})
				}, func() {
					if a.cropBitmap.Get() == nil {
						return
					}
					ui.Dynamic(func() {
						img := a.cropBitmap.Get()
						if img == nil || a.cropImage == nil {
							return
						}
						bounds := a.cropImage.Bounds()
						w, h := cropDisplaySizeFor(bounds.Dx(), bounds.Dy(), viewW, viewH, a.cropZoom.Get())
						left := (viewW - w) / 2
						top := (viewH - h) / 2
						maxX := max((w-viewW)/2, 0)
						maxY := max((h-viewH)/2, 0)
						view := ui.Image(img).Fit(ui.Cover).Style(
							s.Width(w), s.Height(h), s.Position(s.Absolute), s.Left(left), s.Top(top),
							s.Cursor(s.CursorGrab),
						)
						view.Draggable(a.cropPan, ui.DraggableOptions{
							Bounds: &ui.Rect{X: -maxX, Y: -maxY, W: maxX * 2, H: maxY * 2},
							Rigid:  true,
						})
					})
					ui.Box().Style(
						s.Width(s.Fill), s.Height(s.Fill), s.Radius(10),
						s.BorderWidth(2), s.BorderColor(s.RGBA(255, 255, 255, 0.65)),
					).PassThrough(true)
				})
			})
		})
		ui.Text(i18n.T("crop.hint")).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.TextAlign(s.Center))
		ui.Watch(func() float64 { return a.cropZoom.Get() }, func(zoom, old float64) {
			if zoom != old {
				a.cropPan.Set(ui.Point{})
			}
		})
		ui.Watch(func() float64 { return a.cropBrightness.Get() }, func(v, old float64) {
			if v != old {
				a.scheduleCropPreview()
			}
		})
		ui.Watch(func() float64 { return a.cropContrast.Get() }, func(v, old float64) {
			if v != old {
				a.scheduleCropPreview()
			}
		})
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(10)).Children(func() {
			ui.Text(i18n.T("crop.zoom")).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
			ui.Slider(a.cropZoom, 1, cropMaxZoom).Style(s.Grow(1), s.MinWidth(80))
		})
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(10)).Children(func() {
			ui.Text(i18n.T("crop.brightness")).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
			ui.Slider(a.cropBrightness, -100, 100).Style(s.Grow(1), s.MinWidth(80))
		})
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(10)).Children(func() {
			ui.Text(i18n.T("crop.contrast")).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
			ui.Slider(a.cropContrast, 50, 150).Style(s.Grow(1), s.MinWidth(80))
		})
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
			a.cropToolButton("↺", "crop.rotateLeft", func() bool { return false }, func() { a.rotateCropImage(false) })
			a.cropToolButton("↻", "crop.rotateRight", func() bool { return false }, func() { a.rotateCropImage(true) })
			a.cropToolButton("⇄", "crop.flip", func() bool { return false }, a.flipCropImage)
		})
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Text(i18n.T("crop.filter")).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
			a.cropToolButton(i18n.T("crop.filter.none"), "crop.filter.none", func() bool { return a.cropFilter.Get() == 0 }, func() { a.setCropFilter(0) })
			a.cropToolButton(i18n.T("crop.filter.gray"), "crop.filter.gray", func() bool { return a.cropFilter.Get() == 1 }, func() { a.setCropFilter(1) })
			a.cropToolButton(i18n.T("crop.filter.sepia"), "crop.filter.sepia", func() bool { return a.cropFilter.Get() == 2 }, func() { a.setCropFilter(2) })
		})
		ui.Show(func() bool { return a.cropErr.Get() != "" }, func() {
			ui.Text(func() string { return a.cropErr.Get() }).Style(profileError)
		})
		ui.Show(func() bool { return a.cropBusy.Get() }, func() {
			ui.Text(i18n.T("crop.processing")).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
		})
		ui.Row().Style(s.Width(s.Fill), s.Justify(s.End), s.Gap(8)).Children(func() {
			ui.Button(i18n.T("common.cancel")).OnClick(a.closeCropEditor)
			ui.PrimaryButton(i18n.T("common.save")).Disabled(func() bool {
				return a.cropBusy.Get() || a.cropLoading.Get() || a.cropBitmap.Get() == nil
			}).OnClick(a.applyCrop)
		})
	})
}

func (a *App) cropToolButton(text, label string, active func() bool, onClick func()) {
	el := ui.Box().Style(
		s.PaddingX(12), s.Height(28), s.Radius(14),
		s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer),
		s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
	).Label(i18n.T(label)).Focusable().Role(ui.RoleButton)
	ui.Dynamic(func() {
		if active != nil && active() {
			el.Style(s.Background(s.Palette.Accent), s.BorderColor(s.Palette.Accent))
			return
		}
		el.Style(s.Background(s.Palette.Surface), s.BorderColor(s.Palette.Border))
	})
	el.Children(func() {
		ui.Dynamic(func() {
			col := s.Palette.Text
			if active != nil && active() {
				col = s.Palette.AccentText
			}
			ui.Text(text).Style(s.FontSize(12), s.TextColor(col))
		})
	})
	el.OnClick(onClick)
}
