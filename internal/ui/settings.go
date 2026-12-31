package appui

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/config"
	"github.com/alimy/graem/internal/i18n"
	"github.com/alimy/graem/internal/model"
	"github.com/alimy/graem/internal/theme"
)

var (
	settingsPageStyle = s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Background))
	settingsNavStyle  = s.Of(
		s.Width(theme.SettingsNavWidth), s.Height(s.Fill), s.NoShrink(true),
		s.Background(theme.Paper2),
		s.BorderWidth(0, 0, 0, 1), s.BorderColor(s.Palette.Border),
	)
	settingsHeader   = s.Of(s.Height(theme.HeaderHeight), s.PaddingX(10), s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8))
	settingsContent  = s.Of(s.Grow(1), s.Width(s.Fill), s.Padding(18, 26, 24, 26), s.Gap(0))
	settingsTitle    = s.Of(s.FontSize(22), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text), s.PaddingBottom(6))
	settingsPageNote = s.Of(s.FontSize(12.5), s.TextColor(s.Palette.TextMuted), s.LineHeight(1.45), s.PaddingBottom(10))
	settingsRowStyle = s.Of(
		s.Width(s.Fill), s.MinHeight(52), s.Padding(11, 0),
		s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(14),
		s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border),
	)
	settingsLabel        = s.Of(s.FontSize(14), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text), s.SingleLine(true), s.Grow(1))
	settingsValue        = s.Of(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.MaxLines(2))
	settingsSectionTitle = s.Of(s.FontSize(11), s.FontWeight(s.Semibold), s.TextColor(s.Palette.TextMuted), s.Padding(24, 0, 6, 0))
	settingsSearchStyle  = s.Of(
		s.Width(s.Fill), s.Height(32), s.PaddingX(10), s.FontSize(12), s.Radius(7),
		s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
	)
	navRowStyle = s.Of(
		s.Width(s.Fill), s.Height(34), s.PaddingX(8), s.Margin(1, 0),
		s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(10),
		s.BorderWidth(0), s.Radius(6), s.Cursor(s.CursorPointer),
		s.Hover(s.Background(theme.Hover)),
	)
	navGroupStyle = s.Of(s.FontSize(11), s.FontWeight(s.Semibold), s.TextColor(s.Palette.TextMuted), s.Padding(16, 8, 4, 8))
)

type settingsSectionDef struct {
	id    string
	label string
	icon  *ui.SVG
}

type settingsSectionGroup struct {
	label string
	ids   []string
}

var settingsSectionDefs = []settingsSectionDef{
	{"account", "settings.account", iconUser},
	{"look", "settings.appearance", iconTheme},
	{"notifications", "settings.notifications", iconBell},
	{"privacy", "settings.privacy", iconLock},
	{"chat", "settings.chat", iconEmoji},
	{"devices", "settings.devices", iconLaptop},
	{"calls", "settings.calls", iconPhone},
	{"websites", "settings.websites", iconNetwork},
	{"passkeys", "settings.passkeys", iconLock},
	{"stickers", "settings.stickers", iconEmoji},
	{"data", "settings.data", iconArchive},
	{"business", "settings.business", iconInfo},
	{"stars", "settings.stars", iconHeart},
	{"power", "settings.power", iconPower},
	{"advanced", "settings.advanced", iconSettings},
	{"about", "settings.about", iconInfo},
}

var settingsSectionGroups = []settingsSectionGroup{
	{"", []string{"account", "look", "notifications", "privacy", "chat"}},
	{"settings.group.devices", []string{"devices", "calls", "websites", "passkeys", "stickers", "data"}},
	{"settings.group.advanced", []string{"business", "stars", "power", "advanced"}},
	{"", []string{"about"}},
}

func settingsSectionByID(id string) (settingsSectionDef, bool) {
	for _, def := range settingsSectionDefs {
		if def.id == id {
			return def, true
		}
	}
	return settingsSectionDef{}, false
}

func (a *App) settingsView() {
	ui.Row().Style(settingsPageStyle).Children(func() {
		a.settingsSidebar(true)
		ui.ScrollView().Style(s.Grow(1), s.Height(s.Fill)).Children(func() {
			a.settingsPages()
		})
	})
}

func (a *App) settingsPages() {
	ui.Column().Style(settingsContent).Children(func() {
		ui.DynamicOn(func() string { return a.settingsPage.Get() }, func(page string) {
			switch page {
			case "look":
				a.settingsAppearance()
			case "stars":
				a.settingsStars()
			case "business":
				a.settingsBusiness()
			case "notifications":
				a.settingsNotifications()
			case "chat":
				a.settingsChat()
			case "stickers":
				a.settingsStickers()
			case "websites":
				a.settingsWebsites()
			case "passkeys":
				a.settingsPasskeys()
			case "power":
				a.settingsPower()
			case "privacy":
				a.settingsPrivacy()
			case "devices":
				a.settingsDevices()
			case "calls":
				a.settingsCalls()
			case "data":
				a.settingsData()
			case "advanced":
				a.settingsAdvanced()
			case "about":
				a.settingsAbout()
			default:
				a.settingsAccount()
			}
		})
	})
}

