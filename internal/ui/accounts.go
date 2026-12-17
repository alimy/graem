package appui

import (
	"fmt"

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
	if err := a.service.SwitchAccount(id); err != nil {
		a.toast(i18n.T("accounts.failed"))
	}
}

func (a *App) addAccount() {
	if a.passcodeEnabled.Peek() {
		a.toast(i18n.T("accounts.passcodeBlocked"))
		return
	}
	if err := a.service.AddAccount(); err != nil {
		a.toast(i18n.T("accounts.failed"))
	}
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
	ui.Text(i18n.T("accounts.saved")).Style(authHint)
	ui.Dynamic(func() {
		for _, account := range a.accounts.Get() {
			account := account
			ui.PrimaryButton(accountLabel(account)).Style(authButton).OnClick(func() {
				a.switchAccount(account.ID)
			})
		}
	})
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
	menu.Item(i18n.T("accounts.add")).OnClick(a.addAccount)
}
