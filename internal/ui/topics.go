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

var (
	topicBarStyle = s.Of(
		s.Width(s.Fill), s.Height(38), s.PaddingX(12), s.Gap(6),
		s.Align(s.Center), s.Overflow(s.ScrollX),
		s.Background(s.Palette.Background),
		s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border),
	)
	topicChipStyle = s.Of(
		s.Height(26), s.PaddingX(10), s.Radius(13),
		s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.Center), s.Gap(4),
		s.Cursor(s.CursorPointer),
	)
	topicUnreadPill = s.Of(
		s.Height(16), s.MinWidth(16), s.PaddingX(4), s.Radius(8),
		s.Align(s.Center), s.Justify(s.Center),
		s.Background(theme.Accent),
	)
)

func (a *App) topicBar() {
	ui.Row().Style(topicBarStyle).Children(func() {
		ui.Dynamic(func() {
			for _, topic := range a.forumTopics() {
				a.topicChip(topic)
			}
			ui.Show(func() bool { return a.topicsLoading.Get() }, func() {
				ui.Spinner().Style(topicChipStyle, s.Width(18), s.Height(18))
			})
			ui.Box().Style(
				s.Width(26), s.Height(26), s.Radius(13), s.NoShrink(true),
				s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer),
				s.Hover(s.Background(s.Palette.SurfaceHover)),
			).Children(func() {
				ui.Icon(iconPlus).Style(s.Width(15), s.Height(15), s.TextColor(s.Palette.TextMuted))
			}).OnClick(a.openTopicCreate)
		})
	})
}

func (a *App) forumTopics() []model.Topic {
	topics := a.topics.Get()
	out := make([]model.Topic, 0, len(topics)+1)
	hasGeneral := false
	for _, topic := range topics {
		if topic.ID == 1 {
			hasGeneral = true
			break
		}
	}
	if !hasGeneral {
		out = append(out, model.Topic{ID: 1, Title: i18n.T("chat.generalTopic")})
	}
	out = append(out, topics...)
	return out
}

func (a *App) topicChip(topic model.Topic) {
	id := topic.ID
	active := func() bool { return a.activeTopic.Get() == id }
	title := strings.TrimSpace(topic.Title)
	if title == "" {
		if id == 1 {
			title = i18n.T("chat.generalTopic")
		} else {
			title = i18n.T("chat.topicFallback")
		}
	}
	el := ui.Box().Style(
		topicChipStyle,
		s.Background(func() s.Color {
			if active() {
				return s.Palette.SurfacePressed
			}
			return s.Transparent
		}),
		s.Hover(s.Background(s.Palette.SurfaceHover)),
	)
	el.Children(func() {
		if id > 1 && topic.IconColor != 0 {
			ui.Box().Style(
				s.Width(7), s.Height(7), s.Radius(4),
				s.Background(s.RGB(uint8(topic.IconColor>>16), uint8(topic.IconColor>>8), uint8(topic.IconColor))),
			)
		}
		ui.Text(title).Style(
			s.FontSize(12), s.FontWeight(s.Semibold), s.SingleLine(true),
			s.TextColor(func() s.Color {
				if active() {
					return s.Palette.Text
				}
				return s.Palette.TextMuted
			}),
		)
		ui.Show(func() bool { return topic.Unread > 0 }, func() {
			ui.Box().Style(topicUnreadPill).Children(func() {
				ui.Text(func() string {
					if topic.Unread > 99 {
						return "99+"
					}
					return fmt.Sprint(topic.Unread)
				}).Style(s.FontSize(10), s.FontWeight(s.Bold), s.TextColor(s.Palette.AccentText))
			})
		})
	})
	el.OnClick(func() { a.setActiveTopic(id) })
	el.ContextMenu(func(menu *ui.Menu) {
		styleMenu(menu)
		if id > 1 {
			a.menuItem(menu, i18n.T("chat.renameTopic"), iconEdit).OnClick(func() { a.openTopicRename(topic) })
			label := i18n.T("chat.closeTopic")
			if topic.Closed {
				label = i18n.T("chat.reopenTopic")
			}
			a.menuItem(menu, label, iconLock).OnClick(func() { a.toggleTopicClosed(topic) })
		}
		label := i18n.T("chat.pinTopic")
		if topic.Pinned {
			label = i18n.T("chat.unpinTopic")
		}
		a.menuItem(menu, label, iconPin).OnClick(func() { a.toggleTopicPinned(topic) })
	})
}

