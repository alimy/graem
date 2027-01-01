package appui

import (
	"path/filepath"
	"strings"
	"time"

	"github.com/alimy/graem/internal/config"
	"github.com/alimy/graem/internal/i18n"
	"github.com/alimy/graem/internal/maps"
	"github.com/alimy/graem/internal/media"
	"github.com/alimy/graem/internal/model"
	"github.com/alimy/graem/internal/theme"
	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (a *App) SetStarting(on bool) {
	a.starting.Set(on)
}

func (a *App) View() {
	c := ui.Current()
	a.ctx = c
	i18n.SetLang(i18n.Resolve(a.cfg.Language))
	theme.SetHighContrast(a.cfg != nil && a.cfg.HighContrast)
	theme.ApplyAccent(c, a.cfg.Theme, a.cloudAccent())
	a.applyMotion(c)
	c.SetZoom(float32(a.cfg.UIScale))
	if a.media == nil {
		a.media = media.New(a.paths.MediaDir, a.service, c.Post)
	}
	if a.mapPreviewer == nil {
		a.mapPreviewer = maps.New(filepath.Join(a.paths.CacheDir, "maps"))
	}
	a.loadCloudWallpaper()
	c.Root().Style(s.Background(theme.WindowBG))
	a.bar = c.TitleBar()
	a.refreshProxyInfo()
	a.startTicker()
	a.startHeartbeat()
	a.startStickyTicker()
	a.registerShortcuts()
	active := c.WindowActive()
	ui.Watch(func() bool { return active.Get() }, func(on, prev bool) {
		if on && !prev {
			a.markActiveChatRead()
		}
	})
	c.After(12*time.Second, func() {
		if !a.ready.Get() {
			a.connectSlow.Set(true)
		}
	})

	ui.Show(func() bool { return a.locked.Get() }, a.lockView, func() {
		ui.ZStack().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			ui.Show(func() bool { return !a.configured.Get() }, a.configView, func() {
				ui.Show(func() bool { return a.screen.Get() == ScreenMain }, a.mainView, func() {
					ui.Show(func() bool { return a.starting.Get() }, a.startupView, a.authView)
				})
			})
			a.titleBar()
		})
	})
	if a.hooks.OpenWindow == nil {
		a.proxyDialog()
		a.proxyImportDialog()
	}
	a.viewer()
	a.videoViewer()
	a.callDialog()
	a.storyPostDialog()
	a.storyArchiveDialog()
	a.adminLogDialog()
	a.effectsDialog()
	a.transferDialog()
	a.statsDialog()
	a.uploadPreviewDialog()
	a.recordDialog()
	a.contactQRDialog()
	a.boostsDialog()
	a.relatedDialog()
	a.storyViewsDialog()
	a.restrictedDialog()
	a.commentsDialog()
	a.closeFriendsDialog()
	a.websitesDialog()
	a.pinnedListDialog()
	a.downloadsDialog()
	a.filesDialog()
	a.audioViewer()
	a.searchDialog()
	a.searchFromDialog()
	a.forwardDialog()
	a.scheduleDialog()
	a.scheduledDialog()
	a.locationDialog()
	a.sendContactDialog()
	a.createPollDialog()
	a.pollVotersDialog()
	a.blockedUsersDialog()
	a.createTodoDialog()
	a.exportDialog()
	if a.hooks.OpenWindow == nil {
		a.profileDialog()
	}
	ui.Show(func() bool { return !a.cropInSettings.Get() }, func() { a.cropDialog() })
	a.groupEditDialog()
	a.membersDialog()
	a.promoteDialog()
	a.joinDialog()
	a.folderEditDialog()
	a.folderPeersDialog()
	a.storyPrivacyDialog()
	a.aiComposeDialog()
	a.aiToneCreateDialog()
	a.stickerAddDialog()
	a.folderCreateDialog()
	a.notifyDialog()
	a.defaultNotifyDialog()
	a.topicCreateDialog()
	a.contactDialog()
	a.chatInfoDialog()
	a.chatPreviewDialog()
	a.inviteLinkDialog()
	a.sharedMediaDialog()
	a.reactionUsersDialog()
	a.translationDialog()
	if a.hooks.OpenWindow == nil {
		a.passcodeDialog()
		a.twoStepDialog()
		a.privacyExceptionsDialog()
		a.cloudThemesDialog()
	}
}

func (a *App) auxWindowTitleBar(title string, closeFn func()) {
	ui.Row().Style(
		s.Width(s.Fill), s.Height(theme.HeaderHeight), s.PaddingX(12), s.Gap(8),
		s.Direction(s.Horizontal), s.Align(s.Center),
		s.Background(s.Transparent),
	).DragWindow().Children(func() {
		ui.Text(title).Style(
			s.FontSize(16), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text), s.Grow(1),
		)
		a.iconButton(iconClose, 32, closeFn)
	})
}

