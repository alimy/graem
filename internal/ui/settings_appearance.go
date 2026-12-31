package appui

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/i18n"
	"github.com/alimy/graem/internal/theme"
)

type settingsChoice struct {
	value string
	label string
}

func accentPresetKey(hex string) string {
	switch strings.ToUpper(hex) {
	case "#DDFB4C", "":
		return "lime"
	case "#4B3BF5":
		return "indigo"
	case "#FF6A3D":
		return "coral"
	case "#14B8A6":
		return "teal"
	case "#FF5FA2":
		return "pink"
	case "INK":
		return "ink"
	default:
		return "custom"
	}
}

func (a *App) settingsOptionRow(title, desc string, control func()) {
	ui.Row().Style(settingsRowStyle).Children(func() {
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
			ui.Text(title).Style(s.FontSize(14), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text), s.SingleLine(true))
			if desc != "" {
				ui.Text(desc).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.LineHeight(1.4), s.MaxLines(2))
			}
		})
		ui.Row().Style(s.NoShrink(true), s.Align(s.Center)).Children(control)
	})
}

func (a *App) settingsSegmented(options []settingsChoice, current func() string, set func(string)) {
	ui.Dynamic(func() {
		active := current()
		ui.Row().Style(
			s.Padding(3), s.Gap(2), s.Radius(8), s.Background(s.Palette.Border), s.Align(s.Center),
		).Children(func() {
			for _, option := range options {
				opt := option
				on := active == opt.value
				bg := s.Transparent
				hover := theme.Hover
				text := s.Palette.TextMuted
				weight := s.Regular
				if on {
					bg = theme.Raised
					hover = theme.Raised
					text = s.Palette.Text
					weight = s.Semibold
				}
				ui.Box().Style(
					s.Height(26), s.PaddingX(10), s.Radius(5), s.Align(s.Center), s.Justify(s.Center),
					s.Cursor(s.CursorPointer), s.Background(bg), s.Hover(s.Background(hover)),
				).Label(opt.label).Children(func() {
					ui.Text(opt.label).Style(s.FontSize(12), s.TextColor(text), s.FontWeight(weight))
				}).OnClick(func() { set(opt.value) })
			}
		})
	})
}

func scaleChoice(value float64) string {
	switch value {
	case 0.9:
		return "90"
	case 1.1:
		return "110"
	case 1.25:
		return "125"
	case 0.85:
		return "85"
	case 1.15:
		return "115"
	case 1.3:
		return "130"
	default:
		return "100"
	}
}

func (a *App) settingsAppearance() {
	ui.Text(i18n.T("settings.appearance")).Style(settingsTitle)
	ui.Text(i18n.T("settings.appearanceHint")).Style(settingsPageNote)

	ui.Text(i18n.T("settings.theme")).Style(settingsSectionTitle)
	a.settingsOptionRow(i18n.T("settings.lightDark"), i18n.T("settings.lightDarkHint"), func() {
		a.settingsSegmented([]settingsChoice{
			{"system", i18n.T("settings.theme.system")},
			{"light", i18n.T("settings.theme.light")},
			{"dark", i18n.T("settings.theme.dark")},
		}, func() string { return a.themeMode.Get() }, a.setTheme)
	})
	a.settingsAccentRow()
	a.settingsAccentCustomRow()
	a.settingsOptionRow(i18n.T("settings.scale"), i18n.T("settings.scaleHint"), func() {
		a.settingsSegmented([]settingsChoice{
			{"90", "90%"}, {"100", "100%"}, {"110", "110%"}, {"125", "125%"},
		}, func() string { return scaleChoice(a.uiScale.Get()) }, func(value string) {
			switch value {
			case "90":
				a.setUIScale(0.9)
			case "110":
				a.setUIScale(1.1)
			case "125":
				a.setUIScale(1.25)
			default:
				a.setUIScale(1)
			}
		})
	})

	ui.Text(i18n.T("settings.messages")).Style(settingsSectionTitle)
	a.settingsOptionRow(i18n.T("settings.messageFont"), i18n.T("settings.messageFontHint"), func() {
		a.settingsSegmented([]settingsChoice{
			{"85", "85%"}, {"100", "100%"}, {"115", "115%"}, {"130", "130%"},
		}, func() string { return scaleChoice(a.messageFontScale.Get()) }, func(value string) {
			switch value {
			case "85":
				a.setMessageFontScale(0.85)
			case "115":
				a.setMessageFontScale(1.15)
			case "130":
				a.setMessageFontScale(1.3)
			default:
				a.setMessageFontScale(1)
			}
		})
	})
	a.settingsOptionRow(i18n.T("settings.messageDensity"), i18n.T("settings.messageDensityHint"), func() {
		a.settingsSegmented([]settingsChoice{
			{"compact", i18n.T("settings.density.compact")},
			{"normal", i18n.T("settings.density.normal")},
			{"relaxed", i18n.T("settings.density.relaxed")},
		}, func() string { return a.messageDensity.Get() }, a.setMessageDensity)
	})

	ui.Text(i18n.T("settings.chatBackground")).Style(settingsSectionTitle)
	a.settingsOptionRow(i18n.T("settings.chatBackground"), i18n.T("settings.chatBackgroundHint"), func() {
		a.settingsSegmented([]settingsChoice{
			{"default", i18n.T("settings.chatBackground.default")},
			{"blue", i18n.T("settings.chatBackground.blue")},
			{"warm", i18n.T("settings.chatBackground.warm")},
			{"gray", i18n.T("settings.chatBackground.gray")},
		}, func() string { return a.chatBackground.Get() }, a.setChatBackground)
	})
	ui.Row().Style(settingsRowStyle).Children(func() {
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
			ui.Text(i18n.T("settings.localWallpaper")).Style(settingsLabel)
			ui.Text(i18n.T("settings.localWallpaperHint")).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
		})
		ui.Dynamic(func() {
			if a.localWallpaper.Get() {
				ui.Button(i18n.T("common.delete")).Style(s.Height(28)).OnClick(a.clearLocalWallpaper)
			}
			ui.Button(i18n.T("story.choosePhoto")).Style(s.Height(28)).OnClick(a.chooseLocalWallpaper)
		})
	})
	a.settingsActionRow(iconPhoto, i18n.T("cloudThemes.title"), func() string {
		if a.cfg.CloudThemeTitle != "" {
			return a.cfg.CloudThemeTitle
		}
		return i18n.T("cloudThemes.none")
	}, a.openCloudThemes)

	ui.Text(i18n.T("settings.motion")).Style(settingsSectionTitle)
	a.settingsThemeSharing()
	ui.Watch(func() bool { return a.reduceAnimations.Get() }, func(v, prev bool) {
		if v != prev {
			a.setReduceAnimations(v)
		}
	})
	ui.Row().Style(settingsRowStyle).Children(func() {
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
			ui.Text(i18n.T("settings.reduceAnimations")).Style(settingsLabel)
			ui.Text(i18n.T("settings.reduceAnimationsHint")).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
		})
		ui.Switch(a.reduceAnimations, "")
	})
	a.settingsOptionRow(i18n.T("settings.highContrast"), i18n.T("settings.highContrastHint"), func() {
		ui.Watch(func() bool { return a.highContrast.Get() }, func(v, prev bool) {
			if v != prev {
				a.setHighContrast(v)
			}
		})
		ui.Switch(a.highContrast, "")
	})
}