func (a *App) settingsWindowView() {
	c := ui.Current()
	a.settingsCtx = c
	theme.ApplyAccent(c, a.cfg.Theme, a.cloudAccent())
	a.applyMotion(c)
	c.SetZoom(float32(a.cfg.UIScale))
	ui.Shortcut(0, ui.KeyEscape, a.closeSettings)
	ui.Column().Style(settingsPageStyle).Children(func() {
		a.settingsTitleBar()
		ui.Row().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0), s.Align(s.Stretch)).Children(func() {
			a.settingsSidebar(false)
			ui.ScrollView().Style(s.Grow(1), s.Height(s.Fill)).Children(func() {
				a.settingsPages()
			})
		})
	})
	a.profileDialog()
	ui.Show(func() bool { return a.cropInSettings.Get() }, func() { a.cropDialog() })
	a.proxyDialog()
	a.proxyImportDialog()
	a.passcodeDialog()
	a.twoStepDialog()
	a.privacyExceptionsDialog()
	a.cloudThemesDialog()
}

func (a *App) settingsTitleBar() {
	a.auxWindowTitleBar(i18n.T("settings.title"), a.closeSettings)
}

func (a *App) settingsSidebar(showBack bool) {
	ui.Column().Style(settingsNavStyle).Children(func() {
		if showBack {
			ui.Row().Style(settingsHeader).Children(func() {
				a.iconButton(iconBack, 32, a.closeSettings)
				ui.Text(i18n.T("settings.title")).Style(s.FontSize(16), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text), s.Grow(1))
			})
		} else {
			ui.Box().Style(s.Height(10))
		}
		ui.Box().Style(s.Padding(4, 8, 8, 8)).Children(func() {
			ui.TextInput(a.settingsQuery).
				Placeholder(i18n.T("settings.search")).
				Label(i18n.T("settings.search")).
				Style(settingsSearchStyle)
		})
		ui.ScrollView().Style(s.Grow(1), s.MinHeight(0)).Children(func() {
			ui.Dynamic(func() {
				query := strings.ToLower(strings.TrimSpace(a.settingsQuery.Get()))
				found := 0
				for _, group := range settingsSectionGroups {
					items := make([]settingsSectionDef, 0, len(group.ids))
					for _, id := range group.ids {
						def, ok := settingsSectionByID(id)
						if !ok {
							continue
						}
						label := i18n.T(def.label)
						if query != "" && !strings.Contains(strings.ToLower(label), query) {
							continue
						}
						items = append(items, def)
					}
					if len(items) == 0 {
						continue
					}
					if group.label != "" && query == "" {
						ui.Text(i18n.T(group.label)).Style(navGroupStyle)
					} else if group.label == "settings.group.advanced" && query == "" {
						ui.Box().Style(s.Height(8))
					}
					ui.Column().Style(s.Padding(0, 4, 2, 4)).Children(func() {
						for _, def := range items {
							a.settingsNavItem(def)
							found++
						}
					})
				}
				if found == 0 {
					ui.Text(i18n.T("settings.noResults")).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.Padding(12, 10))
				}
			})
		})
		ui.Row().Style(s.Padding(10, 10, 12, 12), s.Gap(7), s.Align(s.Center)).Children(func() {
			ui.Box().Style(s.Width(6), s.Height(6), s.Radius(3), s.Background(theme.Good))
			ui.Text("Graem "+config.Version).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.NoWrap(true), s.Shrink(1), s.MinWidth(0))
		})
	})
}

func (a *App) settingsNavItem(def settingsSectionDef) {
	label := i18n.T(def.label)
	active := func() bool { return a.settingsPage.Get() == def.id }
	el := ui.Row().Style(navRowStyle,
		s.Background(func() s.Color {
			if active() {
				return s.Palette.Text.Alpha(0.06)
			}
			return s.Transparent
		}),
	).Children(func() {
		ui.Icon(def.icon).Style(s.Width(15), s.Height(15), s.TextColor(func() s.Color {
			if active() {
				return s.Palette.Text
			}
			return s.Palette.TextMuted
		}))
		ui.Text(label).Style(
			s.FontSize(13), s.TextColor(func() s.Color {
				if active() {
					return s.Palette.Text
				}
				return s.Palette.TextMuted
			}),
			s.FontWeight(func() s.Weight {
				if active() {
					return s.Semibold
				}
				return s.Regular
			}),
			s.SingleLine(true), s.Grow(1),
		)
	}).Label(label).Tooltip(label).Focusable().Role(ui.RoleButton)
	el.OnClick(func() {
		a.settingsQuery.Set("")
		a.settingsPage.Set(def.id)
		a.loadSettingsPage(def.id)
	})
}

