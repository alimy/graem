package appui

import (
	"fmt"
	"sort"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/i18n"
	"github.com/alimy/graem/internal/model"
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
	{"p2p_calls", "settings.privacy.p2p", "settings.privacy.p2pHint", iconPhone},
	{"added_by_phone", "settings.privacy.addedByPhone", "settings.privacy.addedByPhoneHint", iconInfo},
	{"bio", "settings.privacy.bio", "settings.privacy.bioHint", iconUser},
	{"birthday", "settings.privacy.birthday", "settings.privacy.birthdayHint", iconChart},
	{"saved_music", "settings.privacy.savedMusic", "settings.privacy.savedMusicHint", iconVolume},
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
		a.settingsActionRow(iconLock, i18n.T("settings.blockedUsers"), func() string {
			a.blockedRev.Get()
			count := 0
			for _, peer := range a.reg.Peers {
				if peer != nil && peer.Blocked {
					count++
				}
			}
			if count == 0 {
				return i18n.T("settings.blockedEmpty")
			}
			return i18n.Tf("settings.blockedCount", count)
		}, a.openBlockedUsers)
		a.settingsActionRow(iconLock, i18n.T("settings.passcode"), func() string {
			if a.passcodeEnabled.Get() {
				return i18n.T("settings.passcodeOn")
			}
			return i18n.T("settings.passcodeOff")
		}, a.openPasscodeDialog)
		ui.Row().Style(settingsRowStyle).Children(func() {
			ui.Icon(iconLock).Style(s.Width(20), s.Height(20), s.TextColor(s.Palette.TextMuted))
			ui.Column().Style(s.Grow(1), s.Gap(2), s.MinWidth(0)).Children(func() {
				ui.Text(i18n.T("settings.autoLock")).Style(settingsLabel)
				ui.Text(i18n.T("settings.autoLockHint")).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
			})
			ui.Dynamic(func() {
				ui.MenuButton(autoLockLabel(a.autoLock.Get()), func(m *ui.Menu) {
					styleMenu(m)
					for _, option := range autoLockOptions {
						option := option
						m.Item(autoLockLabel(option)).Radio(a.autoLock.Get() == option).
							OnClick(func() { a.setAutoLock(option) })
					}
				})
			})
		})
		ui.Row().Style(settingsRowStyle).Children(func() {
			ui.Icon(iconClock).Style(s.Width(20), s.Height(20), s.TextColor(s.Palette.TextMuted))
			ui.Text(i18n.T("settings.globalTTL")).Style(settingsLabel)
			ui.Dynamic(func() {
				ui.MenuButton(a.globalTTLLabel(), func(m *ui.Menu) {
					styleMenu(m)
					for _, option := range globalTTLOptions {
						option := option
						m.Item(globalTTLLabel(option)).Radio(a.globalTTL.Get() == option).
							OnClick(func() { a.setGlobalTTL(option) })
					}
				})
			})
		})
		a.settingsActionRow(iconHeart, i18n.T("settings.closeFriends"), func() string {
			count := 0
			for _, peer := range a.reg.Peers {
				if peer != nil && peer.IsCloseFriend {
					count++
				}
			}
			return i18n.Tf("settings.closeFriendsCount", count)
		}, a.openCloseFriends)
		a.settingsActionRow(iconLock, i18n.T("settings.twoStep"), func() string {
			if a.twoStepLoading.Get() {
				return i18n.T("settings.twoStep.checking")
			}
			if a.twoStepEnabled.Get() {
				return i18n.T("settings.twoStep.on")
			}
			return i18n.T("settings.twoStep.off")
		}, a.openTwoStepDialog)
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
				a.privacyAllow[setting.Key] = setting.Allow
				a.privacyDisallow[setting.Key] = setting.Disallow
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
	allow := a.privacyAllow[key]
	disallow := a.privacyDisallow[key]
	if value == "everybody" {
		allow = nil
	}
	if value == "nobody" {
		disallow = nil
	}
	go func() {
		err := a.service.SetPrivacy(key, value, allow, disallow)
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

type privacyExceptionUser struct {
	user model.PrivacyUser
	peer *model.Peer
}

type privacyExceptionsState struct {
	open   *ui.Signal[bool]
	mode   *ui.Signal[string]
	key    string
	users  []privacyExceptionUser
	allow  map[int64]*ui.Signal[bool]
	never  map[int64]*ui.Signal[bool]
	rev    *ui.Signal[int]
	saving *ui.Signal[bool]
	err    *ui.Signal[string]
}

func newPrivacyExceptionsState() privacyExceptionsState {
	return privacyExceptionsState{
		open:   ui.NewSignal(false),
		mode:   ui.NewSignal("allow"),
		allow:  map[int64]*ui.Signal[bool]{},
		never:  map[int64]*ui.Signal[bool]{},
		rev:    ui.NewSignal(0),
		saving: ui.NewSignal(false),
		err:    ui.NewSignal(""),
	}
}

func (a *App) openPrivacyExceptions(key string) {
	a.privacyExceptions.key = key
	mode := "allow"
	if a.privacyValues[key] == "everybody" {
		mode = "disallow"
	}
	a.privacyExceptions.mode.Set(mode)
	users := map[int64]privacyExceptionUser{}
	for _, peer := range a.reg.Peers {
		if peer == nil || peer.Kind != model.PeerUser || !peer.IsContact || peer.IsSelf {
			continue
		}
		users[peer.ID] = privacyExceptionUser{
			user: model.PrivacyUser{ID: peer.ID, AccessHash: peer.AccessHash, Title: peer.DisplayName()},
			peer: peer,
		}
	}
	for _, user := range append(append([]model.PrivacyUser(nil), a.privacyAllow[key]...), a.privacyDisallow[key]...) {
		if user.ID == 0 {
			continue
		}
		if _, ok := users[user.ID]; ok {
			continue
		}
		users[user.ID] = privacyExceptionUser{
			user: user,
			peer: a.reg.Peer(model.UserKey(user.ID)),
		}
	}
	list := make([]privacyExceptionUser, 0, len(users))
	for _, user := range users {
		list = append(list, user)
	}
	sort.SliceStable(list, func(i, j int) bool {
		return privacyExceptionName(list[i]) < privacyExceptionName(list[j])
	})
	a.privacyExceptions.users = list
	a.privacyExceptions.allow = map[int64]*ui.Signal[bool]{}
	a.privacyExceptions.never = map[int64]*ui.Signal[bool]{}
	for _, entry := range list {
		a.privacyExceptions.allow[entry.user.ID] = ui.NewSignal(containsPrivacyUser(a.privacyAllow[key], entry.user.ID))
		a.privacyExceptions.never[entry.user.ID] = ui.NewSignal(containsPrivacyUser(a.privacyDisallow[key], entry.user.ID))
	}
	a.privacyExceptions.err.Set("")
	a.privacyExceptions.rev.Update(func(v int) int { return v + 1 })
	a.privacyExceptions.open.Set(true)
}

func privacyExceptionName(entry privacyExceptionUser) string {
	if entry.peer != nil {
		return entry.peer.DisplayName()
	}
	if entry.user.Title != "" {
		return entry.user.Title
	}
	if entry.user.ID != 0 {
		return fmt.Sprintf("#%d", entry.user.ID)
	}
	return ""
}

func containsPrivacyUser(users []model.PrivacyUser, id int64) bool {
	for _, user := range users {
		if user.ID == id {
			return true
		}
	}
	return false
}

func (a *App) closePrivacyExceptions() {
	a.privacyExceptions.open.Set(false)
	a.privacyExceptions.saving.Set(false)
	a.privacyExceptions.err.Set("")
}

func (a *App) privacyExceptionsDialog() {
	ui.Dialog(a.privacyExceptions.open, func(panel ui.Element) {
		panel.Label(i18n.T("privacy.exceptions.title"))
		panel.Style(s.Width(s.Percent(92)), s.MaxWidth(480), s.Padding(20), s.Gap(10))
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Text(i18n.T("privacy.exceptions.title")).Style(
				s.FontSize(19), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text), s.Grow(1),
			)
			a.iconButton(iconClose, 32, a.closePrivacyExceptions)
		})
		ui.Text(i18n.T("privacy.exceptions.hint")).Style(
			s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.LineHeight(1.4),
		)
		ui.Dynamic(func() {
			a.privacyExceptions.rev.Get()
			mode := a.privacyExceptions.mode.Get()
			ui.Row().Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
				for _, choice := range []string{"allow", "disallow"} {
					value := choice
					label := i18n.T("privacy.alwaysAllow")
					if value == "disallow" {
						label = i18n.T("privacy.neverAllow")
					}
					ui.Box().Style(
						s.Grow(1), s.Height(32), s.Radius(6),
						s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer),
						s.Background(func() s.Color {
							if mode == value {
								return s.Palette.SurfacePressed
							}
							return s.Transparent
						}),
						s.Hover(s.Background(s.Palette.SurfaceHover)),
					).Label(label).Children(func() {
						ui.Text(label).Style(
							s.FontSize(12), s.FontWeight(s.Semibold),
							s.TextColor(func() s.Color {
								if mode == value {
									return s.Palette.Accent
								}
								return s.Palette.TextMuted
							}),
						)
					}).OnClick(func() { a.privacyExceptions.mode.Set(value) })
				}
			})
			if len(a.privacyExceptions.users) == 0 {
				ui.Column().Style(s.Width(s.Fill), s.Height(160), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
					ui.Text(i18n.T("privacy.exceptions.empty")).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
				})
				return
			}
			ui.ScrollView().Style(s.Width(s.Fill), s.Height(280)).Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.Gap(2)).Children(func() {
					for _, entry := range a.privacyExceptions.users {
						name := privacyExceptionName(entry)
						selected := a.privacyExceptions.allow[entry.user.ID]
						if mode == "disallow" {
							selected = a.privacyExceptions.never[entry.user.ID]
						}
						if selected == nil {
							continue
						}
						ui.Checkbox(selected, name).Style(s.Padding(6, 8)).Label(name)
					}
				})
			})
		})
		ui.Show(func() bool { return a.privacyExceptions.err.Get() != "" }, func() {
			ui.Text(func() string { return a.privacyExceptions.err.Get() }).Style(profileError)
		})
		ui.Row().Style(s.Width(s.Fill), s.Justify(s.End), s.Gap(8), s.PaddingTop(4)).Children(func() {
			ui.Button(i18n.T("common.cancel")).OnClick(a.closePrivacyExceptions)
			ui.PrimaryButton(i18n.T("common.save")).OnClick(a.savePrivacyExceptions)
		})
	})
}

