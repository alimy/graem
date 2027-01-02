package appui

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/i18n"
	"github.com/alimy/graem/internal/model"
	"github.com/alimy/graem/internal/theme"
)

var (
	selectionBar = s.Of(
		s.Width(s.Fill), s.Height(44), s.PaddingX(10), s.Gap(6),
		s.Direction(s.Horizontal), s.Align(s.Center),
		s.Background(s.Palette.Surface),
		s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border),
	)
	selectionCount = s.Of(s.FontSize(13), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Accent), s.Grow(1))
)

func (a *App) startSelection(peer model.PeerKey, id int) {
	h := a.reg.Histories[peer]
	if h == nil || id <= 0 {
		return
	}
	m := h.MessageByID(id)
	if m == nil || m.Service {
		return
	}
	h.StartSelection(id)
}

func (a *App) toggleSelection(peer model.PeerKey, id int) {
	h := a.reg.Histories[peer]
	if h == nil || !h.Selecting || id <= 0 {
		return
	}
	if m := h.MessageByID(id); m == nil || m.Service {
		return
	}
	h.ToggleSelection(id)
	if len(h.Selected) == 0 {
		h.ClearSelection()
	}
}

func (a *App) clearSelection(peer model.PeerKey) {
	if h := a.reg.Histories[peer]; h != nil && h.Selecting {
		h.ClearSelection()
	}
}

func (a *App) selecting(peer model.PeerKey) bool {
	h := a.reg.Histories[peer]
	return h != nil && h.Selecting
}

func (a *App) selectionBarView(peer model.PeerKey) {
	ui.Show(func() bool {
		h := a.reg.Histories[peer]
		if h == nil {
			return false
		}
		h.RowsSig.Get()
		return h.Selecting
	}, func() {
		ui.Row().Style(selectionBar).Children(func() {
			a.iconButton(iconClose, 30, func() { a.clearSelection(peer) })
			a.iconButtonElement(iconSelect, 30, a.selectAllMessages).Label(i18n.T("selection.all"))
			ui.Text(func() string {
				h := a.reg.Histories[peer]
				if h == nil {
					return ""
				}
				h.RowsSig.Get()
				return i18n.Tf("selection.count", len(h.SelectedMessages()))
			}).Style(selectionCount)
			a.iconButton(iconForward, 30, func() { a.forwardSelected(peer) })
			a.iconButton(iconDownload, 30, func() { a.saveSelectedMedia(peer) })
			a.iconButton(iconCopy, 30, func() { a.copySelected(peer) })
			a.iconButton(iconDelete, 30, func() { a.deleteSelected(peer) })
		})
	})
}

func (a *App) forwardSelected(peer model.PeerKey) {
	a.openForwardSelection(peer)
}

func (a *App) copySelected(peer model.PeerKey) {
	h := a.reg.Histories[peer]
	if h == nil {
		return
	}
	var parts []string
	for _, m := range h.SelectedMessages() {
		if m != nil && strings.TrimSpace(m.Text) != "" {
			parts = append(parts, m.Text)
		}
	}
	if len(parts) == 0 {
		return
	}
	a.ctx.WriteClipboard(strings.Join(parts, "\n\n"))
	a.toast(i18n.T("chat.copied"))
}

func (a *App) deleteSelected(peer model.PeerKey) {
	h := a.reg.Histories[peer]
	if h == nil {
		return
	}
	msgs := h.SelectedMessages()
	if len(msgs) == 0 {
		return
	}
	ids := make([]int, 0, len(msgs))
	for _, m := range msgs {
		if m != nil && m.ID > 0 {
			ids = append(ids, m.ID)
		}
	}
	if len(ids) == 0 {
		return
	}
	a.confirm(i18n.T("chat.confirmDelete"), i18n.T("chat.confirmDeleteDetail"), func() {
		a.deleteSelectedNow(peer, ids)
	})
}

func (a *App) deleteSelectedNow(peer model.PeerKey, ids []int) {
	if len(ids) == 0 {
		return
	}
	if p := a.reg.Peer(peer); p != nil {
		a.service.DeleteMessages(p, ids)
	}
	a.reg.RemoveMessages(peer, ids)
	for _, id := range ids {
		delete(a.msgPeer, id)
	}
	if h := a.reg.Histories[peer]; h != nil {
		h.ClearSelection()
	}
	a.updateBadge()
}

