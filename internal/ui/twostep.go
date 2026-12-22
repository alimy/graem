package appui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/i18n"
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
