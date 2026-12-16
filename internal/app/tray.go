package app

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"image/png"

	"github.com/egoist/mygo"
	"golang.org/x/image/font"
	"golang.org/x/image/font/basicfont"
	"golang.org/x/image/math/fixed"

	"github.com/alimy/graem/internal/config"
	"github.com/alimy/graem/internal/i18n"
)

func (a *App) createTray() {
	i18n.SetLang(i18n.Resolve(a.cfg.Language))
	icon := trayIcon()
	tray, err := mygo.NewTray(mygo.TrayOptions{
		ID:             "main",
		Icon:           icon,
		IconIsTemplate: true,
		ToolTip:        config.AppDisplay,
		Title:          "",
		Menu: mygo.NewMenu([]*mygo.MenuItem{
			{
				Label: i18n.T("menu.show"),
				Click: func(_ *mygo.MenuItem, _ *mygo.Window) {
					if a.win != nil {
						a.win.Show()
						a.win.Focus()
					}
				},
			},
			mygo.Separator(),
			{
				Label: i18n.T("menu.quit"),
				Click: func(_ *mygo.MenuItem, _ *mygo.Window) {
					mygo.App.Quit()
				},
			},
		}),
	})
	if err != nil {
		a.log.Zap.Debug("create tray", zapErr(err))
		return
	}
	a.tray = tray
}

func trayIcon() []byte {
	img := image.NewRGBA(image.Rect(0, 0, 32, 32))
	draw.Draw(img, img.Bounds(), &image.Uniform{C: color.NRGBA{0, 0, 0, 0}}, image.Point{}, draw.Src)
	d := font.Drawer{
		Dst:  img,
		Src:  image.NewUniform(color.NRGBA{0, 0, 0, 255}),
		Face: basicfont.Face7x13,
		Dot:  fixed.P(10, 21),
	}
	d.DrawString("G")
	var buf bytes.Buffer
	_ = png.Encode(&buf, img)
	return buf.Bytes()
}
