package app

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/alimy/graem/internal/model"
	"github.com/alimy/graem/internal/secure"
)

var errAccountsPasscode = errors.New("account switching needs the passcode removed")

type accountEntry struct {
	UserID   int64  `json:"user_id"`
	Title    string `json:"title,omitempty"`
	Username string `json:"username,omitempty"`
}

type accountIndex struct {
	Active   int64          `json:"active"`
	Accounts []accountEntry `json:"accounts"`
}

func (a *App) loadAccounts() {
	a.accountsMu.Lock()
	defer a.accountsMu.Unlock()
	if data, err := os.ReadFile(a.paths.AccountsFile); err == nil {
		if err := json.Unmarshal(data, &a.accounts); err != nil {
			a.log.Zap.Warn("parse accounts", zapErr(err))
			a.accounts = accountIndex{}
		}
	}
	if a.accounts.Active > 0 && a.accountEntryLocked(a.accounts.Active) == nil {
		a.accounts.Active = 0
	}
	if len(a.accounts.Accounts) == 0 {
		if meta, err := readAccount(a.paths.AccountFile); err == nil {
			if info, statErr := os.Stat(a.paths.SessionFile); statErr == nil && info.Size() > 0 {
				a.accounts.Accounts = append(a.accounts.Accounts, accountEntry{
					UserID: meta.UserID, Title: meta.Title, Username: meta.Username,
				})
				a.accounts.Active = meta.UserID
			}
		}
	}
	if a.accounts.Active > 0 {
		if _, err := os.Stat(a.paths.SessionFile); errors.Is(err, os.ErrNotExist) {
			snapshot := a.accountSessionPath(a.accounts.Active)
			if copyErr := copyFile(snapshot, a.paths.SessionFile); copyErr != nil {
				a.log.Zap.Warn("restore account session", zapErr(copyErr))
			}
		}
	}
	_ = a.saveAccountsLocked()
}

func (a *App) accountEntryLocked(id int64) *accountEntry {
	for i := range a.accounts.Accounts {
		if a.accounts.Accounts[i].UserID == id {
			return &a.accounts.Accounts[i]
		}
	}
	return nil
}

func (a *App) saveAccountsLocked() error {
	data, err := json.MarshalIndent(a.accounts, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	if err := os.MkdirAll(filepath.Dir(a.paths.AccountsFile), 0o700); err != nil {
		return err
	}
	tmp := a.paths.AccountsFile + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, a.paths.AccountsFile)
}

func (a *App) accountSessionPath(id int64) string {
	return filepath.Join(filepath.Dir(a.storePath(id)), "session.json")
}

func (a *App) Accounts() []model.Account {
	a.accountsMu.Lock()
	defer a.accountsMu.Unlock()
	out := make([]model.Account, 0, len(a.accounts.Accounts))
	for _, account := range a.accounts.Accounts {
		out = append(out, model.Account{
			ID: account.UserID, Title: account.Title, Username: account.Username,
			Active: account.UserID == a.accounts.Active,
		})
	}
	return out
}

func (a *App) registerAccount(self *model.Peer) {
	if self == nil || self.ID <= 0 {
		return
	}
	a.accountsMu.Lock()
	entry := a.accountEntryLocked(self.ID)
	if entry == nil {
		a.accounts.Accounts = append(a.accounts.Accounts, accountEntry{UserID: self.ID})
		entry = a.accountEntryLocked(self.ID)
	}
	entry.Title = self.Title
	entry.Username = self.Username
	a.accounts.Active = self.ID
	_ = a.saveAccountsLocked()
	snapshot := a.accountSessionPath(self.ID)
	if err := copyFile(a.paths.SessionFile, snapshot); err != nil {
		a.log.Zap.Warn("save account session", zapErr(err))
	}
	a.accountsMu.Unlock()
}

func (a *App) saveActiveSession() {
	a.accountsMu.Lock()
	defer a.accountsMu.Unlock()
	if a.accounts.Active <= 0 {
		return
	}
	if err := copyFile(a.paths.SessionFile, a.accountSessionPath(a.accounts.Active)); err != nil {
		a.log.Zap.Warn("save active session", zapErr(err))
	}
}

