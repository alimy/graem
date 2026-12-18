package tg

import (
	"context"
	"time"

	"github.com/gotd/td/tg"

	"github.com/alimy/graem/internal/model"
)

func (c *Client) LoadThemes() {
	if !c.ready.Load() {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		res, err := c.api.AccountGetThemes(ctx, &tg.AccountGetThemesRequest{
			Format: "tdesktop",
			Hash:   0,
		})
		if err != nil {
			c.log.Zap.Warn("load cloud themes", zapErr(err))
			c.handler.OnError(err)
			return
		}
		var list []tg.Theme
		switch value := res.(type) {
		case *tg.AccountThemes:
			if value != nil {
				list = value.Themes
			}
		case *tg.AccountThemesNotModified:
		}
		c.handler.OnThemes(cloudThemes(list))
	}()
}

func cloudThemes(list []tg.Theme) []model.CloudTheme {
	themes := make([]model.CloudTheme, 0, len(list))
	for _, theme := range list {
		if len(theme.Settings) == 0 {
			continue
		}
		cloud := model.CloudTheme{ID: theme.ID, Title: theme.Title}
		for _, settings := range theme.Settings {
			base, mode := themeBase(settings.BaseTheme)
			variant := model.CloudThemeVariant{
				Base:          base,
				Mode:          mode,
				Accent:        settings.AccentColor,
				MessageColors: append([]int(nil), settings.MessageColors...),
			}
			if wallpaper, ok := settings.Wallpaper.(*tg.WallPaper); ok {
				if doc, ok := wallpaper.Document.AsNotEmpty(); ok {
					variant.HasWallpaper = true
					variant.Wallpaper = model.MediaLocation{
						Kind:          model.LocationDocument,
						PhotoID:       doc.ID,
						AccessHash:    doc.AccessHash,
						FileReference: append([]byte(nil), doc.FileReference...),
						DCID:          doc.DCID,
					}
				}
			}
			cloud.Variants = append(cloud.Variants, variant)
		}
		primary := cloud.Variants[0]
		cloud.Base = primary.Base
		cloud.Mode = primary.Mode
		cloud.Accent = primary.Accent
		cloud.MessageColors = append([]int(nil), primary.MessageColors...)
		cloud.Wallpaper = primary.Wallpaper
		cloud.HasWallpaper = primary.HasWallpaper
		themes = append(themes, cloud)
	}
	return themes
}

func themeBase(base tg.BaseThemeClass) (string, string) {
	switch base.(type) {
	case *tg.BaseThemeTinted:
		return "tinted", "light"
	case *tg.BaseThemeDay:
		return "day", "light"
	case *tg.BaseThemeNight:
		return "night", "dark"
	case *tg.BaseThemeClassic:
		return "classic", "light"
	case *tg.BaseThemeArctic:
		return "arctic", "light"
	default:
		return "classic", "light"
	}
}
