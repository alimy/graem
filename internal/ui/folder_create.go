package appui

import (
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/i18n"
	"github.com/alimy/graem/internal/model"
)

func (a *App) openFolderCreate() {
	a.folderCreateTitle.Set("")
	a.folderCreateEmoji.Set("")
	a.folderCreateQuery.Set("")
	a.folderCreateSel.Set(map[model.PeerKey]bool{})
	a.folderCreateErr.Set("")
	a.setFolderCreateFilters(model.FolderFilters{})
	a.folderCreateOpen.Set(true)
	if a.ctx != nil {
		a.ctx.After(50*time.Millisecond, func() {
			if a.folderCreateEl.Valid() {
				a.folderCreateEl.Focus()
			}
		})
	}
}

func (a *App) closeFolderCreate() {
	a.folderCreateOpen.Set(false)
}

func (a *App) toggleFolderCreate(peer model.PeerKey) {
	current := a.folderCreateSel.Peek()
	updated := make(map[model.PeerKey]bool, len(current)+1)
	for key, on := range current {
		updated[key] = on
	}
	if updated[peer] {
		delete(updated, peer)
	} else {
		updated[peer] = true
	}
	a.folderCreateSel.Set(updated)
}

func (a *App) folderCreateDialogs() []*model.Dialog {
	dialogs := a.reg.DialogsSig.Get()
	query := strings.ToLower(strings.TrimSpace(a.folderCreateQuery.Get()))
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

func (a *App) saveFolderCreate() {
	title := strings.TrimSpace(a.folderCreateTitle.Peek())
	if title == "" {
		a.folderCreateErr.Set(i18n.T("chats.folderNameRequired"))
		return
	}
	selected := a.folderCreateSel.Peek()
	peers := make([]*model.Peer, 0, len(selected))
	for key, on := range selected {
		if !on {
			continue
		}
		if peer := a.reg.Peer(key); peer != nil {
			peers = append(peers, peer)
		}
	}
	filters := a.currentFolderCreateFilters()
	if len(peers) == 0 && !folderFiltersHasAny(filters) {
		a.folderCreateErr.Set(i18n.T("chats.folderSelectRequired"))
		return
	}
	a.service.CreateFolder(title, a.folderCreateEmoji.Peek(), peers, filters)
	a.folderCreateOpen.Set(false)
}

func (a *App) folderCreateDialog() {
	ui.Dialog(a.folderCreateOpen, func(panel ui.Element) {
		panel.Label(i18n.T("chats.createFolder"))
		panel.Style(
			s.Width(s.Percent(92)), s.MaxWidth(520),
			s.Height(s.Percent(76)), s.MaxHeight(640),
			s.Padding(18), s.Gap(10),
		)
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Text(i18n.T("chats.createFolder")).Style(
				s.FontSize(19), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text), s.Grow(1),
			)
			a.iconButton(iconClose, 32, a.closeFolderCreate)
		})
		ui.Row().Style(s.Width(s.Fill), s.Gap(10)).Children(func() {
			ui.Column().Style(s.Width(74), s.Gap(3)).Children(func() {
				ui.Text(i18n.T("chats.folderEmoji")).Style(profileLabel)
				ui.TextInput(a.folderCreateEmoji).
					MaxLength(8).
					Style(profileField).
					Label(i18n.T("chats.folderEmoji"))
			})
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(3)).Children(func() {
				ui.Text(i18n.T("chats.folderName")).Style(profileLabel)
				ui.TextInput(a.folderCreateTitle).
					MaxLength(12).
					Style(profileField).
					Label(i18n.T("chats.folderName")).
					Ref(&a.folderCreateEl)
			})
		})
		ui.Text(i18n.T("chats.folderRules")).Style(profileLabel)
		ui.Column().Style(s.Width(s.Fill), s.Gap(2)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
				a.folderCreateRuleToggle(i18n.T("chats.folderRule.contacts"), "contacts")
				a.folderCreateRuleToggle(i18n.T("chats.folderRule.nonContacts"), "non_contacts")
				a.folderCreateRuleToggle(i18n.T("chats.folderRule.groups"), "groups")
			})
			ui.Row().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
				a.folderCreateRuleToggle(i18n.T("chats.folderRule.channels"), "broadcasts")
				a.folderCreateRuleToggle(i18n.T("chats.folderRule.bots"), "bots")
				a.folderCreateRuleToggle(i18n.T("chats.folderRule.muted"), "mute")
			})
			ui.Row().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
				a.folderCreateRuleToggle(i18n.T("chats.folderRule.read"), "read")
				a.folderCreateRuleToggle(i18n.T("chats.folderRule.archived"), "archived")
			})
		})
		ui.TextInput(a.folderCreateQuery).
			Placeholder(i18n.T("chats.search")).
			Style(searchDialogField).
			Label(i18n.T("chats.search"))
		ui.Box().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(func() {
			ui.List(func() []*model.Dialog { return a.folderCreateDialogs() },
				func(d *model.Dialog) string {
					if d == nil || d.Peer == nil {
						return ""
					}
					return string(d.Peer.Key)
				},
				func(d *model.Dialog, _ ui.ListRow) {
					a.folderCreateRow(d)
				}).
				EstimatedRowHeight(52).
				RowStyle(s.Of(s.Width(s.Fill), s.Height(52))).
				Style(s.Width(s.Fill), s.Height(s.Fill)).
				Label(i18n.T("chats.createFolder"))
		})
		ui.Show(func() bool { return a.folderCreateErr.Get() != "" }, func() {
			ui.Text(func() string { return a.folderCreateErr.Get() }).Style(profileError)
		})
		ui.Row().Style(s.Width(s.Fill), s.Justify(s.End), s.Gap(8), s.PaddingTop(4)).Children(func() {
			ui.Button(i18n.T("common.cancel")).OnClick(a.closeFolderCreate)
			ui.PrimaryButton(i18n.T("chats.createFolder")).OnClick(a.saveFolderCreate)
		})
	})
}

