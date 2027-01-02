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
		if poll.Public && poll.Total > 0 {
			ui.Row().Style(s.Width(s.Fill), s.Justify(s.End)).Children(func() {
				ui.Button(i18n.T("chat.poll.viewVoters")).Style(s.Height(26), s.FontSize(11)).
					OnClick(func() { a.openPollVoters(m) })
			})
		}
		if poll.Creator && !poll.Closed {
			ui.Row().Style(s.Width(s.Fill), s.Justify(s.End)).Children(func() {
				ui.Button(i18n.T("chat.poll.stop")).Style(s.Height(28), s.FontSize(12)).
					OnClick(func() { a.closePollMessage(m) })
			})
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

func (a *App) closePollMessage(m *model.Message) {
	if m == nil || m.Media.Poll == nil || m.Media.Poll.Closed || !m.Media.Poll.Creator || m.ID <= 0 {
		return
	}
	peer := a.reg.Peer(m.Peer)
	if peer == nil || a.service == nil {
		return
	}
	poll := m.Media.Poll
	a.service.ClosePoll(peer, m.ID, poll)
	poll.Closed = true
	delete(a.pollSelected, gifKey(m))
	m.Touch()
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

func (a *App) openPollVoters(m *model.Message) {
	if m == nil || m.Media.Poll == nil || !m.Media.Poll.Public || a.service == nil {
		return
	}
	peer := a.reg.Peer(m.Peer)
	if peer == nil {
		return
	}
	a.pollVotersPeer = peer.Key
	a.pollVotersMsgID = m.ID
	a.pollVotersList.Set(nil)
	a.pollVotersErr.Set("")
	a.pollVotersOpen.Set(true)
	a.loadPollVoters()
}

func (a *App) closePollVoters() {
	a.pollVotersOpen.Set(false)
	a.pollVotersLoading.Set(false)
}

func (a *App) loadPollVoters() {
	peer := a.reg.Peer(a.pollVotersPeer)
	if peer == nil || a.pollVotersMsgID <= 0 || a.service == nil {
		return
	}
	a.pollVotersLoading.Set(true)
	a.pollVotersErr.Set("")
	msgID := a.pollVotersMsgID
	go func() {
		voters, err := a.service.LoadPollVotes(peer, msgID, nil)
		a.postUI(func() {
			if a.pollVotersPeer != peer.Key || a.pollVotersMsgID != msgID {
				return
			}
			a.pollVotersLoading.Set(false)
			if err != nil {
				a.pollVotersErr.Set(err.Error())
				return
			}
			a.pollVotersList.Set(voters)
		})
	}()
}

func (a *App) pollOptionLabel(peerKey model.PeerKey, msgID int, option []byte) string {
	if h := a.reg.Histories[peerKey]; h != nil {
		if m := h.MessageByID(msgID); m != nil && m.Media.Poll != nil {
			for _, answer := range m.Media.Poll.Answers {
				if string(answer.Option) == string(option) {
					if answer.Text != "" {
						return answer.Text
					}
					break
				}
			}
		}
	}
	return string(option)
}

func (a *App) pollVotersDialog() {
	ui.Dialog(a.pollVotersOpen, func(panel ui.Element) {
		panel.Label(i18n.T("chat.poll.voters"))
		panel.Style(
			s.Width(s.Percent(92)), s.MaxWidth(460), s.Height(s.Percent(70)), s.MaxHeight(600),
			s.Padding(18), s.Gap(10),
		)
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Text(i18n.T("chat.poll.voters")).Style(
				s.FontSize(19), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text), s.Grow(1),
			)
			a.iconButton(iconClose, 32, a.closePollVoters)
		})
		ui.Dynamic(func() {
			a.pollVotersLoading.Get()
			a.pollVotersErr.Get()
			a.pollVotersList.Get()
			switch {
			case a.pollVotersLoading.Get():
				ui.Row().Style(s.Width(s.Fill), s.Height(140), s.Align(s.Center), s.Justify(s.Center), s.Gap(8)).Children(func() {
					ui.Spinner()
					ui.Text(i18n.T("chats.loading")).Style(searchHintText)
				})
			case a.pollVotersErr.Get() != "":
				ui.Column().Style(s.Width(s.Fill), s.Height(140), s.Align(s.Center), s.Justify(s.Center), s.Gap(8)).Children(func() {
					ui.Text(i18n.T("chat.poll.votersFailed")).Style(s.FontSize(12), s.TextColor(s.Palette.Danger))
					ui.Text(a.pollVotersErr.Get()).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.MaxLines(2))
					ui.Button(i18n.T("stats.refresh")).Style(s.Height(28)).OnClick(a.loadPollVoters)
				})
			default:
				voters := a.pollVotersList.Get()
				if len(voters) == 0 {
					ui.Text(i18n.T("chat.poll.votersEmpty")).Style(searchHintText)
					return
				}
				ui.ScrollView().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(func() {
					ui.Column().Style(s.Width(s.Fill), s.Gap(2)).Children(func() {
						for _, voter := range voters {
							voter := voter
							peer := voter.Peer
							if peer == nil {
								continue
							}
							ui.Row().Style(
								s.Width(s.Fill), s.Padding(6, 10), s.Gap(10), s.Align(s.Center), s.Radius(8),
								s.Background(s.Palette.Surface),
							).Children(func() {
								a.avatarView(peer, 34)
								ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(1)).Children(func() {
									ui.Text(func() string { peer.Sig.Get(); return peer.DisplayName() }).Style(
										s.FontSize(13), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text), s.SingleLine(true),
									)
									ui.Text(a.pollOptionLabel(a.pollVotersPeer, a.pollVotersMsgID, voter.Option)).Style(
										s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.SingleLine(true),
									)
								})
								if !voter.Date.IsZero() {
									ui.Text(i18n.ClockLabel(voter.Date)).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
								}
							})
						}
					})
				})
			}
		})
	})
}