func (a *App) selectionCheck(row model.ChatRow) {
	bg := s.Transparent
	if row.Selected {
		bg = theme.Accent
	}
	label := i18n.T("selection.toggle")
	if row.Msg != nil {
		label += " " + model.FirstLine(a.messagePreview(row.Msg), 60)
	}
	ui.Box().Style(
		s.Width(22), s.Height(22), s.Radius(11),
		s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer),
		s.BorderWidth(1.5), s.BorderColor(theme.Accent),
		s.Background(bg),
	).Children(func() {
		if row.Selected {
			ui.Icon(iconCheck).Style(s.Width(14), s.Height(14), s.TextColor(s.Palette.AccentText))
		}
	}).Label(label).Tooltip(label).Focusable().Role(ui.RoleCheckBox).Checked(row.Selected).
		OnClick(func() {
			if row.Msg != nil {
				a.toggleSelection(row.Msg.Peer, row.Msg.ID)
			}
		})
}

func (a *App) selectAllMessages() {
	key := model.PeerKey(a.selected.Peek())
	h := a.reg.Histories[key]
	if h == nil {
		return
	}
	ids := make([]int, 0, len(h.Messages))
	for _, m := range h.Messages {
		if m != nil && m.ID > 0 && !m.Service {
			ids = append(ids, m.ID)
		}
	}
	if len(ids) == 0 {
		return
	}
	h.StartSelectionIDs(ids)
}

func (a *App) copySelectedShortcut() {
	key := model.PeerKey(a.selected.Peek())
	if a.selecting(key) {
		a.copySelected(key)
	}
}

func (a *App) pruneSelection(peer model.PeerKey, ids []int) {
	h := a.reg.Histories[peer]
	if h == nil || !h.Selecting {
		return
	}
	for _, id := range ids {
		delete(h.Selected, id)
	}
	if len(h.Selected) == 0 {
		h.ClearSelection()
		return
	}
	h.Rebuild()
}

func mediaMessagesOf(msgs []*model.Message) []*model.Message {
	out := make([]*model.Message, 0, len(msgs))
	for _, m := range msgs {
		if m == nil || m.Media.Location.Kind == model.LocationNone {
			continue
		}
		switch m.Media.Kind {
		case model.MediaPhoto, model.MediaVideo, model.MediaVoice, model.MediaAudio, model.MediaSticker, model.MediaGif, model.MediaFile:
			out = append(out, m)
		}
	}
	return out
}

func (a *App) selectedMediaMessages(peer model.PeerKey) []*model.Message {
	h := a.reg.Histories[peer]
	if h == nil {
		return nil
	}
	return mediaMessagesOf(h.SelectedMessages())
}

func (a *App) saveSelectedMedia(peer model.PeerKey) {
	if len(a.selectedMediaMessages(peer)) == 0 {
		a.toast(i18n.T("selection.noMedia"))
		return
	}
	ctx := a.ctx
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Title:     i18n.T("selection.saveMedia"),
			Directory: true,
		})
		if err != nil || len(paths) == 0 {
			return
		}
		if ctx != nil {
			ctx.Post(func() { a.saveSelectedMediaToDir(peer, paths[0]) })
			return
		}
		a.saveSelectedMediaToDir(peer, paths[0])
	}()
}

func (a *App) saveSelectedMediaToDir(peer model.PeerKey, dir string) {
	msgs := a.selectedMediaMessages(peer)
	if len(msgs) == 0 || dir == "" || a.service == nil {
		return
	}
	a.saveMediaMessagesToDir(msgs, dir, func() {
		if h := a.reg.Histories[peer]; h != nil {
			h.ClearSelection()
		}
	})
}

func (a *App) saveAlbumMedia(album []*model.Message) {
	msgs := mediaMessagesOf(album)
	if len(msgs) == 0 {
		a.toast(i18n.T("selection.noMedia"))
		return
	}
	ctx := a.ctx
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Title:     i18n.T("selection.saveMedia"),
			Directory: true,
		})
		if err != nil || len(paths) == 0 {
			return
		}
		if ctx != nil {
			ctx.Post(func() { a.saveMediaMessagesToDir(msgs, paths[0], nil) })
			return
		}
		a.saveMediaMessagesToDir(msgs, paths[0], nil)
	}()
}

func (a *App) saveMediaMessagesToDir(msgs []*model.Message, dir string, done func()) {
	if len(msgs) == 0 || dir == "" || a.service == nil {
		return
	}
	go func() {
		saved := 0
		for _, m := range msgs {
			dlCtx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
			data, err := a.service.DownloadWithProgress(dlCtx, m.Media.Location, nil)
			cancel()
			if err != nil || len(data) == 0 {
				continue
			}
			path := filepath.Join(dir, exportMediaName(m))
			if err := os.WriteFile(path, data, 0o644); err != nil {
				continue
			}
			saved++
		}
		a.postUI(func() {
			if saved > 0 {
				if done != nil {
					done()
				}
				a.toast(i18n.Tf("selection.mediaSaved", saved))
				return
			}
			a.toast(i18n.T("selection.saveFailed"))
		})
	}()
}
