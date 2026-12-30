package appui

import (
	"sort"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/i18n"
	"github.com/alimy/graem/internal/model"
)

func (a *App) loadWebAuthorizations() {
	if a.websitesLoading.Peek() || a.websitesLoaded {
		return
	}
	a.websitesLoading.Set(true)
	a.websitesErr.Set("")
	go func() {
		items, err := a.service.LoadWebAuthorizations()
		a.postUI(func() {
			a.websitesLoading.Set(false)
			if err != nil {
				a.websitesErr.Set(err.Error())
				return
			}
			a.websitesLoaded = true
			a.websites.Set(items)
		})
	}()
}

func (a *App) terminateWebAuthorization(item model.WebAuthorization) {
	go func() {
		err := a.service.TerminateWebAuthorization(item.Hash)
		a.postUI(func() {
			if err != nil {
				a.toast(i18n.T("websites.terminateFailed"))
				return
			}
			items := a.websites.Peek()
			out := make([]model.WebAuthorization, 0, len(items))
			for _, current := range items {
				if current.Hash != item.Hash {
					out = append(out, current)
				}
			}
			a.websites.Set(out)
			a.toast(i18n.T("websites.terminated"))
		})
	}()
}

func (a *App) terminateAllWebAuthorizations() {
	a.websitesLoading.Set(true)
	go func() {
		err := a.service.TerminateOtherWebAuthorizations()
		a.postUI(func() {
			a.websitesLoading.Set(false)
			if err != nil {
				a.toast(i18n.T("websites.terminateFailed"))
				return
			}
			a.websitesLoaded = false
			a.websites.Set(nil)
			a.loadWebAuthorizations()
			a.toast(i18n.T("websites.terminated"))
		})
	}()
}

func (a *App) settingsWebsites() {
	ui.Text(i18n.T("settings.websites")).Style(settingsTitle)
	ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Padding(0, 0, 8, 0)).Children(func() {
		ui.Text(i18n.T("websites.hint")).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.Grow(1))
		ui.Button(i18n.T("devices.refresh")).Style(s.Height(30)).OnClick(func() {
			a.websitesLoaded = false
			a.loadWebAuthorizations()
		})
	})
	ui.Dynamic(func() {
		a.websitesLoading.Get()
		a.websitesErr.Get()
		a.websites.Get()
		if a.websitesLoading.Get() {
			ui.Row().Style(s.Width(s.Fill), s.Height(140), s.Align(s.Center), s.Justify(s.Center), s.Gap(8)).Children(func() {
				ui.Spinner()
				ui.Text(i18n.T("chats.loading")).Style(searchHintText)
			})
			return
		}
		if errText := a.websitesErr.Get(); errText != "" {
			ui.Column().Style(s.Width(s.Fill), s.Height(140), s.Align(s.Center), s.Justify(s.Center), s.Gap(8)).Children(func() {
				ui.Text(i18n.T("websites.error")).Style(s.FontSize(12), s.TextColor(s.Palette.Danger))
				ui.Text(errText).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.MaxLines(2))
				ui.Button(i18n.T("common.retry")).Style(s.Height(28)).OnClick(func() {
					a.websitesLoaded = false
					a.loadWebAuthorizations()
				})
			})
			return
		}
		items := append([]model.WebAuthorization(nil), a.websites.Get()...)
		sort.SliceStable(items, func(i, j int) bool { return items[i].DateActive.After(items[j].DateActive) })
		if len(items) == 0 {
			ui.Column().Style(s.Width(s.Fill), s.Height(120), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
				ui.Text(i18n.T("websites.empty")).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
			})
			return
		}
		for _, item := range items {
			a.webAuthorizationRow(item)
		}
		if len(items) > 1 {
			ui.Row().Style(s.PaddingTop(12)).Children(func() {
				ui.Button(i18n.T("websites.terminateAll")).Style(s.Height(36)).OnClick(func() {
					a.confirmAction(
						i18n.T("websites.terminateAllConfirm"),
						i18n.T("websites.terminateAllDetail"),
						i18n.T("websites.terminateAll"),
						a.terminateAllWebAuthorizations,
					)
				})
			})
		}
	})
}

func (a *App) webAuthorizationRow(item model.WebAuthorization) {
	title := strings.TrimSpace(item.Domain)
	if title == "" {
		title = item.BotTitle
	}
	if title == "" {
		title = i18n.T("websites.unknown")
	}
	parts := []string{}
	for _, part := range []string{item.Browser, item.Platform, item.IP, item.Region} {
		part = strings.TrimSpace(part)
		if part != "" {
			parts = append(parts, part)
		}
	}
	ui.Row().Style(settingsRowStyle).Children(func() {
		ui.Icon(iconNetwork).Style(s.Width(22), s.Height(22), s.TextColor(s.Palette.TextMuted))
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
			ui.Text(title).Style(s.FontSize(14), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text), s.SingleLine(true))
			if subtitle := strings.Join(parts, " · "); subtitle != "" {
				ui.Text(subtitle).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
			}
			if !item.DateActive.IsZero() {
				ui.Text(i18n.Tf("devices.lastActive",
					i18n.DateLabel(item.DateActive, time.Now())+" "+i18n.ClockLabel(item.DateActive),
				)).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
			}
		})
		ui.Button(i18n.T("websites.terminate")).Style(s.Height(30)).OnClick(func() {
			a.confirmAction(
				i18n.T("websites.terminateConfirm"),
				i18n.T("websites.terminateDetail"),
				i18n.T("websites.terminate"),
				func() { a.terminateWebAuthorization(item) },
			)
		})
	})
}

func (a *App) websitesDialog() {}
