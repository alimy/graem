package appui

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/i18n"
	"github.com/alimy/graem/internal/model"
)

func (a *App) loadTwoStepState() {
	if a.twoStepStateReady || a.twoStepLoading.Peek() {
		return
	}
	a.twoStepLoading.Set(true)
	go func() {
		state, err := a.service.LoadTwoStepState()
		a.postUI(func() {
			a.twoStepLoading.Set(false)
			if err != nil {
				a.twoStepErr.Set(err.Error())
				return
			}
			a.twoStepStateReady = true
			a.twoStepEnabled.Set(state.Enabled)
			a.twoStepHint.Set(state.Hint)
			a.twoStepRecovery.Set(state.LoginEmail)
			a.twoStepPending.Set(state.PendingEmail)
			if state.HasRecovery && state.LoginEmail == "" && state.PendingEmail == "" {
				a.twoStepRecovery.Set(i18n.T("twoStep.emailNone"))
			}
			a.twoStepPasskeys.Set(state.Passkeys)
			if a.twoStepOpen.Peek() && a.twoStepHintInput.Peek() == "" {
				a.twoStepHintInput.Set(state.Hint)
			}
		})
	}()
}

func (a *App) openTwoStepDialog() {
	a.twoStepErr.Set("")
	a.twoStepCurrent.Set("")
	a.twoStepNew.Set("")
	a.twoStepHintInput.Set(a.twoStepHint.Peek())
	a.twoStepOpen.Set(true)
	if !a.twoStepStateReady {
		a.loadTwoStepState()
	}
}

func (a *App) closeTwoStepDialog() {
	a.twoStepOpen.Set(false)
	a.twoStepCurrent.Set("")
	a.twoStepNew.Set("")
	a.twoStepErr.Set("")
	a.twoStepLoading.Set(false)
}

func (a *App) deletePasskey(passkey model.Passkey) {
	if passkey.ID == "" || a.service == nil {
		return
	}
	a.deletePasskeyNow(passkey.ID)
}

func (a *App) deletePasskeyNow(id string) {
	go func() {
		err := a.service.DeletePasskey(id)
		a.postUI(func() {
			if err != nil {
				a.toast(i18n.T("twoStep.passkeyDeleted") + ": " + err.Error())
				return
			}
			current := a.twoStepPasskeys.Peek()
			out := make([]model.Passkey, 0, len(current))
			for _, entry := range current {
				if entry.ID != id {
					out = append(out, entry)
				}
			}
			a.twoStepPasskeys.Set(out)
			a.toast(i18n.T("twoStep.passkeyDeleted"))
		})
	}()
}

