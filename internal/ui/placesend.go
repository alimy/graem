package appui

import (
	"sort"
	"strconv"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/i18n"
	"github.com/alimy/graem/internal/model"
)

func (a *App) openLocation() {
	peer := a.selectedPeer()
	if peer == nil || !a.ready.Get() {
		return
	}
	if !a.service.IsReady() {
		a.toast(i18n.T("auth.connecting"))
		return
	}
	a.locationPeer = peer.Key
	a.locationLat.Set("")
	a.locationLon.Set("")
	a.locationName.Set("")
	a.locationAddress.Set("")
	a.locationErr.Set("")
	a.locationOpen.Set(true)
	if a.ctx != nil {
		a.ctx.After(50*time.Millisecond, func() {
			if a.locationEl.Valid() {
				a.locationEl.Focus()
			}
		})
	}
}

func (a *App) closeLocation() {
	a.locationOpen.Set(false)
}

func (a *App) sendLocation() {
	peer := a.reg.Peer(a.locationPeer)
	if peer == nil {
		return
	}
	lat, err := strconv.ParseFloat(strings.TrimSpace(a.locationLat.Peek()), 64)
	if err != nil || lat < -90 || lat > 90 {
		a.locationErr.Set(i18n.T("location.invalid"))
		return
	}
	lon, err := strconv.ParseFloat(strings.TrimSpace(a.locationLon.Peek()), 64)
	if err != nil || lon < -180 || lon > 180 {
		a.locationErr.Set(i18n.T("location.invalid"))
		return
	}
	reply := 0
	if m := a.replyTo.Peek(); m != nil {
		reply = m.ID
	}
	caption := strings.TrimSpace(a.draft.Peek())
	a.service.SendLocation(peer, lat, lon,
		strings.TrimSpace(a.locationName.Peek()),
		strings.TrimSpace(a.locationAddress.Peek()),
		caption, reply, a.topicIDFor(peer))
	a.locationOpen.Set(false)
	a.clearComposerAfterSend(peer)
}

func (a *App) locationDialog() {
	ui.Dialog(a.locationOpen, func(panel ui.Element) {
		panel.Label(i18n.T("location.title"))
		panel.Style(
			s.Width(s.Percent(92)), s.MaxWidth(520),
			s.Padding(20), s.Gap(10),
		)
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Text(i18n.T("location.title")).Style(
				s.FontSize(19), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text), s.Grow(1),
			)
			a.iconButton(iconClose, 32, a.closeLocation)
		})
		ui.Text(i18n.T("location.hint")).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
		ui.Row().Style(s.Width(s.Fill), s.Gap(10)).Children(func() {
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(3)).Children(func() {
				ui.Text(i18n.T("location.latitude")).Style(profileLabel)
				ui.TextInput(a.locationLat).
					Placeholder("41.90278").
					Style(profileField).
					Label(i18n.T("location.latitude")).
					Ref(&a.locationEl)
			})
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(3)).Children(func() {
				ui.Text(i18n.T("location.longitude")).Style(profileLabel)
				ui.TextInput(a.locationLon).
					Placeholder("12.49639").
					Style(profileField).
					Label(i18n.T("location.longitude"))
			})
		})
		ui.Column().Style(s.Width(s.Fill), s.Gap(3)).Children(func() {
			ui.Text(i18n.T("location.name")).Style(profileLabel)
			ui.TextInput(a.locationName).
				MaxLength(128).
				Style(profileField).
				Label(i18n.T("location.name"))
		})
		ui.Column().Style(s.Width(s.Fill), s.Gap(3)).Children(func() {
			ui.Text(i18n.T("location.address")).Style(profileLabel)
			ui.TextInput(a.locationAddress).
				MaxLength(128).
				Style(profileField).
				Label(i18n.T("location.address"))
		})
		ui.Show(func() bool { return a.locationErr.Get() != "" }, func() {
			ui.Text(func() string { return a.locationErr.Get() }).Style(profileError)
		})
		ui.Row().Style(s.Width(s.Fill), s.Justify(s.End), s.Gap(8), s.PaddingTop(4)).Children(func() {
			ui.Button(i18n.T("common.cancel")).OnClick(a.closeLocation)
			ui.PrimaryButton(i18n.T("chat.send")).OnClick(a.sendLocation)
		})
	})
}

