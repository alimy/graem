package appui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/i18n"
)

type privacyEntry struct {
	key   string
	title string
	hint  string
	icon  *ui.SVG
}

var privacyRows = []privacyEntry{
	{"last_seen", "settings.privacy.lastSeen", "settings.privacy.lastSeenHint", iconClock},
	{"profile_photo", "settings.privacy.photo", "settings.privacy.photoHint", iconUser},
	{"calls", "settings.privacy.calls", "settings.privacy.callsHint", iconPhone},
	{"phone_number", "settings.privacy.phone", "settings.privacy.phoneHint", iconInfo},
	{"groups", "settings.privacy.groups", "settings.privacy.groupsHint", iconNetwork},
	{"voice_messages", "settings.privacy.voice", "settings.privacy.voiceHint", iconVolume},
	{"forwards", "settings.privacy.forwards", "settings.privacy.forwardsHint", iconForward},
}

var privacyModes = []string{"everybody", "contacts", "nobody"}

func (a *App) settingsPrivacy() {
	ui.Text(i18n.T("settings.privacy")).Style(settingsTitle)
	ui.Dynamic(func() {
		a.privacyLoading.Get()
		a.privacyErr.Get()
		a.privacyRev.Get()
		if a.privacyLoading.Get() {
			ui.Row().Style(s.Width(s.Fill), s.Height(120), s.Align(s.Center), s.Justify(s.Center), s.Gap(8)).Children(func() {
				ui.Spinner()
				ui.Text(i18n.T("settings.privacy.loading")).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
			})
			return
		}
		if errText := a.privacyErr.Get(); errText != "" {
			ui.Column().Style(s.Width(s.Fill), s.Height(140), s.Align(s.Center), s.Justify(s.Center), s.Gap(8)).Children(func() {
				ui.Text(i18n.T("settings.privacy.error")).Style(s.FontSize(12), s.TextColor(s.Palette.Danger))
				ui.Text(errText).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.MaxLines(2), s.MaxWidth(420))
				ui.Button(i18n.T("common.retry")).Style(s.Height(28)).OnClick(func() {
					a.privacyLoaded = false
					a.loadPrivacy()
				})
			})
			return
		}
		ui.Text(i18n.T("settings.privacy.whoCan")).Style(settingsSectionTitle)
		for _, row := range privacyRows {
			a.privacyRow(row)
		}
		ui.Text(i18n.T("settings.security")).Style(settingsSectionTitle)
		a.settingsActionRow(iconLock, i18n.T("settings.passcode"), func() string {
			if a.passcodeEnabled.Get() {
				return i18n.T("settings.passcodeOn")
			}
			return i18n.T("settings.passcodeOff")
		}, a.openPasscodeDialog)
	})
}

func (a *App) privacyRow(row privacyEntry) {
	value := a.privacyValues[row.key]
	ui.Row().Style(settingsRowStyle).Children(func() {
		ui.Icon(row.icon).Style(s.Width(20), s.Height(20), s.TextColor(s.Palette.TextMuted))
		ui.Column().Style(s.Grow(1), s.Gap(2), s.MinWidth(0)).Children(func() {
			ui.Text(i18n.T(row.title)).Style(s.FontSize(14), s.TextColor(s.Palette.Text), s.SingleLine(true))
			ui.Text(i18n.T(row.hint)).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.MaxLines(2))
		})
		ui.MenuButton(privacyModeLabel(value), func(m *ui.Menu) {
			styleMenu(m)
			for _, mode := range privacyModes {
				choice := mode
				m.Item(i18n.T("settings.privacy." + choice)).
					Radio(value == choice).
					OnClick(func() { a.setPrivacy(row.key, choice) })
			}
		}).Label(i18n.T(row.title)).Tooltip(i18n.T(row.title))
	}).Label(i18n.T(row.title)).Focusable()
}

func privacyModeLabel(value string) string {
	switch value {
	case "everybody", "contacts", "nobody":
		return i18n.T("settings.privacy." + value)
	default:
		return i18n.T("settings.privacy.custom")
	}
}

func (a *App) loadPrivacy() {
	if a.privacyLoading.Peek() || a.privacyLoaded {
		return
	}
	a.privacyLoading.Set(true)
	a.privacyErr.Set("")
	go func() {
		settings, err := a.service.LoadPrivacy()
		a.postUI(func() {
			a.privacyLoading.Set(false)
			if err != nil {
				a.privacyErr.Set(err.Error())
				return
			}
			for _, setting := range settings {
				a.privacyValues[setting.Key] = setting.Value
			}
			a.privacyLoaded = true
			a.privacyErr.Set("")
			a.privacyRev.Update(func(v int) int { return v + 1 })
		})
	}()
}

func (a *App) setPrivacy(key, value string) {
	old := a.privacyValues[key]
	if old == value {
		return
	}
	a.privacyValues[key] = value
	a.privacyRev.Update(func(v int) int { return v + 1 })
	go func() {
		err := a.service.SetPrivacy(key, value)
		a.postUI(func() {
			if err == nil {
				a.toast(i18n.T("settings.privacy.saved"))
				return
			}
			if a.privacyValues[key] == value {
				a.privacyValues[key] = old
				a.privacyRev.Update(func(v int) int { return v + 1 })
			}
			a.toast(i18n.T("settings.privacy.saveFailed"))
		})
	}()
}