func (a *App) twoStepDialog() {
	ui.Dialog(a.twoStepOpen, func(panel ui.Element) {
		panel.Label(i18n.T("twoStep.title"))
		panel.Style(s.Width(s.Percent(92)), s.MaxWidth(460), s.Padding(20), s.Gap(10))
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Text(i18n.T("twoStep.title")).Style(
				s.FontSize(19), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text), s.Grow(1),
			)
			a.iconButton(iconClose, 32, a.closeTwoStepDialog)
		})
		ui.Text(i18n.T("twoStep.description")).Style(
			s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.LineHeight(1.4),
		)
		ui.Dynamic(func() {
			a.twoStepRecovery.Get()
			a.twoStepPending.Get()
			a.twoStepPasskeys.Get()
			ui.Column().Style(s.Width(s.Fill), s.Gap(4), s.Padding(10), s.Radius(8), s.Background(s.Palette.SurfacePressed)).Children(func() {
				ui.Text(i18n.T("twoStep.loginEmail")+": "+func() string {
					if email := a.twoStepRecovery.Get(); email != "" {
						return email
					}
					return i18n.T("twoStep.emailNone")
				}()).Style(s.FontSize(12), s.TextColor(s.Palette.Text))
				if pending := a.twoStepPending.Get(); pending != "" {
					ui.Text(i18n.Tf("twoStep.emailPending", pending)).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
				}
				ui.Text(i18n.T("twoStep.passkeys")).Style(s.FontSize(12), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text))
				passkeys := a.twoStepPasskeys.Get()
				if len(passkeys) == 0 {
					ui.Text(i18n.T("twoStep.noPasskeys")).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
				} else {
					for _, passkey := range passkeys {
						passkey := passkey
						ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
							ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(1)).Children(func() {
								ui.Text(passkey.Name).Style(s.FontSize(12), s.TextColor(s.Palette.Text), s.SingleLine(true))
								if !passkey.Date.IsZero() {
									ui.Text(i18n.DateLabel(passkey.Date, time.Now())).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
								}
							})
							ui.Button(i18n.T("twoStep.deletePasskey")).Style(s.Height(26)).OnClick(func() {
								a.deletePasskey(passkey)
							})
						})
					}
				}
			})
		})
		ui.Dynamic(func() {
			if a.twoStepLoading.Get() && !a.twoStepStateReady {
				ui.Row().Style(s.Width(s.Fill), s.Height(100), s.Align(s.Center), s.Justify(s.Center), s.Gap(8)).Children(func() {
					ui.Spinner()
					ui.Text(i18n.T("twoStep.loading")).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
				})
				return
			}
			if !a.twoStepStateReady && a.twoStepErr.Get() != "" {
				ui.Column().Style(s.Width(s.Fill), s.Height(120), s.Align(s.Center), s.Justify(s.Center), s.Gap(8)).Children(func() {
					ui.Text(func() string { return a.twoStepErr.Get() }).Style(s.FontSize(12), s.TextColor(s.Palette.Danger), s.MaxLines(2))
					ui.Button(i18n.T("common.retry")).Style(s.Height(28)).OnClick(func() {
						a.twoStepErr.Set("")
						a.loadTwoStepState()
					})
				})
				return
			}
			a.twoStepEnabled.Get()
			if a.twoStepEnabled.Get() {
				ui.Column().Style(s.Width(s.Fill), s.Gap(3)).Children(func() {
					ui.Text(i18n.T("twoStep.current")).Style(profileLabel)
					ui.TextInput(a.twoStepCurrent).
						Password(true).
						MaxLength(256).
						Style(profileField).
						Label(i18n.T("twoStep.current"))
				})
			}
			ui.Column().Style(s.Width(s.Fill), s.Gap(3)).Children(func() {
				ui.Text(i18n.T("twoStep.new")).Style(profileLabel)
				ui.TextInput(a.twoStepNew).
					Password(true).
					MaxLength(256).
					Style(profileField).
					Label(i18n.T("twoStep.new"))
			})
			ui.Column().Style(s.Width(s.Fill), s.Gap(3)).Children(func() {
				ui.Text(i18n.T("twoStep.hintLabel")).Style(profileLabel)
				ui.TextInput(a.twoStepHintInput).
					MaxLength(64).
					Placeholder(i18n.T("twoStep.hintPlaceholder")).
					Style(profileField).
					Label(i18n.T("twoStep.hintLabel"))
			})
			ui.Show(func() bool { return a.twoStepErr.Get() != "" }, func() {
				ui.Text(func() string { return a.twoStepErr.Get() }).Style(profileError)
			})
			ui.Row().Style(s.Width(s.Fill), s.Justify(s.End), s.Gap(8), s.PaddingTop(4)).Children(func() {
				ui.Button(i18n.T("common.cancel")).OnClick(a.closeTwoStepDialog)
				ui.PrimaryButton(i18n.T("common.save")).OnClick(a.saveTwoStepPassword)
			})
		})
	})
}

func (a *App) saveTwoStepPassword() {
	a.twoStepErr.Set("")
	if !a.twoStepStateReady {
		a.twoStepErr.Set(i18n.T("twoStep.loading"))
		return
	}
	current := a.twoStepCurrent.Peek()
	next := a.twoStepNew.Peek()
	hint := a.twoStepHintInput.Peek()
	if a.twoStepEnabled.Peek() && current == "" {
		a.twoStepErr.Set(i18n.T("twoStep.currentRequired"))
		return
	}
	if next == "" {
		a.twoStepErr.Set(i18n.T("twoStep.newRequired"))
		return
	}
	a.twoStepLoading.Set(true)
	go func() {
		err := a.service.UpdateTwoStepPassword(current, next, hint)
		a.postUI(func() {
			a.twoStepLoading.Set(false)
			if err != nil {
				a.twoStepErr.Set(err.Error())
				return
			}
			a.twoStepStateReady = true
			a.twoStepEnabled.Set(true)
			a.twoStepHint.Set(hint)
			a.closeTwoStepDialog()
			a.toast(i18n.T("twoStep.saved"))
		})
	}()
}
