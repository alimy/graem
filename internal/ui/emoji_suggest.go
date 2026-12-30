package appui

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/i18n"
	"github.com/alimy/graem/internal/theme"
)

type emojiSuggestion struct {
	Code  string
	Emoji string
}

var emojiShortcodeList = []emojiSuggestion{
	{"smile", "😄"},
	{"joy", "😂"},
	{"laugh", "😆"},
	{"wink", "😉"},
	{"blush", "😊"},
	{"heart", "❤️"},
	{"heartbreak", "💔"},
	{"kiss", "😘"},
	{"cool", "😎"},
	{"thinking", "🤔"},
	{"sad", "😞"},
	{"cry", "😢"},
	{"angry", "😠"},
	{"surprised", "😮"},
	{"confused", "😕"},
	{"sleep", "😴"},
	{"sweat", "😅"},
	{"rofl", "🤣"},
	{"cowboy", "🤠"},
	{"nerd", "🤓"},
	{"thumbsup", "👍"},
	{"thumbsdown", "👎"},
	{"ok", "👌"},
	{"clap", "👏"},
	{"pray", "🙏"},
	{"wave", "👋"},
	{"muscle", "💪"},
	{"eyes", "👀"},
	{"point", "👉"},
	{"peace", "✌️"},
	{"fire", "🔥"},
	{"party", "🎉"},
	{"sparkles", "✨"},
	{"star", "⭐"},
	{"boom", "💥"},
	{"check", "✅"},
	{"x", "❌"},
	{"warning", "⚠️"},
	{"question", "❓"},
	{"exclamation", "❗"},
	{"rocket", "🚀"},
	{"100", "💯"},
	{"gem", "💎"},
	{"crown", "👑"},
	{"trophy", "🏆"},
	{"medal", "🏅"},
	{"ball", "⚽"},
	{"coffee", "☕"},
	{"pizza", "🍕"},
	{"cake", "🎂"},
	{"beer", "🍺"},
	{"gift", "🎁"},
	{"money", "💰"},
	{"chart", "📊"},
	{"chartup", "📈"},
	{"lock", "🔒"},
	{"key", "🔑"},
	{"phone", "📱"},
	{"mail", "✉️"},
	{"camera", "📷"},
	{"music", "🎵"},
	{"note", "🎶"},
	{"book", "📚"},
	{"pencil", "✏️"},
	{"computer", "💻"},
	{"bug", "🐛"},
	{"sun", "☀️"},
	{"moon", "🌙"},
	{"cloud", "☁️"},
	{"rain", "🌧️"},
	{"snow", "❄️"},
	{"cat", "🐱"},
	{"dog", "🐶"},
	{"fox", "🦊"},
	{"bear", "🐻"},
	{"panda", "🐼"},
	{"rabbit", "🐰"},
	{"penguin", "🐧"},
	{"unicorn", "🦄"},
	{"lion", "🦁"},
	{"flower", "🌸"},
	{"tree", "🌳"},
	{"ghost", "👻"},
	{"robot", "🤖"},
	{"poop", "💩"},
	{"clock", "🕒"},
	{"calendar", "📅"},
	{"pin", "📌"},
	{"link", "🔗"},
	{"search", "🔍"},
	{"bell", "🔔"},
	{"mute", "🔇"},
	{"volume", "🔊"},
	{"battery", "🔋"},
	{"shield", "🛡️"},
	{"plus", "➕"},
	{"minus", "➖"},
	{"arrow", "➡️"},
	{"back", "⬅️"},
	{"info", "ℹ️"},
}

var emojiAutoReplace = map[string]string{
	":)":  "🙂",
	":D":  "😀",
	":P":  "😛",
	";)":  "😉",
	":(":  "🙁",
	"<3":  "❤️",
	":'(": "😢",
}

func emojiShortcodeSuggestions(text string) (tokenStart int, suggestions []emojiSuggestion, ok bool) {
	runes := []rune(text)
	if len(runes) == 0 || runes[len(runes)-1] == ' ' || runes[len(runes)-1] == '\n' {
		return 0, nil, false
	}
	start := len(runes) - 1
	for start >= 0 && runes[start] != ' ' && runes[start] != '\n' && runes[start] != '\t' {
		start--
	}
	start++
	token := string(runes[start:])
	if len(token) < 2 || !strings.HasPrefix(token, ":") {
		return 0, nil, false
	}
	query := strings.ToLower(token[1:])
	if query == "" {
		return 0, nil, false
	}
	var out []emojiSuggestion
	seen := map[string]bool{}
	for _, entry := range emojiShortcodeList {
		if strings.HasPrefix(entry.Code, query) && !seen[entry.Emoji] {
			seen[entry.Emoji] = true
			out = append(out, entry)
			if len(out) == 6 {
				break
			}
		}
	}
	if len(out) == 0 {
		return 0, nil, false
	}
	return start, out, true
}

