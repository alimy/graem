package tg

import (
	"testing"

	"github.com/gotd/td/tg"
)

func TestCloudThemesKeepDayAndNightVariants(t *testing.T) {
	themes := cloudThemes([]tg.Theme{{
		ID:    7,
		Title: "Day & Night",
		Settings: []tg.ThemeSettings{
			{BaseTheme: &tg.BaseThemeDay{}, AccentColor: 0xff29b071, MessageColors: []int{0xe6f5d5, 0xf0f6d1}},
			{BaseTheme: &tg.BaseThemeNight{}, AccentColor: 0xff5288c1, MessageColors: []int{0x2b5278, 0x1f2a44}},
		},
	}})
	if len(themes) != 1 || len(themes[0].Variants) != 2 {
		t.Fatalf("themes = %+v", themes)
	}
	cloud := themes[0]
	if cloud.Base != "day" || cloud.Mode != "light" || len(cloud.MessageColors) != 2 {
		t.Fatalf("primary variant = %+v", cloud)
	}
	night := cloud.Variants[1]
	if night.Base != "night" || night.Mode != "dark" || night.Accent != 0xff5288c1 || night.MessageColors[0] != 0x2b5278 {
		t.Fatalf("night variant = %+v", night)
	}
}
