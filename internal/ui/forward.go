package appui

import (
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/i18n"
	"github.com/alimy/graem/internal/model"
)

var (
	forwardField = s.Of(
		s.Width(s.Fill), s.Height(38), s.PaddingX(12), s.FontSize(13), s.Radius(8),
		s.Background(s.Palette.Surface),
		s.BorderWidth(1), s.BorderColor(s.Palette.Border),
	)
	forwardRowStyle = s.Of(
		s.Width(s.Fill), s.Height(56), s.Padding(8, 10),
		s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(10),
		s.Hover(s.Background(s.Palette.SurfaceHover)),
		s.Cursor(s.CursorPointer),
	)
	forwardName         = s.Of(s.FontSize(13), s.FontWeight(s.Semibold), s.SingleLine(true), s.Grow(1))
	forwardPreviewStyle = s.Of(
		s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.SingleLine(true),
		s.Background(s.Palette.Surface), s.Padding(8, 10), s.Radius(6),
	)
)

func (a *App) openForward(m *model.Message) {
	if m == nil || m.Service || m.ID <= 0 {
		return
	}
	a.openForwardMessages([]*model.Message{m})
}

func (a *App) openForwardSelection(peer model.PeerKey) {
	h := a.reg.Histories[peer]
	if h == nil {
		return
	}
	msgs := h.SelectedMessages()
	if len(msgs) == 0 {
		return
	}
	a.openForwardMessages(msgs)
}

func (a *App) openForwardMessages(messages []*model.Message) {
	msgs := make([]*model.Message, 0, len(messages))
	skippedTTL := false
	for _, m := range messages {
		if m == nil || m.Service || m.ID <= 0 {
			continue
		}
		if m.TTLPeriod > 0 {
			skippedTTL = true
			continue
		}
		msgs = append(msgs, m)
	}
	if len(msgs) == 0 {
		if skippedTTL {
			a.toast(i18n.T("chat.ttlForwardBlocked"))
		}
		return
	}
	if !a.ready.Get() {
		return
	}
	if !a.service.IsReady() {
		a.toast(i18n.T("auth.connecting"))
		return
	}
	a.forwardMsgs = msgs
	a.forwardFrom = msgs[0].Peer
	a.forwardQuery.Set("")
	a.forwardMultiMode.Set(false)
	a.forwardMultiSel.Set(map[model.PeerKey]bool{})
	a.forwardDropAuthor.Set(false)
	a.forwardDropCaptions.Set(false)
	a.forwardSilent.Set(false)
	a.forwardOpen.Set(true)
	if a.ctx != nil {
		a.ctx.After(50*time.Millisecond, func() {
			if a.forwardEl.Valid() {
				a.forwardEl.Focus()
			}
		})
	}
}

func (a *App) closeForward() {
	a.forwardOpen.Set(false)
	a.forwardMultiMode.Set(false)
	a.forwardMultiSel.Set(map[model.PeerKey]bool{})
}

func (a *App) forwardDialogs() []*model.Dialog {
	dialogs := a.reg.DialogsSig.Get()
	query := strings.ToLower(strings.TrimSpace(a.forwardQuery.Get()))
	out := make([]*model.Dialog, 0, len(dialogs)+1)
	saved := a.savedMessagesDialog()
	if saved != nil && queryMatches(saved.Peer, query) {
		out = append(out, saved)
	}
	for _, d := range dialogs {
		if d.Peer == nil {
			continue
		}
		if self := a.reg.Self; self != nil && d.Peer.Key == self.Key {
			continue
		}
		if queryMatches(d.Peer, query) {
			out = append(out, d)
		}
	}
	return out
}

func queryMatches(peer *model.Peer, query string) bool {
	if peer == nil {
		return false
	}
	if query == "" {
		return true
	}
	return strings.Contains(strings.ToLower(peer.DisplayName()), query) ||
		strings.Contains(strings.ToLower(peer.Username), query)
}