func (a *App) savePrivacyExceptions() {
	if a.privacyExceptions.saving.Peek() {
		return
	}
	key := a.privacyExceptions.key
	base := a.privacyValues[key]
	allow := make([]model.PrivacyUser, 0, len(a.privacyExceptions.allow))
	never := make([]model.PrivacyUser, 0, len(a.privacyExceptions.never))
	for _, entry := range a.privacyExceptions.users {
		allowed := false
		if signal := a.privacyExceptions.allow[entry.user.ID]; signal != nil && signal.Peek() {
			allowed = true
		}
		forbidden := false
		if signal := a.privacyExceptions.never[entry.user.ID]; signal != nil && signal.Peek() {
			forbidden = true
		}
		if allowed && !forbidden {
			allow = append(allow, entry.user)
		}
		if forbidden {
			never = append(never, entry.user)
		}
	}
	if base == "everybody" {
		allow = nil
	}
	if base == "nobody" {
		never = nil
	}
	a.privacyExceptions.saving.Set(true)
	a.privacyExceptions.err.Set("")
	go func() {
		err := a.service.SetPrivacy(key, base, allow, never)
		a.postUI(func() {
			a.privacyExceptions.saving.Set(false)
			if err != nil {
				a.privacyExceptions.err.Set(err.Error())
				return
			}
			a.privacyAllow[key] = allow
			a.privacyDisallow[key] = never
			a.privacyRev.Update(func(v int) int { return v + 1 })
			a.closePrivacyExceptions()
			a.toast(i18n.T("privacy.exceptions.saved"))
		})
	}()
}

