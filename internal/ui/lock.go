package appui

import (
	"strings"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/i18n"
)

func (a *App) lockView() {
	ui.Box().Style(authPage).Children(func() {
		ui.Column().Style(authCard).Children(func() {
			a.brand()
			ui.Text(i18n.T("lock.title")).Style(authTitle)
			ui.Text(i18n.T("lock.hint")).Style(authHint)
			ui.Row().Style(s.Justify(s.Center)).Children(func() {
				ui.TextInput(a.lockPass).
					Placeholder(i18n.T("lock.placeholder")).
					Password(true).
					OnChange(func() {
						if a.lockErr.Peek() != "" {
							a.lockErr.Set("")
						}
					}).
					OnSubmit(a.unlockSession).
					Style(authInput).
					Ref(&a.lockEl)
			})
			ui.Show(func() bool { return a.lockErr.Get() != "" }, func() {
				ui.Text(func() string { return a.lockErr.Get() }).Style(authError)
			})
			ui.Row().Style(s.Justify(s.Center)).Children(func() {
				ui.PrimaryButton(i18n.T("lock.unlock")).Style(authButton).
					Disabled(func() bool { return a.lockBusy.Get() }).
					OnClick(a.unlockSession)
			})
			ui.Row().Style(s.Justify(s.Center)).Children(func() {
				ui.Text(i18n.T("menu.quit")).Style(authLink).OnClick(func() { mygo.App.Quit() })
			})
		})
	})
	if a.ctx != nil {
		a.ctx.After(50*time.Millisecond, func() {
			if a.lockEl.Valid() {
				a.lockEl.Focus()
			}
		})
	}
}

func (a *App) unlockSession() {
	if a.lockBusy.Peek() {
		return
	}
	passcode := a.lockPass.Peek()
	if passcode == "" {
		a.lockErr.Set(i18n.T("lock.required"))
		return
	}
	a.lockBusy.Set(true)
	a.lockErr.Set("")
	go func() {
		err := a.service.UnlockSession(passcode)
		a.postUI(func() {
			a.lockBusy.Set(false)
			if err != nil {
				a.lockErr.Set(i18n.T("lock.wrong"))
				return
			}
			a.lockPass.Set("")
			a.locked.Set(false)
		})
	}()
}

func (a *App) openPasscodeDialog() {
	a.passcodeCurrent.Set("")
	a.passcodeNew.Set("")
	a.passcodeConfirm.Set("")
	a.passcodeErr.Set("")
	a.passcodeOpen.Set(true)
	if a.ctx != nil {
		a.ctx.After(50*time.Millisecond, func() {
			if a.passcodeEl.Valid() {
				a.passcodeEl.Focus()
			}
		})
	}
}

func (a *App) closePasscodeDialog() {
	a.passcodeOpen.Set(false)
}

func (a *App) savePasscode() {
	enabled := a.passcodeEnabled.Peek()
	current := a.passcodeCurrent.Peek()
	next := a.passcodeNew.Peek()
	confirm := a.passcodeConfirm.Peek()
	if enabled && strings.TrimSpace(current) == "" {
		a.passcodeErr.Set(i18n.T("passcode.currentRequired"))
		return
	}
	if len([]rune(next)) < 4 {
		a.passcodeErr.Set(i18n.T("passcode.required"))
		return
	}
	if next != confirm {
		a.passcodeErr.Set(i18n.T("passcode.mismatch"))
		return
	}
	if a.passcodeBusy.Peek() {
		return
	}
	a.passcodeBusy.Set(true)
	a.passcodeErr.Set("")
	go func() {
		err := a.service.SetSessionPasscode(current, next)
		a.postUI(func() {
			a.passcodeBusy.Set(false)
			if err != nil {
				a.passcodeErr.Set(i18n.T("passcode.wrong"))
				return
			}
			a.passcodeEnabled.Set(true)
			a.passcodeOpen.Set(false)
			a.toast(i18n.T("passcode.set"))
		})
	}()
}

func (a *App) removePasscode() {
	current := a.passcodeCurrent.Peek()
	if strings.TrimSpace(current) == "" {
		a.passcodeErr.Set(i18n.T("passcode.currentRequired"))
		return
	}
	if a.passcodeBusy.Peek() {
		return
	}
	a.passcodeBusy.Set(true)
	a.passcodeErr.Set("")
	go func() {
		err := a.service.SetSessionPasscode(current, "")
		a.postUI(func() {
			a.passcodeBusy.Set(false)
			if err != nil {
				a.passcodeErr.Set(i18n.T("passcode.wrong"))
				return
			}
			a.passcodeEnabled.Set(false)
			a.passcodeOpen.Set(false)
			a.toast(i18n.T("passcode.removed"))
		})
	}()
}

func (a *App) passcodeDialog() {
	ui.Dialog(a.passcodeOpen, func(panel ui.Element) {
		panel.Label(i18n.T("passcode.title"))
		panel.Style(s.Width(s.Percent(92)), s.MaxWidth(440), s.Padding(20), s.Gap(10))
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Text(i18n.T("passcode.title")).Style(
				s.FontSize(19), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text), s.Grow(1),
			)
			a.iconButton(iconClose, 32, a.closePasscodeDialog)
		})
		ui.Text(i18n.T("passcode.hint")).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.LineHeight(1.4))
		ui.Show(func() bool { return a.passcodeEnabled.Get() }, func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(3)).Children(func() {
				ui.Text(i18n.T("passcode.current")).Style(profileLabel)
				ui.TextInput(a.passcodeCurrent).
					Password(true).
					Style(profileField).
					Label(i18n.T("passcode.current")).
					Ref(&a.passcodeEl)
			})
		})
		ui.Column().Style(s.Width(s.Fill), s.Gap(3)).Children(func() {
			ui.Text(i18n.T("passcode.new")).Style(profileLabel)
			ui.TextInput(a.passcodeNew).
				Password(true).
				MaxLength(64).
				Style(profileField).
				Label(i18n.T("passcode.new"))
		})
		ui.Column().Style(s.Width(s.Fill), s.Gap(3)).Children(func() {
			ui.Text(i18n.T("passcode.confirm")).Style(profileLabel)
			ui.TextInput(a.passcodeConfirm).
				Password(true).
				MaxLength(64).
				Style(profileField).
				Label(i18n.T("passcode.confirm"))
		})
		ui.Show(func() bool { return a.passcodeErr.Get() != "" }, func() {
			ui.Text(func() string { return a.passcodeErr.Get() }).Style(profileError)
		})
		ui.Row().Style(s.Width(s.Fill), s.Justify(s.End), s.Gap(8), s.PaddingTop(4)).Children(func() {
			ui.Button(i18n.T("common.cancel")).OnClick(a.closePasscodeDialog)
			ui.Show(func() bool { return a.passcodeEnabled.Get() }, func() {
				ui.Button(i18n.T("passcode.remove")).OnClick(a.removePasscode)
			})
			ui.PrimaryButton(i18n.T("passcode.save")).OnClick(a.savePasscode)
		})
	})
}
