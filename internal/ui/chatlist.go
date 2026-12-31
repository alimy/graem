package appui

import (
	"fmt"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/i18n"
	"github.com/alimy/graem/internal/model"
	"github.com/alimy/graem/internal/theme"
)

type folderDrag struct {
	ID int
}

var (
	sidebarStyle = s.Of(
		s.Width(theme.SidebarWidth),
		s.Height(s.Fill),
		s.NoShrink(true),
		s.Background(theme.DialogBG),
		s.BorderWidth(0, 0, 0, 1),
		s.BorderColor(theme.DialogBorder),
	)
	searchWrap = s.Of(s.Padding(4, 12, 6, 12))
	folderRow  = s.Of(s.Width(s.Fill), s.Height(38), s.PaddingX(12), s.Gap(6), s.Align(s.Center), s.Overflow(s.ScrollX))
	folderTab  = s.Of(
		s.Height(28), s.PaddingX(12), s.Radius(14),
		s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer),
	)
	connectionBar = s.Of(
		s.Width(s.Fill), s.Height(24), s.PaddingX(12), s.Gap(6),
		s.Align(s.Center), s.Background(s.Palette.Surface),
	)
	searchStyle = s.Of(
		s.Width(s.Fill), s.Height(theme.SearchHeight),
		s.PaddingX(12), s.FontSize(13), s.Radius(7),
		s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
	)
	dialogRowStyle = s.Of(
		s.Width(s.Fill), s.Height(theme.DialogRowHeight),
		s.Padding(8, 16, 8, 10),
		s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(10),
		s.Hover(s.Background(theme.DialogHover)),
	)
	dialogName   = s.Of(s.FontSize(13), s.FontWeight(s.Semibold), s.SingleLine(true), s.Grow(1))
	dialogPrev   = s.Of(s.FontSize(13), s.SingleLine(true), s.Grow(1))
	dialogTime   = s.Of(s.FontSize(12), s.SingleLine(true))
	unreadText   = s.Of(s.FontSize(12), s.FontWeight(s.Bold), s.TextColor(theme.UnreadFG))
	unreadPill   = s.Of(s.Height(theme.UnreadBadge), s.MinWidth(theme.UnreadBadge), s.PaddingX(5), s.Radius(theme.UnreadBadge/2), s.Align(s.Center), s.Justify(s.Center))
	reactionPill = s.Of(
		s.Height(theme.UnreadBadge), s.MinWidth(theme.UnreadBadge), s.PaddingX(4),
		s.Radius(theme.UnreadBadge/2), s.Direction(s.Horizontal),
		s.Align(s.Center), s.Justify(s.Center), s.Gap(2),
	)
	onlineDot = s.Of(
		s.Width(10), s.Height(10), s.Radius(5),
		s.Position(s.Absolute), s.Right(0), s.Bottom(0),
		s.Background(theme.Online), s.BorderWidth(2), s.BorderColor(theme.DialogBG),
	)
)

