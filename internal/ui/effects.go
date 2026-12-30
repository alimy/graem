package appui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/i18n"
	"github.com/alimy/graem/internal/model"
)

func (a *App) openEffects() {
	a.effectsOpen.Set(true)
	if len(a.effects.Peek()) > 0 || a.effectsLoading.Peek() {
		return
	}
	a.loadEffects()
}

func (a *App) closeEffects() {
	a.effectsOpen.Set(false)
}

func (a *App) loadEffects() {
	if a.service == nil {
		return
	}
	a.effectsLoading.Set(true)
	a.effectsErr.Set("")
	go func() {
		effects, err := a.service.LoadAvailableEffects()
		a.postUI(func() {
			a.effectsLoading.Set(false)
			if err != nil {
				a.effectsErr.Set(err.Error())
				return
			}
			a.effects.Set(effects)
		})
	}()
}

func (a *App) chooseEffect(effect model.MessageEffect) {
	if effect.ID == 0 {
		a.effectID.Set(0)
		a.effectEmoji.Set("")
	} else {
		a.effectID.Set(effect.ID)
		a.effectEmoji.Set(effect.Emoji)
	}
	a.closeEffects()
}

func (a *App) effectsDialog() {
	ui.Dialog(a.effectsOpen, func(panel ui.Element) {
		panel.Label(i18n.T("chat.effect"))
		panel.Style(
			s.Width(s.Percent(90)), s.MaxWidth(520), s.Height(s.Percent(78)), s.MaxHeight(620),
			s.Padding(16), s.Gap(10),
		)
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Text(i18n.T("chat.effect")).Style(
				s.FontSize(19), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text), s.Grow(1),
			)
			a.iconButton(iconClose, 32, a.closeEffects)
		})
		ui.Dynamic(func() {
			a.effectsLoading.Get()
			a.effectsErr.Get()
			a.effects.Get()
			switch {
			case a.effectsLoading.Get():
				ui.Row().Style(s.Width(s.Fill), s.Height(140), s.Align(s.Center), s.Justify(s.Center), s.Gap(8)).Children(func() {
					ui.Spinner()
					ui.Text(i18n.T("chat.effectsLoading")).Style(searchHintText)
				})
			case a.effectsErr.Get() != "":
				ui.Column().Style(s.Width(s.Fill), s.Height(140), s.Align(s.Center), s.Justify(s.Center), s.Gap(8)).Children(func() {
					ui.Text(i18n.T("chat.effectsFailed")).Style(s.FontSize(12), s.TextColor(s.Palette.Danger))
					ui.Text(a.effectsErr.Get()).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.MaxLines(2))
					ui.Button(i18n.T("adminLog.refresh")).Style(s.Height(28)).OnClick(a.loadEffects)
				})
			default:
				ui.ScrollView().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(func() {
					ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
						ui.Row().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
							a.effectButton(model.MessageEffect{})
							if current := a.effectID.Get(); current != 0 {
								for _, effect := range a.effects.Get() {
									if effect.ID == current {
										a.effectButton(effect)
										break
									}
								}
							}
						})
						rows := a.effects.Get()
						for i := 0; i < len(rows); i += 6 {
							ui.Row().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
								end := i + 6
								if end > len(rows) {
									end = len(rows)
								}
								for _, effect := range rows[i:end] {
									a.effectButton(effect)
								}
							})
						}
					})
				})
			}
		})
	})
}

func (a *App) effectButton(effect model.MessageEffect) {
	label := effect.Emoji
	if effect.ID == 0 {
		label = i18n.T("chat.effectsNone")
	}
	button := ui.Button(label).Style(
		s.Height(48), s.MinWidth(64), s.PaddingX(12), s.Radius(10),
		s.Background(func() s.Color {
			if a.effectID.Get() == effect.ID {
				return s.Palette.Accent.Alpha(0.18)
			}
			return s.Palette.Surface
		}),
		s.FontSize(22),
	).Label(label)
	if effect.Premium {
		button.Label(label + " (Premium)")
	}
	button.OnClick(func() { a.chooseEffect(effect) })
}