var globalTTLOptions = []int{0, 3600, 86400, 604800}

func globalTTLLabel(period int) string {
	switch period {
	case 3600:
		return i18n.T("settings.globalTTL.hour")
	case 86400:
		return i18n.T("settings.globalTTL.day")
	case 604800:
		return i18n.T("settings.globalTTL.week")
	default:
		return i18n.T("settings.globalTTL.off")
	}
}

func (a *App) globalTTLLabel() string {
	a.globalTTL.Get()
	return globalTTLLabel(a.globalTTL.Get())
}

func (a *App) loadGlobalTTL() {
	if a.service == nil || a.globalTTLLoading.Peek() || a.globalTTLLoaded {
		return
	}
	a.globalTTLLoading.Set(true)
	a.globalTTLErr.Set("")
	go func() {
		period, err := a.service.LoadDefaultHistoryTTL()
		a.postUI(func() {
			a.globalTTLLoading.Set(false)
			if err != nil {
				a.globalTTLErr.Set(err.Error())
				return
			}
			a.globalTTLLoaded = true
			a.globalTTL.Set(period)
		})
	}()
}

func (a *App) setGlobalTTL(period int) {
	if a.service == nil {
		return
	}
	go func() {
		err := a.service.SetDefaultHistoryTTL(period)
		a.postUI(func() {
			if err != nil {
				a.toast(i18n.T("business.failed") + ": " + err.Error())
				return
			}
			a.globalTTL.Set(period)
			a.toast(i18n.T("settings.globalTTL.saved"))
		})
	}()
}

