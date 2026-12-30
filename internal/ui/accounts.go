package appui

import (
	"fmt"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/i18n"
	"github.com/alimy/graem/internal/model"
)

func (a *App) OnAccountsChanged(accounts []model.Account) {
	a.accounts.Set(accounts)
}

func (a *App) OnAccountSwitched(accounts []model.Account) {
	a.OnLoggedOut()
	a.accounts.Set(accounts)
}

func (a *App) switchAccount(id int64) {
	if id <= 0 || a.passcodeEnabled.Peek() {
		a.toast(i18n.T("accounts.passcodeBlocked"))
		return
	}
	go func() {
		if err := a.service.SwitchAccount(id); err != nil {
			a.postUI(func() { a.toast(i18n.T("accounts.failed")) })
		}
	}()
}

func (a *App) addAccount() {
	if a.passcodeEnabled.Peek() {
		a.toast(i18n.T("accounts.passcodeBlocked"))
		return
	}
	go func() {
		if err := a.service.AddAccount(); err != nil {
			a.postUI(func() { a.toast(i18n.T("accounts.failed")) })
		}
	}()
}

func accountLabel(account model.Account) string {
	if account.Title != "" {
		return account.Title
	}
	if account.Username != "" {
		return "@" + account.Username
	}
	return fmt.Sprint(account.ID)
}

func (a *App) savedAccounts() {
	ui.Box().Style(authDivider)
	ui.Text(i18n.T("accounts.saved")).Style(authHint)
	ui.Dynamic(func() {
		for _, account := range a.accounts.Get() {
			account := account
			label := accountLabel(account)
			button := ui.Button("").Style(savedAccountButton).Label(label)
			button.Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(10)).Children(func() {
					ui.Box().Style(
						s.Width(32), s.Height(32), s.Radius(16),
						s.Align(s.Center), s.Justify(s.Center),
						s.Background(s.Palette.Accent.Alpha(0.16)),
					).Children(func() {
						ui.Text(accountInitial(label)).Style(
							s.FontSize(14), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Accent),
						)
					})
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(1)).Children(func() {
						ui.Text(label).Style(s.FontSize(13), s.FontWeight(s.Semibold), s.SingleLine(true))
						if account.Username != "" {
							ui.Text("@"+account.Username).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
						}
					})
				})
			})
			button.OnClick(func() { a.switchAccount(account.ID) })
		}
	})
}

func accountInitial(label string) string {
	for _, r := range strings.ToUpper(label) {
		return string(r)
	}
	return "?"
}

func (a *App) accountsMenu(menu *ui.Menu) {
	accounts := a.accounts.Peek()
	for _, account := range accounts {
		account := account
		menu.Item(accountLabel(account)).
			Radio(account.Active).
			OnClick(func() { a.switchAccount(account.ID) })
	}
	if len(accounts) > 0 {
		menu.Separator()
	}
	a.menuItem(menu, i18n.T("accounts.add"), iconPlus).OnClick(a.addAccount)
}
