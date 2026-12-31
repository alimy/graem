package appui

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/i18n"
	"github.com/alimy/graem/internal/model"
)

func notifyDefaultKindLabel(kind string) string {
	switch kind {
	case "groups":
		return i18n.T("settings.notifications.groups")
	case "channels":
		return i18n.T("settings.notifications.channels")
	default:
		return i18n.T("settings.notifications.privateChats")
	}
}

func (a *App) ensureNotifyDefaultsLoaded() {
	if a.defaultNotifyLoaded || a.defaultNotifyLoading.Peek() {
		return
	}
	a.loadNotifyDefaults()
}

func (a *App) loadNotifyDefaults() {
	if a.service == nil {
		return
	}
	a.defaultNotifyLoading.Set(true)
	a.defaultNotifyErr.Set("")
	go func() {
		defaults, err := a.service.LoadNotifyDefaults()
		a.postUI(func() {
			a.defaultNotifyLoading.Set(false)
			if err != nil {
				a.defaultNotifyErr.Set(err.Error())
				return
			}
			a.defaultNotifyLoaded = true
			if defaults.Users.Sound || defaults.Groups.Sound || defaults.Channels.Sound {
				defaults.Users.SoundSet = true
				defaults.Groups.SoundSet = true
				defaults.Channels.SoundSet = true
			}
			a.defaultNotifyData.Set(&defaults)
		})
	}()
}

func (a *App) retryNotifyDefaults() {
	a.defaultNotifyLoaded = false
	a.loadNotifyDefaults()
}

func (a *App) saveNotifyDefault(kind string, settings model.NotifySettings) {
	data := a.defaultNotifyData.Peek()
	if data == nil {
		return
	}
	settings.SoundSet = true
	copy := *data
	copy.Set(kind, settings)
	a.defaultNotifyData.Set(&copy)
	if a.service != nil {
		a.service.SetNotifyDefault(kind, settings)
	}
}

func notifyDefaultMuteLabel(settings model.NotifySettings) string {
	d := model.NewDialog(nil)
	d.Muted = !settings.MuteUntil.IsZero() && settings.MuteUntil.After(time.Now())
	d.MuteUntil = settings.MuteUntil
	return notifyMuteLabel(d)
}

func (a *App) defaultNotifyMuteMenu(m *ui.Menu, kind string) {
	data := a.defaultNotifyData.Peek()
	if m == nil || data == nil {
		return
	}
	settings := data.Get(kind)
	d := model.NewDialog(nil)
	d.Muted = !settings.MuteUntil.IsZero() && settings.MuteUntil.After(time.Now())
	d.MuteUntil = settings.MuteUntil
	current, until := notifyPresetState(d)
	if current < 0 {
		m.Item(i18n.Tf("chat.notifications.until", i18n.DateLabel(until, time.Now()))).Disabled(true)
		m.Separator()
	}
	for i := range notifyMutePresets {
		index := i
		m.Item(i18n.T("chat.notifications." + notifyMutePresets[i].key)).
			Radio(current == i).
			OnClick(func() { a.setDefaultNotifyPreset(kind, index) })
	}
}

func (a *App) setDefaultNotifyPreset(kind string, index int) {
	data := a.defaultNotifyData.Peek()
	if data == nil {
		return
	}
	settings := data.Get(kind)
	settings.MuteUntil = notifyPresetUntil(index)
	a.saveNotifyDefault(kind, settings)
}

func (a *App) openDefaultNotifyDialog(kind string) {
	data := a.defaultNotifyData.Peek()
	if data == nil {
		return
	}
	settings := data.Get(kind)
	a.defaultNotifyKind = kind
	a.defaultNotifyApplying = true
	a.defaultNotifyPreviews.Set(settings.ShowPreviews)
	a.defaultNotifySound.Set(settings.Sound)
	a.defaultNotifyApplying = false
	a.defaultNotifyOpen.Set(true)
}

func (a *App) closeDefaultNotifyDialog() {
	a.defaultNotifyOpen.Set(false)
}

func (a *App) applyDefaultNotifyToggles() {
	if a.defaultNotifyApplying {
		return
	}
	data := a.defaultNotifyData.Peek()
	if data == nil {
		return
	}
	kind := a.defaultNotifyKind
	settings := data.Get(kind)
	previews := a.defaultNotifyPreviews.Peek()
	sound := a.defaultNotifySound.Peek()
	if settings.ShowPreviews == previews && settings.Sound == sound {
		return
	}
	settings.ShowPreviews = previews
	settings.Sound = sound
	a.saveNotifyDefault(kind, settings)
}

