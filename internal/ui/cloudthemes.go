package appui

import (
	"context"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/i18n"
	"github.com/alimy/graem/internal/model"
	"github.com/alimy/graem/internal/theme"
)

func (a *App) cloudAccent() s.Color {
	value := a.cfg.CloudAccent
	if value == 0 {
		return s.Color{}
	}
	return s.RGB(uint8(value>>16), uint8(value>>8), uint8(value))
}

func (a *App) openCloudThemes() {
	if !a.service.IsReady() {
		a.toast(i18n.T("auth.connecting"))
		return
	}
	a.cloudThemes.Set(nil)
	a.cloudThemeLoading.Set(true)
	a.cloudThemesOpen.Set(true)
	a.service.LoadThemes()
}

func (a *App) closeCloudThemes() {
	a.cloudThemesOpen.Set(false)
}

func (a *App) OnThemes(themes []model.CloudTheme) {
	a.cloudThemes.Set(themes)
	a.cloudThemeLoading.Set(false)
}

func (a *App) applyCloudTheme(cloud model.CloudTheme) {
	a.cfg.CloudThemeID = cloud.ID
	a.cfg.CloudThemeTitle = cloud.Title
	a.cfg.CloudThemeMode = cloud.Mode
	a.cfg.CloudAccent = cloud.Accent
	a.cfg.CloudMessageColors = append([]int(nil), cloud.MessageColors...)
	if cloud.Mode != "" {
		a.cfg.Theme = cloud.Mode
		a.themeMode.Set(cloud.Mode)
	}
	if a.ctx != nil {
		theme.ApplyAccent(a.ctx, a.cfg.Theme, a.cloudAccent())
	}
	if a.hooks.SaveConfig != nil {
		_ = a.hooks.SaveConfig()
	}
	if cloud.HasWallpaper && cloud.Wallpaper.Kind != 0 {
		loc := cloud.Wallpaper
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
			defer cancel()
			data, err := a.service.Download(ctx, loc)
			if a.ctx == nil {
				return
			}
			a.ctx.Post(func() {
				if err != nil || len(data) == 0 {
					a.toast(i18n.T("cloudThemes.wallpaperFailed"))
					return
				}
				a.saveCloudWallpaper(data)
			})
		}()
	} else {
		a.clearCloudWallpaper()
	}
	a.cloudThemesOpen.Set(false)
	a.toast(i18n.T("cloudThemes.applied"))
}

func (a *App) cloudThemesDialog() {
	ui.Dialog(a.cloudThemesOpen, func(panel ui.Element) {
		panel.Label(i18n.T("cloudThemes.title"))
		panel.Style(
			s.Width(s.Percent(92)), s.MaxWidth(480),
			s.Height(s.Percent(64)), s.MaxHeight(580),
			s.Padding(18), s.Gap(10),
		)
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Text(i18n.T("cloudThemes.title")).Style(
				s.FontSize(19), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text), s.Grow(1),
			)
			a.iconButton(iconClose, 32, a.closeCloudThemes)
		})
		ui.Box().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(func() {
			ui.Show(func() bool { return a.cloudThemeLoading.Get() }, func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(8)).Children(func() {
					ui.Spinner()
					ui.Text(i18n.T("chats.loading")).Style(searchHintText)
				})
			}, func() {
				ui.Show(func() bool { return len(a.cloudThemes.Get()) == 0 }, func() {
					ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
						ui.Text(i18n.T("cloudThemes.empty")).Style(searchHintText)
					})
				}, func() {
					ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
						ui.Column().Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
							for _, cloud := range a.cloudThemes.Get() {
								cloud := cloud
								a.cloudThemeRow(cloud)
							}
						})
					})
				})
			})
		})
	})
}

func (a *App) cloudThemeRow(cloud model.CloudTheme) {
	active := a.cfg.CloudThemeID == cloud.ID
	ui.Row().Style(
		s.Width(s.Fill), s.Height(52), s.Padding(8, 12), s.Gap(10),
		s.Align(s.Center), s.Direction(s.Horizontal), s.Radius(8),
		s.Background(func() s.Color {
			if active {
				return s.Palette.SurfacePressed
			}
			return s.Palette.Surface
		}),
		s.Hover(s.Background(s.Palette.SurfaceHover)),
		s.Cursor(s.CursorPointer),
	).Children(func() {
		if cloud.Accent != 0 {
			ui.Box().Style(
				s.Width(20), s.Height(20), s.Radius(10),
				s.Background(s.RGB(uint8(cloud.Accent>>16), uint8(cloud.Accent>>8), uint8(cloud.Accent))),
			)
		}
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(1)).Children(func() {
			ui.Text(cloud.Title).Style(s.FontSize(14), s.FontWeight(s.Medium), s.SingleLine(true))
			ui.Text(i18n.Tf("cloudThemes.base", cloud.Base, cloud.Mode)).Style(
				s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.SingleLine(true),
			)
		})
		if active {
			ui.Icon(iconCheck).Style(s.Width(16), s.Height(16), s.TextColor(s.Palette.Accent))
		}
	}).OnClick(func() { a.applyCloudTheme(cloud) })
}