func (a *App) sidebar() {
	ui.Column().Style(
		sidebarStyle,
		s.PaddingTop(func() float32 { return a.titleBarBottom() + 4 }),
	).Children(func() {
		ui.Box().Style(searchWrap).Children(func() {
			ui.TextInput(a.query).
				Placeholder(i18n.T("chats.search")).
				OnSubmit(func() { a.openGlobalSearchFor(a.query.Peek()) }).
				Style(searchStyle).
				Ref(&a.searchEl)
		})
		ui.Row().Style(folderRow).Children(func() {
			a.folderChip(0, i18n.T("chats.title"), 0, false)
			a.folderChip(1, i18n.T("chats.archive"), 0, false)
			ui.Dynamic(func() {
				for _, folder := range a.folders.Get() {
					label := folder.Title
					if folder.Emoticon != "" {
						label = folder.Emoticon + " " + label
					}
					a.folderChip(folder.ID, label, folder.Color, folder.HasColor)
				}
			})
			ui.Box().Style(
				s.Width(28), s.Height(28), s.Radius(14), s.NoShrink(true),
				s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer),
				s.Hover(s.Background(s.Palette.SurfaceHover)),
			).Children(func() {
				ui.Icon(iconPlus).Style(s.Width(16), s.Height(16), s.TextColor(s.Palette.TextMuted))
			}).OnClick(a.openFolderCreate)
		})
		ui.Show(func() bool { return a.chatSelecting.Get() }, func() {
			a.chatSelectionBarView()
		})
		ui.Show(func() bool { return a.ready.Get() && !a.connected.Get() }, func() {
			ui.Row().Style(connectionBar).Children(func() {
				ui.Box().Style(s.Width(6), s.Height(6), s.Radius(3), s.Background(theme.Accent))
				ui.Text(i18n.T("auth.connecting")).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
			})
		})
		ui.Watch(func() string { return a.selected.Get() }, func(key, prev string) {
			if key == "" {
				a.openedKey = ""
				return
			}
			if prev != "" && prev != key {
				a.drafts[model.PeerKey(prev)] = a.draft.Peek()
			}
			next := model.PeerKey(key)
			if a.openedKey == next {
				return
			}
			a.openChat(next)
		})
		ui.List(func() []*model.Dialog { return a.searchDialogs() },
			func(d *model.Dialog) string {
				if d == nil || d.Peer == nil {
					return ""
				}
				return string(d.Peer.Key)
			},
			func(d *model.Dialog, r ui.ListRow) {
				a.dialogRow(d, r)
			}).
			RowHeight(theme.DialogRowHeight).
			RowStyle(s.Of(s.Width(s.Fill), s.Height(theme.DialogRowHeight))).
			Select(a.selected).
			SelectionColor(theme.DialogActive).
			SelectionTextColor(theme.SelectedText).
			RowLabel(func(d *model.Dialog) string {
				if d == nil || d.Peer == nil {
					return ""
				}
				return d.Peer.DisplayName()
			}).
			Style(s.Grow(1), s.MinHeight(0)).
			ScrollbarStyle(ui.ScrollbarStyle{TrackWidth: 10, ThumbWidth: 4, MinLength: 20}).
			Label(a.folderLabel).
			Children(func() {
				ui.Column().Style(s.Grow(1), s.Align(s.Center), s.Justify(s.Center), s.Gap(6)).Children(func() {
					ui.Show(func() bool { return a.dialogsLoading.Get() }, func() {
						ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
							ui.Spinner()
							ui.Text(i18n.T("chats.loading")).Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
						})
					}, func() {
						ui.Icon(iconSearch).Style(s.Width(28), s.Height(28), s.TextColor(s.Palette.TextMuted))
						ui.Text(func() string {
							if strings.TrimSpace(a.query.Get()) != "" {
								return i18n.T("chats.noResults")
							}
							if a.archive.Get() {
								return i18n.T("chats.noArchive")
							}
							return i18n.T("chats.empty")
						}).Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
					})
				})
			})
	})
}

