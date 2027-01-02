package appui

import (
	"strconv"

	"github.com/alimy/graem/internal/i18n"
	"github.com/alimy/graem/internal/model"
	"github.com/alimy/graem/internal/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (a *App) folderChip(id int, label string, color int, hasColor bool) {
	active := func() bool { return a.folderID() == id }
	unread := a.folderUnreadCount(id)
	unreadLabel := ""
	if unread > 0 {
		unreadLabel = strconv.Itoa(unread)
		if unread > 99 {
			unreadLabel = "99+"
		}
	}
	width := float32(30)
	for _, r := range label {
		if r < 128 {
			width += 8
		} else {
			width += 14
		}
	}
	if hasColor {
		width += 10
	}
	if unreadLabel != "" {
		width += 8 + float32(len(unreadLabel))*6
	}
	el := ui.Box().Style(
		folderTab,
		s.Width(width),
		s.Background(func() s.Color {
			if a.folderDropTarget.Get() == id && a.folderDragging.Get() != id {
				return theme.Accent
			}
			if active() {
				return theme.Raised
			}
			return s.Transparent
		}),
		s.Hover(s.Background(theme.Hover)),
	)
	el.Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(4)).Children(func() {
			if hasColor {
				ui.Box().Style(s.Width(7), s.Height(7), s.Radius(4), s.Background(theme.FolderTagColor(color)))
			}
			ui.Text(label).Style(
				s.FontSize(12), s.FontWeight(s.Semibold), s.SingleLine(true),
				s.TextColor(func() s.Color {
					if a.folderDropTarget.Get() == id && a.folderDragging.Get() != id {
						return theme.OnAccent
					}
					if active() {
						return s.Palette.Text
					}
					return s.Palette.TextMuted
				}),
			)
			if unreadLabel != "" {
				ui.Box().Style(
					s.Height(16), s.MinWidth(16), s.PaddingX(4), s.Radius(8),
					s.Align(s.Center), s.Justify(s.Center), s.Background(theme.Accent),
				).Children(func() {
					ui.Text(unreadLabel).Style(s.FontSize(10), s.FontWeight(s.Bold), s.TextColor(theme.OnAccent))
				})
			}
		})
	})
	el.OnClick(func() { a.setFolderID(id) })
	if id > 1 {
		el = el.Drag(folderDrag{ID: id}).
			OnDragging(func(on bool) {
				if on {
					a.folderDragging.Set(id)
					return
				}
				a.folderDragging.Set(0)
				a.folderDropTarget.Set(0)
			}).
			OnDragMissed(func(ui.Point) {
				a.folderDropTarget.Set(0)
			}).
			OnDragOver(func(v folderDrag, over bool) {
				if over {
					if v.ID != id {
						a.folderDropTarget.Set(id)
					}
					return
				}
				if a.folderDropTarget.Peek() == id {
					a.folderDropTarget.Set(0)
				}
			}).
			OnDrop(func(v folderDrag, _ ui.Point) {
				a.folderDropTarget.Set(0)
				a.folderDragging.Set(0)
				if v.ID != id {
					a.moveFolderTo(v.ID, id)
				}
			})
		el.ContextMenu(func(menu *ui.Menu) {
			styleMenu(menu)
			folders := a.folders.Peek()
			index := -1
			for i, folder := range folders {
				if folder.ID == id {
					index = i
					break
				}
			}
			a.menuItem(menu, i18n.T("chats.renameFolder"), iconEdit).OnClick(func() {
				if index >= 0 {
					a.openFolderEditor(id, folders[index].Title, folders[index].Emoticon)
					a.setFolderEditRules(folders[index].Filters)
				}
			})
			a.menuItem(menu, i18n.T("chats.moveFolderLeft"), iconBack).
				Disabled(index <= 0).OnClick(func() { a.moveFolder(id, -1) })
			a.menuItem(menu, i18n.T("chats.moveFolderRight"), iconNext).
				Disabled(index < 0 || index >= len(folders)-1).OnClick(func() { a.moveFolder(id, 1) })
			a.menuItem(menu, i18n.T("chats.folderLinks"), iconLink).OnClick(func() {
				a.openFolderLinks(id)
			})
			a.menuItem(menu, i18n.T("chats.copyFolderLink"), iconLink).OnClick(func() {
				a.exportFolderLink(id)
			})
			if index >= 0 {
				current := folders[index]
				a.menuSubmenu(menu, i18n.T("chats.folderColor"), iconTheme, func(sub *ui.Menu) {
					for i := 0; i < 8; i++ {
						color := i
						sub.Item(i18n.Tf("chats.folderColorName", color+1)).
							Radio(current.HasColor && current.Color == color).
							OnClick(func() { a.setFolderColor(id, color) })
					}
				})
			}
			menu.Separator()
			a.menuItem(menu, i18n.T("chats.deleteFolder"), iconDelete).Danger().
				IconColor(s.Palette.Danger).
				OnClick(func() { a.deleteFolder(id, label) })
		})
	}
}