func (a *App) prepareForumTopic(peer *model.Peer, topicID int) {
	if peer == nil || !peer.IsForum {
		a.activeTopic.Set(0)
		return
	}
	if topicID <= 0 {
		topicID = 1
	}
	a.activeTopic.Set(topicID)
	a.topicByPeer[peer.Key] = topicID
	h := a.reg.EnsureHistory(peer.Key)
	if h == nil || h.TopicID == topicID {
		return
	}
	h.TopicID = topicID
	h.Messages = nil
	h.LoadedAll = false
	h.Primed = false
	h.Loading = false
	h.TopID = 0
	h.Selecting = false
	h.Selected = map[int]bool{}
	h.Rebuild()
}

func (a *App) topicIDFor(peer *model.Peer) int {
	if peer == nil || !peer.IsForum {
		return 0
	}
	id := a.activeTopic.Peek()
	if id <= 0 {
		id = 1
	}
	return id
}

func (a *App) messageInActiveTopic(m *model.Message) bool {
	if m == nil {
		return false
	}
	peer := a.reg.Peer(m.Peer)
	if peer == nil || !peer.IsForum {
		return true
	}
	if a.selected.Peek() != string(m.Peer) {
		return false
	}
	active := a.activeTopic.Peek()
	if active <= 0 {
		active = 1
	}
	if active == 1 {
		return m.TopicID == 0 || m.TopicID == 1
	}
	return m.TopicID == active
}

func (a *App) setActiveTopic(topicID int) {
	peer := a.selectedPeer()
	if peer == nil || !peer.IsForum {
		return
	}
	if topicID <= 0 {
		topicID = 1
	}
	h := a.currentHistory()
	if a.activeTopic.Peek() == topicID && h != nil && h.TopicID == topicID && h.Primed {
		return
	}
	a.prepareForumTopic(peer, topicID)
	a.jumpContext.Set("")
	a.highlightPeer.Set("")
	a.highlightQuery.Set("")
	if h := a.currentHistory(); h != nil {
		h.Loading = true
		h.Rebuild()
	}
	a.replyTo.Set(nil)
	a.editing.Set(nil)
	a.draft.Set("")
	delete(a.drafts, peer.Key)
	if d := a.reg.Dialog(peer.Key); d != nil {
		d.Draft = ""
		d.Touch()
		a.saveDialog(d)
	}
	if a.hooks.Store != nil {
		a.hooks.Store.PersistDraft(peer.Key, "", nil, 0)
	}
	a.service.LoadHistory(peer, topicID, 0, 50)
	a.scrollToEnd()
}

func (a *App) openTopicCreate() {
	peer := a.selectedPeer()
	if peer == nil || !peer.IsForum {
		return
	}
	if !a.service.IsReady() {
		a.toast(i18n.T("auth.connecting"))
		return
	}
	a.topicEditingID = 0
	a.topicCreateTitle.Set("")
	a.topicCreateErr.Set("")
	a.topicCreateBusy.Set(false)
	a.topicCreateOpen.Set(true)
	if a.ctx != nil {
		a.ctx.After(50*time.Millisecond, func() {
			if a.topicCreateEl.Valid() {
				a.topicCreateEl.Focus()
			}
		})
	}
}

func (a *App) closeTopicCreate() {
	a.topicCreateOpen.Set(false)
	a.topicCreateBusy.Set(false)
	a.topicEditingID = 0
}

