package appui

import (
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/i18n"
	"github.com/alimy/graem/internal/model"
)

var contactNoteField = s.Of(
	s.Width(s.Fill), s.MinHeight(72), s.Padding(10),
	s.FontSize(13), s.Radius(6),
	s.Background(s.Palette.Surface),
	s.BorderWidth(1), s.BorderColor(s.Palette.Border),
)

func (a *App) deleteContact(peer *model.Peer) {
	if peer == nil || !peer.IsContact {
		return
	}
	a.confirmAction(i18n.T("contacts.delete"), i18n.T("contacts.deleteDetail"), i18n.T("common.delete"), func() {
		a.deleteContactNow(peer)
	})
}

func (a *App) deleteContactNow(peer *model.Peer) {
	if peer == nil {
		return
	}
	a.service.DeleteContact(peer)
}

func (a *App) toggleBlockPeer(peer *model.Peer) {
	if peer == nil || peer.Kind != model.PeerUser || peer.IsSelf {
		return
	}
	if peer.Blocked {
		a.blockPeerNow(peer, false)
		return
	}
	a.confirmAction(
		i18n.T("contacts.block"),
		i18n.Tf("contacts.blockDetail", peer.DisplayName()),
		i18n.T("contacts.blockAction"),
		func() { a.blockPeerNow(peer, true) },
	)
}

func (a *App) copyContactValue(value string) {
	if value == "" || a.ctx == nil {
		return
	}
	a.ctx.WriteClipboard(value)
	a.toast(i18n.T("contacts.copied"))
}

func (a *App) copyContactLink(peer *model.Peer) {
	if peer == nil || peer.Username == "" {
		return
	}
	a.copyContactValue("https://t.me/" + peer.Username)
}

func (a *App) reportPeer(peer *model.Peer) {
	if peer == nil || peer.IsSelf || a.service == nil {
		return
	}
	a.confirmAction(
		i18n.T("contacts.report"),
		i18n.Tf("contacts.reportDetail", peer.DisplayName()),
		i18n.T("contacts.reportAction"),
		func() { a.reportPeerNow(peer) },
	)
}

func (a *App) reportPeerNow(peer *model.Peer) {
	if peer == nil || peer.IsSelf || a.service == nil {
		return
	}
	go func() {
		err := a.service.ReportPeer(peer)
		a.postUI(func() {
			if err != nil {
				a.toast(i18n.T("contacts.reportFailed"))
				return
			}
			a.toast(i18n.T("contacts.reported"))
		})
	}()
}

func (a *App) blockPeerNow(peer *model.Peer, blocked bool) {
	if peer == nil || peer.IsSelf {
		return
	}
	a.service.BlockPeer(peer, blocked)
}

func (a *App) OnPeerBlocked(peer model.PeerKey, blocked bool) {
	p := a.reg.Peer(peer)
	if p == nil {
		return
	}
	p.Blocked = blocked
	p.Touch()
	if a.hooks.Store != nil {
		a.hooks.Store.PersistPeers([]*model.Peer{p})
	}
	if a.blockedRev != nil {
		a.blockedRev.Update(func(v int) int { return v + 1 })
	}
	if blocked {
		a.toast(i18n.T("contacts.blocked"))
	} else {
		a.toast(i18n.T("contacts.unblocked"))
	}
}

func (a *App) openContactEditor(peer *model.Peer) {
	if peer == nil || peer.Kind != model.PeerUser || peer.IsSelf {
		return
	}
	if !a.service.IsReady() {
		a.toast(i18n.T("auth.connecting"))
		return
	}
	a.contactPeer = peer.Key
	a.contactEdit = peer.IsContact
	a.contactPhone.Set(peer.Phone)
	a.contactFirst.Set(peer.FirstName)
	a.contactLast.Set(peer.LastName)
	a.contactNote.Set(peer.Note)
	a.contactErr.Set("")
	a.contactOpen.Set(true)
	if a.ctx != nil {
		a.ctx.After(50*time.Millisecond, func() {
			if a.contactEl.Valid() {
				a.contactEl.Focus()
			}
		})
	}
}

func (a *App) openContactFromMedia(media model.Media) {
	if media.Kind != model.MediaContact || (media.ContactName == "" && media.ContactPhone == "") {
		return
	}
	first, last := media.ContactFirst, media.ContactLast
	if first == "" && last == "" {
		parts := strings.Fields(media.ContactName)
		if len(parts) > 0 {
			first = parts[0]
			if len(parts) > 1 {
				last = strings.Join(parts[1:], " ")
			}
		}
	}
	a.contactPeer = ""
	a.contactEdit = false
	a.contactPhone.Set(media.ContactPhone)
	a.contactFirst.Set(first)
	a.contactLast.Set(last)
	a.contactNote.Set("")
	a.contactErr.Set("")
	a.contactOpen.Set(true)
	if a.ctx != nil {
		a.ctx.After(50*time.Millisecond, func() {
			if a.contactEl.Valid() {
				a.contactEl.Focus()
			}
		})
	}
}