func (a *App) removeActiveAccount() []model.Account {
	a.accountsMu.Lock()
	defer a.accountsMu.Unlock()
	active := a.accounts.Active
	if active > 0 {
		out := a.accounts.Accounts[:0]
		for _, account := range a.accounts.Accounts {
			if account.UserID != active {
				out = append(out, account)
			}
		}
		a.accounts.Accounts = out
		_ = os.Remove(a.accountSessionPath(active))
	}
	a.accounts.Active = 0
	_ = a.saveAccountsLocked()
	return a.accountViewsLocked()
}

func (a *App) accountViewsLocked() []model.Account {
	out := make([]model.Account, 0, len(a.accounts.Accounts))
	for _, account := range a.accounts.Accounts {
		out = append(out, model.Account{
			ID: account.UserID, Title: account.Title, Username: account.Username,
			Active: account.UserID == a.accounts.Active,
		})
	}
	return out
}

func (a *App) SwitchAccount(id int64) error {
	a.accountsMu.Lock()
	entry := a.accountEntryLocked(id)
	snapshot := a.accountSessionPath(id)
	_, statErr := os.Stat(snapshot)
	currentPasscode := a.sessionStore != nil && a.sessionStore.Encrypted()
	targetPasscode := secure.New(snapshot).Encrypted()
	a.accountsMu.Unlock()
	if entry == nil {
		return errors.New("account not found")
	}
	if statErr != nil {
		return errors.New("account session not found")
	}
	if currentPasscode || targetPasscode {
		return errAccountsPasscode
	}
	if id == a.accounts.Active {
		return nil
	}
	a.saveActiveSession()
	a.stopTG()
	a.closeStore()
	if err := copyFile(snapshot, a.paths.SessionFile); err != nil {
		return fmt.Errorf("restore account session: %w", err)
	}
	a.accountsMu.Lock()
	a.accounts.Active = id
	meta := *a.accountEntryLocked(id)
	_ = a.saveAccountsLocked()
	a.accountsMu.Unlock()
	_ = writeAccount(a.paths.AccountFile, accountMeta{
		UserID: meta.UserID, Title: meta.Title, Username: meta.Username,
	})
	a.sessionStore = secure.New(a.paths.SessionFile)
	a.sessionMu.Lock()
	a.sessionLocked = false
	a.sessionMu.Unlock()
	a.cachePreview.Store(false)
	accounts := a.Accounts()
	notify := func() {
		if a.ui != nil {
			a.ui.OnAccountSwitched(accounts)
		}
	}
	if a.win != nil {
		a.post(notify)
	} else {
		notify()
	}
	a.loadCachedAccount()
	if a.cfg.Configured() {
		a.startTG()
	}
	return nil
}

func (a *App) AddAccount() error {
	if a.sessionStore != nil && a.sessionStore.Encrypted() {
		return errAccountsPasscode
	}
	a.saveActiveSession()
	a.stopTG()
	a.closeStore()
	_ = os.Remove(a.paths.SessionFile)
	_ = os.Remove(a.paths.AccountFile)
	a.accountsMu.Lock()
	a.accounts.Active = 0
	_ = a.saveAccountsLocked()
	a.accountsMu.Unlock()
	a.sessionStore = secure.New(a.paths.SessionFile)
	a.sessionMu.Lock()
	a.sessionLocked = false
	a.sessionMu.Unlock()
	a.cachePreview.Store(false)
	accounts := a.Accounts()
	notify := func() {
		if a.ui != nil {
			a.ui.OnAccountSwitched(accounts)
		}
	}
	if a.win != nil {
		a.post(notify)
	} else {
		notify()
	}
	if a.cfg.Configured() {
		a.startTG()
	}
	return nil
}

func copyFile(src, dst string) error {
	if src == "" || dst == "" || src == dst {
		return nil
	}
	data, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0o700); err != nil {
		return err
	}
	if err := os.WriteFile(dst, data, 0o600); err != nil {
		return err
	}
	return os.Chmod(dst, 0o600)
}
