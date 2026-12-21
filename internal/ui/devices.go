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

func (a *App) settingsDevices() {
	ui.Text(i18n.T("settings.devices")).Style(settingsTitle)
	ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Padding(0, 0, 8, 0)).Children(func() {
		ui.Text(i18n.T("devices.hint")).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.Grow(1))
		ui.Button(i18n.T("devices.refresh")).Style(s.Height(30)).OnClick(func() {
			a.authsLoaded = false
			a.loadAuthorizations()
		})
	})
	ui.Dynamic(func() {
		a.authsLoading.Get()
		a.authsErr.Get()
		a.authorizations.Get()
		if a.authsLoading.Get() {
			ui.Row().Style(s.Width(s.Fill), s.Height(140), s.Align(s.Center), s.Justify(s.Center), s.Gap(8)).Children(func() {
				ui.Spinner()
				ui.Text(i18n.T("devices.loading")).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
			})
			return
		}
		if errText := a.authsErr.Get(); errText != "" {
			ui.Column().Style(s.Width(s.Fill), s.Height(140), s.Align(s.Center), s.Justify(s.Center), s.Gap(8)).Children(func() {
				ui.Text(i18n.T("devices.error")).Style(s.FontSize(12), s.TextColor(s.Palette.Danger))
				ui.Text(errText).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.MaxLines(2), s.MaxWidth(420))
				ui.Button(i18n.T("common.retry")).Style(s.Height(28)).OnClick(func() {
					a.authsLoaded = false
					a.loadAuthorizations()
				})
			})
			return
		}
		items := append([]model.Authorization(nil), a.authorizations.Get()...)
		sort.SliceStable(items, func(i, j int) bool {
			if items[i].Current != items[j].Current {
				return items[i].Current
			}
			return items[i].DateActive.After(items[j].DateActive)
		})
		if len(items) == 0 {
			ui.Column().Style(s.Width(s.Fill), s.Height(120), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
				ui.Text(i18n.T("devices.empty")).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
			})
			return
		}
		for _, item := range items {
			a.authorizationRow(item)
		}
		if len(items) > 1 {
			ui.Row().Style(s.PaddingTop(12)).Children(func() {
				ui.Button(i18n.T("devices.terminateAll")).Style(s.Height(38)).OnClick(func() {
					a.confirmAction(
						i18n.T("devices.terminateAllConfirm"),
						i18n.T("devices.terminateAllDetail"),
						i18n.T("devices.terminateAll"),
						a.terminateOtherAuthorizations,
					)
				})
			})
		}
	})
}

func (a *App) authorizationRow(item model.Authorization) {
	title := item.DeviceModel
	if title == "" {
		title = item.AppName
	}
	if title == "" {
		title = i18n.T("devices.unknown")
	}
	subtitle := authorizationSubtitle(item)
	ui.Row().Style(settingsRowStyle).Children(func() {
		icon := iconLaptop
		platform := strings.ToLower(item.Platform)
		if strings.Contains(platform, "android") || strings.Contains(platform, "ios") || strings.Contains(platform, "iphone") {
			icon = iconPhone
		}
		ui.Icon(icon).Style(s.Width(22), s.Height(22), s.TextColor(s.Palette.TextMuted))
		ui.Column().Style(s.Grow(1), s.Gap(2), s.MinWidth(0)).Children(func() {
			ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
				ui.Text(title).Style(s.FontSize(14), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text), s.SingleLine(true))
				if item.Current {
					ui.Text(i18n.T("devices.current")).Style(
						s.FontSize(11), s.TextColor(s.Palette.Accent), s.Background(s.Palette.Accent.Alpha(0.1)),
						s.Radius(4), s.Padding(2, 6),
					)
				}
			})
			ui.Text(subtitle).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
			lastActive := "—"
			if !item.DateActive.IsZero() {
				lastActive = i18n.Tf("devices.lastActive",
					i18n.DateLabel(item.DateActive, time.Now())+" "+i18n.ClockLabel(item.DateActive),
				)
			}
			ui.Text(lastActive).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
		})
		if !item.Current {
			ui.Button(i18n.T("devices.terminate")).Style(s.Height(30)).OnClick(func() {
				a.confirmAction(
					i18n.T("devices.terminateConfirm"),
					i18n.T("devices.terminateDetail"),
					i18n.T("devices.terminate"),
					func() { a.terminateAuthorization(item) },
				)
			})
		}
	}).Label(title)
}

func authorizationSubtitle(item model.Authorization) string {
	parts := []string{}
	for _, value := range []string{item.Platform, item.SystemVersion, item.IP, item.Country} {
		value = strings.TrimSpace(value)
		if value == "" {
			continue
		}
		found := false
		for _, existing := range parts {
			if existing == value {
				found = true
				break
			}
		}
		if !found {
			parts = append(parts, value)
		}
	}
	return strings.Join(parts, " · ")
}

func (a *App) loadAuthorizations() {
	if a.authsLoading.Peek() || a.authsLoaded {
		return
	}
	a.authsLoading.Set(true)
	a.authsErr.Set("")
	go func() {
		items, err := a.service.LoadAuthorizations()
		a.postUI(func() {
			a.authsLoading.Set(false)
			if err != nil {
				a.authsErr.Set(err.Error())
				return
			}
			a.authsLoaded = true
			a.authsErr.Set("")
			a.authorizations.Set(items)
		})
	}()
}

func (a *App) terminateAuthorization(item model.Authorization) {
	go func() {
		err := a.service.TerminateAuthorization(item.Hash)
		a.postUI(func() {
			if err != nil {
				a.toast(i18n.T("devices.terminateFailed"))
				return
			}
			items := a.authorizations.Peek()
			out := make([]model.Authorization, 0, len(items))
			for _, current := range items {
				if current.Hash != item.Hash {
					out = append(out, current)
				}
			}
			a.authorizations.Set(out)
			a.toast(i18n.T("devices.terminated"))
		})
	}()
}

func (a *App) terminateOtherAuthorizations() {
	a.authsLoading.Set(true)
	go func() {
		err := a.service.TerminateOtherAuthorizations()
		a.postUI(func() {
			a.authsLoading.Set(false)
			if err != nil {
				a.toast(i18n.T("devices.terminateFailed"))
				return
			}
			a.authsLoaded = false
			a.loadAuthorizations()
			a.toast(i18n.T("devices.terminated"))
		})
	}()
}