func (a *App) closeContactEditor() {
	a.contactOpen.Set(false)
}

func (a *App) saveContact() {
	first := strings.TrimSpace(a.contactFirst.Peek())
	if first == "" {
		a.contactErr.Set(i18n.T("contacts.required"))
		return
	}
	phone := normalizePhone(a.contactPhone.Peek())
	if (!a.contactEdit || phone != "") && !validPhone(phone) {
		a.contactErr.Set(i18n.T("contacts.invalidPhone"))
		return
	}
	if !a.service.IsReady() {
		a.toast(i18n.T("auth.connecting"))
		return
	}
	if a.contactEdit {
		peer := a.reg.Peer(a.contactPeer)
		if peer == nil {
			a.contactErr.Set(i18n.T("contacts.failed"))
			return
		}
		a.service.SaveContact(peer, phone, first, a.contactLast.Peek(), a.contactNote.Peek())
	} else {
		a.service.AddContact(phone, first, a.contactLast.Peek())
	}
	a.contactOpen.Set(false)
}

func (a *App) OnContact(peer model.PeerKey, contact bool) {
	p := a.reg.Peer(peer)
	if p == nil {
		return
	}
	p.IsContact = contact
	if !contact {
		p.MutualContact = false
	}
	p.Touch()
	if a.hooks.Store != nil {
		a.hooks.Store.PersistPeers([]*model.Peer{p})
	}
	if contact {
		a.toast(i18n.T("contacts.added"))
	} else {
		a.toast(i18n.T("contacts.removed"))
	}
}

func (a *App) OnContactFailed(_ error) {
	a.toast(i18n.T("contacts.failed"))
}

func (a *App) OnContactNote(peer model.PeerKey, note string) {
	p := a.reg.Peer(peer)
	if p == nil || p.Note == note {
		return
	}
	p.Note = note
	p.Touch()
	if a.hooks.Store != nil {
		a.hooks.Store.PersistNote(peer, note)
	}
}

func (a *App) contactDialog() {
	ui.Dialog(a.contactOpen, func(panel ui.Element) {
		title := i18n.T("contacts.title")
		if a.contactEdit {
			title = i18n.T("contacts.editTitle")
		}
		panel.Label(title)
		panel.Style(s.Width(s.Percent(92)), s.MaxWidth(500), s.Padding(20), s.Gap(10))
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Text(title).Style(
				s.FontSize(19), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text), s.Grow(1),
			)
			a.iconButton(iconClose, 32, a.closeContactEditor)
		})
		ui.Column().Style(s.Width(s.Fill), s.Gap(3)).Children(func() {
			ui.Text(i18n.T("contacts.phone")).Style(profileLabel)
			ui.TextInput(a.contactPhone).
				Placeholder("+1 555 0100").
				Style(profileField).
				Label(i18n.T("contacts.phone")).
				Ref(&a.contactEl)
		})
		ui.Row().Style(s.Width(s.Fill), s.Gap(10)).Children(func() {
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(3)).Children(func() {
				ui.Text(i18n.T("profile.first")).Style(profileLabel)
				ui.TextInput(a.contactFirst).
					MaxLength(64).
					Style(profileField).
					Label(i18n.T("profile.first"))
			})
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(3)).Children(func() {
				ui.Text(i18n.T("profile.last")).Style(profileLabel)
				ui.TextInput(a.contactLast).
					MaxLength(64).
					Style(profileField).
					Label(i18n.T("profile.last"))
			})
		})
		ui.Show(func() bool { return a.contactEdit }, func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(3)).Children(func() {
				ui.Text(i18n.T("contacts.note")).Style(profileLabel)
				ui.TextArea(a.contactNote).
					Placeholder(i18n.T("contacts.notePlaceholder")).
					MaxLength(128).
					Lines(3, 6).
					Style(contactNoteField).
					Label(i18n.T("contacts.note"))
				ui.Text(i18n.T("contacts.noteHint")).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
			})
		})
		ui.Show(func() bool { return a.contactErr.Get() != "" }, func() {
			ui.Text(func() string { return a.contactErr.Get() }).Style(profileError)
		})
		ui.Row().Style(s.Width(s.Fill), s.Justify(s.End), s.Gap(8), s.PaddingTop(4)).Children(func() {
			ui.Button(i18n.T("common.cancel")).OnClick(a.closeContactEditor)
			ui.PrimaryButton(i18n.T("common.save")).OnClick(a.saveContact)
		})
	})
}