func (a *App) titleBarBottom() float32 {
	if a.bar == nil {
		return 38
	}
	if b := a.bar.Get(); b.Bottom > 0 {
		return b.Bottom
	}
	return 38
}

func (a *App) titleBar() {
	bar := a.bar
	ui.Row().DragWindow().Style(s.Dynamic(func() s.Attr {
		b := bar.Get()
		h := b.Height
		if h <= 0 {
			h = 38
		}
		right := b.Right
		if b.ControlsRight > right {
			right = b.ControlsRight
		}
		return s.Of(
			s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(0),
			s.Height(h),
			s.Padding(0, right+8, 0, b.Left+12),
			s.Align(s.Center), s.Gap(6),
			s.Background(s.Transparent),
		)
	})).Children(func() {
		a.menuIconButton(iconMenu, 28, func(m *ui.Menu) {
			a.buildMainMenu(m)
		}).Label(i18n.T("menu.main"))
		ui.Text("Græm").Style(
			s.FontSize(12),
			s.FontWeight(s.Semibold),
			s.TextColor(theme.TextMuted),
		)
		ui.Box().Style(s.Grow(1))
	})
}

func (a *App) buildMainMenu(m *ui.Menu) {
	styleMenu(m)
	if a.ready.Get() {
		a.menuItem(m, i18n.T("menu.settings"), iconSettings).Shortcut(ui.Ctrl, ui.KeyComma).OnClick(a.openSettings)
		a.menuItem(m, i18n.T("menu.downloads"), iconDownload).OnClick(a.openDownloads)
		a.menuItem(m, i18n.T("menu.files"), iconFile).OnClick(a.openFileArchive)
	}
	if a.ready.Get() || len(a.accounts.Peek()) > 0 {
		a.menuSubmenu(m, i18n.T("accounts.title"), iconUser, a.accountsMenu)
	}
	a.menuSubmenu(m, i18n.T("menu.theme"), iconTheme, func(m *ui.Menu) {
		m.Item(i18n.T("settings.theme.system")).Radio(a.cfg.Theme == "system").OnClick(func() { a.setTheme("system") })
		m.Item(i18n.T("settings.theme.light")).Radio(a.cfg.Theme == "light").OnClick(func() { a.setTheme("light") })
		m.Item(i18n.T("settings.theme.dark")).Radio(a.cfg.Theme == "dark").OnClick(func() { a.setTheme("dark") })
	})
	m.Separator()
	a.menuItem(m, i18n.T("menu.about"), iconInfo).OnClick(func() {
		a.toast("Graem " + config.Version)
	})
	if a.ready.Get() {
		a.menuItem(m, i18n.T("menu.logout"), iconLogout).OnClick(a.logout)
	}
	a.menuItem(m, i18n.T("menu.quit"), iconPower).OnClick(func() { mygo.App.Quit() })
}

func (a *App) startTicker() {
	var tick func()
	tick = func() {
		a.ctx.After(5*time.Second, func() {
			a.tick.Update(func(v int) int { return v + 1 })
			a.expireMutes(time.Now())
			if left := a.codeResendLeft.Peek(); left > 0 {
				if left > 5 {
					a.codeResendLeft.Set(left - 5)
				} else {
					a.codeResendLeft.Set(0)
				}
			}
			tick()
		})
	}
	tick()
}

func (a *App) startHeartbeat() {
	if a.ctx == nil || a.hooks.Heartbeat == nil {
		return
	}
	a.ctx.After(time.Second, func() {
		a.hooks.Heartbeat()
		active := true
		if a.ctx != nil {
			active = a.ctx.WindowActive().Get()
		}
		a.checkAutoLock(active, time.Now())
		a.startHeartbeat()
	})
}