func (a *App) saveTopicCreate() {
	peer := a.selectedPeer()
	if peer == nil || !peer.IsForum {
		a.topicCreateOpen.Set(false)
		return
	}
	if a.topicCreateBusy.Peek() {
		return
	}
	title := strings.TrimSpace(a.topicCreateTitle.Peek())
	if title == "" {
		a.topicCreateErr.Set(i18n.T("chat.topicRequired"))
		return
	}
	if len([]rune(title)) > 128 {
		title = string([]rune(title)[:128])
	}
	if !a.service.IsReady() {
		a.toast(i18n.T("auth.connecting"))
		return
	}
	if a.topicEditingID > 0 {
		topicID := a.topicEditingID
		a.topicCreateBusy.Set(true)
		a.topicCreateErr.Set("")
		go func() {
			err := a.service.RenameTopic(peer, topicID, title)
			a.postUI(func() {
				a.topicCreateBusy.Set(false)
				if err != nil {
					a.topicCreateErr.Set(i18n.T("chat.topicUpdateFailed") + ": " + err.Error())
					return
				}
				a.updateTopicLocal(topicID, func(topic *model.Topic) { topic.Title = title })
				a.closeTopicCreate()
				a.toast(i18n.T("chat.topicUpdated"))
			})
		}()
		return
	}
	color := a.topicCreateColor.Peek()
	if !validTopicColor(color) {
		color = 0x6FB9F0
	}
	a.service.CreateTopic(peer, title, color)
	a.topicCreateOpen.Set(false)
}

func (a *App) OnTopics(peer model.PeerKey, topics []*model.Topic) {
	if peer != model.PeerKey(a.selected.Peek()) {
		return
	}
	out := make([]model.Topic, 0, len(topics))
	for _, topic := range topics {
		if topic != nil {
			out = append(out, *topic)
		}
	}
	a.topics.Set(out)
	a.topicsLoading.Set(false)
	if a.hooks.Store != nil {
		a.hooks.Store.PersistTopics(peer, out)
	}
}

func (a *App) OnTopicsFailed(peer model.PeerKey) {
	if peer != model.PeerKey(a.selected.Peek()) {
		return
	}
	a.topicsLoading.Set(false)
}

func (a *App) OnTopicCreated(peer model.PeerKey, topic *model.Topic) {
	if topic == nil || peer != model.PeerKey(a.selected.Peek()) {
		return
	}
	current := a.topics.Peek()
	out := make([]model.Topic, 0, len(current)+1)
	replaced := false
	for _, existing := range current {
		if existing.ID == topic.ID {
			out = append(out, *topic)
			replaced = true
			continue
		}
		out = append(out, existing)
	}
	if !replaced {
		out = append(out, *topic)
	}
	a.topics.Set(out)
	a.topicsLoading.Set(false)
	if a.hooks.Store != nil {
		a.hooks.Store.PersistTopics(peer, out)
	}
	a.toast(i18n.T("chat.topicCreated"))
	a.setActiveTopic(topic.ID)
}

func (a *App) topicCreateDialog() {
	ui.Dialog(a.topicCreateOpen, func(panel ui.Element) {
		panel.Label(i18n.T("chat.newTopic"))
		panel.Style(s.Width(s.Percent(92)), s.MaxWidth(440), s.Padding(20), s.Gap(10))
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Text(func() string {
				if a.topicEditingID > 0 {
					return i18n.T("chat.renameTopic")
				}
				return i18n.T("chat.newTopic")
			}).Style(
				s.FontSize(19), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text), s.Grow(1),
			)
			a.iconButton(iconClose, 32, a.closeTopicCreate)
		})
		ui.Column().Style(s.Width(s.Fill), s.Gap(3)).Children(func() {
			ui.Text(i18n.T("chat.topicTitle")).Style(profileLabel)
			ui.TextInput(a.topicCreateTitle).
				Placeholder(i18n.T("chat.topicTitle")).
				MaxLength(128).
				OnSubmit(a.saveTopicCreate).
				Style(profileField).
				Label(i18n.T("chat.topicTitle")).
				Ref(&a.topicCreateEl)
		})
		ui.Show(func() bool { return a.topicEditingID == 0 }, func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
				ui.Text(i18n.T("chat.topicColor")).Style(profileLabel)
				ui.Row().Style(s.Width(s.Fill), s.Gap(10), s.Align(s.Center)).Children(func() {
					for _, color := range []int{0x6FB9F0, 0xFFD67E, 0xCB86DB, 0x8EEE98, 0xFF93B2, 0xFB6F5F} {
						color := color
						ui.Dynamic(func() {
							selected := a.topicCreateColor.Get() == color
							box := ui.Box().Style(
								s.Width(28), s.Height(28), s.Radius(14), s.Align(s.Center), s.Justify(s.Center),
								s.Background(s.RGB(uint8(color>>16), uint8(color>>8), uint8(color))),
								s.BorderWidth(func() float32 {
									if selected {
										return 2
									}
									return 0
								}), s.BorderColor(s.Palette.Text), s.Cursor(s.CursorPointer),
							).OnClick(func() { a.topicCreateColor.Set(color) })
							if selected {
								box.Children(func() { ui.Icon(iconCheck).Style(s.Width(14), s.Height(14), s.TextColor(s.Palette.Text)) })
							}
						})
					}
				})
			})
		})
		ui.Show(func() bool { return a.topicCreateErr.Get() != "" }, func() {
			ui.Text(func() string { return a.topicCreateErr.Get() }).Style(profileError)
		})
		ui.Row().Style(s.Width(s.Fill), s.Justify(s.End), s.Gap(8), s.PaddingTop(4)).Children(func() {
			ui.Button(i18n.T("common.cancel")).OnClick(a.closeTopicCreate)
			ui.PrimaryButton(func() string {
				if a.topicEditingID > 0 {
					return i18n.T("chat.renameTopic")
				}
				return i18n.T("chat.createTopic")
			}).Disabled(func() bool { return a.topicCreateBusy.Get() }).OnClick(a.saveTopicCreate)
		})
	})
}

