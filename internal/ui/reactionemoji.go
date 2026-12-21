package appui

import (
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
		a.staticStickerViewSize(model.Media{
			Kind:     model.MediaSticker,
			MimeType: sticker.MimeType,
			Location: sticker.Location,
			Thumb:    sticker.Thumb,
			Width:    sticker.Width,
			Height:   sticker.Height,
		}, size)
		return
	}
	a.ensureCustomEmoji(reaction.DocumentID)
	ui.Text("✦").Style(s.FontSize(size*0.72), s.TextColor(s.Palette.TextMuted))
}

func (a *App) bumpCustomEmoji() {
	update := func() {
		a.customEmojiRev.Update(func(v int) int { return v + 1 })
	}
	if a.ctx != nil {
		a.ctx.Post(update)
		return
	}
	update()
}

func (a *App) ensureCustomEmoji(documentID int64) {
	if documentID == 0 || a.customEmojiLoading[documentID] || a.customEmojiFailed[documentID] {
		return
	}
	if _, ok := a.customEmoji[documentID]; ok {
		return
	}
	a.customEmojiLoading[documentID] = true
	store := a.hooks.Store
	if store == nil {
		a.fetchCustomEmoji(documentID)
		return
	}
	go func() {
		docs, ok := store.CachedCustomEmoji([]int64{documentID})
		a.postUI(func() {
			if !a.customEmojiLoading[documentID] {
				return
			}
			if ok && len(docs) > 0 {
				delete(a.customEmojiLoading, documentID)
				for _, doc := range docs {
					if doc.DocumentID != 0 {
						a.customEmoji[doc.DocumentID] = doc
					}
				}
				a.bumpCustomEmoji()
				return
			}
			a.fetchCustomEmoji(documentID)
		})
	}()
}

func (a *App) fetchCustomEmoji(documentID int64) {
	if !a.customEmojiLoading[documentID] {
		a.customEmojiLoading[documentID] = true
	}
	go func() {
		docs, err := a.service.LoadCustomEmoji([]int64{documentID})
		a.postUI(func() {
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