func (a *App) savedMessagesDialog() *model.Dialog {
	self := a.reg.Self
	if self == nil {
		return nil
	}
	if a.savedDialog == nil || a.savedDialog.Peer == nil || a.savedDialog.Peer.ID != self.ID {
		peer := &model.Peer{
			Key: self.Key, Kind: model.PeerSelf, ID: self.ID,
			Title: i18n.T("chats.savedMessages"), IsSelf: true, Sig: self.Sig,
		}
		d := model.NewDialog(peer)
		d.Sig = self.Sig
		a.savedDialog = d
	}
	return a.savedDialog
}

func (a *App) forwardTo(peer *model.Peer) {
	if peer == nil || len(a.forwardMsgs) == 0 || !a.forwardOpen.Peek() {
		return
	}
	a.forwardToTargets([]*model.Peer{peer})
}

func (a *App) forwardToTargets(targets []*model.Peer) {
	if len(targets) == 0 || len(a.forwardMsgs) == 0 {
		return
	}
	from := a.reg.Peer(a.forwardFrom)
	if from == nil {
		a.toast(i18n.T("forward.failed"))
		return
	}
	ids := make([]int, 0, len(a.forwardMsgs))
	for _, m := range a.forwardMsgs {
		if m != nil && m.ID > 0 {
			ids = append(ids, m.ID)
		}
	}
	if len(ids) == 0 {
		return
	}
	selectHistory := a.reg.Histories[a.forwardFrom]
	a.closeForward()
	a.forwardMsgs = nil
	a.forwardFrom = ""
	if selectHistory != nil && selectHistory.Selecting {
		selectHistory.ClearSelection()
	}
	opts := model.ForwardOptions{
		DropAuthor:   a.forwardDropAuthor.Peek(),
		DropCaptions: a.forwardDropCaptions.Peek(),
		Silent:       a.forwardSilent.Peek(),
	}
	for _, target := range targets {
		if target == nil {
			continue
		}
		a.service.ForwardMessages(target, from, ids, opts)
	}
	a.toast(i18n.T("forward.done"))
}

func (a *App) toggleForwardMultiMode() {
	a.forwardMultiMode.Update(func(v bool) bool { return !v })
	a.forwardMultiSel.Set(map[model.PeerKey]bool{})
}

func (a *App) toggleForwardTarget(peer *model.Peer) {
	if peer == nil {
		return
	}
	a.forwardMultiSel.Update(func(current map[model.PeerKey]bool) map[model.PeerKey]bool {
		next := make(map[model.PeerKey]bool, len(current)+1)
		for key, on := range current {
			next[key] = on
		}
		next[peer.Key] = !next[peer.Key]
		return next
	})
}

func (a *App) forwardToSelected() {
	selected := a.forwardMultiSel.Peek()
	if len(selected) == 0 || len(a.forwardMsgs) == 0 || !a.forwardOpen.Peek() {
		return
	}
	dialogs := a.forwardDialogs()
	targets := make([]*model.Peer, 0, len(selected))
	for _, d := range dialogs {
		if d != nil && d.Peer != nil && selected[d.Peer.Key] {
			targets = append(targets, d.Peer)
		}
	}
	if len(targets) == 0 {
		return
	}
	a.forwardToTargets(targets)
}

func (a *App) OnForwarded(peer model.PeerKey) {
	pending := a.forwardFrom != ""
	if h := a.reg.Histories[a.forwardFrom]; h != nil && h.Selecting {
		h.ClearSelection()
	}
	a.forwardMsgs = nil
	a.forwardFrom = ""
	if self := a.reg.Self; self != nil && peer == self.Key {
		a.service.LoadDialogs()
	}
	if pending {
		a.toast(i18n.T("forward.done"))
	}
}

func (a *App) forwardPreview() string {
	switch len(a.forwardMsgs) {
	case 0:
		return ""
	case 1:
		m := a.forwardMsgs[0]
		text := model.FirstLine(a.messagePreview(m), 140)
		if from := a.reg.Peer(m.From); from != nil && from.Key != m.Peer {
			text = from.DisplayName() + ": " + text
		}
		return text
	default:
		return i18n.Tf("forward.count", len(a.forwardMsgs))
	}
}