func (a *App) notifyDefaultsSection() {
	a.ensureNotifyDefaultsLoaded()
	ui.Text(i18n.T("settings.notifications.defaults")).Style(settingsSectionTitle)
	ui.Text(i18n.T("settings.notifications.defaultsHint")).Style(settingsPageNote)
	ui.Dynamic(func() {
		a.defaultNotifyLoading.Get()
		a.defaultNotifyErr.Get()
		a.defaultNotifyData.Get()
		if a.defaultNotifyLoading.Peek() {
			ui.Row().Style(s.Width(s.Fill), s.Height(64), s.Align(s.Center), s.Justify(s.Center), s.Gap(8)).Children(func() {
				ui.Spinner()
				ui.Text(i18n.T("chats.loading")).Style(searchHintText)
			})
			return
		}
		if errText := a.defaultNotifyErr.Get(); errText != "" {
			ui.Row().Style(s.Width(s.Fill), s.Padding(8, 12), s.Align(s.Center), s.Gap(8)).Children(func() {
				ui.Text(i18n.T("settings.notifications.defaultFailed")).Style(s.FontSize(12), s.TextColor(s.Palette.Danger), s.Grow(1))
				ui.Button(i18n.T("common.retry")).Style(s.Height(28)).OnClick(a.retryNotifyDefaults)
			})
			return
		}
		data := a.defaultNotifyData.Get()
		if data == nil {
			return
		}
		kinds := []struct {
			kind string
			icon *ui.SVG
		}{
			{"users", iconUser},
			{"groups", iconInfo},
			{"channels", iconNetwork},
		}
		for _, item := range kinds {
			kind := item.kind
			a.settingsActionRow(item.icon, notifyDefaultKindLabel(kind), func() string {
				return notifyDefaultMuteLabel(data.Get(kind))
			}, func() { a.openDefaultNotifyDialog(kind) })
		}
	})
}

func (a *App) defaultNotifyDialog() {
	ui.Dialog(a.defaultNotifyOpen, func(panel ui.Element) {
		panel.Label(i18n.T("settings.notifications.defaults"))
		panel.Style(
			s.Width(s.Percent(92)), s.MaxWidth(520),
			s.Padding(20), s.Gap(10),
		)
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Text(i18n.T("settings.notifications.defaults")).Style(
				s.FontSize(19), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text), s.Grow(1),
			)
			a.iconButton(iconClose, 32, a.closeDefaultNotifyDialog)
		})
		ui.Text(notifyDefaultKindLabel(a.defaultNotifyKind)).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
		ui.Dynamic(func() {
			ui.Row().Style(
				settingsRowStyle, s.Cursor(s.CursorPointer),
				s.Hover(s.Background(s.Palette.SurfaceHover)),
			).Menu(func(m *ui.Menu) {
				styleMenu(m)
				a.defaultNotifyMuteMenu(m, a.defaultNotifyKind)
			}).Children(func() {
				ui.Text(i18n.T("chat.notifications.mute")).Style(settingsLabel)
				ui.Text(func() string {
					data := a.defaultNotifyData.Get()
					if data == nil {
						return ""
					}
					return notifyDefaultMuteLabel(data.Get(a.defaultNotifyKind))
				}).Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
				ui.Icon(iconDown).Style(s.Width(14), s.Height(14), s.TextColor(s.Palette.TextMuted))
			})
		})
		ui.Row().Style(settingsRowStyle).Children(func() {
			ui.Column().Style(s.Grow(1), s.Gap(2), s.MinWidth(0)).Children(func() {
				ui.Text(i18n.T("chat.notifications.previews")).Style(settingsLabel)
				ui.Text(i18n.T("chat.notifications.previewsHint")).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
			})
			ui.Switch(a.defaultNotifyPreviews, "")
		})
		ui.Row().Style(settingsRowStyle).Children(func() {
			ui.Column().Style(s.Grow(1), s.Gap(2), s.MinWidth(0)).Children(func() {
				ui.Text(i18n.T("chat.notifications.sound")).Style(settingsLabel)
				ui.Text(i18n.T("chat.notifications.soundHint")).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
			})
			ui.Switch(a.defaultNotifySound, "")
		})
		ui.Watch(func() bool { return a.defaultNotifyPreviews.Get() }, func(v, prev bool) {
			if v != prev && !a.defaultNotifyApplying {
				a.applyDefaultNotifyToggles()
			}
		})
		ui.Watch(func() bool { return a.defaultNotifySound.Get() }, func(v, prev bool) {
			if v != prev && !a.defaultNotifyApplying {
				a.applyDefaultNotifyToggles()
			}
		})
		ui.Row().Style(s.Width(s.Fill), s.Justify(s.End), s.PaddingTop(4)).Children(func() {
			ui.PrimaryButton(i18n.T("common.close")).OnClick(a.closeDefaultNotifyDialog)
		})
	})
}
