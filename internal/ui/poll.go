package appui

import (
	"fmt"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/i18n"
	"github.com/alimy/graem/internal/model"
)

func (a *App) pollView(m *model.Message) {
	if m == nil || m.Media.Poll == nil {
		return
	}
	poll := m.Media.Poll
	key := gifKey(m)
	ui.Column().Style(s.Width(s.Fill), s.MaxWidth(340), s.Gap(6)).Children(func() {
		ui.Text(poll.Question).Style(s.FontSize(15), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text))
		meta := i18n.T("chat.poll.anonymous")
		if poll.Public {
			meta = i18n.T("chat.poll.public")
		}
		if poll.Quiz {
			meta += " · " + i18n.T("chat.poll.quiz")
		}
		if poll.Multiple {
			meta += " · " + i18n.T("chat.poll.multiple")
		}
		if poll.Total > 0 {
			meta += " · " + i18n.Tf("chat.poll.votes", poll.Total)
		}
		ui.Text(meta).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
		selected := a.pollSelected[key]
		for _, answer := range poll.Answers {
			answer := answer
			option := string(answer.Option)
			chosen := answer.Chosen || selected[option]
			percent := 0
			if poll.Total > 0 {
				percent = answer.Voters * 100 / poll.Total
			}
			row := ui.Row().Style(
				s.Width(s.Fill), s.MinHeight(38), s.Padding(6, 10), s.Gap(8),
				s.Direction(s.Horizontal), s.Align(s.Center), s.Radius(8),
				s.Cursor(s.CursorPointer),
				s.Background(func() s.Color {
					if chosen {
						return s.Palette.Accent.Alpha(0.18)
					}
					return s.Palette.Surface
				}),
				s.Hover(s.Background(s.Palette.SurfaceHover)),
			)
			row.Children(func() {
				ui.Text(answer.Text).Style(s.FontSize(13), s.TextColor(s.Palette.Text), s.Grow(1), s.MaxLines(3))
				if poll.Quiz && answer.Correct && answer.Chosen {
					ui.Icon(iconCheck).Style(s.Width(15), s.Height(15), s.TextColor(s.Palette.Success))
				} else if chosen {
					ui.Icon(iconCheck).Style(s.Width(15), s.Height(15), s.TextColor(s.Palette.Accent))
				}
				if poll.Total > 0 {
					ui.Text(fmt.Sprintf("%d%%", percent)).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
				}
			})
			row.OnClick(func() { a.votePollOption(m, answer.Option) })
		}
		if poll.Multiple && !poll.Closed {
			ui.Row().Style(s.Width(s.Fill), s.Justify(s.End)).Children(func() {
				ui.PrimaryButton(i18n.T("chat.poll.vote")).
					Disabled(func() bool { return len(a.pollSelected[key]) == 0 }).
					OnClick(func() { a.submitPollVote(m) })
			})
		}
		if poll.Solution != "" {
			ui.Text(poll.Solution).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
		}
		if poll.Closed {
			ui.Text(i18n.T("chat.poll.closed")).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
		}
	})
}

func (a *App) votePollOption(m *model.Message, option []byte) {
	if m == nil || m.Media.Poll == nil || m.Media.Poll.Closed || len(option) == 0 {
		return
	}
	key := gifKey(m)
	optionKey := string(option)
	if m.Media.Poll.Multiple {
		selected := a.pollSelected[key]
		if selected == nil {
			selected = map[string]bool{}
			a.pollSelected[key] = selected
		}
		selected[optionKey] = !selected[optionKey]
		m.Touch()
		return
	}
	peer := a.reg.Peer(m.Peer)
	if peer == nil {
		return
	}
	a.service.VotePoll(peer, m.ID, [][]byte{option})
	for i := range m.Media.Poll.Answers {
		m.Media.Poll.Answers[i].Chosen = string(m.Media.Poll.Answers[i].Option) == optionKey
	}
	delete(a.pollSelected, key)
	m.Touch()
}

func (a *App) submitPollVote(m *model.Message) {
	if m == nil || m.Media.Poll == nil || m.Media.Poll.Closed {
		return
	}
	key := gifKey(m)
	selected := a.pollSelected[key]
	if len(selected) == 0 {
		return
	}
	peer := a.reg.Peer(m.Peer)
	if peer == nil {
		return
	}
	options := make([][]byte, 0, len(selected))
	for _, answer := range m.Media.Poll.Answers {
		if selected[string(answer.Option)] {
			options = append(options, append([]byte(nil), answer.Option...))
		}
	}
	if len(options) == 0 {
		return
	}
	a.service.VotePoll(peer, m.ID, options)
	for i := range m.Media.Poll.Answers {
		m.Media.Poll.Answers[i].Chosen = selected[string(m.Media.Poll.Answers[i].Option)]
	}
	delete(a.pollSelected, key)
	m.Touch()
}

func (a *App) OnPollUpdate(peer model.PeerKey, msgID int, poll *model.Poll) {
	if poll == nil {
		return
	}
	for _, h := range a.reg.Histories {
		if h == nil || h.Peer == nil || h.Peer.Key != peer {
			continue
		}
		message := h.MessageByID(msgID)
		if message == nil || message.Media.Poll == nil {
			continue
		}
		if strings.TrimSpace(poll.Question) != "" {
			message.Media.Poll = poll
		} else {
			message.Media.Poll.Total = poll.Total
			message.Media.Poll.Solution = poll.Solution
			results := make(map[string]model.PollAnswer, len(poll.Answers))
			for _, answer := range poll.Answers {
				results[string(answer.Option)] = answer
			}
			for i := range message.Media.Poll.Answers {
				if answer, ok := results[string(message.Media.Poll.Answers[i].Option)]; ok {
					message.Media.Poll.Answers[i].Voters = answer.Voters
					message.Media.Poll.Answers[i].Chosen = answer.Chosen
					message.Media.Poll.Answers[i].Correct = answer.Correct
				}
			}
		}
		delete(a.pollSelected, gifKey(message))
		message.Touch()
		h.Rebuild()
		return
	}
}