func (a *App) loadSettingsPage(id string) {
	switch id {
	case "data":
		a.refreshCacheStats()
	case "privacy":
		a.loadPrivacy()
		a.loadTwoStepState()
		a.loadGlobalTTL()
	case "devices":
		a.loadAuthorizations()
	case "websites":
		a.loadWebAuthorizations()
	case "passkeys":
		a.loadTwoStepState()
	case "stickers":
		a.openStickerTab()
	case "stars":
		a.loadStars()
	case "business":
		a.loadBusinessLinks()
	}
}

func (a *App) settingsAccount() {
	ui.Text(i18n.T("settings.account")).Style(settingsTitle)
	ui.Row().Style(s.Align(s.Center), s.Gap(14), s.PaddingBottom(12)).Children(func() {
		ui.Dynamic(func() {
			self := a.reg.Self
			if self == nil {
				return
			}
			a.avatarView(self, 72)
		})
		ui.Column().Style(s.Gap(3)).Children(func() {
			if self := a.reg.Self; self != nil {
				ui.Text(func() string { self.Sig.Get(); return self.DisplayName() }).Style(s.FontSize(18), s.FontWeight(s.Semibold))
				ui.Text(func() string {
					self.Sig.Get()
					if self.Username != "" {
						return "@" + self.Username
					}
					return self.Phone
				}).Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
			}
		})
	})
	ui.Row().Style(settingsRowStyle).Children(func() {
		ui.Text(i18n.T("settings.editProfile")).Style(settingsLabel)
		ui.Button(i18n.T("common.edit")).OnClick(a.openProfileEditor)
	})
	ui.Row().Style(settingsRowStyle).Children(func() {
		ui.Text(i18n.T("story.add")).Style(settingsLabel)
		ui.Button(i18n.T("story.addAction")).OnClick(a.openStoryPostDialog)
	})
	ui.Row().Style(settingsRowStyle).Children(func() {
		ui.Text(i18n.T("story.archive")).Style(settingsLabel)
		ui.Button(i18n.T("story.archiveOpen")).OnClick(a.openStoryArchive)
	})
	a.settingsValueRow(i18n.T("settings.name"), a.selfName())
	a.settingsValueRow(i18n.T("settings.username"), a.selfUsername())
	a.settingsValueRow(i18n.T("settings.phone"), a.selfPhone())
	a.settingsValueRow(i18n.T("settings.bio"), a.selfBio())
}

func (a *App) selfName() string {
	if self := a.reg.Self; self != nil {
		return self.DisplayName()
	}
	return ""
}

func (a *App) selfUsername() string {
	if self := a.reg.Self; self != nil && self.Username != "" {
		return "@" + self.Username
	}
	return ""
}

func (a *App) selfPhone() string {
	if self := a.reg.Self; self != nil {
		return self.Phone
	}
	return ""
}

func (a *App) selfBio() string {
	if self := a.reg.Self; self != nil {
		return self.Bio
	}
	return ""
}

