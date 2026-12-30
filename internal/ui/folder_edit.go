package appui

import (
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/i18n"
	"github.com/alimy/graem/internal/model"
)

func (a *App) openFolderEditor(id int, title, emoticon string) {
	if id <= 1 {
		return
	}
	a.folderEditID = id
	a.folderEditTitle.Set(title)
	a.folderEditEmoji.Set(emoticon)
	a.folderEditErr.Set("")
	a.setFolderEditRules(model.FolderFilters{})
	a.folderEditOpen.Set(true)
	if a.ctx != nil {
		a.ctx.After(50*time.Millisecond, func() {
			if a.folderEditEl.Valid() {
				a.folderEditEl.Focus()
			}
		})
	}
}

func (a *App) closeFolderEdit() {
	a.folderEditOpen.Set(false)
}

func (a *App) saveFolderEdit() {
	title := strings.TrimSpace(a.folderEditTitle.Peek())
	if title == "" {
		a.folderEditErr.Set(i18n.T("chats.folderNameRequired"))
		return
	}
	rules := a.currentFolderEditRules()
	a.service.RenameFolder(a.folderEditID, title, a.folderEditEmoji.Peek())
	a.service.UpdateFolderRules(a.folderEditID, rules)
	current := a.folders.Peek()
	out := make([]model.Folder, 0, len(current))
	for _, folder := range current {
		if folder.ID == a.folderEditID {
			folder.Title = title
			folder.Emoticon = a.folderEditEmoji.Peek()
			folder.Filters = rules
		}
		out = append(out, folder)
	}
	a.folders.Set(out)
	a.persistFolders()
	a.folderEditOpen.Set(false)
}

func (a *App) OnFolderRenamed(folderID int, title, emoticon string) {
	current := a.folders.Peek()
	out := make([]model.Folder, 0, len(current))
	for _, folder := range current {
		if folder.ID == folderID {
			folder.Title = title
			folder.Emoticon = emoticon
		}
		out = append(out, folder)
	}
	a.folders.Set(out)
	a.persistFolders()
	a.toast(i18n.T("chats.folderRenamed"))
}

func (a *App) folderEditDialog() {
	ui.Dialog(a.folderEditOpen, func(panel ui.Element) {
		panel.Label(i18n.T("chats.renameFolder"))
		panel.Style(s.Width(s.Percent(92)), s.MaxWidth(420), s.Padding(20), s.Gap(10))
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Text(i18n.T("chats.renameFolder")).Style(
				s.FontSize(19), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text), s.Grow(1),
			)
			a.iconButton(iconClose, 32, a.closeFolderEdit)
		})
		ui.Row().Style(s.Width(s.Fill), s.Gap(10)).Children(func() {
			ui.Column().Style(s.Width(74), s.Gap(3)).Children(func() {
				ui.Text(i18n.T("chats.folderEmoji")).Style(profileLabel)
				ui.TextInput(a.folderEditEmoji).
					MaxLength(8).
					Style(profileField).
					Label(i18n.T("chats.folderEmoji"))
			})
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(3)).Children(func() {
				ui.Text(i18n.T("chats.folderName")).Style(profileLabel)
				ui.TextInput(a.folderEditTitle).
					MaxLength(12).
					Style(profileField).
					Label(i18n.T("chats.folderName")).
					Ref(&a.folderEditEl)
			})
		})
		ui.Text(i18n.T("chats.folderRules")).Style(profileLabel)
		ui.Column().Style(s.Width(s.Fill), s.Gap(2)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
				a.folderRuleToggle(i18n.T("chats.folderRule.contacts"), "contacts")
				a.folderRuleToggle(i18n.T("chats.folderRule.nonContacts"), "non_contacts")
				a.folderRuleToggle(i18n.T("chats.folderRule.groups"), "groups")
			})
			ui.Row().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
				a.folderRuleToggle(i18n.T("chats.folderRule.channels"), "broadcasts")
				a.folderRuleToggle(i18n.T("chats.folderRule.bots"), "bots")
			})
			ui.Text(i18n.T("chats.folderExclude")).Style(profileLabel)
			ui.Row().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
				a.folderRuleToggle(i18n.T("chats.folderRule.muted"), "mute")
				a.folderRuleToggle(i18n.T("chats.folderRule.read"), "read")
				a.folderRuleToggle(i18n.T("chats.folderRule.archived"), "archived")
			})
			ui.Dynamic(func() {
				rules := a.currentFolderEditRules()
				ui.Row().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
					ui.Button(i18n.Tf("chats.folderIncludePeers", len(rules.IncludePeers))).Style(s.Height(30), s.FontSize(12)).
						OnClick(func() { a.openFolderPeerPicker("include") })
					ui.Button(i18n.Tf("chats.folderExcludePeers", len(rules.ExcludePeers))).Style(s.Height(30), s.FontSize(12)).
						OnClick(func() { a.openFolderPeerPicker("exclude") })
				})
			})
		})
		ui.Show(func() bool { return a.folderEditErr.Get() != "" }, func() {
			ui.Text(func() string { return a.folderEditErr.Get() }).Style(profileError)
		})
		ui.Row().Style(s.Width(s.Fill), s.Justify(s.End), s.Gap(8), s.PaddingTop(4)).Children(func() {
			ui.Button(i18n.T("common.cancel")).OnClick(a.closeFolderEdit)
			ui.PrimaryButton(i18n.T("common.save")).OnClick(a.saveFolderEdit)
		})
	})
}

