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
		id := string(message.RandomID)
		if len(message.RandomID) > 0 && !a.sponsoredViewed[id] {
			a.sponsoredViewed[id] = true
			a.service.ViewSponsoredMessage(message.RandomID)
		}
		return
	}
	a.sponsored.Set(nil)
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

func (a *App) sponsoredView() {
	ui.Show(func() bool { return a.sponsored.Get() != nil }, func() {
		ui.Dynamic(func() {
			msg := a.sponsored.Get()
			if msg == nil {
				return
			}
			ui.Row().Style(
				s.Width(s.Fill), s.Padding(10, 12), s.Gap(10), s.Align(s.Center),
				s.Background(s.Palette.Surface),
				s.BorderWidth(1, 0, 0, 0), s.BorderColor(s.Palette.Border),
			).Children(func() {
				ui.Box().Style(
					s.Width(34), s.Height(34), s.Radius(17), s.Align(s.Center), s.Justify(s.Center),
					s.Background(s.Palette.Accent), s.NoShrink(true),
				).Children(func() {
					ui.Text(firstRune(msg.Title)).Style(
						s.FontSize(14), s.FontWeight(s.Semibold), s.TextColor(s.Palette.AccentText),
					)
				})
				ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(1)).Children(func() {
					label := i18n.T("chat.sponsored")
					if msg.Recommended {
						label = i18n.T("chat.recommended")
					}
					ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(6)).Children(func() {
						ui.Text(label).Style(
							s.FontSize(10), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Accent), s.SingleLine(true),
						)
						if msg.SponsorInfo != "" {
							ui.Text(msg.SponsorInfo).Style(
								s.FontSize(10), s.TextColor(s.Palette.TextMuted), s.SingleLine(true), s.Grow(1), s.MinWidth(0),
							)
						}
					})
					if msg.Title != "" {
						ui.Text(msg.Title).Style(
							s.FontSize(13), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text), s.SingleLine(true),
						)
					}
					if msg.Text != "" {
						ui.Text(msg.Text).Style(
							s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.MaxLines(2),
						)
					}
					if msg.AdditionalInfo != "" {
						ui.Text(msg.AdditionalInfo).Style(
							s.FontSize(10), s.TextColor(s.Palette.TextMuted), s.SingleLine(true),
						)
					}
				})
				ui.Column().Style(s.NoShrink(true), s.Align(s.Center), s.Gap(4)).Children(func() {
					buttonText := msg.ButtonText
					if buttonText == "" {
						buttonText = i18n.T("chat.sponsoredOpen")
					}
					ui.PrimaryButton(buttonText).Style(s.Height(28)).OnClick(func() { a.openSponsored(msg) })
					ui.Button(i18n.T("chat.sponsoredHide")).Style(s.Height(26)).OnClick(func() { a.hideSponsored(msg) })
				})
			})
		})
	})
}