func (a *App) settingsNotifications() {
	ui.Text(i18n.T("settings.notifications")).Style(settingsTitle)
	ui.Watch(func() bool { return a.notifications.Get() }, func(v, prev bool) {
		if v != prev {
			a.setNotifications(v)
		}
	})
	ui.Row().Style(settingsRowStyle).Children(func() {
		ui.Text(i18n.T("settings.notifications.desktop")).Style(settingsLabel)
		ui.Switch(a.notifications, "")
	})
	ui.Watch(func() bool { return a.notificationSound.Get() }, func(v, prev bool) {
		if v != prev {
			a.setNotificationSound(v)
		}
	})
	ui.Row().Style(settingsRowStyle).Children(func() {
		ui.Text(i18n.T("settings.notifications.sound")).Style(settingsLabel)
		ui.Switch(a.notificationSound, "")
	})
	ui.Watch(func() bool { return a.notificationPreviews.Get() }, func(v, prev bool) {
		if v != prev {
			a.setNotificationPreviews(v)
		}
	})
	a.settingsOptionRow(i18n.T("chat.notifications.previews"), i18n.T("chat.notifications.previewsHint"), func() {
		ui.Switch(a.notificationPreviews, "")
	})
	ui.Text(i18n.T("settings.notifications.hint")).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.Padding(8))

	a.notifyDefaultsSection()
	a.ensureReactionsNotifyLoaded()
	ui.Text(i18n.T("settings.notifications.reactions")).Style(settingsSectionTitle)
	ui.Text(i18n.T("settings.notifications.reactionsHint")).Style(settingsPageNote)
	ui.Watch(func() bool { return a.reactionPreviews.Get() }, func(v, prev bool) {
		if v != prev && !a.reactionApplying && a.reactionNotifyLoaded && a.reactionNotify.Peek().ShowPreviews != v {
			a.setReactionNotifyPreviews(v)
		}
	})
	ui.Dynamic(func() {
		a.reactionNotifyLoading.Get()
		a.reactionNotifyErr.Get()
		a.reactionNotify.Get()
		if a.reactionNotifyLoading.Peek() {
			ui.Row().Style(s.Width(s.Fill), s.Height(64), s.Align(s.Center), s.Justify(s.Center), s.Gap(8)).Children(func() {
				ui.Spinner()
				ui.Text(i18n.T("chats.loading")).Style(searchHintText)
			})
			return
		}
		if errText := a.reactionNotifyErr.Get(); errText != "" {
			ui.Row().Style(s.Width(s.Fill), s.Padding(8, 12), s.Align(s.Center), s.Gap(8)).Children(func() {
				ui.Text(i18n.T("settings.notifications.reactionFailed")).Style(s.FontSize(12), s.TextColor(s.Palette.Danger), s.Grow(1))
				ui.Button(i18n.T("common.retry")).Style(s.Height(28)).OnClick(a.retryReactionsNotify)
			})
			return
		}
		data := a.reactionNotify.Get()
		options := a.reactionNotifyOptions()
		a.settingsOptionRow(i18n.T("settings.notifications.reactionMessages"), "", func() {
			a.settingsSegmented(options, func() string { return data.MessagesFrom.String() }, func(value string) {
				a.setReactionNotifyFrom("messages", value)
			})
		})
		a.settingsOptionRow(i18n.T("settings.notifications.reactionStories"), "", func() {
			a.settingsSegmented(options, func() string { return data.StoriesFrom.String() }, func(value string) {
				a.setReactionNotifyFrom("stories", value)
			})
		})
		a.settingsOptionRow(i18n.T("settings.notifications.reactionPolls"), "", func() {
			a.settingsSegmented(options, func() string { return data.PollVotesFrom.String() }, func(value string) {
				a.setReactionNotifyFrom("polls", value)
			})
		})
		a.settingsOptionRow(i18n.T("settings.notifications.reactionPreviews"), i18n.T("settings.notifications.reactionPreviewsHint"), func() {
			ui.Switch(a.reactionPreviews, "")
		})
	})
}

func (a *App) settingsChat() {
	ui.Text(i18n.T("settings.chat")).Style(settingsTitle)
	ui.Text(i18n.T("settings.chatHint")).Style(settingsPageNote)
	ui.Text(i18n.T("settings.language")).Style(settingsSectionTitle)
	a.languageRow("en", "English")
	a.languageRow("zh", "中文")
	ui.Text(i18n.T("settings.translation")).Style(settingsSectionTitle)
	ui.Row().Style(settingsRowStyle).Children(func() {
		ui.Text(i18n.T("settings.translateTo")).Style(settingsLabel)
		ui.Dynamic(func() {
			ui.MenuButton(a.translateLanguageLabel(), a.translateLanguageMenu)
		})
	})
	ui.Watch(func() bool { return a.sendOnEnter.Get() }, func(v, prev bool) {
		if v != prev {
			a.setSendOnEnter(v)
		}
	})
	ui.Row().Style(settingsRowStyle).Children(func() {
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
			ui.Text(i18n.T("settings.sendOnEnter")).Style(settingsLabel)
			ui.Text(i18n.T("settings.sendOnEnterHint")).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
		})
		ui.Switch(a.sendOnEnter, "")
	})
	a.ensureContentSettingsLoaded()
	ui.Watch(func() bool { return a.sensitiveContent.Get() }, func(v, prev bool) {
		if v != prev {
			a.setSensitiveContent(v)
		}
	})
	a.sensitiveContentSection()
}

func (a *App) themeRow(mode, label string) {
	ui.Row().Style(settingsRowStyle).Children(func() {
		ui.Text(label).Style(settingsLabel)
		ui.Show(func() bool { return a.themeMode.Get() == mode }, func() {
			ui.Icon(iconCheck).Style(s.Width(17), s.Height(17), s.TextColor(s.Palette.Accent))
		})
	}).OnClick(func() {
		a.setTheme(mode)
	})
}

func (a *App) languageRow(lang, label string) {
	ui.Row().Style(settingsRowStyle).Children(func() {
		ui.Text(label).Style(settingsLabel)
		ui.Show(func() bool { return a.language.Get() == lang }, func() {
			ui.Icon(iconCheck).Style(s.Width(17), s.Height(17), s.TextColor(s.Palette.Accent))
		})
	}).OnClick(func() {
		a.setLanguage(lang)
	})
}

