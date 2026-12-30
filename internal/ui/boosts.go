package appui

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/i18n"
	"github.com/alimy/graem/internal/model"
)

func (a *App) openBoosts(peer *model.Peer) {
	if peer == nil || peer.Kind != model.PeerChannel || a.service == nil {
		return
	}
	a.boostsPeer = peer.Key
	a.boostsData.Set(nil)
	a.boostsErr.Set("")
	a.boostsOpen.Set(true)
	a.loadBoosts()
}

func (a *App) closeBoosts() {
	a.boostsOpen.Set(false)
	a.boostsGen++
	a.boostsLoading.Set(false)
}

func (a *App) loadBoosts() {
	peer := a.reg.Peer(a.boostsPeer)
	if peer == nil || a.service == nil {
		return
	}
	a.boostsGen++
	gen := a.boostsGen
	a.boostsLoading.Set(true)
	a.boostsErr.Set("")
	go func() {
		data, err := a.service.LoadChannelBoosts(peer)
		a.postUI(func() {
			if gen != a.boostsGen || a.boostsPeer != peer.Key {
				return
			}
			a.boostsLoading.Set(false)
			if err != nil {
				a.boostsErr.Set(err.Error())
				return
			}
			a.boostsData.Set(data)
		})
	}()
}

func (a *App) boostsDialog() {
	ui.Dialog(a.boostsOpen, func(panel ui.Element) {
		panel.Label(i18n.T("chat.boosts"))
		panel.Style(s.Width(420), s.MaxWidth(s.Percent(92)), s.Padding(18), s.Gap(12))
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Text(i18n.T("chat.boosts")).Style(
				s.FontSize(19), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text), s.Grow(1),
			)
			a.iconButton(iconClose, 32, a.closeBoosts)
		})
		ui.Dynamic(func() {
			a.boostsLoading.Get()
			a.boostsErr.Get()
			a.boostsData.Get()
			switch {
			case a.boostsLoading.Get():
				ui.Row().Style(s.Width(s.Fill), s.Height(120), s.Align(s.Center), s.Justify(s.Center), s.Gap(8)).Children(func() {
					ui.Spinner()
					ui.Text(i18n.T("boosts.loading")).Style(searchHintText)
				})
			case a.boostsErr.Get() != "":
				ui.Column().Style(s.Width(s.Fill), s.Height(120), s.Align(s.Center), s.Justify(s.Center), s.Gap(8)).Children(func() {
					ui.Text(i18n.T("boosts.failed")).Style(s.FontSize(12), s.TextColor(s.Palette.Danger))
					ui.Text(a.boostsErr.Get()).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.MaxLines(2))
					ui.Button(i18n.T("stats.refresh")).Style(s.Height(28)).OnClick(a.loadBoosts)
				})
			default:
				data := a.boostsData.Get()
				if data == nil {
					ui.Text(i18n.T("boosts.empty")).Style(searchHintText)
					return
				}
				ui.Row().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
					a.boostMetric(i18n.T("boosts.level"), fmt.Sprint(data.Level))
					a.boostMetric(i18n.T("boosts.total"), fmt.Sprint(data.Boosts))
					a.boostMetric(i18n.T("boosts.current"), fmt.Sprintf("%d/%d", data.CurrentLevelBoosts, max(data.NextLevelBoosts, data.CurrentLevelBoosts)))
				})
				if data.GiftBoosts > 0 {
					a.infoRow(i18n.T("boosts.giftBoosts"), fmt.Sprint(data.GiftBoosts))
				}
				if data.MyBoost {
					ui.Text(i18n.T("boosts.myBoost")).Style(s.FontSize(12), s.TextColor(s.Palette.Accent))
				}
				if data.BoostURL != "" {
					ui.Row().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
						ui.Button(i18n.T("contacts.copyLink")).OnClick(func() {
							if a.ctx != nil {
								a.ctx.WriteClipboard(data.BoostURL)
								a.toast(i18n.T("chat.copied"))
							}
						})
						ui.Text(data.BoostURL).Style(
							s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.SingleLine(true), s.Grow(1), s.MinWidth(0),
						)
					})
				}
			}
		})
	})
}

func (a *App) boostMetric(label, value string) {
	ui.Column().Style(
		s.Grow(1), s.MinWidth(0), s.Gap(2), s.Padding(12), s.Radius(10), s.Background(s.Palette.Surface),
	).Children(func() {
		ui.Text(label).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
		ui.Text(value).Style(s.FontSize(18), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text))
	})
}
