package appui

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/model"
)

func (a *App) customEmojiSignal(documentID int64) *ui.Signal[int] {
	if a.customEmojiSig == nil {
		a.customEmojiSig = map[int64]*ui.Signal[int]{}
	}
	if sig, ok := a.customEmojiSig[documentID]; ok {
		return sig
	}
	sig := ui.NewSignal(0)
	a.customEmojiSig[documentID] = sig
	return sig
}

func (a *App) bumpCustomEmojiID(documentID int64) {
	if documentID == 0 {
		return
	}
	a.customEmojiSignal(documentID).Update(func(v int) int { return v + 1 })
}

func (a *App) reactionEmojiView(reaction model.MessageReaction, size float32) {
	if reaction.DocumentID == 0 {
		ui.Text(reaction.Emoji).Style(s.FontSize(size * 0.72))
		return
	}
	documentID := reaction.DocumentID
	sig := a.customEmojiSignal(documentID)
	ui.Dynamic(func() {
		sig.Get()
		if sticker, ok := a.customEmoji[documentID]; ok {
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
		a.ensureCustomEmoji(documentID)
		ui.Text("✦").Style(s.FontSize(size*0.72), s.TextColor(s.Palette.TextMuted))
	})
}

func (a *App) ensureCustomEmoji(documentID int64) {
	if documentID == 0 || a.customEmojiLoading[documentID] || a.customEmojiFailed[documentID] {
		return
	}
	if _, ok := a.customEmoji[documentID]; ok {
		return
	}
	if a.customEmojiQueued == nil {
		a.customEmojiQueued = map[int64]bool{}
	}
	if a.customEmojiQueued[documentID] {
		return
	}
	a.customEmojiLoading[documentID] = true
	a.customEmojiQueued[documentID] = true
	a.customEmojiBatch = append(a.customEmojiBatch, documentID)
	if a.customEmojiBatchScheduled {
		return
	}
	a.customEmojiBatchScheduled = true
	if a.ctx != nil {
		a.ctx.After(25*time.Millisecond, a.flushCustomEmojiBatch)
		return
	}
	a.flushCustomEmojiBatch()
}

func (a *App) flushCustomEmojiBatch() {
	a.customEmojiBatchScheduled = false
	if len(a.customEmojiBatch) == 0 {
		return
	}
	ids := append([]int64(nil), a.customEmojiBatch...)
	a.customEmojiBatch = a.customEmojiBatch[:0]
	store := a.hooks.Store
	service := a.service
	go func() {
		cached := map[int64]model.Sticker{}
		if store != nil {
			if docs, ok := store.CachedCustomEmoji(ids); ok {
				for _, doc := range docs {
					if doc.DocumentID != 0 {
						cached[doc.DocumentID] = doc
					}
				}
			}
		}
		missing := make([]int64, 0, len(ids))
		for _, id := range ids {
			if _, ok := cached[id]; !ok {
				missing = append(missing, id)
			}
		}
		var fetched []model.Sticker
		if len(missing) > 0 && service != nil {
			fetched, _ = service.LoadCustomEmoji(missing)
		}
		a.postUI(func() {
			for _, id := range ids {
				delete(a.customEmojiLoading, id)
				delete(a.customEmojiQueued, id)
			}
			got := map[int64]bool{}
			for id, doc := range cached {
				a.customEmoji[id] = doc
				got[id] = true
				a.bumpCustomEmojiID(id)
			}
			for _, doc := range fetched {
				if doc.DocumentID == 0 {
					continue
				}
				a.customEmoji[doc.DocumentID] = doc
				got[doc.DocumentID] = true
				a.bumpCustomEmojiID(doc.DocumentID)
			}
			if store != nil && len(fetched) > 0 {
				store.PersistCustomEmoji(fetched)
			}
			for _, id := range missing {
				if got[id] {
					continue
				}
				a.customEmojiFailed[id] = true
				a.bumpCustomEmojiID(id)
			}
		})
	}()
}
