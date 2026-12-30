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
	a.commandOpen.Set(true)
}

func (a *App) closeCommands() {
	a.commandOpen.Set(false)
}

func (a *App) commandPanel(panel ui.Element) {
	panel.Label(i18n.T("chat.botCommands"))
	panel.Style(
		s.Width(360), s.MaxWidth(s.Percent(92)), s.Padding(6), s.Gap(4), s.Radius(8),
		s.Background(theme.MenuBG), s.BorderWidth(1), s.BorderColor(theme.MenuBorder),
	)
	ui.Dynamic(func() {
		prefix, ok := parseBotCommandPrefix(a.draft.Get())
		peer := a.selectedPeer()
		if !ok || peer == nil || !peer.IsBot {
			return
		}
		for _, cmd := range filterBotCommands(peer.BotCommands, prefix) {
			a.botCommandRow(cmd)
		}
	})
}

func (a *App) botCommandRow(cmd model.BotCommand) {
	ui.Row().Style(
		s.Width(s.Fill), s.Padding(8, 10), s.Gap(8), s.Align(s.Center), s.Radius(6),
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
