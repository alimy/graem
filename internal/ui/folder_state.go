package appui

import (
	"strings"

	"github.com/alimy/graem/internal/i18n"
	"github.com/alimy/graem/internal/model"
)

func (a *App) folderID() int {
	if id := a.customFolder.Peek(); id > 0 {
		return id
	}
	if a.archive.Peek() {
		return 1
	}
	return 0
}

func (a *App) folderDialogs() []*model.Dialog {
	if id := a.customFolder.Get(); id > 0 {
		return a.customDialogs.Get()[id]
	}
	dialogs := a.reg.DialogsSig.Get()
	archive := a.archive.Get()
	out := make([]*model.Dialog, 0, len(dialogs))
	for _, d := range dialogs {
		if d == nil || (d.FolderID == 1) != archive {
			continue
		}
		out = append(out, d)
	}
	return out
}

func (a *App) folderLabel() string {
	if id := a.customFolder.Get(); id > 0 {
		for _, folder := range a.folders.Get() {
			if folder.ID == id {
				return folder.Title
			}
		}
		return i18n.T("chats.title")
	}
	if a.archive.Get() {
		return i18n.T("chats.archive")
	}
	return i18n.T("chats.title")
}

func (a *App) searchDialogs() []*model.Dialog {
	dialogs := a.folderDialogs()
	query := strings.ToLower(strings.TrimSpace(a.query.Get()))
	if query == "" {
		return dialogs
	}
	out := make([]*model.Dialog, 0, len(dialogs))
	for _, d := range dialogs {
		if d.Peer == nil {
			continue
		}
		if strings.Contains(strings.ToLower(d.Peer.DisplayName()), query) ||
			strings.Contains(strings.ToLower(d.Peer.Username), query) {
			out = append(out, d)
		}
	}
	return out
}

func (a *App) setFolder(archive bool) {
	if archive {
		a.setFolderID(1)
		return
	}
	a.setFolderID(0)
}

func (a *App) setFolderID(id int) {
	if a.folderID() == id {
		return
	}
	if id == 1 {
		a.archive.Set(true)
		a.customFolder.Set(0)
	} else if id > 1 {
		a.archive.Set(false)
		a.customFolder.Set(id)
		a.loadFolder(id)
	} else {
		a.archive.Set(false)
		a.customFolder.Set(0)
	}
	a.ensureSelectedInFolder()
}

func (a *App) loadFolder(id int) {
	if id <= 1 || a.folderLoading.Peek() == id {
		return
	}
	a.folderLoading.Set(id)
	a.service.LoadFolderDialogs(id)
}

func (a *App) ensureSelectedInFolder() {
	key := model.PeerKey(a.selected.Peek())
	if key == "" {
		return
	}
	for _, d := range a.folderDialogs() {
		if d != nil && d.Peer != nil && d.Peer.Key == key {
			return
		}
	}
	a.selected.Set("")
	a.narrowChat.Set(false)
	a.setInfoOpen(false)
}

func (a *App) OnFolders(folders []model.Folder) {
	a.folders.Set(folders)
	a.persistFolders()
	if id := a.customFolder.Peek(); id > 0 {
		for _, folder := range folders {
			if folder.ID == id {
				return
			}
		}
		a.setFolderID(0)
	}
}

func (a *App) OnFolderDialogs(folderID int, dialogs []*model.Dialog, peers []*model.Peer) {
	a.OnPeers(peers)
	current := a.customDialogs.Peek()
	updated := make(map[int][]*model.Dialog, len(current)+1)
	for id, list := range current {
		updated[id] = list
	}
	updated[folderID] = dialogs
	a.customDialogs.Set(updated)
	if a.folderLoading.Peek() == folderID {
		a.folderLoading.Set(0)
	}
	if a.customFolder.Peek() == folderID {
		a.ensureSelectedInFolder()
	}
}

func (a *App) rememberMessagePeer(m *model.Message) {
	if m == nil || m.ID == 0 {
		return
	}
	a.msgPeer[m.ID] = m.Peer
}

func (a *App) removePeer(peer model.PeerKey) {
	dialogs := a.reg.Dialogs[:0]
	for _, d := range a.reg.Dialogs {
		if d.Peer == nil || d.Peer.Key != peer {
			dialogs = append(dialogs, d)
		}
	}
	a.reg.Dialogs = dialogs
	delete(a.reg.Histories, peer)
	delete(a.reg.Peers, peer)
	delete(a.drafts, peer)
	for id, key := range a.msgPeer {
		if key == peer {
			delete(a.msgPeer, id)
		}
	}
	if a.selected.Peek() == string(peer) {
		a.selected.Set("")
		a.narrowChat.Set(false)
		a.setInfoOpen(false)
	}
	a.reg.SortDialogs()
	a.updateBadge()
}

func (a *App) toggleSilentSend() {
	a.silent.Update(func(on bool) bool { return !on })
}

func dialogInFolder(d *model.Dialog, folder model.Folder) bool {
	if d == nil || d.Peer == nil {
		return false
	}
	peer := d.Peer
	filters := folder.Filters
	for _, key := range filters.ExcludePeers {
		if key == peer.Key {
			return false
		}
	}
	if filters.ExcludeArchived && d.FolderID == 1 {
		return false
	}
	if filters.ExcludeMuted && d.Muted {
		return false
	}
	if filters.ExcludeRead && d.Unread == 0 {
		return false
	}
	included := false
	for _, key := range filters.IncludePeers {
		if key == peer.Key {
			included = true
			break
		}
	}
	if !included {
		switch {
		case filters.Contacts && peer.Kind == model.PeerUser && peer.IsContact:
			included = true
		case filters.NonContacts && peer.Kind == model.PeerUser && !peer.IsContact:
			included = true
		case filters.Groups && (peer.IsGroup || peer.Kind == model.PeerChat):
			included = true
		case filters.Broadcasts && peer.IsChannel:
			included = true
		case filters.Bots && peer.Kind == model.PeerUser && peer.IsBot:
			included = true
		}
	}
	return included
}

func (a *App) folderUnreadCount(id int) int {
	if id <= 0 {
		return 0
	}
	if id == 1 {
		total := 0
		for _, d := range a.reg.DialogsSig.Peek() {
			if d != nil && d.FolderID == 1 && d.Unread > 0 {
				total += d.Unread
			}
		}
		return total
	}
	var folder *model.Folder
	for _, candidate := range a.folders.Peek() {
		if candidate.ID == id {
			copy := candidate
			folder = &copy
			break
		}
	}
	if folder == nil {
		return 0
	}
	dialogs := a.reg.DialogsSig.Peek()
	total := 0
	for _, d := range dialogs {
		if d != nil && d.Unread > 0 && dialogInFolder(d, *folder) {
			total += d.Unread
		}
	}
	return total
}