func (a *App) settingsAccentRow() {
	ui.Row().Style(settingsRowStyle).Children(func() {
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
			ui.Text(i18n.T("settings.themeColor")).Style(s.FontSize(14), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text), s.SingleLine(true))
			ui.Text(i18n.T("settings.themeColorHint")).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.LineHeight(1.4), s.MaxLines(2))
		})
		ui.Dynamic(func() {
			current := a.accent.Get()
			if current == "" {
				current = "#DDFB4C"
			}
			ui.Row().Style(s.NoShrink(true), s.Align(s.Center), s.Gap(4)).Children(func() {
				for _, preset := range theme.AccentPresets {
					preset := preset
					on := strings.EqualFold(current, preset.Hex)
					label := i18n.T("settings.accent." + accentPresetKey(preset.Hex))
					ring := s.Palette.Border
					if on {
						ring = s.Palette.Text
					}
					ui.Box().Style(
						s.Width(28), s.Height(28), s.Radius(14), s.Align(s.Center), s.Justify(s.Center),
						s.Cursor(s.CursorPointer), s.Background(s.Transparent),
						s.Hover(s.Background(theme.Hover)),
					).Label(label).Tooltip(label).Focusable().Role(ui.RoleRadio).Checked(on).Children(func() {
						ui.Box().Style(
							s.Width(17), s.Height(17), s.Radius(9),
							s.Background(theme.AccentSwatchColor(preset.Hex)),
							s.BorderWidth(2), s.BorderColor(ring),
						)
					}).OnClick(func() { a.setThemeAccent(preset.Hex) })
				}
			})
		})
	})
}

func normalizeAccentHex(value string) (string, bool) {
	value = strings.TrimSpace(value)
	if value == "" {
		return "", false
	}
	if !strings.HasPrefix(value, "#") {
		value = "#" + value
	}
	if len(value) != 7 {
		return "", false
	}
	for _, r := range value[1:] {
		if !((r >= '0' && r <= '9') || (r >= 'a' && r <= 'f') || (r >= 'A' && r <= 'F')) {
			return "", false
		}
	}
	return strings.ToUpper(value), true
}

func (a *App) applyCustomAccent() {
	hex, ok := normalizeAccentHex(a.accentCustomInput.Peek())
	if !ok {
		a.accentCustomErr.Set(i18n.T("settings.customColorInvalid"))
		return
	}
	a.accentCustomErr.Set("")
	a.accentCustomInput.Set(hex)
	a.setThemeAccent(hex)
}

func (a *App) settingsAccentCustomRow() {
	ui.Row().Style(settingsRowStyle).Children(func() {
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
			ui.Text(i18n.T("settings.customColor")).Style(settingsLabel)
			ui.Text(i18n.T("settings.customColorHint")).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
			ui.Show(func() bool { return a.accentCustomErr.Get() != "" }, func() {
				ui.Text(func() string { return a.accentCustomErr.Get() }).Style(s.FontSize(11), s.TextColor(s.Palette.Danger))
			})
		})
		ui.Row().Style(s.NoShrink(true), s.Align(s.Center), s.Gap(6)).Children(func() {
			ui.TextInput(a.accentCustomInput).
				Placeholder(i18n.T("settings.customColorPlaceholder")).
				MaxLength(7).
				OnSubmit(a.applyCustomAccent).
				Style(s.Width(96), s.Height(30), s.FontSize(12)).
				Label(i18n.T("settings.customColorPlaceholder"))
			ui.PrimaryButton(i18n.T("settings.apply")).Style(s.Height(30)).OnClick(a.applyCustomAccent)
		})
	})
}