func (a *App) settingsAdvanced() {
	ui.Text(i18n.T("settings.advanced")).Style(settingsTitle)
	ui.Text(i18n.T("settings.connection")).Style(settingsSectionTitle)
	a.settingsActionRow(iconNetwork, i18n.T("settings.connectionType"), a.proxyLabel, a.openProxySettings)
	ui.Text(i18n.T("proxy.aboutShort")).Style(
		s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.Padding(4, 12, 10, 12),
	)
	ui.Text(i18n.T("settings.security")).Style(settingsSectionTitle)
	a.settingsActionRow(iconLock, i18n.T("settings.passcode"), func() string {
		if a.passcodeEnabled.Get() {
			return i18n.T("settings.passcodeOn")
		}
		return i18n.T("settings.passcodeOff")
	}, a.openPasscodeDialog)
	ui.Text(i18n.T("settings.autoDownload")).Style(settingsSectionTitle)
	a.autoDownloadRow(a.autoPrivate, i18n.T("settings.autoDownload.private"))
	a.autoDownloadRow(a.autoGroups, i18n.T("settings.autoDownload.groups"))
	a.autoDownloadRow(a.autoChannels, i18n.T("settings.autoDownload.channels"))
	a.autoDownloadRow(a.autoPhotos, i18n.T("settings.autoDownload.photos"))
	a.autoDownloadRow(a.autoVideos, i18n.T("settings.autoDownload.videos"))
	a.autoDownloadRow(a.autoFiles, i18n.T("settings.autoDownload.files"))
	a.autoDownloadRow(a.autoAudio, i18n.T("settings.autoDownload.audio"))
	ui.Row().Style(settingsRowStyle).Children(func() {
		ui.Text(i18n.T("settings.autoDownload.maxSize")).Style(settingsLabel)
		ui.Dynamic(func() {
			ui.MenuButton(autoDownloadSizeLabel(a.autoMaxMB.Get()), func(m *ui.Menu) {
				styleMenu(m)
				for _, size := range autoDownloadSizes {
					value := size
					m.Item(autoDownloadSizeLabel(value)).
						Radio(a.autoMaxMB.Get() == value).
						OnClick(func() {
							a.autoMaxMB.Set(value)
							a.saveAutoDownload()
						})
				}
			})
		})
	})
	a.autoDownloadRow(a.autoMetered, i18n.T("settings.autoDownload.metered"))
	ui.Text(i18n.T("settings.contacts")).Style(settingsSectionTitle)
	a.settingsActionRow(iconUser, i18n.T("settings.contacts.import"), func() string { return i18n.T("settings.contacts.hint") }, a.importContacts)
	a.settingsActionRow(iconUser, i18n.T("settings.contacts.export"), func() string { return i18n.T("settings.contacts.hint") }, a.exportContacts)
	a.settingsValueRow(i18n.T("settings.dataPath"), a.paths.DataDir)
	a.settingsValueRow(i18n.T("settings.logPath"), a.paths.LogFile)
	a.settingsValueRow(i18n.T("settings.sessionPath"), a.paths.SessionFile)
	a.settingsValueRow(i18n.T("settings.apiId"), fmt.Sprint(a.cfg.APIID))
	a.settingsValueRow(i18n.T("settings.logLevel"), a.cfg.LogLevel)
	ui.Text(i18n.T("settings.support")).Style(settingsSectionTitle)
	a.settingsActionRow(iconInfo, i18n.T("settings.faq"), func() string { return i18n.T("settings.faqHint") }, func() {
		a.openSupportLink("https://telegram.org/faq")
	})
	a.settingsActionRow(iconUser, i18n.T("settings.askQuestion"), func() string { return i18n.T("settings.askQuestionHint") }, func() {
		a.openSupportLink("https://telegram.org/support")
	})
}

func (a *App) settingsAbout() {
	ui.Text(i18n.T("settings.about")).Style(settingsTitle)
	ui.Text("Græm").Style(s.FontSize(28), s.FontWeight(s.Semibold))
	ui.Text(i18n.T("settings.version")+" "+config.Version).Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
	ui.Text(i18n.T("settings.about.text")).Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted), s.MaxWidth(520), s.Padding(8, 0))
	ui.Text("MyGo v1.0.0-beta.13 · gotd/td v0.180.0 · zap").Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.Font("monospace"))
	ui.Text(i18n.T("settings.shortcuts")).Style(settingsSectionTitle, s.PaddingTop(18))
	a.shortcutRow("Ctrl + F", i18n.T("shortcuts.chatSearch"))
	a.shortcutRow("Ctrl + Shift + F", i18n.T("shortcuts.globalSearch"))
	a.shortcutRow("Ctrl + O", i18n.T("shortcuts.attach"))
	a.shortcutRow("Ctrl + E", i18n.T("shortcuts.editLast"))
	a.shortcutRow("Ctrl + Shift + U", i18n.T("shortcuts.markUnread"))
	a.shortcutRow("Ctrl + Tab", i18n.T("shortcuts.nextChat"))
	a.shortcutRow("Ctrl + Shift + Tab", i18n.T("shortcuts.previousChat"))
	a.shortcutRow("Ctrl + ,", i18n.T("shortcuts.settings"))
	ui.Row().Style(s.PaddingTop(18)).Children(func() {
		ui.Button(i18n.T("settings.logout")).Style(s.Width(160), s.Height(38)).OnClick(a.logout)
		ui.Button(i18n.T("menu.quit")).Style(s.Width(110), s.Height(38), s.MarginLeft(10)).OnClick(func() { mygo.App.Quit() })
	})
}

