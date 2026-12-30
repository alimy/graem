package appui

import (
	"sort"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/i18n"
	"github.com/alimy/graem/internal/model"
)

func (a *App) openCloseFriends() {
	sel := map[model.PeerKey]bool{}
	for _, peer := range a.reg.Peers {
		if peer != nil && peer.Kind == model.PeerUser && peer.IsContact && peer.IsCloseFriend {
			sel[peer.Key] = true
		}
	}
	a.closeFriendsQuery.Set("")
	a.closeFriendsSel.Set(sel)
	a.closeFriendsErr.Set("")
	a.closeFriendsBusy.Set(false)
	a.closeFriendsOpen.Set(true)
}

func (a *App) closeCloseFriends() {
	a.closeFriendsOpen.Set(false)
	a.closeFriendsBusy.Set(false)
}

func (a *App) closeFriendContacts() []*model.Peer {
	query := strings.ToLower(strings.TrimSpace(a.closeFriendsQuery.Get()))
	out := make([]*model.Peer, 0, len(a.reg.Peers))
	for _, peer := range a.reg.Peers {
		if peer == nil || peer.Kind != model.PeerUser || !peer.IsContact || peer.IsSelf {
			continue
		}
		if query != "" &&
			!strings.Contains(strings.ToLower(peer.DisplayName()), query) &&
			!strings.Contains(strings.ToLower(peer.Username), query) &&
			!strings.Contains(strings.ToLower(peer.Phone), query) {
			continue
		}
		out = append(out, peer)
	}
	sort.SliceStable(out, func(i, j int) bool {
		return strings.ToLower(out[i].DisplayName()) < strings.ToLower(out[j].DisplayName())
	})
	return out
}

func (a *App) toggleCloseFriend(peer *model.Peer) {
	if peer == nil {
		return
	}
	a.closeFriendsSel.Update(func(current map[model.PeerKey]bool) map[model.PeerKey]bool {
		next := make(map[model.PeerKey]bool, len(current)+1)
		for k, v := range current {
			next[k] = v
		}
		if next[peer.Key] {
			delete(next, peer.Key)
		} else {
			next[peer.Key] = true
		}
		return next
	})
}

func (a *App) saveCloseFriends() {
	if a.closeFriendsBusy.Peek() || a.service == nil {
		return
	}
	selected := a.closeFriendsSel.Peek()
	ids := make([]int64, 0, len(selected))
	chosen := map[model.PeerKey]bool{}
	for key, on := range selected {
		if on {
			ids = append(ids, key.ID())
			chosen[key] = true
		}
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	a.closeFriendsBusy.Set(true)
	a.closeFriendsErr.Set("")
	go func() {
		err := a.service.SetCloseFriends(ids)
		a.postUI(func() {
			a.closeFriendsBusy.Set(false)
			if err != nil {
				a.closeFriendsErr.Set(err.Error())
				return
			}
			for _, peer := range a.reg.Peers {
				if peer != nil && peer.Kind == model.PeerUser && peer.IsContact {
					peer.IsCloseFriend = chosen[peer.Key]
					peer.Touch()
				}
			}
			a.closeCloseFriends()
			a.toast(i18n.T("settings.closeFriendsSaved"))
		})
	}()
}

func (a *App) closeFriendsDialog() {
	ui.Dialog(a.closeFriendsOpen, func(panel ui.Element) {
		panel.Label(i18n.T("settings.closeFriends"))
		panel.Style(
			s.Width(s.Percent(92)), s.MaxWidth(480), s.Height(s.Percent(74)), s.MaxHeight(620),
			s.Padding(18), s.Gap(10),
		)
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Text(i18n.T("settings.closeFriends")).Style(
				s.FontSize(19), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text), s.Grow(1),
			)
			a.iconButton(iconClose, 32, a.closeCloseFriends)
		})
		ui.Text(i18n.T("settings.closeFriendsHint")).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
		ui.TextInput(a.closeFriendsQuery).
			Placeholder(i18n.T("contact.send.search")).
			Style(forwardField).
			Label(i18n.T("contact.send.search"))
		ui.ScrollView().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(func() {
			ui.Dynamic(func() {
				a.closeFriendsSel.Get()
				contacts := a.closeFriendContacts()
				if len(contacts) == 0 {
					ui.Text(i18n.T("contacts.empty")).Style(searchHintText)
					return
				}
				ui.Column().Style(s.Width(s.Fill), s.Gap(2)).Children(func() {
					for _, peer := range contacts {
						a.closeFriendRow(peer)
					}
				})
			})
		})
		ui.Show(func() bool { return a.closeFriendsErr.Get() != "" }, func() {
			ui.Text(func() string { return a.closeFriendsErr.Get() }).Style(profileError)
		})
		ui.Row().Style(s.Width(s.Fill), s.Justify(s.End), s.Gap(8)).Children(func() {
			ui.Button(i18n.T("common.cancel")).OnClick(a.closeCloseFriends)
			ui.PrimaryButton(i18n.T("common.save")).
				Disabled(func() bool { return a.closeFriendsBusy.Get() }).
				OnClick(a.saveCloseFriends)
		})
	})
}

func (a *App) closeFriendRow(peer *model.Peer) {
	ui.Row().Style(
		s.Width(s.Fill), s.Padding(6, 10), s.Gap(10), s.Align(s.Center), s.Radius(8),
		s.Hover(s.Background(s.Palette.SurfaceHover)), s.Cursor(s.CursorPointer),
	).Children(func() {
		a.avatarView(peer, 34)
		ui.Text(func() string { peer.Sig.Get(); return peer.DisplayName() }).Style(
			s.FontSize(13), s.TextColor(s.Palette.Text), s.Grow(1), s.MinWidth(0), s.SingleLine(true),
		)
		ui.Dynamic(func() {
			selected := a.closeFriendsSel.Get()[peer.Key]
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
	}).OnClick(func() { a.toggleCloseFriend(peer) })
}
