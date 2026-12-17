package tg

import (
	"context"
	"strings"
	"time"

	"github.com/gotd/td/tg"

	"github.com/alimy/graem/internal/model"
)

func (c *Client) LoadStickerSets() ([]model.StickerSet, error) {
	if !c.ready.Load() {
		return nil, errString("telegram client is not ready")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	raw, err := c.api.MessagesGetAllStickers(ctx, 0)
	if err != nil {
		return nil, err
	}
	res, ok := raw.(*tg.MessagesAllStickers)
	if !ok {
		return nil, errString("no sticker sets")
	}
	out := make([]model.StickerSet, 0, len(res.Sets))
	for _, set := range res.Sets {
		if set.Archived || set.Masks || set.Emojis {
			continue
		}
		out = append(out, model.StickerSet{
			ID: set.ID, AccessHash: set.AccessHash, Title: set.Title,
			ShortName: set.ShortName, Count: set.Count,
		})
	}
	return out, nil
}

func (c *Client) LoadStickerSet(set model.StickerSet) ([]model.Sticker, error) {
	if !c.ready.Load() || set.ID == 0 {
		return nil, errString("telegram client is not ready")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	rawSet, err := c.api.MessagesGetStickerSet(ctx, &tg.MessagesGetStickerSetRequest{
		Stickerset: &tg.InputStickerSetID{ID: set.ID, AccessHash: set.AccessHash},
		Hash:       0,
	})
	if err != nil {
		return nil, err
	}
	res, ok := rawSet.(*tg.MessagesStickerSet)
	if !ok {
		return nil, errString("no stickers in set")
	}
	out := make([]model.Sticker, 0, len(res.Documents))
	for _, raw := range res.Documents {
		doc, ok := raw.(*tg.Document)
		if !ok {
			continue
		}
		sticker := model.Sticker{
			DocumentID:    doc.ID,
			AccessHash:    doc.AccessHash,
			FileReference: append([]byte(nil), doc.FileReference...),
			MimeType:      doc.MimeType,
			Location: model.MediaLocation{
				Kind:          model.LocationDocument,
				PhotoID:       doc.ID,
				AccessHash:    doc.AccessHash,
				FileReference: append([]byte(nil), doc.FileReference...),
				DCID:          doc.DCID,
			},
		}
		if w, h, thumb := documentThumb(doc.Thumbs); thumb != "" {
			sticker.Thumb = model.MediaLocation{
				Kind:          model.LocationDocument,
				PhotoID:       doc.ID,
				AccessHash:    doc.AccessHash,
				FileReference: append([]byte(nil), doc.FileReference...),
				ThumbSize:     thumb,
				DCID:          doc.DCID,
			}
			sticker.Width, sticker.Height = w, h
		}
		for _, attr := range doc.Attributes {
			switch a := attr.(type) {
			case *tg.DocumentAttributeSticker:
				sticker.Emoji = a.Alt
			case *tg.DocumentAttributeImageSize:
				if sticker.Width == 0 {
					sticker.Width, sticker.Height = a.W, a.H
				}
			}
		}
		out = append(out, sticker)
	}
	return out, nil
}

func (c *Client) SendSticker(peer *model.Peer, sticker model.Sticker, replyTo, topicID int) int64 {
	id := randomID()
	if peer == nil || sticker.DocumentID == 0 || !c.ready.Load() {
		return id
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		input, err := inputPeer(peer)
		if err != nil {
			c.handler.OnSendFailed(id, err)
			return
		}
		req := &tg.MessagesSendMediaRequest{
			Peer: input,
			Media: &tg.InputMediaDocument{ID: &tg.InputDocument{
				ID:            sticker.DocumentID,
				AccessHash:    sticker.AccessHash,
				FileReference: sticker.FileReference,
			}},
			RandomID: id,
		}
		if reply := inputReply(replyTo, topicID); reply != nil {
			req.ReplyTo = reply
		}
		res, err := c.api.MessagesSendMedia(ctx, req)
		if err != nil {
			c.log.Zap.Warn("send sticker", zapString("peer", string(peer.Key)), zapErr(err))
			c.handler.OnSendFailed(id, err)
			c.handler.OnError(err)
			return
		}
		c.consumeUpdates(res)
	}()
	return id
}

func stickerEmoji(sticker model.Sticker) string {
	if sticker.Emoji != "" {
		return sticker.Emoji
	}
	if strings.Contains(sticker.MimeType, "tgsticker") {
		return "🩷"
	}
	return "🙂"
}
