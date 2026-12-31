package appui

import (
	"fmt"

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
		s.Background(s.Palette.Background),
		s.BorderWidth(0, 0, 0, 1), s.BorderColor(s.Palette.Border),
	)
	settingsHeader   = s.Of(s.Height(theme.HeaderHeight), s.PaddingX(12), s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8))
	settingsContent  = s.Of(s.Grow(1), s.Height(s.Fill), s.Padding(24), s.Gap(6))
	settingsTitle    = s.Of(s.FontSize(20), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text), s.PaddingBottom(10))
	settingsRowStyle = s.Of(
		s.Width(s.Fill), s.MinHeight(54), s.Padding(8, 12),
		s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(12),
		s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border),
	)
	settingsLabel        = s.Of(s.FontSize(14), s.TextColor(s.Palette.Text), s.SingleLine(true), s.Grow(1))
	settingsValue        = s.Of(s.FontSize(13), s.TextColor(s.Palette.TextMuted), s.MaxLines(2))
	settingsSectionTitle = s.Of(s.FontSize(12), s.FontWeight(s.Semibold), s.TextColor(s.Palette.TextMuted), s.Padding(12, 0, 4, 0))
	navRowStyle          = s.Of(
		s.Width(s.Fill), s.Height(38), s.PaddingX(14), s.Margin(2, 6),
		s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(10),
		s.BorderWidth(0), s.Radius(6),
		s.Hover(s.Background(s.Palette.SurfaceHover)),
	)
)

func (a *App) settingsView() {
	ui.Row().Style(settingsPageStyle).Children(func() {
		ui.Column().Style(settingsNavStyle).Children(func() {
			ui.Row().Style(settingsHeader).Children(func() {
				a.iconButton(iconBack, 34, a.closeSettings)
				ui.Text(i18n.T("settings.title")).Style(s.FontSize(16), s.FontWeight(s.Semibold), s.Grow(1))
			})
			a.settingsNavItem("account", i18n.T("settings.account"))
			a.settingsNavItem("stars", i18n.T("settings.stars"))
			a.settingsNavItem("business", i18n.T("settings.business"))
			a.settingsNavItem("notifications", i18n.T("settings.notifications"))
			a.settingsNavItem("privacy", i18n.T("settings.privacy"))
			a.settingsNavItem("devices", i18n.T("settings.devices"))
			a.settingsNavItem("chat", i18n.T("settings.chat"))
			a.settingsNavItem("stickers", i18n.T("settings.stickers"))
			a.settingsNavItem("websites", i18n.T("settings.websites"))
			a.settingsNavItem("passkeys", i18n.T("settings.passkeys"))
			a.settingsNavItem("power", i18n.T("settings.power"))
			a.settingsNavItem("data", i18n.T("settings.data"))
			a.settingsNavItem("advanced", i18n.T("settings.advanced"))
			a.settingsNavItem("about", i18n.T("settings.about"))
		})
		ui.ScrollView().Style(s.Grow(1), s.Height(s.Fill)).Children(func() {
			a.settingsPages()
		})
	})
}

