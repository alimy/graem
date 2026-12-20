package appui

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/model"
)

func (a *App) reactionEmojiView(reaction model.MessageReaction, size float32) {
	if reaction.DocumentID == 0 {
		ui.Text(reaction.Emoji).Style(s.FontSize(size * 0.72))
		return
	}
	if sticker, ok := a.customEmoji[reaction.DocumentID]; ok {
		a.stickerCanvas(
			fmt.Sprintf("emoji:%d", reaction.DocumentID),
			size,
			model.Media{
				Kind:     model.MediaSticker,
				MimeType: sticker.MimeType,
				Location: sticker.Location,
				Thumb:    sticker.Thumb,
				Width:    sticker.Width,
				Height:   sticker.Height,
			},
			nil,
		)
		return
	}
	a.ensureCustomEmoji(reaction.DocumentID)
	ui.Text("✦").Style(s.FontSize(size*0.72), s.TextColor(s.Palette.TextMuted))
}

func (a *App) ensureCustomEmoji(documentID int64) {
	if documentID == 0 || a.customEmojiLoading[documentID] || a.customEmojiFailed[documentID] {
		return
	}
	if _, ok := a.customEmoji[documentID]; ok {
		return
	}
	if a.hooks.Store != nil {
		if docs, ok := a.hooks.Store.CachedCustomEmoji([]int64{documentID}); ok {
			for _, doc := range docs {
				if doc.DocumentID != 0 {
					a.customEmoji[doc.DocumentID] = doc
				}
			}
			if a.hooks.Store != nil {
				a.hooks.Store.PersistCustomEmoji(docs)
			}
			a.customEmojiRev.Update(func(v int) int { return v + 1 })
			return
		}
	}
	a.customEmojiLoading[documentID] = true
	go func() {
		docs, err := a.service.LoadCustomEmoji([]int64{documentID})
		post := func(fn func()) {
			if a.ctx != nil {
				a.ctx.Post(fn)
				return
			}
			fn()
		}
		post(func() {
			delete(a.customEmojiLoading, documentID)
			if err != nil || len(docs) == 0 {
				a.customEmojiFailed[documentID] = true
				a.customEmojiRev.Update(func(v int) int { return v + 1 })
				return
			}
			for _, doc := range docs {
				if doc.DocumentID != 0 {
					a.customEmoji[doc.DocumentID] = doc
				}
			}
			if a.hooks.Store != nil {
				a.hooks.Store.PersistCustomEmoji(docs)
			}
			a.customEmojiRev.Update(func(v int) int { return v + 1 })
		})
	}()
}