func autoReplaceEmojiToken(text string) (string, bool) {
	runes := []rune(text)
	start := len(runes)
	for start > 0 && runes[start-1] != ' ' && runes[start-1] != '\n' && runes[start-1] != '\t' {
		start--
	}
	token := string(runes[start:])
	if emoji, ok := emojiAutoReplace[token]; ok {
		return string(runes[:start]) + emoji, true
	}
	if len(token) > 1 && strings.HasPrefix(token, ":") {
		code := strings.ToLower(token[1:])
		for _, entry := range emojiShortcodeList {
			if entry.Code == code {
				return string(runes[:start]) + entry.Emoji, true
			}
		}
	}
	return text, false
}

func (a *App) emojiSuggestChanged(text string) {
	if a.commandOpen.Peek() || a.inlineOpen.Peek() {
		a.closeEmojiSuggest()
		return
	}
	start, suggestions, ok := emojiShortcodeSuggestions(text)
	if !ok {
		a.closeEmojiSuggest()
		return
	}
	a.emojiSuggestStart = start
	a.emojiSuggestions.Set(suggestions)
	a.emojiSuggestOpen.Set(true)
}

func (a *App) closeEmojiSuggest() {
	a.emojiSuggestOpen.Set(false)
	a.emojiSuggestions.Set(nil)
	a.emojiSuggestStart = 0
}

func (a *App) emojiSuggestPanel(panel ui.Element) {
	panel.Label(i18n.T("chat.emojiSuggest"))
	panel.Style(
		s.Width(260), s.MaxWidth(s.Percent(92)), s.Padding(6), s.Gap(2), s.Radius(8),
		s.Background(theme.MenuBG), s.BorderWidth(1), s.BorderColor(theme.MenuBorder),
	)
	ui.Dynamic(func() {
		for _, suggestion := range a.emojiSuggestions.Get() {
			a.emojiSuggestionRow(suggestion)
		}
	})
}

func (a *App) emojiSuggestionRow(suggestion emojiSuggestion) {
	ui.Row().Style(
		s.Width(s.Fill), s.Padding(6, 8), s.Gap(8), s.Align(s.Center), s.Radius(6),
		s.Hover(s.Background(s.Palette.SurfaceHover)), s.Cursor(s.CursorPointer),
	).Children(func() {
		ui.Text(suggestion.Emoji).Style(s.FontSize(18))
		ui.Text(":"+suggestion.Code+":").Style(
			s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.Grow(1), s.MinWidth(0), s.SingleLine(true),
		)
	}).OnClick(func() { a.applyEmojiSuggestion(suggestion) })
}

func (a *App) applyEmojiSuggestion(suggestion emojiSuggestion) {
	text := a.draft.Peek()
	runes := []rune(text)
	start := a.emojiSuggestStart
	if start < 0 || start > len(runes) {
		start = 0
	}
	next := append([]rune{}, runes[:start]...)
	next = append(next, []rune(suggestion.Emoji)...)
	next = append(next, []rune(" ")...)
	value := string(next)
	if a.composerArea != nil && a.composerArea.Valid() {
		a.composerArea.ReplaceText(start, len(runes), suggestion.Emoji+" ")
	}
	a.draft.Set(value)
	a.closeEmojiSuggest()
	a.focusComposer()
}

func (a *App) applyFirstEmojiSuggestion() bool {
	suggestions := a.emojiSuggestions.Peek()
	if !a.emojiSuggestOpen.Peek() || len(suggestions) == 0 {
		return false
	}
	a.applyEmojiSuggestion(suggestions[0])
	return true
}

func (a *App) maybeAutoReplaceEmoji() bool {
	value, ok := autoReplaceEmojiToken(a.draft.Peek())
	if !ok {
		return false
	}
	if a.composerArea != nil && a.composerArea.Valid() {
		a.composerArea.ReplaceText(0, len([]rune(a.draft.Peek())), value)
	}
	a.draft.Set(value)
	a.closeEmojiSuggest()
	return true
}