func (a *App) settingsPages() {
	ui.Column().Style(settingsContent).Children(func() {
		ui.DynamicOn(func() string { return a.settingsPage.Get() }, func(page string) {
			switch page {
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
			ui.Column().Style(settingsNavStyle).Children(func() {
				a.settingsNavItem("account", i18n.T("settings.account"))
				a.settingsNavItem("stars", i18n.T("settings.stars"))
				a.settingsNavItem("business", i18n.T("settings.business"))
				a.settingsNavItem("notifications", i18n.T("settings.notifications"))
				a.settingsNavItem("privacy", i18n.T("settings.privacy"))
				a.settingsNavItem("devices", i18n.T("settings.devices"))
				a.settingsNavItem("chat", i18n.T("settings.chat"))
				a.settingsNavItem("stickers", i18n.T("settings.stickers"))
				a.settingsNavItem("stickers", i18n.T("settings.stickers"))
				a.settingsNavItem("websites", i18n.T("settings.websites"))
				a.settingsNavItem("passkeys", i18n.T("settings.passkeys"))
				a.settingsNavItem("power", i18n.T("settings.power"))
				a.settingsNavItem("power", i18n.T("settings.power"))
				a.settingsNavItem("passkeys", i18n.T("settings.passkeys"))
				a.settingsNavItem("power", i18n.T("settings.power"))
				a.settingsNavItem("power", i18n.T("settings.power"))
				a.settingsNavItem("data", i18n.T("settings.data"))
				a.settingsNavItem("advanced", i18n.T("settings.advanced"))
				a.settingsNavItem("about", i18n.T("settings.about"))
			})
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

func (a *App) settingsNavItem(id, label string) {
	ui.Row().Style(navRowStyle,
		s.Background(func() s.Color {
			if a.settingsPage.Get() == id {
				return s.Palette.Selection
			}
			return s.Transparent
		}),
	).Children(func() {
		ui.Text(label).Style(settingsLabel, s.TextColor(func() s.Color {
			if a.settingsPage.Get() == id {
				return s.Palette.Accent
			}
			return s.Palette.TextMuted
		}))
	}).Label(label).Tooltip(label).Focusable().Role(ui.RoleButton).OnClick(func() {
		a.settingsPage.Set(id)
		if id == "data" {
			a.refreshCacheStats()
		}
		if id == "privacy" {
			a.loadPrivacy()
			a.loadTwoStepState()
			a.loadGlobalTTL()
		}
		if id == "devices" {
			a.loadAuthorizations()
		}
		if id == "stars" {
			a.loadStars()
		}
		if id == "business" {
			a.loadBusinessLinks()
		}
	})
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
	ui.Text(i18n.T("settings.notifications.hint")).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.Padding(8))
}

func (a *App) settingsChat() {
	ui.Text(i18n.T("settings.chat")).Style(settingsTitle)
	ui.Text(i18n.T("settings.theme")).Style(settingsSectionTitle)
	a.themeRow("system", i18n.T("settings.theme.system"))
	a.themeRow("light", i18n.T("settings.theme.light"))
	a.themeRow("dark", i18n.T("settings.theme.dark"))
	ui.Text(i18n.T("settings.scale")).Style(settingsSectionTitle)
	a.scaleRow(0.9, "90%")
	a.scaleRow(1, "100%")
	a.scaleRow(1.1, "110%")
	a.scaleRow(1.25, "125%")
	ui.Text(i18n.T("settings.messageFont")).Style(settingsSectionTitle)
	a.fontScaleRow(0.85, "85%")
	a.fontScaleRow(1, "100%")
	a.fontScaleRow(1.15, "115%")
	a.fontScaleRow(1.3, "130%")
	ui.Text(i18n.T("settings.messageDensity")).Style(settingsSectionTitle)
	a.densityRow("compact", i18n.T("settings.density.compact"))
	a.densityRow("normal", i18n.T("settings.density.normal"))
	a.densityRow("relaxed", i18n.T("settings.density.relaxed"))
	ui.Text(i18n.T("settings.chatBackground")).Style(settingsSectionTitle)
	a.chatBackgroundRow("default", i18n.T("settings.chatBackground.default"))
	a.chatBackgroundRow("blue", i18n.T("settings.chatBackground.blue"))
	a.chatBackgroundRow("warm", i18n.T("settings.chatBackground.warm"))
	a.chatBackgroundRow("gray", i18n.T("settings.chatBackground.gray"))
	ui.Row().Style(settingsRowStyle).Children(func() {
		ui.Text(i18n.T("settings.localWallpaper")).Style(settingsLabel)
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
		ui.Text(i18n.T("settings.sendOnEnter")).Style(settingsLabel)
		ui.Switch(a.sendOnEnter, "")
	})
	ui.Watch(func() bool { return a.reduceAnimations.Get() }, func(v, prev bool) {
		if v != prev {
			a.setReduceAnimations(v)
		}
	})
	ui.Row().Style(settingsRowStyle).Children(func() {
		ui.Text(i18n.T("settings.reduceAnimations")).Style(settingsLabel)
		ui.Switch(a.reduceAnimations, "")
	})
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
