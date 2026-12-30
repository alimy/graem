package appui

import (
	"fmt"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/i18n"
	"github.com/alimy/graem/internal/model"
)

func (a *App) loadStars() {
	if a.service == nil || a.starsLoading.Peek() {
		return
	}
	a.starsLoading.Set(true)
	a.starsErr.Set("")
	go func() {
		state, err := a.service.LoadStars()
		a.postUI(func() {
			a.starsLoading.Set(false)
			if err != nil {
				a.starsErr.Set(err.Error())
				return
			}
			a.starsState.Set(state)
		})
	}()
}

func (a *App) settingsStars() {
	ui.Text(i18n.T("settings.stars")).Style(settingsTitle)
	ui.Dynamic(func() {
		a.starsLoading.Get()
		a.starsErr.Get()
		a.starsState.Get()
		if a.starsLoading.Get() {
			ui.Row().Style(s.Width(s.Fill), s.Height(140), s.Align(s.Center), s.Justify(s.Center), s.Gap(8)).Children(func() {
				ui.Spinner()
				ui.Text(i18n.T("chats.loading")).Style(searchHintText)
			})
			return
		}
		if errText := a.starsErr.Get(); errText != "" {
			ui.Column().Style(s.Width(s.Fill), s.Height(140), s.Align(s.Center), s.Justify(s.Center), s.Gap(8)).Children(func() {
				ui.Text(i18n.T("stars.loadFailed")).Style(s.FontSize(12), s.TextColor(s.Palette.Danger))
				ui.Text(errText).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.MaxLines(2))
				ui.Button(i18n.T("common.retry")).Style(s.Height(28)).OnClick(a.loadStars)
			})
			return
		}
		state := a.starsState.Get()
		ui.Row().Style(settingsRowStyle).Children(func() {
			ui.Text(i18n.T("stars.balance")).Style(settingsLabel)
			ui.Text("⭐ "+formatStars(state.Balance)).Style(s.FontSize(16), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text))
		})
		if state.TonBalance != 0 {
			ui.Row().Style(settingsRowStyle).Children(func() {
				ui.Text(i18n.T("stars.tonBalance")).Style(settingsLabel)
				ui.Text(fmtTonBalance(state.TonBalance)).Style(s.FontSize(14), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text))
			})
		}
		ui.Text(i18n.T("stars.topup")).Style(settingsSectionTitle)
		if len(state.Topup) == 0 {
			ui.Text(i18n.T("stars.empty")).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
		} else {
			for _, opt := range state.Topup {
				ui.Row().Style(settingsRowStyle).Children(func() {
					ui.Text("⭐ " + formatStars(opt.Stars)).Style(settingsLabel)
					ui.Text(invoiceAmount(opt.Currency, opt.Amount)).Style(
						s.FontSize(13), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text),
					)
				})
			}
		}
		ui.Text(i18n.T("stars.premium")).Style(settingsSectionTitle)
		if state.PremiumText == "" && len(state.Premium) == 0 {
			ui.Text(i18n.T("stars.premiumNone")).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
		} else {
			if state.PremiumText != "" {
				ui.Text(state.PremiumText).Style(s.FontSize(13), s.TextColor(s.Palette.Text))
			}
			for _, option := range state.Premium {
				ui.Row().Style(settingsRowStyle).Children(func() {
					label := i18n.Tf("stars.months", option.Months)
					ui.Text(label).Style(settingsLabel)
					ui.Text(invoiceAmount(option.Currency, option.Amount)).Style(
						s.FontSize(13), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text), s.Grow(1),
					)
					if option.BotURL != "" {
						botURL := option.BotURL
						ui.Button(i18n.T("stars.open")).Style(s.Height(28)).OnClick(func() { a.openWebPage(botURL) })
					}
				})
			}
		}
		ui.Text(i18n.T("stars.transactions")).Style(settingsSectionTitle)
		if len(state.Transactions) == 0 {
			ui.Text(i18n.T("stars.empty")).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
			return
		}
		for _, tr := range state.Transactions {
			a.starsTransactionRow(tr)
		}
	})
}

func (a *App) starsTransactionRow(tr model.StarsTransaction) {
	title := tr.Title
	if title == "" {
		title = tr.ID
	}
	ui.Row().Style(settingsRowStyle).Children(func() {
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
			ui.Text(title).Style(s.FontSize(13), s.FontWeight(s.Semibold), s.SingleLine(true))
			if tr.Description != "" {
				ui.Text(tr.Description).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
			}
			ui.Text(i18n.DateLabel(tr.Date, time.Now())).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
		})
		ui.Column().Style(s.Align(s.End), s.Gap(2)).Children(func() {
			ui.Text(starsAmountText(tr.Amount)).Style(s.FontSize(13), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text))
			status := ""
			switch {
			case tr.Failed:
				status = i18n.T("stars.failed")
			case tr.Pending:
				status = i18n.T("stars.pending")
			case tr.Refund:
				status = i18n.T("stars.refund")
			}
			if status != "" {
				ui.Text(status).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
			}
		})
	})
}

func fmtTonBalance(nanograms int64) string {
	if nanograms == 0 {
		return "0 TON"
	}
	return fmt.Sprintf("%.4f TON", float64(nanograms)/1e9)
}

func formatStars(amount int64) string {
	if amount < 0 {
		return "-" + formatStars(-amount)
	}
	return fmtInt(amount)
}

func starsAmountText(amount int64) string {
	if amount > 0 {
		return "⭐ +" + fmtInt(amount)
	}
	if amount < 0 {
		return "⭐ " + fmtInt(amount)
	}
	return "⭐ 0"
}

func fmtInt(value int64) string {
	if value == 0 {
		return "0"
	}
	var digits [20]byte
	i := len(digits)
	neg := value < 0
	if neg {
		value = -value
	}
	for value > 0 {
		i--
		digits[i] = byte('0' + value%10)
		value /= 10
	}
	if neg {
		i--
		digits[i] = '-'
	}
	return string(digits[i:])
}
