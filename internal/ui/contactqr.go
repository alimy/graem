package appui

import (
	"fmt"
	"image"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	xdraw "golang.org/x/image/draw"

	"github.com/alimy/graem/internal/i18n"
	"github.com/alimy/graem/internal/model"
	"github.com/alimy/graem/internal/theme"
)

func contactQRText(peer *model.Peer) string {
	if peer == nil {
		return ""
	}
	if peer.Username != "" {
		return "https://t.me/" + peer.Username
	}
	if peer.Phone != "" {
		var b strings.Builder
		for _, r := range peer.Phone {
			if r >= '0' && r <= '9' {
				b.WriteRune(r)
			}
		}
		if b.Len() > 0 {
			return "https://t.me/+" + b.String()
		}
	}
	if peer.ID != 0 {
		if peer.Kind == model.PeerUser {
			return fmt.Sprintf("tg://user?id=%d", peer.ID)
		}
		if peer.Kind == model.PeerChannel {
			return fmt.Sprintf("https://t.me/c/%d", peer.ID)
		}
	}
	return ""
}

func (a *App) openContactQR(peer *model.Peer) {
	if peer == nil || a.service == nil {
		return
	}
	a.contactQRPeer = peer.Key
	a.openQRText(contactQRText(peer))
}

func (a *App) openQRText(text string) {
	if a.service == nil {
		return
	}
	a.contactQRText = strings.TrimSpace(text)
	a.contactQRImage.Set(nil)
	a.contactQRErr.Set("")
	a.contactQROpen.Set(true)
	if a.contactQRText == "" {
		a.contactQRErr.Set(i18n.T("chat.qrUnavailable"))
		return
	}
	text = a.contactQRText
	go func() {
		img, err := a.service.QRCodeImage(text)
		a.postUI(func() {
			if !a.contactQROpen.Peek() || a.contactQRText != text {
				return
			}
			if err != nil {
				a.contactQRErr.Set(err.Error())
				return
			}
			side := int(theme.QRSize - 24)
			scaled := image.NewRGBA(image.Rect(0, 0, side, side))
			xdraw.NearestNeighbor.Scale(scaled, scaled.Bounds(), img, img.Bounds(), xdraw.Over, nil)
			a.contactQRImage.Set(ui.NewBitmap(scaled).Pixelated())
		})
	}()
}

func (a *App) closeContactQR() {
	a.contactQROpen.Set(false)
	a.contactQRImage.Set(nil)
	a.contactQRErr.Set("")
}

func (a *App) contactQRDialog() {
	ui.Dialog(a.contactQROpen, func(panel ui.Element) {
		panel.Label(i18n.T("chat.qrCode"))
		panel.Style(s.Width(380), s.MaxWidth(s.Percent(92)), s.Padding(18), s.Gap(12), s.Align(s.Center))
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Text(i18n.T("chat.qrCode")).Style(
				s.FontSize(19), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text), s.Grow(1),
			)
			a.iconButton(iconClose, 32, a.closeContactQR)
		})
		ui.Box().Style(
			s.Width(theme.QRSize), s.Height(theme.QRSize), s.Radius(12), s.Padding(12),
			s.Background(s.RGB(255, 255, 255)), s.Align(s.Center), s.Justify(s.Center),
		).Children(func() {
			ui.Dynamic(func() {
				a.contactQRErr.Get()
				if bitmap := a.contactQRImage.Get(); bitmap != nil {
					ui.Image(bitmap).Fit(ui.FillBox).Style(s.Width(156), s.Height(156)).Label(i18n.T("chat.qrCode"))
					return
				}
				if a.contactQRErr.Get() != "" {
					ui.Text(func() string { return a.contactQRErr.Get() }).Style(
						s.FontSize(11), s.TextColor(s.Palette.Danger), s.TextAlign(s.Center),
					)
					return
				}
				ui.Spinner()
			})
		})
		ui.Text(a.contactQRText).Style(
			s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.TextAlign(s.Center), s.MaxLines(2),
		)
		ui.Row().Style(s.Width(s.Fill), s.Justify(s.Center), s.Gap(8)).Children(func() {
			ui.Button(i18n.T("contacts.copyLink")).OnClick(func() {
				if a.contactQRText != "" {
					a.ctx.WriteClipboard(a.contactQRText)
					a.toast(i18n.T("chat.copied"))
				}
			})
			ui.Button(i18n.T("common.close")).OnClick(a.closeContactQR)
		})
	})
}