func (a *App) folderCreateRow(d *model.Dialog) {
	if d == nil || d.Peer == nil {
		return
	}
	peer := d.Peer
	ui.Row().Style(
		s.Width(s.Fill), s.Height(52), s.Padding(6, 10),
		s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(10),
		s.Hover(s.Background(s.Palette.SurfaceHover)), s.Cursor(s.CursorPointer),
	).Children(func() {
		a.avatarView(peer, 32)
		ui.Text(func() string {
			peer.Sig.Get()
			return peer.DisplayName()
		}).Style(s.FontSize(13), s.SingleLine(true), s.Grow(1))
		ui.Dynamic(func() {
			selected := a.folderCreateSel.Get()[peer.Key]
			bg := s.Transparent
			if selected {
				bg = s.Palette.Accent
			}
			ui.Box().Style(
				s.Width(20), s.Height(20), s.Radius(10),
				s.Align(s.Center), s.Justify(s.Center),
				s.BorderWidth(1.5), s.BorderColor(s.Palette.Accent), s.Background(bg),
			).Children(func() {
				if selected {
					ui.Icon(iconCheck).Style(s.Width(13), s.Height(13), s.TextColor(s.Palette.AccentText))
				}
			})
		})
	}).OnClick(func() { a.toggleFolderCreate(peer.Key) })
}

func folderFiltersHasAny(filters model.FolderFilters) bool {
	return filters.Contacts || filters.NonContacts || filters.Groups || filters.Broadcasts || filters.Bots ||
		filters.ExcludeMuted || filters.ExcludeRead || filters.ExcludeArchived ||
		len(filters.IncludePeers) > 0 || len(filters.ExcludePeers) > 0
}

func (a *App) setFolderCreateFilters(filters model.FolderFilters) {
	a.folderCreateFilter = filters
	a.folderCreateRules.Set(a.folderCreateRules.Peek() + 1)
}

func (a *App) currentFolderCreateFilters() model.FolderFilters {
	a.folderCreateRules.Get()
	return a.folderCreateFilter
}

func (a *App) folderCreateRuleToggle(label, key string) {
	ui.Row().Style(
		s.Grow(1), s.Height(30), s.Padding(4, 8), s.Radius(6), s.Gap(6),
		s.Align(s.Center), s.Cursor(s.CursorPointer),
		s.Hover(s.Background(s.Palette.SurfaceHover)),
	).Children(func() {
		ui.Dynamic(func() {
			on := folderRuleEnabled(a.currentFolderCreateFilters(), key)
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
		a.setFolderCreateFilters(setFolderRule(a.currentFolderCreateFilters(), key))
	})
}