func (a *App) dialogRow(d *model.Dialog, r ui.ListRow) {
	if d == nil || d.Peer == nil {
		return
	}
	ink := func(normal s.Color) func() s.Color {
		return func() s.Color {
			if r.Selected() {
				return s.Palette.Text
			}
			return normal
		}
	}
	ui.Row().Style(dialogRowStyle).Children(func() {
		ui.Show(func() bool { return a.chatSelecting.Get() }, func() {
			ui.Dynamic(func() {
				selected := a.chatSelected.Get()[d.Peer.Key]
				if selected {
					ui.Box().Style(s.Width(4), s.Height(theme.DialogRowHeight), s.Background(s.Palette.Accent))
				}
			})
		})
		ui.Box().Style(s.Width(theme.AvatarList), s.Height(theme.AvatarList)).Children(func() {
			a.avatarView(d.Peer, theme.AvatarList)
			ui.Show(func() bool {
				d.Peer.Sig.Get()
				return d.Peer.Online && !d.Peer.IsGroup
			}, func() {
				ui.Box().Style(onlineDot)
			})
		})
		ui.Column().Style(s.Grow(1), s.Gap(2), s.MinWidth(0)).Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(4)).Children(func() {
				ui.Text(func() string {
					d.Sig.Get()
					return d.Peer.DisplayName()
				}).Style(dialogName, s.TextColor(ink(theme.NameText)))
				ui.Show(func() bool {
					d.Sig.Get()
					return d.Pinned
				}, func() {
					ui.Icon(iconPin).Style(s.Width(12), s.Height(12), s.TextColor(ink(theme.PreviewText)))
				})
				ui.Show(func() bool {
					d.Sig.Get()
					return d.Muted
				}, func() {
					ui.Icon(iconMute).Style(s.Width(13), s.Height(13), s.TextColor(ink(theme.PreviewText)))
				})
				ui.Text(func() string {
					a.tick.Get()
					d.Sig.Get()
					return d.TimeLabel(time.Now())
				}).Style(dialogTime, s.TextColor(ink(theme.DateText)))
			})
			ui.Row().Style(s.Align(s.Center), s.Gap(6)).Children(func() {
				ui.Text(func() string {
					a.tick.Get()
					d.Sig.Get()
					return a.previewText(d)
				}).Style(dialogPrev, s.TextColor(ink(theme.PreviewText)))
				ui.Show(func() bool {
					d.Sig.Get()
					return d.UnreadReactions > 0
				}, func() {
					ui.Row().Style(reactionPill, s.Background(func() s.Color {
						if r.Selected() {
							return s.Palette.Text.Alpha(0.12)
						}
						if d.Muted {
							return theme.UnreadMutedBG
						}
						return theme.UnreadBG
					})).Label(func() string {
						d.Sig.Get()
						return i18n.Tf("chats.unreadReactions", d.UnreadReactions)
					}).Children(func() {
						ui.Icon(iconHeart).Style(s.Width(11), s.Height(11), s.TextColor(func() s.Color {
							if d.Muted {
								return theme.UnreadMutedFG
							}
							return theme.UnreadFG
						}))
						ui.Show(func() bool { d.Sig.Get(); return d.UnreadReactions > 1 }, func() {
							ui.Text(func() string { d.Sig.Get(); return fmt.Sprint(d.UnreadReactions) }).Style(
								s.FontSize(10), s.FontWeight(s.Bold), s.TextColor(func() s.Color {
									if d.Muted {
										return theme.UnreadMutedFG
									}
									return theme.UnreadFG
								}),
							)
						})
					})
				})
				ui.Show(func() bool {
					d.Sig.Get()
					return d.Unread > 0
				}, func() {
					ui.Box().Style(unreadPill, s.Background(func() s.Color {
						if d.Muted {
							return theme.UnreadMutedBG
						}
						return theme.UnreadBG
					})).Children(func() {
						ui.Text(func() string {
							d.Sig.Get()
							if d.Unread > 99 {
								return "99+"
							}
							return fmt.Sprint(d.Unread)
						}).Style(unreadText, s.TextColor(func() s.Color {
							if d.Muted {
								return theme.UnreadMutedFG
							}
							return theme.UnreadFG
						}))
					})
				})
			})
		})
		ui.Show(func() bool { return a.chatSelecting.Get() }, func() {
			ui.Box().Style(
				s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(0), s.Bottom(0),
				s.Cursor(s.CursorPointer),
			).OnClick(func() { a.toggleChatSelection(d.Peer.Key) })
		})
	}).ContextMenu(func(m *ui.Menu) {
		styleMenu(m)
		a.menuItem(m, i18n.T("chats.selectChat"), iconSelect).OnClick(func() { a.startChatSelection(d.Peer.Key) })
		m.Separator()
		if d.Unread > 0 {
			a.menuItem(m, i18n.T("chats.markRead"), iconCheck).OnClick(func() { a.markDialogRead(d) })
		} else {
			a.menuItem(m, i18n.T("chats.markUnread"), iconBell).
				Shortcut(ui.Ctrl|ui.Shift, ui.KeyU).
				OnClick(func() { a.markDialogUnread(d) })
		}
		if d.Pinned {
			a.menuItem(m, i18n.T("chats.unpin"), iconPin).OnClick(func() { a.pinDialog(d) })
		} else {
			a.menuItem(m, i18n.T("chats.pin"), iconPin).OnClick(func() { a.pinDialog(d) })
		}
		a.menuSubmenu(m, i18n.T("chat.notifications.mute"), iconMute, func(m *ui.Menu) {
			a.notificationMenu(m, d)
		})
		a.menuItem(m, i18n.T("chat.notifications.settings"), iconBell).
			OnClick(func() { a.openNotifySettings(d) })
		m.Separator()
		if d.FolderID == 1 {
			a.menuItem(m, i18n.T("chats.unarchiveChat"), iconArchive).OnClick(func() { a.archiveDialog(d) })
		} else {
			a.menuItem(m, i18n.T("chats.archiveChat"), iconArchive).OnClick(func() { a.archiveDialog(d) })
		}
		a.menuItem(m, i18n.T("chats.clearHistory"), iconDelete).OnClick(func() { a.clearHistory(d) })
		a.menuItem(m, i18n.T("chats.deleteChat"), iconDelete).Danger().
			IconColor(s.Palette.Danger).
			OnClick(func() { a.deleteChat(d) })
	})
}

