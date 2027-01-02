package appui

import (
	"github.com/alimy/graem/internal/i18n"
	"github.com/alimy/graem/internal/model"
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
	a.openLink(msg.URL)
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

func (a *App) reportSponsored(msg *model.SponsoredMessage) {
	if msg == nil || len(msg.RandomID) == 0 || a.service == nil || !msg.CanReport {
		return
	}
	a.requestSponsoredReport(msg, nil)
}

func (a *App) submitSponsoredReport(option []byte) {
	if a.sponsoredReportMsg == nil || len(a.sponsoredReportID) == 0 || a.service == nil {
		return
	}
	a.requestSponsoredReport(a.sponsoredReportMsg, option)
}

func (a *App) requestSponsoredReport(msg *model.SponsoredMessage, option []byte) {
	randomID := append([]byte(nil), msg.RandomID...)
	optionCopy := append([]byte(nil), option...)
	go func() {
		res, err := a.service.ReportSponsoredMessage(randomID, optionCopy)
		a.postUI(func() {
			if err != nil || res == nil {
				a.toast(i18n.T("chat.sponsoredReportFailed"))
				return
			}
			switch res.Kind {
			case model.SponsoredReportChooseOption:
				a.sponsoredReportID = randomID
				a.sponsoredReportMsg = msg
				a.sponsoredReportTitle.Set(res.Title)
				a.sponsoredReportOpts = append([]model.SponsoredReportOption(nil), res.Options...)
				a.sponsoredReportRev.Update(func(v int) int { return v + 1 })
				a.sponsoredReportOpen.Set(true)
			case model.SponsoredReportReported, model.SponsoredReportAdsHidden:
				a.sponsoredReportOpen.Set(false)
				a.sponsoredReportMsg = nil
				a.sponsoredReportID = nil
				a.hideSponsored(msg)
				a.toast(i18n.T("chat.sponsoredReported"))
			}
		})
	}()
}

func (a *App) closeSponsoredReport() {
	a.sponsoredReportOpen.Set(false)
	a.sponsoredReportMsg = nil
	a.sponsoredReportID = nil
}

func (a *App) sponsoredReportDialog() {
	ui.Dialog(a.sponsoredReportOpen, func(panel ui.Element) {
		panel.Label(i18n.T("chat.sponsoredReport"))
		panel.Style(s.Width(s.Percent(90)), s.MaxWidth(400), s.Padding(18), s.Gap(10))
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(1)).Children(func() {
				ui.Text(func() string {
					if title := a.sponsoredReportTitle.Get(); title != "" {
						return title
					}
					return i18n.T("chat.sponsoredReport")
				}).Style(s.FontSize(17), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text))
				ui.Text(i18n.T("chat.sponsoredReportHint")).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
			})
			a.iconButton(iconClose, 32, a.closeSponsoredReport)
		})
		ui.Dynamic(func() {
			a.sponsoredReportRev.Get()
			options := a.sponsoredReportOpts
			if len(options) == 0 {
				ui.Text(i18n.T("chat.sponsoredReportFailed")).Style(searchHintText)
				return
			}
			ui.Column().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
				for _, opt := range options {
					opt := opt
					ui.Button(opt.Text).Style(s.Width(s.Fill), s.Height(34)).OnClick(func() { a.submitSponsoredReport(opt.Option) })
				}
			})
		})
	})
}