func (a *App) openSendContact() {
	peer := a.selectedPeer()
	if peer == nil || !a.ready.Get() {
		return
	}
	if !a.service.IsReady() {
		a.toast(i18n.T("auth.connecting"))
		return
	}
	a.contactSendPeer = peer.Key
	a.contactSendQuery.Set("")
	a.contactSendOpen.Set(true)
	if a.ctx != nil {
		a.ctx.After(50*time.Millisecond, func() {
			if a.contactSendEl.Valid() {
				a.contactSendEl.Focus()
			}
		})
	}
}

func (a *App) closeSendContact() {
	a.contactSendOpen.Set(false)
}

func (a *App) sendableContacts() []*model.Peer {
	query := strings.ToLower(strings.TrimSpace(a.contactSendQuery.Get()))
	out := make([]*model.Peer, 0, len(a.reg.Peers))
	for _, peer := range a.reg.Peers {
		if peer == nil || peer.Kind != model.PeerUser || peer.Phone == "" {
			continue
		}
		if !peer.IsSelf && !peer.IsContact {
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

func (a *App) sendContact(contact *model.Peer) {
	peer := a.reg.Peer(a.contactSendPeer)
	if peer == nil || contact == nil || contact.Phone == "" {
		return
	}
	reply := 0
	if m := a.replyTo.Peek(); m != nil {
		reply = m.ID
	}
	caption := strings.TrimSpace(a.draft.Peek())
	a.service.SendContact(peer, contact, caption, reply, a.topicIDFor(peer))
	a.contactSendOpen.Set(false)
	a.clearComposerAfterSend(peer)
}

func (a *App) sendContactDialog() {
	ui.Dialog(a.contactSendOpen, func(panel ui.Element) {
		panel.Label(i18n.T("contact.send.title"))
		panel.Style(
			s.Width(s.Percent(92)), s.MaxWidth(500),
			s.Height(s.Percent(68)), s.MaxHeight(620),
			s.Padding(18), s.Gap(10),
		)
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Text(i18n.T("contact.send.title")).Style(
				s.FontSize(19), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text), s.Grow(1),
			)
			a.iconButton(iconClose, 32, a.closeSendContact)
		})
		ui.TextInput(a.contactSendQuery).
			Placeholder(i18n.T("contact.send.search")).
			Style(forwardField).
			Label(i18n.T("contact.send.search")).
			Ref(&a.contactSendEl)
		ui.List(func() []*model.Peer { return a.sendableContacts() },
			func(p *model.Peer) string {
				if p == nil {
					return ""
				}
				return string(p.Key)
			},
			func(p *model.Peer, _ ui.ListRow) {
				a.sendContactRow(p)
			}).
			EstimatedRowHeight(56).
			RowStyle(s.Of(s.Width(s.Fill), s.Height(56))).
			Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).
			Label(i18n.T("contact.send.title")).
			Children(func() {
				ui.Box().Style(s.Width(s.Fill), s.Padding(20), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
					ui.Text(i18n.T("contact.send.empty")).Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
				})
			})
	})
}

func (a *App) sendContactRow(peer *model.Peer) {
	if peer == nil {
		return
	}
	ui.Row().Style(forwardRowStyle).Children(func() {
		ui.Box().Style(s.Width(36), s.Height(36), s.Radius(18)).Children(func() {
			a.avatarView(peer, 36)
		})
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
			ui.Text(func() string {
				peer.Sig.Get()
				return peer.DisplayName()
			}).Style(forwardName)
			ui.Text(peer.Phone).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
		})
		ui.Icon(iconNext).Style(s.Width(18), s.Height(18), s.TextColor(s.Palette.TextMuted))
	}).OnClick(func() { a.sendContact(peer) })
}

func (a *App) clearComposerAfterSend(peer *model.Peer) {
	if peer == nil {
		return
	}
	a.draft.Set("")
	a.replyTo.Set(nil)
	a.editing.Set(nil)
	delete(a.drafts, peer.Key)
	if d := a.reg.Dialog(peer.Key); d != nil {
		d.Draft = ""
		d.Touch()
		a.saveDialog(d)
	}
	if a.hooks.Store != nil {
		a.hooks.Store.PersistDraft(peer.Key, "", nil, 0)
	}
}
