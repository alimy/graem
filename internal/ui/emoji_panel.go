package appui

import (
	"strings"

	"github.com/alimy/graem/internal/i18n"
	"github.com/alimy/graem/internal/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type emojiCategory struct {
	key    string
	label  string
	symbol string
	emojis []string
}

var emojiCategories = []emojiCategory{
	{
		key: "smileys", label: "emoji.smileys", symbol: "😀",
		emojis: []string{
			"😀", "😁", "😂", "🤣", "😊", "😍", "😘", "😎",
			"🤔", "😅", "😭", "😡", "😉", "😋", "🤗", "🤩",
			"🥳", "😴", "🤯", "😱", "😇", "🙂", "🙃", "😐",
			"😴", "🤤", "😷", "🤒", "🥶", "🥵", "😳", "🥺",
		},
	},
	{
		key: "people", label: "emoji.people", symbol: "👍",
		emojis: []string{
			"👍", "👎", "👏", "🙏", "👌", "🤝", "💪", "🙌",
			"👋", "🤞", "✌️", "🤟", "👊", "🫶", "🤙", "☝️",
			"👆", "👇", "👈", "👉", "✋", "🤚", "🖐️", "🖖",
			"🤲", "👐", "🫰", "🤌", "🫵", "🙋", "🙆", "🙅",
		},
	},
	{
		key: "nature", label: "emoji.nature", symbol: "🐶",
		emojis: []string{
			"🐶", "🐱", "🐭", "🐹", "🐰", "🦊", "🐻", "🐼",
			"🐨", "🐯", "🦁", "🐮", "🐷", "🐸", "🐵", "🦄",
			"🐔", "🐧", "🐦", "🦋", "🐝", "🐢", "🐬", "🐳",
			"🌳", "🌲", "🌴", "🌵", "🌷", "🌹", "🌻", "🌺",
		},
	},
	{
		key: "food", label: "emoji.food", symbol: "☕",
		emojis: []string{
			"☕", "🍕", "🍔", "🍟", "🌮", "🍣", "🍎", "🍌",
			"🍓", "🍇", "🍉", "🍰", "🎂", "🍺", "🍷", "🥤",
			"🍩", "🍪", "🍫", "🍿", "🥗", "🍜", "🍚", "🍤",
			"🧁", "🍦", "🍭", "🍬", "🍯", "🥐", "🥖", "🧀",
		},
	},
	{
		key: "activity", label: "emoji.activity", symbol: "⚽",
		emojis: []string{
			"⚽", "🏀", "🏈", "🎾", "🏐", "🎮", "🎯", "🎧",
			"🎸", "🎹", "🎤", "🏆", "🥇", "🎉", "🎨", "🎬",
			"🎳", "🏓", "🏸", "🥊", "🛹", "🎲", "🎰", "🧩",
		},
	},
	{
		key: "travel", label: "emoji.travel", symbol: "🚀",
		emojis: []string{
			"🚀", "✈️", "🚗", "🚕", "🚌", "🚲", "🚂", "🛫",
			"🏖️", "🌍", "🗺️", "🏔️", "🌋", "🏕️", "🏠", "🏢",
			"🗼", "🏰", "⛵", "🚁", "🚢", "🚉", "🛤️", "🌅",
		},
	},
	{
		key: "objects", label: "emoji.objects", symbol: "💡",
		emojis: []string{
			"💬", "📎", "📷", "🎵", "💡", "📱", "💻", "⌚",
			"🎁", "🔑", "📚", "✏️", "📝", "📌", "📁", "🔒",
			"🔔", "🔋", "💎", "🛒", "🧸", "🪄", "🏷️", "📊",
		},
	},
	{
		key: "symbols", label: "emoji.symbols", symbol: "❤️",
		emojis: []string{
			"❤️", "🔥", "✨", "💯", "✅", "❌", "⚠️", "❗",
			"❓", "⭐", "🌙", "☀️", "💤", "💥", "💫", "♻️",
			"🆗", "🆕", "🔴", "🟠", "🟡", "🟢", "🔵", "🟣",
		},
	},
}

const (
	emojiPanelWidth  = 300
	emojiPanelHeight = 386
)

