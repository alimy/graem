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
	if path == "" {
		return
	}
	a.cropGen++
	gen := a.cropGen
	a.cropPeer = peer
	a.cropProfile = profile
	a.cropImage = nil
	a.cropBitmap.Set(nil)
	a.cropZoom.Set(1)
	a.cropPan.Set(ui.Point{})
	a.cropErr.Set("")
	a.cropBusy.Set(false)
	a.cropInSettings.Set(profile && a.hooks.OpenWindow != nil)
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
	a.cropGen++
}

func (a *App) applyCrop() {
	img := a.cropImage
	if img == nil || a.cropBusy.Peek() {
		return
	}
	bounds := img.Bounds()
	rect := cropSourceRect(bounds.Dx(), bounds.Dy(), cropViewport, a.cropZoom.Peek(), a.cropPan.Peek())
	if rect.Empty() {
		return
	}
	rect = rect.Add(bounds.Min)
	peer := a.cropPeer
	profile := a.cropProfile
	a.cropBusy.Set(true)
	a.cropErr.Set("")
	go func() {
		dst := image.NewRGBA(image.Rect(0, 0, cropOutput, cropOutput))
		draw.Draw(dst, dst.Bounds(), &image.Uniform{C: color.White}, image.Point{}, draw.Src)
		xdraw.CatmullRom.Scale(dst, dst.Bounds(), img, rect, draw.Over, nil)
		file, err := os.CreateTemp("", "graem-avatar-*.jpg")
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
			if profile {
				a.uploadProfilePhoto(path)
				return
			}
			a.uploadGroupPhotoFor(peer, path)
		})
	}()
}

func cropSourceRect(width, height int, viewport, zoom float64, pan ui.Point) image.Rectangle {
	if width <= 0 || height <= 0 || viewport <= 0 {
		return image.Rectangle{}
	}
	zoom = math.Max(1, math.Min(zoom, cropMaxZoom))
	cover := math.Max(viewport/float64(width), viewport/float64(height))
	scale := cover * zoom
	srcSize := viewport / scale
	maxX := math.Max((float64(width)*scale-viewport)/2, 0)
	maxY := math.Max((float64(height)*scale-viewport)/2, 0)
	panX := math.Max(-maxX, math.Min(float64(pan.X), maxX))
	panY := math.Max(-maxY, math.Min(float64(pan.Y), maxY))
	x := (float64(width)-srcSize)/2 - panX/scale
	y := (float64(height)-srcSize)/2 - panY/scale
	x = math.Max(0, math.Min(x, float64(width)-srcSize))
	y = math.Max(0, math.Min(y, float64(height)-srcSize))
	left := int(math.Round(x))
	top := int(math.Round(y))
	size := int(math.Round(srcSize))
	if size < 1 {
		size = 1
	}
	if left+size > width {
		left = width - size
	}
	if top+size > height {
		top = height - size
	}
	if left < 0 {
		left = 0
	}
	if top < 0 {
		top = 0
	}
	return image.Rect(left, top, left+size, top+size)
}

func cropDisplaySize(width, height int, zoom float64) (float32, float32) {
	if width <= 0 || height <= 0 {
		return cropViewport, cropViewport
	}
	zoom = math.Max(1, math.Min(zoom, cropMaxZoom))
	cover := math.Max(cropViewport/float64(width), cropViewport/float64(height))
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
		ui.Box().Style(
			s.Width(cropViewport), s.Height(cropViewport), s.Radius(10), s.Overflow(s.Clip),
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
					w, h := cropDisplaySize(bounds.Dx(), bounds.Dy(), a.cropZoom.Get())
					left := (cropViewport - w) / 2
					top := (cropViewport - h) / 2
					maxX := max((w-float32(cropViewport))/2, 0)
					maxY := max((h-float32(cropViewport))/2, 0)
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
		ui.Text(i18n.T("crop.hint")).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.TextAlign(s.Center))
		ui.Watch(func() float64 { return a.cropZoom.Get() }, func(zoom, old float64) {
			if zoom != old {
				a.cropPan.Set(ui.Point{})
			}
		})
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(10)).Children(func() {
			ui.Text(i18n.T("crop.zoom")).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
			ui.Slider(a.cropZoom, 1, cropMaxZoom).Style(s.Grow(1), s.MinWidth(80))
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
