package appui

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/i18n"
	"github.com/alimy/graem/internal/model"
)

func (a *App) openPinnedList(peer *model.Peer) {
	if peer == nil || a.service == nil {
		return
	}
	a.pinnedListPeer = peer.Key
	a.pinnedListItems.Set(nil)
	a.pinnedListErr.Set("")
	a.pinnedListOpen.Set(true)
	a.loadPinnedList()
}

func (a *App) closePinnedList() {
	a.pinnedListOpen.Set(false)
	a.pinnedListGen++
	a.pinnedListLoading.Set(false)
}

func (a *App) loadPinnedList() {
	peer := a.reg.Peer(a.pinnedListPeer)
	if peer == nil || a.service == nil {
		return
	}
	a.pinnedListGen++
	gen := a.pinnedListGen
	a.pinnedListLoading.Set(true)
	a.pinnedListErr.Set("")
	go func() {
		msgs, peers, err := a.service.LoadPinnedMessages(peer)
		a.postUI(func() {
			if gen != a.pinnedListGen || a.pinnedListPeer != peer.Key {
				return
			}
			a.pinnedListLoading.Set(false)
			if err != nil {
				a.pinnedListErr.Set(err.Error())
				return
			}
			a.applyPeers(peers, true)
			a.pinnedListItems.Set(msgs)
		})
	}()
}

func (a *App) jumpPinnedMessage(m *model.Message) {
	if m == nil {
		return
	}
	a.closePinnedList()
	a.jumpToMessage(m.Peer, m.ID)
}

func (a *App) unpinListItem(m *model.Message) {
	if m == nil || !m.Pinned {
		return
	}
	a.pinMessage(m)
	current := a.pinnedListItems.Peek()
	out := make([]*model.Message, 0, len(current))
	for _, item := range current {
		if item != nil && item.ID != m.ID {
			out = append(out, item)
		}
	}
	a.pinnedListItems.Set(out)
}

func (a *App) pinnedListDialog() {
	ui.Dialog(a.pinnedListOpen, func(panel ui.Element) {
		panel.Label(i18n.T("chat.pinnedMessages"))
		panel.Style(
			s.Width(s.Percent(92)), s.MaxWidth(520), s.Height(s.Percent(72)), s.MaxHeight(640),
			s.Padding(18), s.Gap(10),
		)
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Text(i18n.T("chat.pinnedMessages")).Style(
				s.FontSize(19), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text), s.Grow(1),
			)
			a.iconButton(iconClose, 32, a.closePinnedList)
		})
		ui.Dynamic(func() {
			a.pinnedListLoading.Get()
			a.pinnedListErr.Get()
			a.pinnedListItems.Get()
			switch {
			case a.pinnedListLoading.Get():
				ui.Row().Style(s.Width(s.Fill), s.Height(140), s.Align(s.Center), s.Justify(s.Center), s.Gap(8)).Children(func() {
					ui.Spinner()
					ui.Text(i18n.T("chats.loading")).Style(searchHintText)
				})
			case a.pinnedListErr.Get() != "":
				ui.Column().Style(s.Width(s.Fill), s.Height(140), s.Align(s.Center), s.Justify(s.Center), s.Gap(8)).Children(func() {
					ui.Text(i18n.T("pinned.failed")).Style(s.FontSize(12), s.TextColor(s.Palette.Danger))
					ui.Text(a.pinnedListErr.Get()).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.MaxLines(2))
					ui.Button(i18n.T("common.retry")).Style(s.Height(28)).OnClick(a.loadPinnedList)
				})
			default:
				items := a.pinnedListItems.Get()
				if len(items) == 0 {
					ui.Text(i18n.T("pinned.empty")).Style(searchHintText)
					return
				}
				ui.Row().Style(s.Width(s.Fill), s.Justify(s.End), s.Padding(0, 0, 4, 0)).Children(func() {
					ui.Button(i18n.T("pinned.unpinAll")).Style(s.Height(28)).OnClick(a.unpinAllPinnedItems)
				})
				ui.ScrollView().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(func() {
					ui.Column().Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
						for _, m := range items {
							m := m
							ui.Row().Style(
								s.Width(s.Fill), s.Padding(8, 10), s.Gap(8), s.Radius(8),
								s.Background(s.Palette.Surface), s.Hover(s.Background(s.Palette.SurfaceHover)),
								s.Cursor(s.CursorPointer), s.Align(s.Center),
							).Children(func() {
								ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
									ui.Text(model.FirstLine(a.messagePreview(m), 120)).Style(
										s.FontSize(13), s.TextColor(s.Palette.Text), s.MaxLines(2),
									)
									ui.Text(i18n.DateLabel(m.Date, time.Now())+" "+i18n.ClockLabel(m.Date)).Style(
										s.FontSize(11), s.TextColor(s.Palette.TextMuted),
									)
								})
								ui.Button(i18n.T("chat.unpin")).Style(s.Height(26)).
									OnClick(func() { a.unpinListItem(m) })
							}).OnClick(func() { a.jumpPinnedMessage(m) })
						}
					})
				})
			}
		})
	})
}

func (a *App) unpinAllPinnedItems() {
	peer := a.reg.Peer(a.pinnedListPeer)
	if peer == nil || a.service == nil {
		return
	}
	go func() {
		err := a.service.UnpinAllMessages(peer)
		a.postUI(func() {
			if err != nil {
				a.toast(i18n.T("pinned.failed"))
				return
			}
			for _, m := range a.pinnedListItems.Peek() {
				if m != nil && m.Pinned {
					m.Pinned = false
					m.Touch()
				}
			}
			if h := a.reg.Histories[peer.Key]; h != nil {
				for _, m := range h.Messages {
					if m != nil && m.Pinned {
						m.Pinned = false
						m.Touch()
					}
				}
				h.Rebuild()
			}
			a.pinnedListItems.Set(nil)
			a.toast(i18n.T("pinned.unpinnedAll"))
		})
	}()
}
