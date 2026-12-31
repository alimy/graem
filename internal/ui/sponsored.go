package appui

import (
	"github.com/alimy/graem/internal/i18n"
	"github.com/alimy/graem/internal/model"
	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (a *App) loadSponsoredMessages(peer *model.Peer) {
	if peer == nil || a.service == nil {
		return
	}
	key := peer.Key
	go func() {
		res, err := a.service.LoadSponsoredMessages(peer)
		a.postUI(func() {
			if err != nil || res == nil || len(res.Messages) == 0 || a.selected.Peek() != string(key) || a.sponsoredListPeer != key {
				return
			}
			a.sponsoredList = append([]model.SponsoredMessage(nil), res.Messages...)
			a.showNextSponsored(key)
		})
	}()
}

func (a *App) showNextSponsored(key model.PeerKey) {
	if a.sponsoredHidden == nil {
		a.sponsoredHidden = map[model.PeerKey]map[string]bool{}
	}
	if a.sponsoredViewed == nil {
		a.sponsoredViewed = map[string]bool{}
	}
	hidden := a.sponsoredHidden[key]
	for _, msg := range a.sponsoredList {
		if hidden != nil && hidden[string(msg.RandomID)] {
			continue
		}
		message := msg
		a.sponsored.Set(&message)
		if peer := a.reg.Peer(key); peer != nil {
			if h := a.reg.EnsureHistory(key); h != nil {
				h.Sponsored = model.NewSponsoredMessage(key, message)
				h.Rebuild()
			}
		}
		id := string(message.RandomID)
		if len(message.RandomID) > 0 && !a.sponsoredViewed[id] {
			a.sponsoredViewed[id] = true
			a.service.ViewSponsoredMessage(message.RandomID)
		}
		return
	}
	a.sponsored.Set(nil)
	if h := a.reg.Histories[key]; h != nil && h.Sponsored != nil {
		h.Sponsored = nil
		h.Rebuild()
	}
}

func (a *App) hideSponsored(msg *model.SponsoredMessage) {
	if msg == nil {
		return
	}
	key := model.PeerKey(a.selected.Peek())
	if a.sponsoredHidden == nil {
		a.sponsoredHidden = map[model.PeerKey]map[string]bool{}
	}
	if a.sponsoredHidden[key] == nil {
		a.sponsoredHidden[key] = map[string]bool{}
	}
	a.sponsoredHidden[key][string(msg.RandomID)] = true
	a.sponsored.Set(nil)
	if a.sponsoredListPeer == key {
		a.showNextSponsored(key)
	}
}

func (a *App) openSponsored(msg *model.SponsoredMessage) {
	if msg == nil {
		return
	}
	if len(msg.RandomID) > 0 && a.service != nil {
		a.service.ClickSponsoredMessage(msg.RandomID)
	}
	if msg.URL == "" {
		return
	}
	if _, _, _, ok := parseTelegramLink(msg.URL); ok {
		a.openTelegramLink(msg.URL)
		return
	}
	_ = mygo.Shell.OpenExternal(msg.URL)
}

func (a *App) sponsoredMessageBody(m *model.Message, ink, link, date, tick s.Color) {
	sp := m.SponsoredData
	if sp == nil {
		return
	}
	label := i18n.T("chat.sponsored")
	if sp.Recommended {
		label = i18n.T("chat.recommended")
	}
	ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(6)).Children(func() {
		ui.Text(label).Style(
			s.FontSize(11), s.FontWeight(s.Semibold), s.TextColor(link), s.SingleLine(true),
		)
		if sp.SponsorInfo != "" {
			ui.Text(sp.SponsorInfo).Style(
				s.FontSize(11), s.TextColor(date), s.SingleLine(true), s.Grow(1), s.MinWidth(0),
			)
		} else {
			ui.Box().Style(s.Grow(1))
		}
		ui.Button(i18n.T("chat.sponsoredHide")).Style(s.Height(22), s.PaddingX(6), s.FontSize(10)).
			OnClick(func() { a.hideSponsored(sp) })
	})
	if sp.Title != "" {
		ui.Text(sp.Title).Style(
			s.FontSize(13), s.FontWeight(s.Semibold), s.TextColor(ink), s.SingleLine(true),
		)
	}
	if m.Media.Kind != model.MediaNone && m.Media.Kind != model.MediaWebPage {
		a.messageMedia(m)
	}
	if m.Text != "" {
		a.messageText(m, ink, link)
	}
	if sp.AdditionalInfo != "" {
		ui.Text(sp.AdditionalInfo).Style(
			s.FontSize(11), s.TextColor(date), s.LineHeight(1.35),
		)
	}
	buttonText := sp.ButtonText
	if buttonText == "" {
		buttonText = i18n.T("chat.sponsoredOpen")
	}
	ui.Row().Style(s.Width(s.Fill), s.PaddingTop(4)).Children(func() {
		ui.PrimaryButton(buttonText).Style(s.Height(28)).OnClick(func() { a.openSponsored(sp) })
	})
	_ = tick
}

func (a *App) openSponsoredMessage(m *model.Message) {
	if m != nil && m.Sponsored && m.SponsoredData != nil {
		a.openSponsored(m.SponsoredData)
	}
}

func (a *App) hideSponsoredMessage(m *model.Message) {
	if m != nil && m.Sponsored && m.SponsoredData != nil {
		a.hideSponsored(m.SponsoredData)
	}
}