func (a *App) previewText(d *model.Dialog) string {
	if d == nil {
		return ""
	}
	if d.Draft != "" {
		return i18n.T("chats.draft") + model.FirstLine(d.Draft, 80)
	}
	if text := a.reg.TypingText(d.Peer.Key, time.Now()); text != "" {
		return text + " " + i18n.T("chat.typing")
	}
	text := d.LastText
	if text == "" {
		switch d.LastKind {
		case "photo":
			text = i18n.T("chat.photo")
		case "video":
			text = i18n.T("chat.video")
		case "voice":
			text = i18n.T("chat.voice")
		case "audio":
			text = i18n.T("chat.audio")
		case "sticker":
			text = i18n.T("chat.sticker")
		case "gif":
			text = i18n.T("chat.gif")
		case "webpage":
			text = i18n.T("chat.webpage")
		case "poll":
			text = i18n.T("chat.poll.anonymous")
		case "location":
			text = i18n.T("chat.location")
		case "venue":
			text = i18n.T("chat.venue")
		case "contact":
			text = i18n.T("chat.contact")
		case "todo":
			text = i18n.T("chat.todo")
		case "file":
			text = i18n.T("chat.file")
		case "service":
			text = i18n.T("chat.service.generic")
		}
	}
	text = strings.Join(strings.Fields(text), " ")
	if d.LastSender != "" && text != "" {
		text = d.LastSender + ": " + text
	} else if d.LastOut && text != "" {
		text = i18n.T("chats.you") + text
	}
	return model.FirstLine(text, 90)
}

func (a *App) avatarView(p *model.Peer, size float32) ui.Element {
	el := ui.Box().Style(
		s.Width(size), s.Height(size), s.Radius(size/2),
		s.Overflow(s.Clip), s.Align(s.Center), s.Justify(s.Center),
		s.Background(theme.PeerColor(string(peerKey(p)))),
	)
	el.Children(func() {
		if p == nil {
			return
		}
		ui.Dynamic(func() {
			p.Sig.Get()
			if bm := a.avatarBitmap(p, int(size*2)); bm != nil {
				ui.Image(bm).Fit(ui.Cover).Style(s.Width(s.Fill), s.Height(s.Fill))
				return
			}
			ui.Text(p.Initials()).Style(
				s.FontSize(size*0.4),
				s.FontWeight(s.Semibold),
				s.TextColor(s.RGB(255, 255, 255)),
			)
		})
	})
	return el
}

func peerKey(p *model.Peer) model.PeerKey {
	if p == nil {
		return ""
	}
	return p.Key
}

func (a *App) avatarBitmap(p *model.Peer, maxSide int) *ui.Bitmap {
	if p == nil {
		return nil
	}
	loc, ok := a.service.AvatarLocation(p)
	if !ok {
		return nil
	}
	if a.media == nil {
		return nil
	}
	return a.media.Get(loc, maxSide).Get()
}

func (a *App) folderChip(id int, label string, color int, hasColor bool) {
	active := func() bool { return a.folderID() == id }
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
