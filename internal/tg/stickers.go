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
		if doc, ok := raw.(*tg.Document); ok {
			if sticker, ok := stickerFromDocument(doc); ok {
				out = append(out, sticker)
			}
		}
	}
	return out, nil
}

func (c *Client) LoadCustomEmoji(ids []int64) ([]model.Sticker, error) {
	if !c.ready.Load() || len(ids) == 0 {
		return nil, errString("telegram client is not ready")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	raw, err := c.api.MessagesGetCustomEmojiDocuments(ctx, ids)
	if err != nil {
		return nil, err
	}
	out := make([]model.Sticker, 0, len(raw))
	for _, value := range raw {
		if doc, ok := value.(*tg.Document); ok {
			if sticker, ok := stickerFromDocument(doc); ok {
				out = append(out, sticker)
			}
		}
	}
	return out, nil
}

func stickerFromDocument(doc *tg.Document) (model.Sticker, bool) {
	if doc == nil {
		return model.Sticker{}, false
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
		case *tg.DocumentAttributeCustomEmoji:
			sticker.Emoji = a.Alt
		case *tg.DocumentAttributeImageSize:
			if sticker.Width == 0 {
				sticker.Width, sticker.Height = a.W, a.H
			}
		}
	}
	return sticker, true
}

func (c *Client) SearchStickers(query string) ([]model.Sticker, error) {
	out, _, err := c.SearchStickersPage(query, 0)
	return out, err
}

