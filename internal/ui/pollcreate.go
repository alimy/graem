package appui

import (
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/i18n"
	"github.com/alimy/graem/internal/model"
)

const maxPollOptions = 10

var pollHintStyle = s.Of(
	s.FontSize(12), s.TextColor(s.Palette.TextMuted),
)

func (a *App) openCreatePoll() {
	peer := a.selectedPeer()
	if peer == nil || !a.ready.Get() {
		return
	}
	if !a.service.IsReady() {
		a.toast(i18n.T("auth.connecting"))
		return
	}
	a.pollPeer = peer.Key
	a.pollQuestion.Set("")
	a.pollAnonymous.Set(true)
	a.pollMultiple.Set(false)
	a.pollQuiz.Set(false)
	a.pollSolution.Set("")
	a.pollErr.Set("")
	a.pollCount.Set(2)
	for i := range a.pollOptions {
		a.pollOptions[i].Set("")
		a.pollCorrect[i].Set(false)
	}
	a.pollOpen.Set(true)
	if a.ctx != nil {
		a.ctx.After(50*time.Millisecond, func() {
			if a.pollEl.Valid() {
				a.pollEl.Focus()
			}
		})
	}
}

func (a *App) closeCreatePoll() {
	a.pollOpen.Set(false)
}

func (a *App) addPollOption() {
	if count := a.pollCount.Peek(); count < maxPollOptions {
		a.pollCount.Set(count + 1)
	}
}

func (a *App) removePollOption(index int) {
	count := a.pollCount.Peek()
	if index < 2 || index >= count {
		return
	}
	for i := index; i < count-1; i++ {
		a.pollOptions[i].Set(a.pollOptions[i+1].Peek())
		a.pollCorrect[i].Set(a.pollCorrect[i+1].Peek())
	}
	a.pollOptions[count-1].Set("")
	a.pollCorrect[count-1].Set(false)
	a.pollCount.Set(count - 1)
}

func (a *App) sendPoll() {
	peer := a.reg.Peer(a.pollPeer)
	if peer == nil {
		return
	}
	question := strings.TrimSpace(a.pollQuestion.Peek())
	options := make([]string, 0, maxPollOptions)
	correct := make([]int, 0, maxPollOptions)
	seen := make(map[string]bool, maxPollOptions)
	quiz := a.pollQuiz.Peek()
	for i := 0; i < a.pollCount.Peek(); i++ {
		text := strings.TrimSpace(a.pollOptions[i].Peek())
		if text == "" {
			continue
		}
		key := strings.ToLower(text)
		if seen[key] {
			a.pollErr.Set(i18n.T("poll.duplicate"))
			return
		}
		seen[key] = true
		if quiz && a.pollCorrect[i].Peek() {
			correct = append(correct, len(options))
		}
		options = append(options, text)
	}
	if question == "" || len(options) < 2 {
		a.pollErr.Set(i18n.T("poll.required"))
		return
	}
	if quiz && len(correct) == 0 {
		a.pollErr.Set(i18n.T("poll.correctRequired"))
		return
	}
	reply := 0
	if m := a.replyTo.Peek(); m != nil {
		reply = m.ID
	}
	a.service.CreatePoll(peer, model.PollDraft{
		Question:       question,
		Options:        options,
		Anonymous:      a.pollAnonymous.Peek(),
		Multiple:       a.pollMultiple.Peek(),
		Quiz:           quiz,
		CorrectAnswers: correct,
		Solution:       strings.TrimSpace(a.pollSolution.Peek()),
	}, reply, a.topicIDFor(peer))
	a.pollOpen.Set(false)
	a.replyTo.Set(nil)
	a.editing.Set(nil)
}

func (a *App) createPollDialog() {
	ui.Dialog(a.pollOpen, func(panel ui.Element) {
		panel.Label(i18n.T("poll.title"))
		panel.Style(
			s.Width(s.Percent(92)), s.MaxWidth(560),
			s.Height(s.Percent(82)), s.MaxHeight(760),
			s.Padding(20), s.Gap(10),
		)
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Text(i18n.T("poll.title")).Style(
				s.FontSize(19), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text), s.Grow(1),
			)
			a.iconButton(iconClose, 32, a.closeCreatePoll)
		})
		ui.ScrollView().Style(s.Grow(1), s.MinHeight(0)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(10)).Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.Gap(3)).Children(func() {
					ui.Text(i18n.T("poll.question")).Style(profileLabel)
					ui.TextInput(a.pollQuestion).
						Placeholder(i18n.T("poll.question")).
						MaxLength(255).
						Style(profileField).
						Label(i18n.T("poll.question")).
						Ref(&a.pollEl)
				})
				ui.Text(i18n.T("poll.options")).Style(profileLabel)
				ui.Dynamic(func() {
					for i := 0; i < a.pollCount.Get(); i++ {
						a.pollOptionRow(i)
					}
				})
				ui.Show(func() bool { return a.pollCount.Get() < maxPollOptions }, func() {
					ui.Button(i18n.T("poll.addOption")).OnClick(a.addPollOption)
				})
				ui.Row().Style(settingsRowStyle).Children(func() {
					ui.Text(i18n.T("poll.anonymous")).Style(settingsLabel)
					ui.Switch(a.pollAnonymous, "")
				})
				ui.Row().Style(settingsRowStyle).Children(func() {
					ui.Text(i18n.T("poll.multiple")).Style(settingsLabel)
					ui.Switch(a.pollMultiple, "")
				})
				ui.Row().Style(settingsRowStyle).Children(func() {
					ui.Text(i18n.T("poll.quiz")).Style(settingsLabel)
					ui.Switch(a.pollQuiz, "")
				})
				ui.Show(func() bool { return a.pollQuiz.Get() }, func() {
					ui.Column().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
						ui.Text(i18n.T("poll.correctHint")).Style(pollHintStyle)
						ui.Text(i18n.T("poll.solution")).Style(profileLabel)
						ui.TextInput(a.pollSolution).
							Placeholder(i18n.T("poll.solution")).
							MaxLength(200).
							Style(profileField).
							Label(i18n.T("poll.solution"))
					})
				})
				ui.Show(func() bool { return a.pollErr.Get() != "" }, func() {
					ui.Text(func() string { return a.pollErr.Get() }).Style(profileError)
				})
			})
		})
		ui.Row().Style(s.Width(s.Fill), s.Justify(s.End), s.Gap(8), s.PaddingTop(4)).Children(func() {
			ui.Button(i18n.T("common.cancel")).OnClick(a.closeCreatePoll)
			ui.PrimaryButton(i18n.T("poll.create")).OnClick(a.sendPoll)
		})
	})
}

func (a *App) pollOptionRow(index int) {
	ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
		ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
			ui.TextInput(a.pollOptions[index]).
				Placeholder(i18n.Tf("poll.option", index+1)).
				MaxLength(100).
				Style(profileField).
				Label(i18n.Tf("poll.option", index+1))
		})
		ui.Show(func() bool { return a.pollQuiz.Get() }, func() {
			ui.Checkbox(a.pollCorrect[index], "").Label(i18n.T("poll.correct"))
		})
		if index >= 2 {
			a.iconButton(iconClose, 26, func() { a.removePollOption(index) })
		}
	})
}