func (a *App) registerShortcuts() {
	ui.Shortcut(ui.Ctrl, ui.KeyF, a.chatSearchShortcut)
	ui.Shortcut(ui.Ctrl|ui.Shift, ui.KeyF, a.openGlobalSearch)
	ui.Shortcut(ui.Ctrl, ui.KeyComma, a.openSettings)
	ui.Shortcut(ui.Ctrl, ui.KeyO, a.attachFile)
	ui.Shortcut(ui.Ctrl, ui.KeyE, a.editLastMessage)
	ui.Shortcut(ui.Ctrl|ui.Shift, ui.KeyU, a.markCurrentChatUnread)
	ui.Shortcut(ui.Ctrl|ui.Shift, ui.KeyA, a.selectAllMessages)
	ui.Shortcut(ui.Ctrl|ui.Shift, ui.KeyC, a.copySelectedShortcut)
	ui.Shortcut(ui.Alt, ui.KeyUp, func() { a.switchChat(-1) })
	ui.Shortcut(ui.Alt, ui.KeyDown, func() { a.switchChat(1) })
	ui.Shortcut(ui.Ctrl, ui.KeyTab, func() { a.switchChat(1) })
	ui.Shortcut(ui.Ctrl|ui.Shift, ui.KeyTab, func() { a.switchChat(-1) })
	ui.Shortcut(ui.Ctrl, ui.KeyQ, func() { mygo.App.Quit() })
	ui.Shortcut(0, ui.KeyEscape, func() {
		key := model.PeerKey(a.selected.Peek())
		switch {
		case key != "" && a.selecting(key):
			a.clearSelection(key)
		case a.attachOpen.Get() || a.emojiOpen.Get():
			a.CloseComposerPopovers()
		case a.infoOpen.Get():
			a.setInfoOpen(false)
		case a.settingsOpen.Get():
			a.closeSettings()
		case a.isNarrow() && a.narrowChat.Get():
			a.closeChat()
		}
	})
}

func (a *App) chatSearchShortcut() {
	if a.searchOpen.Peek() && a.searchScope.Peek() == "chat" {
		if a.searchDialogEl.Valid() {
			a.searchDialogEl.Focus()
		}
		return
	}
	if a.selectedPeer() != nil {
		a.openChatSearch()
		return
	}
	a.focusSearch()
}

func (a *App) editLastMessage() {
	if a.editing.Peek() != nil || a.replyTo.Peek() != nil || strings.TrimSpace(a.draft.Peek()) != "" {
		return
	}
	if m := a.lastEditableOutgoing(); m != nil {
		a.editMessage(m)
	}
}

func (a *App) markCurrentChatUnread() {
	if d := a.selectedDialog(); d != nil {
		a.markDialogUnread(d)
	}
}

func (a *App) mainView() {
	ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Stretch)).Children(func() {
		ui.Show(func() bool {
			return !a.inlineSettings() && (!a.isNarrow() || !a.narrowChat.Get())
		}, func() {
			a.sidebar()
		})
		ui.Show(func() bool { return !a.isNarrow() || a.narrowChat.Get() }, func() {
			ui.Box().Style(
				s.Grow(1), s.Height(s.Fill), s.MinWidth(0),
				s.PaddingTop(func() float32 { return a.titleBarBottom() }),
			).Children(func() {
				ui.Show(func() bool { return a.inlineSettings() }, func() {
					a.settingsView()
				}, func() {
					a.chatWithInfo()
				})
			})
		})
	})
}

func (a *App) chatWithInfo() {
	ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Stretch)).Children(func() {
		ui.Box().Style(s.Grow(1), s.Height(s.Fill), s.MinWidth(0)).Children(func() {
			a.chatArea()
		})
		ui.Show(func() bool { return a.infoOpen.Get() }, func() {
			ui.Box().Style(s.Width(theme.InfoWidth), s.Height(s.Fill), s.NoShrink(true)).Children(func() {
				a.infoView()
			})
		})
	})
}

func (a *App) setInfoOpen(open bool) {
	if open == a.infoOpen.Peek() {
		return
	}
	if open {
		a.infoOpen.Set(true)
		if a.hooks.ResizeMain != nil && a.ctx != nil && a.ctx.Size().Get().Width < 1000 {
			a.infoAddedWidth = theme.InfoWidth
			a.hooks.ResizeMain(a.infoAddedWidth)
		}
		return
	}
	a.infoOpen.Set(false)
	if a.infoAddedWidth != 0 {
		a.hooks.ResizeMain(-a.infoAddedWidth)
		a.infoAddedWidth = 0
	}
}

func (a *App) isNarrow() bool {
	return a.ctx.Size().Get().Width < 640
}