func (a *App) deleteFolder(id int, label string) {
	if id <= 1 {
		return
	}
	a.confirmAction(i18n.T("chats.deleteFolder"), i18n.Tf("chats.deleteFolderDetail", label), i18n.T("common.delete"), func() {
		a.deleteFolderNow(id)
	})
}

func (a *App) deleteFolderNow(id int) {
	if id <= 1 {
		return
	}
	a.service.DeleteFolder(id)
}

func (a *App) OnFolderDeleted(folderID int) {
	current := a.folders.Peek()
	out := make([]model.Folder, 0, len(current))
	for _, folder := range current {
		if folder.ID != folderID {
			out = append(out, folder)
		}
	}
	a.folders.Set(out)
	a.persistFolders()
	dialogs := a.customDialogs.Peek()
	if _, ok := dialogs[folderID]; ok {
		updated := make(map[int][]*model.Dialog, len(dialogs))
		for id, list := range dialogs {
			if id != folderID {
				updated[id] = list
			}
		}
		a.customDialogs.Set(updated)
	}
	if a.customFolder.Peek() == folderID {
		a.setFolderID(0)
	}
	a.toast(i18n.T("chats.folderDeleted"))
}

func (a *App) moveFolder(id, delta int) {
	folders := a.folders.Peek()
	index := -1
	for i, folder := range folders {
		if folder.ID == id {
			index = i
			break
		}
	}
	target := index + delta
	if index < 0 || target < 0 || target >= len(folders) {
		return
	}
	out := append([]model.Folder(nil), folders...)
	out[index], out[target] = out[target], out[index]
	a.applyFolderOrder(out)
}

func (a *App) moveFolderTo(id, targetID int) {
	if id == targetID {
		return
	}
	folders := a.folders.Peek()
	from, to := -1, -1
	for i, folder := range folders {
		switch folder.ID {
		case id:
			from = i
		case targetID:
			to = i
		}
	}
	if from < 0 || to < 0 || from == to {
		return
	}
	moved := folders[from]
	out := make([]model.Folder, 0, len(folders))
	out = append(out, folders[:from]...)
	out = append(out, folders[from+1:]...)
	insert := to
	if insert > len(out) {
		insert = len(out)
	}
	out = append(out, model.Folder{})
	copy(out[insert+1:], out[insert:])
	out[insert] = moved
	a.applyFolderOrder(out)
}

func (a *App) applyFolderOrder(out []model.Folder) {
	a.folders.Set(out)
	a.persistFolders()
	ids := make([]int, 0, len(out))
	for _, folder := range out {
		ids = append(ids, folder.ID)
	}
	a.service.ReorderFolders(ids)
}

func (a *App) OnFoldersOrder(ids []int) {
	current := a.folders.Peek()
	byID := make(map[int]model.Folder, len(current))
	for _, folder := range current {
		byID[folder.ID] = folder
	}
	out := make([]model.Folder, 0, len(current))
	for _, id := range ids {
		if folder, ok := byID[id]; ok {
			out = append(out, folder)
			delete(byID, id)
		}
	}
	for _, folder := range current {
		if _, ok := byID[folder.ID]; ok {
			out = append(out, folder)
		}
	}
	a.folders.Set(out)
	a.persistFolders()
}

func (a *App) setFolderColor(id, color int) {
	a.service.SetFolderColor(id, color)
}

func (a *App) OnFolderColor(folderID int, color int) {
	current := a.folders.Peek()
	out := make([]model.Folder, 0, len(current))
	for _, folder := range current {
		if folder.ID == folderID {
			folder.Color = color
			folder.HasColor = true
		}
		out = append(out, folder)
	}
	a.folders.Set(out)
	a.persistFolders()
}

func (a *App) persistFolders() {
	if a.hooks.Store != nil {
		a.hooks.Store.PersistFolders(a.folders.Peek())
	}
}

func (a *App) exportFolderLink(folderID int) {
	var folder model.Folder
	found := false
	for _, item := range a.folders.Peek() {
		if item.ID == folderID {
			folder = item
			found = true
			break
		}
	}
	if !found || folderID <= 1 {
		return
	}
	peers := make([]*model.Peer, 0, len(folder.Filters.IncludePeers))
	for _, key := range folder.Filters.IncludePeers {
		if peer := a.reg.Peer(key); peer != nil && (peer.Kind == model.PeerChannel || peer.Kind == model.PeerChat) {
			peers = append(peers, peer)
		}
	}
	if len(peers) == 0 {
		a.toast(i18n.T("chats.folderLinkNoChats"))
		return
	}
	if a.service == nil || !a.service.IsReady() {
		a.toast(i18n.T("auth.connecting"))
		return
	}
	go func() {
		url, err := a.service.ExportFolderInvite(folderID, peers, folder.Title)
		a.postUI(func() {
			if err != nil || url == "" {
				a.toast(i18n.T("chats.folderLinkFailed"))
				return
			}
			if a.ctx != nil {
				a.ctx.WriteClipboard(url)
			}
			a.toast(i18n.T("chats.folderLinkCopied"))
		})
	}()
}