func (c *Client) SearchStickersPage(query string, offset int) ([]model.Sticker, int, error) {
	query = strings.TrimSpace(query)
	if !c.ready.Load() || query == "" {
		return nil, 0, errString("sticker search is empty")
	}
	if offset < 0 {
		offset = 0
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	raw, err := c.api.MessagesSearchStickers(ctx, &tg.MessagesSearchStickersRequest{
		Q:        query,
		LangCode: []string{"en"},
		Offset:   offset,
		Limit:    50,
	})
	if err != nil {
		return nil, 0, err
	}
	var docs []tg.DocumentClass
	next := 0
	switch value := raw.(type) {
	case *tg.MessagesFoundStickers:
		docs = value.Stickers
		if n, ok := value.GetNextOffset(); ok {
			next = n
		}
	case *tg.MessagesFoundStickersNotModified:
		if n, ok := value.GetNextOffset(); ok {
			next = n
		}
	default:
		return nil, 0, errString("no sticker search results")
	}
	out := make([]model.Sticker, 0, len(docs))
	for _, rawDoc := range docs {
		if doc, ok := rawDoc.(*tg.Document); ok {
			if sticker, ok := stickerFromDocument(doc); ok {
				out = append(out, sticker)
			}
		}
	}
	return out, next, nil
}

func (c *Client) LoadReactionList(peer *model.Peer, msgID int) ([]model.ReactionUser, error) {
	if !c.ready.Load() || peer == nil || msgID <= 0 {
		return nil, errString("telegram client is not ready")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	input, err := inputPeer(peer)
	if err != nil {
		return nil, err
	}
	raw, err := c.api.MessagesGetMessageReactionsList(ctx, &tg.MessagesGetMessageReactionsListRequest{
		Peer:  input,
		ID:    msgID,
		Limit: 100,
	})
	if err != nil {
		return nil, err
	}
	list := raw
	if list == nil {
		return nil, errString("no reaction list")
	}
	peers := map[model.PeerKey]*model.Peer{}
	for _, rawUser := range list.Users {
		if user, ok := rawUser.(*tg.User); ok {
			if p := peerFromUser(user); p != nil {
				peers[p.Key] = p
			}
		}
	}
	for _, rawChat := range list.Chats {
		switch chat := rawChat.(type) {
		case *tg.Chat:
			if p := peerFromChat(chat); p != nil {
				peers[p.Key] = p
			}
		case *tg.Channel:
			if p := peerFromChannel(chat); p != nil {
				peers[p.Key] = p
			}
		}
	}
	out := make([]model.ReactionUser, 0, len(list.Reactions))
	for _, reaction := range list.Reactions {
		key := keyFromPeer(reaction.PeerID)
		entry := model.ReactionUser{
			Peer: peers[key],
			Date: time.Unix(int64(reaction.Date), 0),
		}
		if entry.Peer == nil && key != "" {
			entry.Peer = &model.Peer{Key: key, Kind: key.Kind(), ID: key.ID(), Title: string(key)}
		}
		switch value := reaction.Reaction.(type) {
		case *tg.ReactionEmoji:
			entry.Emoji = value.Emoticon
		case *tg.ReactionCustomEmoji:
			entry.DocumentID = value.DocumentID
		}
		out = append(out, entry)
	}
	return out, nil
}

func (c *Client) LoadSavedGifs() ([]model.Sticker, error) {
	if !c.ready.Load() {
		return nil, errString("telegram client is not ready")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	raw, err := c.api.MessagesGetSavedGifs(ctx, 0)
	if err != nil {
		return nil, err
	}
	list, ok := raw.(*tg.MessagesSavedGifs)
	if !ok {
		return nil, errString("no saved gifs")
	}
	out := make([]model.Sticker, 0, len(list.Gifs))
	for _, rawDoc := range list.Gifs {
		if doc, ok := rawDoc.(*tg.Document); ok {
			if gif, ok := stickerFromDocument(doc); ok {
				out = append(out, gif)
			}
		}
	}
	return out, nil
}

func (c *Client) SendSticker(peer *model.Peer, sticker model.Sticker, replyTo, topicID int) int64 {
	return c.sendDocumentMedia(peer, sticker, replyTo, topicID, "send sticker")
}

func (c *Client) SendGif(peer *model.Peer, gif model.Sticker, replyTo, topicID int) int64 {
	return c.sendDocumentMedia(peer, gif, replyTo, topicID, "send gif")
}

func (c *Client) UninstallStickerSet(set model.StickerSet) error {
	if !c.ready.Load() || set.ID == 0 {
		return errString("telegram client is not ready")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	_, err := c.api.MessagesUninstallStickerSet(ctx, &tg.InputStickerSetID{ID: set.ID, AccessHash: set.AccessHash})
	return err
}

func (c *Client) RemoveSavedGif(gif model.Sticker) error {
	if !c.ready.Load() || gif.DocumentID == 0 {
		return errString("telegram client is not ready")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	_, err := c.api.MessagesSaveGif(ctx, &tg.MessagesSaveGifRequest{
		ID: &tg.InputDocument{
			ID:            gif.DocumentID,
			AccessHash:    gif.AccessHash,
			FileReference: gif.FileReference,
		},
		Unsave: true,
	})
	return err
}

func (c *Client) sendDocumentMedia(peer *model.Peer, doc model.Sticker, replyTo, topicID int, label string) int64 {
	id := randomID()
	if peer == nil || doc.DocumentID == 0 || !c.ready.Load() {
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
				ID:            doc.DocumentID,
				AccessHash:    doc.AccessHash,
				FileReference: doc.FileReference,
			}},
			RandomID: id,
		}
		if reply := inputReply(replyTo, topicID); reply != nil {
			req.ReplyTo = reply
		}
		res, err := c.api.MessagesSendMedia(ctx, req)
		if err != nil {
			c.log.Zap.Warn(label, zapString("peer", string(peer.Key)), zapErr(err))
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

func (c *Client) InstallStickerPack(shortName string) error {
	shortName = strings.TrimSpace(shortName)
	if shortName == "" || !c.ready.Load() {
		return errString("sticker pack is unavailable")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	_, err := c.api.MessagesInstallStickerSet(ctx, &tg.MessagesInstallStickerSetRequest{
		Stickerset: &tg.InputStickerSetShortName{ShortName: shortName},
	})
	return err
}

func (c *Client) ReorderStickerSets(ids []int64) error {
	if !c.ready.Load() || len(ids) == 0 {
		return errString("telegram client is not ready")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	_, err := c.api.MessagesReorderStickerSets(ctx, &tg.MessagesReorderStickerSetsRequest{Order: ids})
	return err
}