var autoLockOptions = []int{0, 60, 300, 900, 3600}

func autoLockLabel(seconds int) string {
	switch seconds {
	case 60:
		return i18n.T("settings.autoLock.min1")
	case 300:
		return i18n.T("settings.autoLock.min5")
	case 900:
		return i18n.T("settings.autoLock.min15")
	case 3600:
		return i18n.T("settings.autoLock.hour")
	default:
		return i18n.T("settings.autoLock.off")
	}
}

func (a *App) setAutoLock(seconds int) {
	switch seconds {
	case 0, 60, 300, 900, 3600:
	default:
		seconds = 0
	}
	if a.cfg != nil {
		a.cfg.AutoLockSeconds = seconds
	}
	a.autoLock.Set(seconds)
	a.autoLockIdle = time.Time{}
	if a.hooks.SaveConfig != nil {
		_ = a.hooks.SaveConfig()
	}
}

func (a *App) checkAutoLock(active bool, now time.Time) {
	if active {
		a.autoLockIdle = time.Time{}
		return
	}
	if a.locked.Peek() || !a.passcodeEnabled.Peek() || a.autoLock.Peek() <= 0 {
		a.autoLockIdle = time.Time{}
		return
	}
	if a.autoLockIdle.IsZero() {
		a.autoLockIdle = now
		return
	}
	if now.Sub(a.autoLockIdle) < time.Duration(a.autoLock.Peek())*time.Second {
		return
	}
	a.autoLockIdle = time.Time{}
	a.lockPass.Set("")
	a.lockErr.Set("")
	a.locked.Set(true)
}