func (a *App) forwardDialog() {
	ui.Dialog(a.forwardOpen, func(panel ui.Element) {
		panel.Label(i18n.T("forward.title"))
		panel.Style(
			s.Width(s.Percent(92)), s.MaxWidth(500),
			s.Height(s.Percent(68)), s.MaxHeight(620),
			s.Padding(18), s.Gap(10),
		)
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Text(i18n.T("forward.title")).Style(
				s.FontSize(19), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text), s.Grow(1),
			)
			ui.Button(func() string {
				if a.forwardMultiMode.Get() {
					return i18n.T("forward.cancelMulti")
				}
				return i18n.T("forward.multiSelect")
			}).Style(s.Height(28), s.FontSize(11)).OnClick(a.toggleForwardMultiMode)
			a.iconButton(iconClose, 32, a.closeForward)
		})
		ui.Text(func() string { return a.forwardPreview() }).Style(forwardPreviewStyle)
		ui.Row().Style(s.Width(s.Fill), s.Gap(14), s.Align(s.Center)).Children(func() {
			ui.Checkbox(a.forwardDropAuthor, i18n.T("forward.hideSender")).Style(s.FontSize(12))
			ui.Checkbox(a.forwardDropCaptions, i18n.T("forward.hideCaptions")).Style(s.FontSize(12))
			ui.Checkbox(a.forwardSilent, i18n.T("forward.silent")).Style(s.FontSize(12))
		})
		ui.TextInput(a.forwardQuery).
			Placeholder(i18n.T("forward.placeholder")).
			Style(forwardField).
			Label(i18n.T("forward.placeholder")).
			Ref(&a.forwardEl)
		ui.List(func() []*model.Dialog { return a.forwardDialogs() },
			func(d *model.Dialog) string {
				if d == nil || d.Peer == nil {
					return ""
				}
				return string(d.Peer.Key)
			},
			func(d *model.Dialog, _ ui.ListRow) {
				a.forwardDialogRow(d)
			}).
			EstimatedRowHeight(56).
			RowStyle(s.Of(s.Width(s.Fill), s.Height(56))).
			Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).
			Label(i18n.T("forward.title")).
			Children(func() {
				ui.Box().Style(s.Width(s.Fill), s.Padding(20), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
					ui.Text(i18n.T("forward.empty")).Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
				})
			})
		ui.Dynamic(func() {
			if !a.forwardMultiMode.Get() {
				return
			}
			count := len(a.forwardMultiSel.Get())
			if count == 0 {
				return
			}
			ui.Row().Style(s.Width(s.Fill), s.Justify(s.End)).Children(func() {
				ui.PrimaryButton(i18n.Tf("forward.toCount", count)).Style(s.Height(34)).
					OnClick(a.forwardToSelected)
			})
		})
	})
}

func (a *App) forwardDialogRow(d *model.Dialog) {
	if d == nil || d.Peer == nil {
		return
	}
	peer := d.Peer
	ui.Row().Style(forwardRowStyle).Children(func() {
		ui.Dynamic(func() {
			if !a.forwardMultiMode.Get() {
				return
			}
			on := a.forwardMultiSel.Get()[peer.Key]
			ui.Box().Style(
				s.Width(20), s.Height(20), s.Radius(5), s.Align(s.Center), s.Justify(s.Center),
				s.BorderWidth(1), s.BorderColor(func() s.Color {
					if on {
						return s.Palette.Accent
					}
					return s.Palette.Border
				}),
				s.Background(func() s.Color {
					if on {
						return s.Palette.Accent
					}
					return s.Transparent
				}),
			).Children(func() {
				if on {
					ui.Icon(iconCheck).Style(s.Width(14), s.Height(14), s.TextColor(s.Palette.AccentText))
				}
			})
		})
		ui.Box().Style(s.Width(36), s.Height(36), s.Radius(18)).Children(func() {
			a.avatarView(peer, 36)
		})
		ui.Text(func() string {
			peer.Sig.Get()
			return peer.DisplayName()
		}).Style(forwardName)
		ui.Icon(iconNext).Style(s.Width(18), s.Height(18), s.TextColor(s.Palette.TextMuted))
	}).OnClick(func() {
		if a.forwardMultiMode.Get() {
			a.toggleForwardTarget(peer)
			return
		}
		a.forwardTo(peer)
	})
}
