package appui

import (
	"sort"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/i18n"
	"github.com/alimy/graem/internal/model"
)

func (a *App) openStoryPrivacyPicker() {
	sel := map[model.PeerKey]bool{}
	for key, on := range a.storyPostSelected.Peek() {
		if on {
			sel[key] = true
		}
	}
	a.storyPrivacyQuery.Set("")
	a.storyPrivacySel.Set(sel)
	a.storyPrivacyOpen.Set(true)
}

func (a *App) closeStoryPrivacyPicker() {
	a.storyPrivacyOpen.Set(false)
}

func (a *App) storyPrivacyCandidates() []*model.Peer {
	query := strings.ToLower(strings.TrimSpace(a.storyPrivacyQuery.Get()))
	out := make([]*model.Peer, 0, len(a.reg.Peers))
	for _, peer := range a.reg.Peers {
		if peer == nil || peer.Kind != model.PeerUser || peer.IsSelf {
			continue
		}
		if query != "" &&
			!strings.Contains(strings.ToLower(peer.DisplayName()), query) &&
			!strings.Contains(strings.ToLower(peer.Username), query) {
			continue
		}
		out = append(out, peer)
	}
	sort.SliceStable(out, func(i, j int) bool {
		return strings.ToLower(out[i].DisplayName()) < strings.ToLower(out[j].DisplayName())
	})
	return out
}

func (a *App) toggleStoryPrivacyPeer(peer model.PeerKey) {
	a.storyPrivacySel.Update(func(current map[model.PeerKey]bool) map[model.PeerKey]bool {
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
}

func (a *App) saveStoryPrivacyPicker() {
	sel := map[model.PeerKey]bool{}
	for key, on := range a.storyPrivacySel.Peek() {
		if on {
			sel[key] = true
		}
	}
	a.storyPostSelected.Set(sel)
	a.closeStoryPrivacyPicker()
}

func (a *App) storyPrivacyDialog() {
	ui.Dialog(a.storyPrivacyOpen, func(panel ui.Element) {
		panel.Label(i18n.T("story.privacyChooseTitle"))
		panel.Style(
			s.Width(s.Percent(92)), s.MaxWidth(460), s.Height(s.Percent(70)), s.MaxHeight(600),
			s.Padding(18), s.Gap(10),
		)
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Text(i18n.T("story.privacyChooseTitle")).Style(
				s.FontSize(19), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text), s.Grow(1),
			)
			a.iconButton(iconClose, 32, a.closeStoryPrivacyPicker)
		})
		ui.TextInput(a.storyPrivacyQuery).
			Placeholder(i18n.T("contact.send.search")).
			Style(forwardField).
			Label(i18n.T("contact.send.search"))
		ui.ScrollView().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(func() {
			ui.Dynamic(func() {
				a.storyPrivacySel.Get()
				peers := a.storyPrivacyCandidates()
				if len(peers) == 0 {
					ui.Text(i18n.T("contacts.empty")).Style(searchHintText)
					return
				}
				ui.Column().Style(s.Width(s.Fill), s.Gap(2)).Children(func() {
					for _, peer := range peers {
						peer := peer
						ui.Row().Style(
							s.Width(s.Fill), s.Padding(6, 10), s.Gap(10), s.Align(s.Center), s.Radius(8),
							s.Hover(s.Background(s.Palette.SurfaceHover)), s.Cursor(s.CursorPointer),
						).Children(func() {
							a.avatarView(peer, 32)
							ui.Text(func() string { peer.Sig.Get(); return peer.DisplayName() }).Style(
								s.FontSize(13), s.TextColor(s.Palette.Text), s.Grow(1), s.MinWidth(0), s.SingleLine(true),
							)
							ui.Dynamic(func() {
								selected := a.storyPrivacySel.Get()[peer.Key]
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
						}).OnClick(func() { a.toggleStoryPrivacyPeer(peer.Key) })
					}
				})
			})
		})
		ui.Row().Style(s.Width(s.Fill), s.Justify(s.End), s.Gap(8)).Children(func() {
			ui.Button(i18n.T("common.cancel")).OnClick(a.closeStoryPrivacyPicker)
			ui.PrimaryButton(i18n.T("common.save")).OnClick(a.saveStoryPrivacyPicker)
		})
	})
}