func (a *App) emojiPanel(panel ui.Element) {
	panel.Style(
		s.Width(emojiPanelWidth), s.MinWidth(emojiPanelWidth), s.MaxWidth(emojiPanelWidth),
		s.Height(emojiPanelHeight), s.MinHeight(emojiPanelHeight), s.MaxHeight(emojiPanelHeight),
		s.Padding(8), s.Gap(6), s.Radius(12),
		s.Background(theme.MenuBG), s.BorderWidth(1), s.BorderColor(theme.MenuBorder),
	)
	ui.Row().Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
		a.emojiTabButton("emoji", i18n.T("emoji.tab"))
		a.emojiTabButton("stickers", i18n.T("stickers.tab"))
		a.emojiTabButton("gifs", i18n.T("gifs.tab"))
	})
	ui.DynamicOn(func() string { return a.emojiTab.Get() }, func(tab string) {
		if tab == "stickers" {
			a.stickerPanel()
			return
		}
		if tab == "gifs" {
			a.gifPanel()
			return
		}
		ui.Row().Style(s.Width(s.Fill), s.Gap(2)).Children(func() {
			for i, category := range a.currentEmojiCategories() {
				index := i
				symbol := category.symbol
				ui.Box().Style(
					s.Grow(1), s.Height(30), s.Radius(6),
					s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer),
					s.Background(func() s.Color {
						if a.emojiCategory.Get() == index {
							return s.Palette.SurfacePressed
						}
						return s.Transparent
					}),
					s.Hover(s.Background(s.Palette.SurfaceHover)),
				).Label(i18n.T(category.label)).Children(func() {
					ui.Text(symbol).Style(s.FontSize(16))
				}).OnClick(func() { a.emojiCategory.Set(index) })
			}
		})
		ui.Dynamic(func() {
			categories := a.currentEmojiCategories()
			a.recentEmojis.Get()
			index := a.emojiCategory.Get()
			if index < 0 || index >= len(categories) {
				index = 0
			}
			category := categories[index]
			for i := 0; i < len(category.emojis); i += 8 {
				ui.Row().Style(s.Width(s.Fill)).Children(func() {
					for _, emoji := range category.emojis[i:min(i+8, len(category.emojis))] {
						e := emoji
						ui.Box().Style(
							s.Width(33), s.Height(33), s.Radius(6),
							s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer),
							s.Hover(s.Background(s.Palette.SurfaceHover)),
						).Children(func() {
							ui.Text(e).Style(s.FontSize(20))
						}).OnClick(func() {
							a.insertEmoji(e)
						})
					}
				})
			}
		})
	})
}

func (a *App) emojiTabButton(tab, label string) {
	ui.Box().Style(
		s.Grow(1), s.Height(30), s.Radius(6),
		s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer),
		s.Background(func() s.Color {
			if a.emojiTab.Get() == tab {
				return s.Palette.SurfacePressed
			}
			return s.Transparent
		}),
		s.Hover(s.Background(s.Palette.SurfaceHover)),
	).Children(func() {
		ui.Text(label).Style(s.FontSize(12), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text))
	}).OnClick(func() {
		a.emojiTab.Set(tab)
		if tab == "stickers" {
			a.openStickerTab()
		}
		if tab == "gifs" {
			a.openGifTab()
		}
	})
}

func (a *App) currentEmojiCategories() []emojiCategory {
	recent := a.recentEmojis.Peek()
	if len(recent) == 0 {
		return emojiCategories
	}
	out := make([]emojiCategory, 0, len(emojiCategories)+1)
	out = append(out, emojiCategory{
		key: "recent", label: "emoji.recent", symbol: "🕘", emojis: append([]string(nil), recent...),
	})
	out = append(out, emojiCategories...)
	return out
}

func (a *App) recordRecentEmoji(emoji string) {
	emoji = strings.TrimSpace(emoji)
	if emoji == "" {
		return
	}
	current := a.recentEmojis.Peek()
	next := make([]string, 0, min(len(current)+1, 24))
	next = append(next, emoji)
	for _, existing := range current {
		if existing != emoji && len(next) < 24 {
			next = append(next, existing)
		}
	}
	a.recentEmojis.Set(next)
	if a.cfg != nil {
		a.cfg.RecentEmojis = append([]string(nil), next...)
		if a.hooks.SaveConfig != nil {
			_ = a.hooks.SaveConfig()
		}
	}
}

func (a *App) insertEmoji(emoji string) {
	a.recordRecentEmoji(emoji)
	a.emojiOpen.Set(false)
	if a.composerArea != nil && a.composerArea.Valid() {
		start, end := a.composerArea.TextSelection()
		a.composerArea.ReplaceText(start, end, emoji)
	}
	a.focusComposer()
}