func (a *App) openTopicRename(topic model.Topic) {
	if topic.ID <= 1 || !a.service.IsReady() {
		return
	}
	a.topicEditingID = topic.ID
	a.topicCreateTitle.Set(topic.Title)
	a.topicCreateErr.Set("")
	a.topicCreateBusy.Set(false)
	a.topicCreateOpen.Set(true)
	if a.ctx != nil {
		a.ctx.After(50*time.Millisecond, func() {
			if a.topicCreateEl.Valid() {
				a.topicCreateEl.Focus()
			}
		})
	}
}

func (a *App) updateTopicLocal(topicID int, fn func(*model.Topic)) {
	current := a.topics.Peek()
	out := make([]model.Topic, len(current))
	copy(out, current)
	changed := false
	for i := range out {
		if out[i].ID == topicID {
			fn(&out[i])
			changed = true
			break
		}
	}
	if !changed {
		return
	}
	a.topics.Set(out)
	if peer := a.selectedPeer(); peer != nil && a.hooks.Store != nil {
		a.hooks.Store.PersistTopics(peer.Key, out)
	}
}

func (a *App) toggleTopicClosed(topic model.Topic) {
	peer := a.selectedPeer()
	if peer == nil || !peer.IsForum || topic.ID <= 1 || !a.service.IsReady() {
		return
	}
	closed := !topic.Closed
	go func() {
		err := a.service.SetTopicClosed(peer, topic.ID, closed)
		a.postUI(func() {
			if err != nil {
				a.toast(i18n.T("chat.topicUpdateFailed"))
				return
			}
			a.updateTopicLocal(topic.ID, func(t *model.Topic) { t.Closed = closed })
			a.toast(i18n.T("chat.topicUpdated"))
		})
	}()
}

func (a *App) toggleTopicPinned(topic model.Topic) {
	peer := a.selectedPeer()
	if peer == nil || !peer.IsForum || !a.service.IsReady() {
		return
	}
	pinned := !topic.Pinned
	go func() {
		err := a.service.SetTopicPinned(peer, topic.ID, pinned)
		a.postUI(func() {
			if err != nil {
				a.toast(i18n.T("chat.topicUpdateFailed"))
				return
			}
			a.updateTopicLocal(topic.ID, func(t *model.Topic) { t.Pinned = pinned })
			a.toast(i18n.T("chat.topicUpdated"))
		})
	}()
}

func validTopicColor(color int) bool {
	switch color {
	case 0x6FB9F0, 0xFFD67E, 0xCB86DB, 0x8EEE98, 0xFF93B2, 0xFB6F5F:
		return true
	default:
		return false
	}
}