func folderRuleEnabled(filters model.FolderFilters, key string) bool {
	switch key {
	case "contacts":
		return filters.Contacts
	case "non_contacts":
		return filters.NonContacts
	case "groups":
		return filters.Groups
	case "broadcasts":
		return filters.Broadcasts
	case "bots":
		return filters.Bots
	case "mute":
		return filters.ExcludeMuted
	case "read":
		return filters.ExcludeRead
	case "archived":
		return filters.ExcludeArchived
	}
	return false
}

func setFolderRule(filters model.FolderFilters, key string) model.FolderFilters {
	switch key {
	case "contacts":
		filters.Contacts = !filters.Contacts
	case "non_contacts":
		filters.NonContacts = !filters.NonContacts
	case "groups":
		filters.Groups = !filters.Groups
	case "broadcasts":
		filters.Broadcasts = !filters.Broadcasts
	case "bots":
		filters.Bots = !filters.Bots
	case "mute":
		filters.ExcludeMuted = !filters.ExcludeMuted
	case "read":
		filters.ExcludeRead = !filters.ExcludeRead
	case "archived":
		filters.ExcludeArchived = !filters.ExcludeArchived
	}
	return filters
}

func (a *App) folderRuleToggle(label, key string) {
	ui.Row().Style(
		s.Grow(1), s.Height(30), s.Padding(4, 8), s.Radius(6), s.Gap(6),
		s.Align(s.Center), s.Cursor(s.CursorPointer),
		s.Hover(s.Background(s.Palette.SurfaceHover)),
	).Children(func() {
		ui.Dynamic(func() {
			on := folderRuleEnabled(a.currentFolderEditRules(), key)
			bg := s.Transparent
			if on {
				bg = s.Palette.Accent
			}
			ui.Box().Style(
				s.Width(16), s.Height(16), s.Radius(8), s.Align(s.Center), s.Justify(s.Center),
				s.BorderWidth(1.5), s.BorderColor(s.Palette.Accent), s.Background(bg),
			).Children(func() {
				if on {
					ui.Icon(iconCheck).Style(s.Width(11), s.Height(11), s.TextColor(s.Palette.AccentText))
				}
			})
		})
		ui.Text(label).Style(s.FontSize(12), s.TextColor(s.Palette.Text), s.SingleLine(true))
	}).OnClick(func() {
		a.updateFolderEditRules(func(filters model.FolderFilters) model.FolderFilters {
			return setFolderRule(filters, key)
		})
	})
}

func (a *App) openFolderPeerPicker(mode string) {
	if mode != "exclude" {
		mode = "include"
	}
	a.folderPeersMode = mode
	rules := a.currentFolderEditRules()
	sel := map[model.PeerKey]bool{}
	keys := rules.IncludePeers
	if mode == "exclude" {
		keys = rules.ExcludePeers
	}
	for _, key := range keys {
		sel[key] = true
	}
	a.folderPeersQuery.Set("")
	a.folderPeersSel.Set(sel)
	a.folderPeersOpen.Set(true)
}

func (a *App) closeFolderPeerPicker() {
	a.folderPeersOpen.Set(false)
}

func (a *App) folderPeerDialogs() []*model.Dialog {
	dialogs := a.reg.DialogsSig.Get()
	query := strings.ToLower(strings.TrimSpace(a.folderPeersQuery.Get()))
	out := make([]*model.Dialog, 0, len(dialogs))
	for _, d := range dialogs {
		if d == nil || d.Peer == nil {
			continue
		}
		if query != "" && !strings.Contains(strings.ToLower(d.Peer.DisplayName()), query) &&
			!strings.Contains(strings.ToLower(d.Peer.Username), query) {
			continue
		}
		out = append(out, d)
	}
	return out
}

