package appui

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/i18n"
	"github.com/alimy/graem/internal/model"
	"github.com/alimy/graem/internal/theme"
)

func parseBotCommandPrefix(text string) (string, bool) {
	text = strings.TrimLeft(text, " \t")
	if !strings.HasPrefix(text, "/") || strings.ContainsAny(text, " \t\n") {
		return "", false
	}
	return strings.ToLower(text[1:]), true
}

func filterBotCommands(commands []model.BotCommand, prefix string) []model.BotCommand {
	if len(commands) == 0 {
		return nil
	}
	out := make([]model.BotCommand, 0, len(commands))
	for _, cmd := range commands {
		if cmd.Command == "" {
			continue
		}
		if prefix == "" || strings.HasPrefix(strings.ToLower(cmd.Command), prefix) {
			out = append(out, cmd)
		}
	}
	return out
}

func (a *App) commandQueryChanged(text string) {
	prefix, ok := parseBotCommandPrefix(text)
	if !ok {
		a.closeCommands()
		return
	}
	peer := a.selectedPeer()
	if peer == nil || !peer.IsBot || len(filterBotCommands(peer.BotCommands, prefix)) == 0 {
		a.closeCommands()
		return
	}
	a.attachOpen.Set(false)
	a.emojiOpen.Set(false)
	a.closeInline()
	a.commandIndex.Set(0)
	a.commandOpen.Set(true)
}

func (a *App) closeCommands() {
	a.commandOpen.Set(false)
	a.commandIndex.Set(0)
}

func (a *App) currentBotCommands() []model.BotCommand {
	prefix, ok := parseBotCommandPrefix(a.draft.Peek())
	if !ok {
		return nil
	}
	peer := a.selectedPeer()
	if peer == nil || !peer.IsBot {
		return nil
	}
	return filterBotCommands(peer.BotCommands, prefix)
}

func (a *App) moveCommandSelection(delta int) bool {
	if !a.commandOpen.Peek() {
		return false
	}
	commands := a.currentBotCommands()
	if len(commands) == 0 {
		return false
	}
	index := a.commandIndex.Peek() + delta
	if index < 0 {
		index = len(commands) - 1
	}
	if index >= len(commands) {
		index = 0
	}
	a.commandIndex.Set(index)
	return true
}

func (a *App) applySelectedBotCommand() bool {
	if !a.commandOpen.Peek() {
		return false
	}
	commands := a.currentBotCommands()
	if len(commands) == 0 {
		return false
	}
	index := a.commandIndex.Peek()
	if index < 0 || index >= len(commands) {
		index = 0
	}
	a.applyBotCommand(commands[index])
	return true
}

func (a *App) commandPanel(panel ui.Element) {
	panel.Label(i18n.T("chat.botCommands"))
	panel.Style(
		s.Width(360), s.MaxWidth(s.Percent(92)), s.Padding(6), s.Gap(4), s.Radius(8),
		s.Background(theme.MenuBG), s.BorderWidth(1), s.BorderColor(theme.MenuBorder),
	)
	ui.Dynamic(func() {
		a.commandIndex.Get()
		commands := a.currentBotCommands()
		selected := a.commandIndex.Get()
		for i, cmd := range commands {
			a.botCommandRow(cmd, i == selected)
		}
	})
}

func (a *App) botCommandRow(cmd model.BotCommand, selected bool) {
	ui.Row().Style(
		s.Width(s.Fill), s.Padding(8, 10), s.Gap(8), s.Align(s.Center), s.Radius(6),
		s.Background(func() s.Color {
			if selected {
				return s.Palette.SurfaceHover
			}
			return s.Transparent
		}),
		s.Hover(s.Background(s.Palette.SurfaceHover)), s.Cursor(s.CursorPointer),
	).Children(func() {
		ui.Text("/"+cmd.Command).Style(
			s.FontSize(13), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Accent), s.SingleLine(true),
		)
		if cmd.Description != "" {
			ui.Text(cmd.Description).Style(
				s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.SingleLine(true), s.Grow(1), s.MinWidth(0),
			)
		}
	}).OnClick(func() { a.applyBotCommand(cmd) })
}

func (a *App) applyBotCommand(cmd model.BotCommand) {
	if cmd.Command == "" {
		return
	}
	value := "/" + cmd.Command + " "
	if a.composerArea != nil && a.composerArea.Valid() {
		text := a.draft.Peek()
		a.composerArea.ReplaceText(0, len([]rune(text)), value)
	}
	a.draft.Set(value)
	a.closeCommands()
	a.focusComposer()
}
