package appui

import (
	"github.com/alimy/graem/internal/i18n"
	"github.com/alimy/graem/internal/model"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (a *App) startChatSelection(peer model.PeerKey) {
	if peer == "" {
		return
	}
	a.chatSelecting.Set(true)
	a.chatSelected.Set(map[model.PeerKey]bool{peer: true})
}

func (a *App) clearChatSelection() {
	a.chatSelecting.Set(false)
	a.chatSelected.Set(nil)
}

func (a *App) toggleChatSelection(peer model.PeerKey) {
	if peer == "" {
		return
	}
	a.chatSelected.Update(func(current map[model.PeerKey]bool) map[model.PeerKey]bool {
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
	if len(a.chatSelected.Peek()) == 0 {
		a.chatSelecting.Set(false)
	}
}

func (a *App) selectedChatDialogs() []*model.Dialog {
	selected := a.chatSelected.Get()
	out := make([]*model.Dialog, 0, len(selected))
	for key, on := range selected {
		if !on {
			continue
		}
		if d := a.reg.Dialog(key); d != nil {
			out = append(out, d)
		}
	}
	return out
}

func (a *App) chatSelectionBarView() {
	selectionStyle := s.Of(
		s.Width(s.Fill), s.Height(40), s.PaddingX(8), s.Gap(4),
		s.Direction(s.Horizontal), s.Align(s.Center),
		s.Background(s.Palette.Surface),
		s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border),
	)
	ui.Row().Style(selectionStyle).Children(func() {
		a.iconButton(iconClose, 28, a.clearChatSelection)
		ui.Text(func() string {
			a.chatSelected.Get()
			return i18n.Tf("selection.count", len(a.chatSelected.Get()))
		}).Style(s.FontSize(12), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Accent), s.Grow(1), s.SingleLine(true))
		a.iconButton(iconCheck, 28, a.markSelectedChatsRead)
		a.iconButton(iconMute, 28, a.muteSelectedChats)
		a.iconButton(iconArchive, 28, a.archiveSelectedChats)
		a.iconButton(iconDelete, 28, a.deleteSelectedChats)
	})
}

func (a *App) markSelectedChatsRead() {
	for _, d := range a.selectedChatDialogs() {
		if d != nil && d.Unread > 0 {
			a.markDialogRead(d)
		}
	}
	a.clearChatSelection()
}

func (a *App) muteSelectedChats() {
	for _, d := range a.selectedChatDialogs() {
		if d != nil && d.Peer != nil {
			a.setNotifyPreset(d.Peer.Key, len(notifyMutePresets)-1)
		}
	}
	a.clearChatSelection()
}

func (a *App) archiveSelectedChats() {
	archive := !a.archive.Peek()
	for _, d := range a.selectedChatDialogs() {
		if d == nil || d.Peer == nil {
			continue
		}
		a.service.SetArchived(d.Peer, archive)
		if archive {
			d.FolderID = 1
		} else {
			d.FolderID = 0
		}
		d.Touch()
		a.saveDialog(d)
	}
	a.reg.DialogsSig.Set(a.reg.Dialogs)
	a.clearChatSelection()
	a.ensureSelectedInFolder()
}

func (a *App) deleteSelectedChats() {
	dialogs := a.selectedChatDialogs()
	if len(dialogs) == 0 {
		return
	}
	a.confirm(i18n.T("chats.deleteConfirm"), i18n.T("chats.deleteDetail"), func() {
		for _, d := range dialogs {
			if d == nil || d.Peer == nil {
				continue
			}
			a.service.DeleteChat(d.Peer, false)
			a.removeDialogLocal(d.Peer.Key)
			if a.selected.Peek() == string(d.Peer.Key) {
				a.selected.Set("")
			}
		}
		a.clearChatSelection()
		a.ensureSelectedInFolder()
		a.updateBadge()
	})
}

func (a *App) removeDialogLocal(peer model.PeerKey) {
	out := make([]*model.Dialog, 0, len(a.reg.Dialogs))
	for _, d := range a.reg.Dialogs {
		if d != nil && d.Peer != nil && d.Peer.Key == peer {
			continue
		}
		out = append(out, d)
	}
	a.reg.Dialogs = out
	a.reg.SortDialogs()
	a.reg.DialogsSig.Set(a.reg.Dialogs)
}