func (a *App) toggleFolderPeer(peer model.PeerKey) {
	a.folderPeersSel.Update(func(current map[model.PeerKey]bool) map[model.PeerKey]bool {
		next := make(map[model.PeerKey]bool, len(current)+1)
		for key, on := range current {
			next[key] = on
		}
		if next[peer] {
			delete(next, peer)
		} else {
			next[peer] = true
		}
		return next
	})
}

func (a *App) saveFolderPeerPicker() {
	selected := a.folderPeersSel.Peek()
	keys := make([]model.PeerKey, 0, len(selected))
	for _, d := range a.reg.Dialogs {
		if d == nil || d.Peer == nil {
			continue
		}
		if selected[d.Peer.Key] {
			keys = append(keys, d.Peer.Key)
		}
	}
	for key, on := range selected {
		if !on {
			continue
		}
		found := false
		for _, existing := range keys {
			if existing == key {
				found = true
				break
			}
		}
		if !found {
			keys = append(keys, key)
		}
	}
	mode := a.folderPeersMode
	a.updateFolderEditRules(func(filters model.FolderFilters) model.FolderFilters {
		if mode == "exclude" {
			filters.ExcludePeers = keys
		} else {
			filters.IncludePeers = keys
		}
		return filters
	})
	a.closeFolderPeerPicker()
}

func (a *App) folderPeersDialog() {
	ui.Dialog(a.folderPeersOpen, func(panel ui.Element) {
		panel.Label(i18n.T("chats.folderPeersTitle"))
		panel.Style(
			s.Width(s.Percent(92)), s.MaxWidth(480), s.Height(s.Percent(70)), s.MaxHeight(600),
			s.Padding(18), s.Gap(10),
		)
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Text(i18n.T("chats.folderPeersTitle")).Style(
				s.FontSize(19), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text), s.Grow(1),
			)
			ui.Dynamic(func() {
				title := i18n.T("chats.folderPeersInclude")
				if a.folderPeersMode == "exclude" {
					title = i18n.T("chats.folderPeersExclude")
				}
				ui.Text(title).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
			})
			a.iconButton(iconClose, 32, a.closeFolderPeerPicker)
		})
		ui.TextInput(a.folderPeersQuery).
			Placeholder(i18n.T("chats.search")).
			Style(searchDialogField).
			Label(i18n.T("chats.search"))
		ui.ScrollView().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(func() {
			ui.Dynamic(func() {
				a.folderPeersSel.Get()
				ui.Column().Style(s.Width(s.Fill), s.Gap(2)).Children(func() {
					for _, d := range a.folderPeerDialogs() {
						if d == nil || d.Peer == nil {
							continue
						}
						peer := d.Peer
						ui.Row().Style(
							s.Width(s.Fill), s.Padding(6, 10), s.Gap(10), s.Align(s.Center), s.Radius(8),
							s.Hover(s.Background(s.Palette.SurfaceHover)), s.Cursor(s.CursorPointer),
						).Children(func() {
							a.avatarView(peer, 32)
							ui.Text(func() string { peer.Sig.Get(); return peer.DisplayName() }).Style(
								s.FontSize(13), s.TextColor(s.Palette.Text), s.Grow(1), s.MinWidth(0), s.SingleLine(true),
							)
							ui.Dynamic(func() {
								selected := a.folderPeersSel.Get()[peer.Key]
								bg := s.Transparent
								if selected {
									bg = s.Palette.Accent
								}
								ui.Box().Style(
									s.Width(20), s.Height(20), s.Radius(10), s.Align(s.Center), s.Justify(s.Center),
									s.BorderWidth(1.5), s.BorderColor(s.Palette.Accent), s.Background(bg),
								).Children(func() {
									if selected {
										ui.Icon(iconCheck).Style(s.Width(13), s.Height(13), s.TextColor(s.Palette.AccentText))
									}
								})
							})
						}).OnClick(func() { a.toggleFolderPeer(peer.Key) })
					}
				})
			})
		})
		ui.Row().Style(s.Width(s.Fill), s.Justify(s.End), s.Gap(8)).Children(func() {
			ui.Button(i18n.T("common.cancel")).OnClick(a.closeFolderPeerPicker)
			ui.PrimaryButton(i18n.T("common.save")).OnClick(a.saveFolderPeerPicker)
		})
	})
}

func (a *App) setFolderEditRules(filters model.FolderFilters) {
	a.folderEditRulesValue = filters
	a.folderEditRules.Set(a.folderEditRules.Peek() + 1)
}

func (a *App) currentFolderEditRules() model.FolderFilters {
	a.folderEditRules.Get()
	return a.folderEditRulesValue
}

func (a *App) updateFolderEditRules(fn func(model.FolderFilters) model.FolderFilters) {
	a.setFolderEditRules(fn(a.folderEditRulesValue))
}