func (a *App) openChat(key model.PeerKey) {
	if !a.chatBackPreserve {
		a.clearChatBack()
	}
	a.chatBackPreserve = false
	a.stickyDate.Set("")
	if a.highlightPeer.Peek() != key && a.jumpContext.Peek() != key {
		a.highlightPeer.Set("")
		a.highlightQuery.Set("")
	}
	if key == "" {
		return
	}
	peer := a.reg.Peer(key)
	if peer == nil {
		return
	}
	a.openedKey = key
	prev := a.selected.Peek()
	if prev != "" && prev != string(key) {
		a.drafts[model.PeerKey(prev)] = a.draft.Peek()
		a.clearSelection(model.PeerKey(prev))
	}
	if prev != "" && prev != string(key) {
		if oldHistory := a.reg.Histories[model.PeerKey(prev)]; oldHistory != nil && oldHistory.Sponsored != nil {
			oldHistory.Sponsored = nil
			oldHistory.Rebuild()
		}
	}
	if currentHistory := a.reg.Histories[key]; currentHistory != nil && currentHistory.Sponsored != nil {
		currentHistory.Sponsored = nil
		currentHistory.Rebuild()
	}
	a.selected.Set(string(key))
	a.narrowChat.Set(true)
	a.sponsored.Set(nil)
	a.sponsoredList = nil
	a.sponsoredListPeer = key
	if a.service != nil && a.service.IsReady() && (peer.Kind == model.PeerChannel || (peer.Kind == model.PeerUser && peer.IsBot)) {
		a.loadSponsoredMessages(peer)
	}
	a.closeInline()
	a.replyTo.Set(nil)
	a.editing.Set(nil)
	a.draft.Set(a.drafts[key])
	if d := a.reg.Dialog(key); d != nil {
		d.Draft = a.drafts[key]
		d.Touch()
	}
	if peer.IsForum {
		topicID := a.topicByPeer[key]
		if topicID <= 0 {
			topicID = 1
		}
		a.prepareForumTopic(peer, topicID)
		a.topics.Set(nil)
		a.topicsLoading.Set(true)
		if a.hooks.Store != nil {
			key := peer.Key
			go func() {
				cached, ok := a.hooks.Store.CachedTopics(key)
				if !ok || len(cached) == 0 {
					return
				}
				a.postUI(func() {
					if a.selected.Peek() != string(key) || len(a.topics.Peek()) > 0 {
						return
					}
					a.topics.Set(cached)
					a.topicsLoading.Set(false)
				})
			}()
		}
		a.service.LoadTopics(peer)
	} else {
		a.activeTopic.Set(0)
		a.topics.Set(nil)
		a.topicsLoading.Set(false)
	}
	h := a.reg.EnsureHistory(key)
	jumpID := 0
	if a.jumpID > 0 && a.jumpPeer == key {
		jumpID = a.jumpID
		a.jumpID = 0
		a.jumpPeer = ""
	}
	if jumpID > 0 && h != nil {
		a.startHistoryAt(peer, jumpID)
	} else if h != nil && !h.Loading && !h.Primed {
		a.jumpContext.Set("")
		a.highlightPeer.Set("")
		a.highlightQuery.Set("")
		if (!peer.IsForum || a.activeTopic.Peek() == 1) && a.hooks.Store != nil && len(h.Messages) == 0 {
			go func() {
				cached, ok := a.hooks.Store.CachedMessages(key, 50)
				if !ok || len(cached) == 0 {
					return
				}
				a.postUI(func() {
					if a.selected.Peek() != string(key) {
						return
					}
					current := a.reg.Histories[key]
					if current == nil || len(current.Messages) > 0 {
						return
					}
					current.Messages = cached
					if d := a.reg.Dialog(key); d != nil {
						current.ReadInboxMaxID = d.ReadInboxMaxID
					}
					current.Rebuild()
				})
			}()
		}
		h.Loading = true
		h.Rebuild()
		a.service.LoadHistory(peer, a.topicIDFor(peer), 0, 50)
	}
	a.service.GetFullPeer(peer)
	if d := a.reg.Dialog(key); d != nil && d.TopMessageID > 0 {
		a.reg.MarkReadInbox(key, d.TopMessageID, 0)
		a.service.ReadHistory(peer, d.TopMessageID)
		if d.UnreadReactions > 0 {
			a.service.ReadReactions(peer, a.topicIDFor(peer))
			d.UnreadReactions = 0
			d.Touch()
		}
		a.saveDialog(d)
		a.updateBadge()
	}
	if a.ctx != nil {
		a.ctx.After(60*time.Millisecond, a.focusComposer)
	}
}

func (a *App) closeChat() {
	a.narrowChat.Set(false)
}

func (a *App) setChatBackStack(stack []model.PeerKey) {
	a.chatBackStack = stack
	a.chatBackCount.Set(len(stack))
}

func (a *App) clearChatBack() {
	if len(a.chatBackStack) > 0 {
		a.setChatBackStack(nil)
	}
}

func (a *App) rememberChatForBack() {
	current := model.PeerKey(a.selected.Peek())
	if current == "" {
		return
	}
	if last := len(a.chatBackStack) - 1; last >= 0 && a.chatBackStack[last] == current {
		return
	}
	next := append(append([]model.PeerKey(nil), a.chatBackStack...), current)
	a.setChatBackStack(next)
}