func (a *App) shortcutRow(keys, label string) {
	ui.Row().Style(settingsRowStyle, s.Padding(6, 12)).Children(func() {
		ui.Text(keys).Style(
			s.Width(150), s.FontSize(12), s.Font("monospace"), s.TextColor(s.Palette.TextMuted),
		)
		ui.Text(label).Style(s.FontSize(13), s.TextColor(s.Palette.Text))
	})
}

func (a *App) autoDownloadRow(signal *ui.Signal[bool], label string) {
	ui.Watch(func() bool { return signal.Get() }, func(v, prev bool) {
		if v != prev {
			a.saveAutoDownload()
		}
	})
	ui.Row().Style(settingsRowStyle).Children(func() {
		ui.Text(label).Style(settingsLabel)
		ui.Switch(signal, "")
	})
}

func (a *App) settingsActionRow(icon *ui.SVG, title string, value func() string, onClick func()) {
	ui.Row().Style(settingsRowStyle, s.Cursor(s.CursorPointer), s.Hover(s.Background(s.Palette.SurfaceHover))).Children(func() {
		ui.Icon(icon).Style(s.Width(20), s.Height(20), s.TextColor(s.Palette.TextMuted))
		ui.Column().Style(s.Grow(1), s.Gap(2), s.MinWidth(0)).Children(func() {
			ui.Text(title).Style(s.FontSize(14), s.TextColor(s.Palette.Text), s.SingleLine(true))
			ui.Text(value).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
		})
		ui.Icon(iconDown).Style(s.Width(14), s.Height(14), s.TextColor(s.Palette.TextMuted))
	}).Label(title).Tooltip(title).Focusable().Role(ui.RoleButton).OnClick(onClick)
}

func (a *App) settingsValueRow(label, value string) {
	ui.Row().Style(settingsRowStyle).Children(func() {
		ui.Text(label).Style(settingsLabel)
		ui.Text(value).Selectable().Style(settingsValue)
	})
}

func (a *App) infoView() {
	peer := a.selectedPeer()
	if peer == nil {
		ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Background))
		return
	}
	dialog := a.selectedDialog()
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Background)).Children(func() {
		ui.Row().Style(settingsHeader, s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border)).Children(func() {
			a.iconButton(iconBack, 34, func() { a.setInfoOpen(false) })
			ui.Text(i18n.T("chat.info")).Style(s.FontSize(16), s.FontWeight(s.Semibold), s.Grow(1))
		})
		ui.ScrollView().Style(s.Grow(1)).Children(func() {
			a.infoContent(peer, dialog, false)
		})
	})
}

func (a *App) openChatInfoDialog() {
	if a.selectedPeer() == nil {
		return
	}
	a.infoDialogOpen.Set(true)
}

func (a *App) chatInfoDialog() {
	ui.Dialog(a.infoDialogOpen, func(panel ui.Element) {
		panel.Label(i18n.T("chat.info"))
		panel.Style(
			s.Width(s.Percent(92)), s.MaxWidth(440),
			s.Height(s.Percent(82)), s.MaxHeight(680),
			s.Padding(14), s.Gap(8),
		)
		peer := a.selectedPeer()
		if peer == nil {
			return
		}
		dialog := a.selectedDialog()
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Text(i18n.T("chat.info")).Style(s.FontSize(18), s.FontWeight(s.Semibold), s.Grow(1))
			a.iconButton(iconClose, 32, func() { a.infoDialogOpen.Set(false) })
		})
		ui.ScrollView().Style(s.Grow(1), s.MinHeight(0)).Children(func() {
			a.infoContent(peer, dialog, true)
		})
	})
}

