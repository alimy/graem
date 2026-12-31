package appui

import (
	"context"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/config"
	"github.com/alimy/graem/internal/i18n"
	"github.com/alimy/graem/internal/model"
	"github.com/alimy/graem/internal/theme"
)

func (a *App) cloudAccent() s.Color {
	if variants := a.cfg.CloudVariants; len(variants) > 0 {
		var light, dark s.Color
		for _, variant := range variants {
			color := cloudColor(variant.Accent)
			if !color.IsSet() {
				continue
			}
			if variant.Mode == "dark" {
				if !dark.IsSet() {
					dark = color
				}
			} else if !light.IsSet() {
				light = color
			}
		}
		switch {
		case light.IsSet() && dark.IsSet():
			return s.LightDark(light, dark)
		case light.IsSet():
			return light
		case dark.IsSet():
			return dark
		}
	}
	if value := a.cfg.CloudAccent; value != 0 {
		return cloudColor(value)
	}
	if a.cfg.Accent != "" {
		return theme.AccentColor(a.cfg.Accent)
	}
	return theme.AccentColor("")
}

func cloudColor(value int) s.Color {
	if value == 0 {
		return s.Color{}
	}
	return s.RGB(uint8(value>>16), uint8(value>>8), uint8(value))
}

func (a *App) cloudVariant() (config.CloudVariant, bool) {
	variants := a.cfg.CloudVariants
	if len(variants) == 0 {
		return config.CloudVariant{}, false
	}
	mode := "light"
	if a.effectiveDark() {
		mode = "dark"
	}
	for _, variant := range variants {
		if variant.Mode == mode {
			return variant, true
		}
	}
	return config.CloudVariant{}, false
}

func (a *App) cloudMessageColors() ([]int, bool) {
	if len(a.cfg.CloudVariants) > 0 {
		if variant, ok := a.cloudVariant(); ok && len(variant.MessageColors) >= 2 {
			return variant.MessageColors, true
		}
		return nil, false
	}
	if len(a.cfg.CloudMessageColors) < 2 {
		return nil, false
	}
	if a.cfg.CloudThemeMode != "" && (a.cfg.CloudThemeMode == "dark") != a.effectiveDark() {
		return nil, false
	}
	return a.cfg.CloudMessageColors, true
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
	if a.cfg.CloudThemeID == 0 || len(a.cfg.CloudVariants) > 0 {
		return
	}
	for _, cloud := range themes {
		if cloud.ID != a.cfg.CloudThemeID || len(cloud.Variants) <= 1 {
			continue
		}
		a.cfg.CloudThemeMode = cloud.Mode
		a.cfg.CloudAccent = cloud.Accent
		a.cfg.CloudMessageColors = append([]int(nil), cloud.MessageColors...)
		a.cfg.CloudVariants = cloudConfigVariants(cloud)
		a.applyThemeToWindows()
		if a.hooks.SaveConfig != nil {
			_ = a.hooks.SaveConfig()
		}
		return
	}
}

func (a *App) applyCloudTheme(cloud model.CloudTheme) {
	a.cfg.CloudThemeID = cloud.ID
	a.cfg.CloudThemeTitle = cloud.Title
	a.cfg.CloudThemeMode = cloud.Mode
	a.cfg.CloudAccent = cloud.Accent
	a.cfg.CloudMessageColors = append([]int(nil), cloud.MessageColors...)
	a.cfg.CloudVariants = cloudConfigVariants(cloud)
	if len(cloud.Variants) <= 1 && cloud.Mode != "" {
		a.cfg.Theme = cloud.Mode
		a.themeMode.Set(cloud.Mode)
	}
	a.applyThemeToWindows()
	if a.hooks.SaveConfig != nil {
		_ = a.hooks.SaveConfig()
	}
	active := cloud
	if variant, ok := a.activeCloudVariant(cloud); ok {
		active.Base, active.Mode, active.Accent = variant.Base, variant.Mode, variant.Accent
		active.MessageColors = variant.MessageColors
		active.Wallpaper, active.HasWallpaper = variant.Wallpaper, variant.HasWallpaper
	}
	if active.HasWallpaper && active.Wallpaper.Kind != 0 {
		loc := active.Wallpaper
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

func cloudConfigVariants(cloud model.CloudTheme) []config.CloudVariant {
	variants := make([]config.CloudVariant, 0, len(cloud.Variants))
	for _, variant := range cloud.Variants {
		variants = append(variants, config.CloudVariant{
			Base:          variant.Base,
			Mode:          variant.Mode,
			Accent:        variant.Accent,
			MessageColors: append([]int(nil), variant.MessageColors...),
		})
	}
	return variants
}

func (a *App) activeCloudVariant(cloud model.CloudTheme) (model.CloudThemeVariant, bool) {
	if len(cloud.Variants) == 0 {
		return model.CloudThemeVariant{}, false
	}
	mode := "light"
	if a.effectiveDark() {
		mode = "dark"
	}
	for _, variant := range cloud.Variants {
		if variant.Mode == mode {
			return variant, true
		}
	}
	return model.CloudThemeVariant{}, false
}

func cloudThemeBases(cloud model.CloudTheme) string {
	variants := cloud.Variants
	if len(variants) == 0 {
		return cloud.Base + " · " + cloud.Mode
	}
	parts := make([]string, 0, len(variants))
	for _, variant := range variants {
		part := variant.Base + " · " + variant.Mode
		duplicate := false
		for _, existing := range parts {
			if existing == part {
				duplicate = true
				break
			}
		}
		if !duplicate {
			parts = append(parts, part)
		}
	}
	return strings.Join(parts, " / ")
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
			ui.Text(i18n.Tf("cloudThemes.bases", cloudThemeBases(cloud))).Style(
				s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.SingleLine(true),
			)
		})
		if active {
			ui.Icon(iconCheck).Style(s.Width(16), s.Height(16), s.TextColor(s.Palette.Accent))
		}
	}).OnClick(func() { a.applyCloudTheme(cloud) })
}