func (a *App) backToPreviousChat() {
	if len(a.chatBackStack) == 0 {
		a.closeChat()
		return
	}
	stack := append([]model.PeerKey(nil), a.chatBackStack...)
	target := stack[len(stack)-1]
	a.setChatBackStack(stack[:len(stack)-1])
	for target != "" {
		if peer := a.reg.Peer(target); peer != nil {
			a.chatBackPreserve = true
			a.openChat(target)
			return
		}
		if len(a.chatBackStack) == 0 {
			break
		}
		stack = append([]model.PeerKey(nil), a.chatBackStack...)
		target = stack[len(stack)-1]
		a.setChatBackStack(stack[:len(stack)-1])
	}
	a.closeChat()
}

func (a *App) postUI(fn func()) {
	if a.ctx != nil {
		a.ctx.Post(fn)
		return
	}
	fn()
}

func (a *App) focusComposer() {
	if a.composer.Valid() {
		a.composer.Focus()
	}
}

func (a *App) focusSearch() {
	if a.searchEl.Valid() {
		a.searchEl.Focus()
	}
}

func (a *App) openSettings() {
	if !a.ready.Get() {
		return
	}
	a.settingsOpen.Set(true)
	a.settingsQuery.Set("")
	if a.hooks.OpenWindow == nil {
		a.setInfoOpen(false)
		a.narrowChat.Set(true)
		return
	}
	if a.settingsWin == nil {
		a.settingsWin = a.hooks.OpenWindow(WindowSpec{
			Title:    config.AppDisplay + " · " + i18n.T("settings.title"),
			Width:    960,
			Height:   720,
			OnClosed: a.settingsWindowClosed,
		}, a.settingsWindowView)
	} else {
		a.settingsWin.Focus()
	}
}

func (a *App) closeSettings() {
	a.settingsOpen.Set(false)
	win := a.settingsWin
	a.settingsWin = nil
	a.settingsCtx = nil
	if win != nil {
		win.Close()
	}
}

func (a *App) settingsWindowClosed() {
	a.settingsWin = nil
	a.settingsCtx = nil
	a.settingsOpen.Set(false)
	a.profileOpen.Set(false)
	a.proxyOpen.Set(false)
	a.passcodeOpen.Set(false)
	a.cloudThemesOpen.Set(false)
}

func (a *App) inlineSettings() bool {
	return a.settingsOpen.Get() && a.hooks.OpenWindow == nil
}

func (a *App) toggleInfoPanel() {
	if a.selected.Peek() == "" {
		return
	}
	a.setInfoOpen(!a.infoOpen.Peek())
}

func (a *App) switchChat(delta int) {
	dialogs := a.folderDialogs()
	if len(dialogs) == 0 {
		return
	}
	cur := -1
	key := a.selected.Peek()
	for i, d := range dialogs {
		if string(d.Peer.Key) == key {
			cur = i
			break
		}
	}
	next := 0
	if cur >= 0 {
		next = (cur + delta + len(dialogs)) % len(dialogs)
	}
	a.openChat(dialogs[next].Peer.Key)
}

func (a *App) selectedPeer() *model.Peer {
	key := a.selected.Peek()
	if key == "" {
		return nil
	}
	return a.reg.Peer(model.PeerKey(key))
}

func (a *App) selectedDialog() *model.Dialog {
	key := a.selected.Peek()
	if key == "" {
		return nil
	}
	return a.reg.Dialog(model.PeerKey(key))
}

func (a *App) currentHistory() *model.History {
	key := a.selected.Peek()
	if key == "" {
		return nil
	}
	return a.reg.Histories[model.PeerKey(key)]
}

func (a *App) scrollToEnd() {
	list := a.msgList
	if list == nil {
		return
	}
	if a.ctx == nil {
		return
	}
	a.ctx.After(30*time.Millisecond, func() {
		if list.Valid() {
			list.ScrollToEnd()
		}
	})
}

func (a *App) loadOlder() {
	peer := a.selectedPeer()
	h := a.currentHistory()
	if peer == nil || h == nil || h.Loading || h.LoadedAll || len(h.Messages) == 0 {
		return
	}
	offset := 0
	for _, m := range h.Messages {
		if m.ID > 0 {
			offset = m.ID
			break
		}
	}
	if offset == 0 {
		return
	}
	h.Loading = true
	h.Rebuild()
	a.service.LoadHistory(peer, a.topicIDFor(peer), offset, 50)
}