func (a *App) infoContent(peer *model.Peer, dialog *model.Dialog, compact bool) {
	size, padding := float32(theme.AvatarInfo), float32(16)
	if compact {
		size, padding = 84, 8
	}
	ui.Column().Style(s.Width(s.Fill), s.Align(s.Center), s.Padding(padding), s.Gap(8)).Children(func() {
		a.avatarView(peer, size)
		ui.Text(func() string { peer.Sig.Get(); return peer.DisplayName() }).Style(s.FontSize(19), s.FontWeight(s.Semibold), s.TextAlign(s.Center))
		ui.Text(func() string {
			a.tick.Get()
			peer.Sig.Get()
			if d := a.reg.Dialog(peer.Key); d != nil {
				d.Sig.Get()
			}
			return a.statusText(peer, a.reg.Dialog(peer.Key))
		}).Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted), s.TextAlign(s.Center))
		ui.Dynamic(func() {
			peer.Sig.Get()
			ui.Button(i18n.T("chat.sharedMedia")).OnClick(func() { a.openSharedMedia(peer) })
			if peer.IsGroup || peer.IsChannel {
				ui.Button(i18n.T("common.edit")).OnClick(func() { a.openGroupEditor(peer) })
				ui.Button(i18n.T("chat.inviteLinks")).OnClick(func() { a.openInviteLinkDialog(peer) })
				if peer.Kind == model.PeerChannel {
					ui.Button(i18n.T("chat.adminLog")).OnClick(func() { a.openAdminLog(peer) })
					ui.Button(i18n.T("chat.stats")).OnClick(func() { a.openStats(peer) })
					ui.Button(i18n.T("chat.boosts")).OnClick(func() { a.openBoosts(peer) })
					ui.Button(i18n.T("chat.similarChannels")).OnClick(func() { a.openRelated(peer, "similar") })
					ui.Button(i18n.T("chat.restrictedMembers")).OnClick(func() { a.openRestricted(peer) })
				}
				if peer.IsChannel {
					ui.Button(i18n.T("chat.membersList")).OnClick(func() { a.openMembers(peer) })
					ui.Button(i18n.T("chat.joinRequests")).OnClick(func() { a.openJoinRequests(peer) })
					if peer.LinkedChatID != 0 {
						ui.Button(i18n.T("chat.discussion")).OnClick(func() { a.openDiscussion(peer) })
					}
				}
				return
			}
			if peer.Kind != model.PeerUser || peer.IsSelf {
				return
			}
			ui.Button(i18n.T("chat.sendMessage")).OnClick(func() { a.openLinkedPeer(peer, 0) })
			ui.Button(i18n.T("chat.commonChats")).OnClick(func() { a.openRelated(peer, "common") })
			ui.Button(i18n.T("chat.call")).OnClick(func() { a.startCall(peer) })
			ui.Button(i18n.T("story.add")).OnClick(func() { a.openPeerStories(peer) })
			if peer.Username != "" {
				ui.Button(i18n.T("contacts.copyUsername")).OnClick(func() { a.copyContactValue("@" + peer.Username) })
				ui.Button(i18n.T("contacts.copyLink")).OnClick(func() { a.copyContactLink(peer) })
				ui.Button(i18n.T("chat.qrCode")).OnClick(func() { a.openContactQR(peer) })
			}
			if peer.Phone != "" {
				ui.Button(i18n.T("contacts.copyPhone")).OnClick(func() { a.copyContactValue(peer.Phone) })
			}
			if peer.Blocked {
				ui.Button(i18n.T("contacts.unblock")).OnClick(func() { a.toggleBlockPeer(peer) })
			} else {
				ui.Button(i18n.T("contacts.block")).OnClick(func() { a.toggleBlockPeer(peer) })
			}
			if peer.IsContact {
				ui.Button(i18n.T("contacts.edit")).OnClick(func() { a.openContactEditor(peer) })
				ui.Button(i18n.T("contacts.delete")).OnClick(func() { a.deleteContact(peer) })
				ui.Button(i18n.T("contacts.report")).OnClick(func() { a.reportPeer(peer) })
				return
			}
			ui.Button(i18n.T("contacts.add")).OnClick(func() { a.openContactEditor(peer) })
			ui.Button(i18n.T("contacts.report")).OnClick(func() { a.reportPeer(peer) })
		})
		ui.Row().Style(s.Width(s.Fill), s.Justify(s.Center), s.Gap(10), s.Padding(12, 0)).Children(func() {
			a.infoAction(iconMute, func() {
				if dialog != nil {
					a.openNotifySettings(dialog)
				}
			})
			a.infoAction(iconSearch, a.openChatSearch)
			a.infoAction(iconDelete, func() {
				if dialog != nil {
					a.deleteChat(dialog)
				}
			})
		})
		ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(s.Palette.Border), s.MarginY(10))
		ui.Dynamic(func() {
			peer.Sig.Get()
			if peer.Phone != "" {
				a.infoRow(i18n.T("settings.phone"), peer.Phone)
			}
			if peer.Username != "" {
				a.infoRow(i18n.T("settings.username"), "@"+peer.Username)
			}
			if peer.Bio != "" {
				a.infoRow(i18n.T("settings.bio"), peer.Bio)
			}
			if peer.Note != "" {
				a.infoRow(i18n.T("contacts.note"), peer.Note)
			}
			if peer.Members > 0 {
				a.infoRow(i18n.T("chat.members"), fmt.Sprint(peer.Members))
			}
			if peer.IsCloseFriend {
				a.infoRow(i18n.T("settings.closeFriends"), i18n.T("settings.closeFriendsOn"))
			}
			if dialog != nil {
				dialog.Sig.Get()
				a.infoRow(i18n.T("chat.messagesCount"), fmt.Sprint(len(a.historyMessages(peer.Key))))
				a.infoRow(i18n.T("chat.unread"), fmt.Sprint(dialog.Unread))
			}
			if peer.IsBot && len(peer.BotCommands) > 0 {
				ui.Text(i18n.T("chat.botCommands")).Style(
					s.FontSize(12), s.FontWeight(s.Semibold), s.TextColor(s.Palette.TextMuted), s.MarginTop(8),
				)
				for _, cmd := range peer.BotCommands {
					a.infoRow("/"+cmd.Command, cmd.Description)
				}
			}
			if peer.IsBot && peer.BotPrivacyURL != "" {
				ui.Row().Style(s.Width(s.Fill), s.Justify(s.Center), s.Padding(6, 0)).Children(func() {
					ui.Button(i18n.T("chat.botPrivacyPolicy")).Style(s.Height(30)).
						OnClick(func() { a.openBotPrivacyPolicy(peer) })
				})
			}
		})
	})
}

