package appui

import (
	"fmt"
	"strings"

	"github.com/alimy/graem/internal/i18n"
	"github.com/alimy/graem/internal/model"
	"github.com/alimy/graem/internal/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var reactionEmojis = []string{"👍", "❤️", "🔥", "🎉", "😢", "😮", "👎"}

func (a *App) fillReactionMenu(menu *ui.Menu, m *model.Message) {
	if m == nil {
		return
	}
	chosen := ""
	for _, reaction := range m.Reactions {
		if reaction.Chosen {
			chosen = reaction.Emoji
			break
		}
	}
	for _, emoji := range a.reactionEmojiChoices() {
		emoji := emoji
		menu.Item(emoji).Checked(chosen == emoji).OnClick(func() { a.toggleReaction(m, emoji, 0) })
	}
}

func (a *App) toggleReaction(m *model.Message, emoji string, documentID int64) {
	if m == nil || m.ID <= 0 {
		return
	}
	peer := a.reg.Peer(m.Peer)
	if peer == nil {
		return
	}
	chosenEmoji, chosenDocument := "", int64(0)
	for _, reaction := range m.Reactions {
		if reaction.Chosen {
			chosenEmoji, chosenDocument = reaction.Emoji, reaction.DocumentID
			break
		}
	}
	targetEmoji, targetDocument := emoji, documentID
	if chosenEmoji == emoji && chosenDocument == documentID {
		targetEmoji, targetDocument = "", 0
	}
	a.applyLocalReaction(m, targetEmoji, targetDocument)
	if targetEmoji != "" {
		a.recordRecentReaction(targetEmoji)
	}
	a.service.SendReaction(peer, m.ID, targetEmoji, targetDocument)
}

func sameReaction(reaction model.MessageReaction, emoji string, documentID int64) bool {
	return reaction.Emoji == emoji && reaction.DocumentID == documentID
}

func (a *App) applyLocalReaction(m *model.Message, emoji string, documentID int64) {
	if m == nil {
		return
	}
	next := make([]model.MessageReaction, 0, len(m.Reactions)+1)
	found := false
	for _, reaction := range m.Reactions {
		if reaction.Chosen && !sameReaction(reaction, emoji, documentID) {
			reaction.Count--
			reaction.Chosen = false
		}
		if sameReaction(reaction, emoji, documentID) {
			reaction.Count++
			reaction.Chosen = true
			found = true
		}
		if reaction.Count > 0 {
			next = append(next, reaction)
		}
	}
	if (emoji != "" || documentID != 0) && !found {
		next = append(next, model.MessageReaction{Emoji: emoji, DocumentID: documentID, Count: 1, Chosen: true})
	}
	m.Reactions = next
	m.Touch()
	if h := a.reg.Histories[m.Peer]; h != nil {
		h.Rebuild()
	}
	if a.hooks.Store != nil && a.cacheableMessage(m) {
		a.hooks.Store.PersistMessages(m.Peer, []*model.Message{m})
	}
}

func (a *App) reactionChips(m *model.Message, out bool, selecting bool) {
	if m == nil || len(m.Reactions) == 0 {
		return
	}
	justify := s.Start
	if out {
		justify = s.End
	}
	ui.Row().Style(s.Width(s.Fill), s.Justify(justify), s.Gap(4), s.PaddingTop(3)).Children(func() {
		for _, reaction := range m.Reactions {
			reaction := reaction
			chip := ui.Row().Style(
				s.MinHeight(22), s.Padding(2, 7), s.Radius(11),
				s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(4),
				s.Cursor(func() s.CursorShape {
					if selecting {
						return s.CursorDefault
					}
					return s.CursorPointer
				}()),
				s.Background(func() s.Color {
					if reaction.Chosen {
						return theme.Accent.Alpha(0.16)
					}
					return s.Palette.Surface
				}),
				s.BorderWidth(1),
				s.BorderColor(func() s.Color {
					if reaction.Chosen {
						return theme.Accent
					}
					return s.Palette.Border
				}),
				s.Hover(s.Background(s.Palette.SurfaceHover)),
			).Label(func() string {
				label := reaction.Emoji
				if label == "" {
					label = i18n.T("chat.customReaction")
				}
				return i18n.Tf("chat.reactionCount", label, reaction.Count)
			}()).Children(func() {
				a.reactionEmojiView(reaction, 18)
				ui.Text(fmt.Sprint(reaction.Count)).Style(
					s.FontSize(11),
					s.TextColor(func() s.Color {
						if reaction.Chosen {
							return theme.Accent
						}
						return s.Palette.TextMuted
					}),
				)
			})
			if !selecting {
				chip.OnClick(func() { a.toggleReaction(m, reaction.Emoji, reaction.DocumentID) })
				chip.ContextMenu(func(menu *ui.Menu) {
					styleMenu(menu)
					a.menuItem(menu, i18n.T("chat.reactions"), iconEmoji).OnClick(func() { a.openReactionList(m) })
				})
			}
		}
	})
}

func (a *App) saveMessagesToSaved(peerKey model.PeerKey, ids []int) {
	self := a.self()
	from := a.reg.Peer(peerKey)
	if self == nil || from == nil || len(ids) == 0 {
		return
	}
	a.service.ForwardMessages(self, from, ids, model.ForwardOptions{})
	a.toast(i18n.T("chat.savedToSaved"))
}

func (a *App) loadAvailableReactions() {
	if a.service == nil || a.availableReactionsSet {
		return
	}
	a.availableReactionsSet = true
	go func() {
		list, err := a.service.LoadAvailableReactions()
		a.postUI(func() {
			if err != nil || len(list) == 0 {
				return
			}
			a.availableReactions = list
		})
	}()
}

func (a *App) reactionBaseChoices() []string {
	if len(a.availableReactions) > 0 {
		return a.availableReactions
	}
	return reactionEmojis
}

func (a *App) reactionEmojiChoices() []string {
	recent := a.recentReactions.Peek()
	base := a.reactionBaseChoices()
	if len(recent) == 0 {
		return base
	}
	out := make([]string, 0, len(recent)+len(base))
	seen := map[string]bool{}
	for _, emoji := range recent {
		if emoji != "" && !seen[emoji] {
			seen[emoji] = true
			out = append(out, emoji)
		}
	}
	for _, emoji := range base {
		if !seen[emoji] {
			seen[emoji] = true
			out = append(out, emoji)
		}
	}
	return out
}

func (a *App) recordRecentReaction(emoji string) {
	emoji = strings.TrimSpace(emoji)
	if emoji == "" {
		return
	}
	current := a.recentReactions.Peek()
	next := make([]string, 0, min(len(current)+1, 12))
	next = append(next, emoji)
	for _, existing := range current {
		if existing != emoji && len(next) < 12 {
			next = append(next, existing)
		}
	}
	a.recentReactions.Set(next)
	if a.cfg != nil {
		a.cfg.RecentReactions = append([]string(nil), next...)
		if a.hooks.SaveConfig != nil {
			_ = a.hooks.SaveConfig()
		}
	}
}