func (a *App) openDiscussion(peer *model.Peer) {
	if peer == nil || peer.LinkedChatID == 0 {
		return
	}
	a.openServicePeer(model.ChannelKey(peer.LinkedChatID))
}

func (a *App) historyMessages(key model.PeerKey) []*model.Message {
	if h := a.reg.Histories[key]; h != nil {
		return h.Messages
	}
	return nil
}

func (a *App) infoAction(icon *ui.SVG, onClick func()) {
	ui.Box().Style(
		s.Width(58), s.Height(52), s.Radius(10), s.Gap(2),
		s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer),
		s.Background(s.Palette.Surface), s.Hover(s.Background(s.Palette.SurfaceHover)),
	).Children(func() {
		ui.Icon(icon).Style(s.Width(20), s.Height(20), s.TextColor(s.Palette.TextMuted))
	}).OnClick(onClick)
}

func (a *App) infoRow(label, value string) {
	ui.Column().Style(s.Width(s.Fill), s.Padding(8, 4), s.Gap(2)).Children(func() {
		ui.Text(label).Style(s.FontSize(12), s.TextColor(s.Palette.Accent))
		ui.Text(value).Selectable().Style(s.FontSize(14), s.TextColor(s.Palette.Text))
	})
}

func (a *App) chatBackgroundRow(name, label string) {
	ui.Row().Style(settingsRowStyle).Children(func() {
		ui.Text(label).Style(settingsLabel)
		ui.Show(func() bool { return a.chatBackground.Get() == name }, func() {
			ui.Icon(iconCheck).Style(s.Width(17), s.Height(17), s.TextColor(s.Palette.Accent))
		})
	}).OnClick(func() {
		a.setChatBackground(name)
	})
}

func (a *App) scaleRow(scale float64, label string) {
	ui.Row().Style(settingsRowStyle).Children(func() {
		ui.Text(label).Style(settingsLabel)
		ui.Show(func() bool { return a.uiScale.Get() == scale }, func() {
			ui.Icon(iconCheck).Style(s.Width(17), s.Height(17), s.TextColor(s.Palette.Accent))
		})
	}).OnClick(func() {
		a.setUIScale(scale)
	})
}

func (a *App) fontScaleRow(scale float64, label string) {
	ui.Row().Style(settingsRowStyle).Children(func() {
		ui.Text(label).Style(settingsLabel)
		ui.Show(func() bool { return a.messageFontScale.Get() == scale }, func() {
			ui.Icon(iconCheck).Style(s.Width(17), s.Height(17), s.TextColor(s.Palette.Accent))
		})
	}).OnClick(func() {
		a.setMessageFontScale(scale)
	})
}

func (a *App) densityRow(density, label string) {
	ui.Row().Style(settingsRowStyle).Children(func() {
		ui.Text(label).Style(settingsLabel)
		ui.Show(func() bool { return a.messageDensity.Get() == density }, func() {
			ui.Icon(iconCheck).Style(s.Width(17), s.Height(17), s.TextColor(s.Palette.Accent))
		})
	}).OnClick(func() {
		a.setMessageDensity(density)
	})
}

func (a *App) openBotPrivacyPolicy(peer *model.Peer) {
	if peer == nil || peer.BotPrivacyURL == "" {
		return
	}
	if _, _, _, ok := parseTelegramLink(peer.BotPrivacyURL); ok {
		a.openTelegramLink(peer.BotPrivacyURL)
		return
	}
	_ = mygo.Shell.OpenExternal(peer.BotPrivacyURL)
}

func (a *App) openSupportLink(raw string) {
	if raw == "" {
		return
	}
	_ = mygo.Shell.OpenExternal(raw)
}
