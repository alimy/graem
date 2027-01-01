package store

import (
	"context"
	"encoding/json"
	"time"

	"github.com/alimy/graem/internal/model"
)

func (s *Store) SaveStickerSets(sets []model.StickerSet) {
	copies := append([]model.StickerSet(nil), sets...)
	s.schedule(func(ctx context.Context) error {
		tx, err := s.db.BeginTx(ctx, nil)
		if err != nil {
			return err
		}
		defer tx.Rollback()
		if _, err := tx.ExecContext(ctx, `DELETE FROM sticker_sets`); err != nil {
			return err
		}
		for i, set := range copies {
			if set.ID == 0 {
				continue
			}
			if _, err := tx.ExecContext(ctx, `
INSERT INTO sticker_sets(set_id, access_hash, title, short_name, count, position, updated_at)
VALUES(?, ?, ?, ?, ?, ?, ?)`,
				set.ID, set.AccessHash, set.Title, set.ShortName, set.Count, i, time.Now().Unix(),
			); err != nil {
				return err
			}
		}
		if _, err := tx.ExecContext(ctx, `
DELETE FROM sticker_docs WHERE set_id NOT IN (SELECT set_id FROM sticker_sets)`); err != nil {
			return err
		}
		return tx.Commit()
	})
}

func (s *Store) SaveStickerSet(set model.StickerSet, stickers []model.Sticker) {
	if set.ID == 0 {
		return
	}
	copies := make([]model.Sticker, 0, len(stickers))
	for _, sticker := range stickers {
		if sticker.DocumentID == 0 {
			continue
		}
		sticker.FileReference = append([]byte(nil), sticker.FileReference...)
		sticker.Location.FileReference = append([]byte(nil), sticker.Location.FileReference...)
		sticker.Thumb.FileReference = append([]byte(nil), sticker.Thumb.FileReference...)
		copies = append(copies, sticker)
	}
	s.schedule(func(ctx context.Context) error {
		tx, err := s.db.BeginTx(ctx, nil)
		if err != nil {
			return err
		}
		defer tx.Rollback()
		if _, err := tx.ExecContext(ctx, `
INSERT INTO sticker_sets(set_id, access_hash, title, short_name, count, position, updated_at)
VALUES(?, ?, ?, ?, ?, 0, ?)
ON CONFLICT(set_id) DO UPDATE SET
    access_hash = excluded.access_hash,
    title = excluded.title,
    short_name = excluded.short_name,
    count = excluded.count,
    updated_at = excluded.updated_at`,
			set.ID, set.AccessHash, set.Title, set.ShortName, set.Count, time.Now().Unix(),
		); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM sticker_docs WHERE set_id = ?`, set.ID); err != nil {
			return err
		}
		for i, sticker := range copies {
			if _, err := tx.ExecContext(ctx, `
INSERT INTO sticker_docs(
    set_id, document_id, access_hash, file_reference, dc_id, mime_type,
    width, height, emoji, thumb_size, position
) VALUES(?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
				set.ID, sticker.DocumentID, sticker.AccessHash, sticker.FileReference,
				sticker.Location.DCID, sticker.MimeType, sticker.Width, sticker.Height,
				sticker.Emoji, sticker.Thumb.ThumbSize, i,
			); err != nil {
				return err
			}
		}
		return tx.Commit()
	})
}

func (s *Store) LoadStickerSets() ([]model.StickerSet, bool) {
	if s == nil {
		return nil, false
	}
	rows, err := s.db.Query(`
SELECT set_id, access_hash, title, short_name, count
FROM sticker_sets ORDER BY position, set_id`)
	if err != nil {
		return nil, false
	}
	defer rows.Close()
	var sets []model.StickerSet
	for rows.Next() {
		var set model.StickerSet
		if err := rows.Scan(&set.ID, &set.AccessHash, &set.Title, &set.ShortName, &set.Count); err != nil {
			return nil, false
		}
		sets = append(sets, set)
	}
	if rows.Err() != nil {
		return nil, false
	}
	return sets, len(sets) > 0
}

func (s *Store) LoadStickerSet(setID int64) ([]model.Sticker, bool) {
	if s == nil || setID == 0 {
		return nil, false
	}
	rows, err := s.db.Query(`
SELECT document_id, access_hash, file_reference, dc_id, mime_type, width, height, emoji, thumb_size
FROM sticker_docs WHERE set_id = ? ORDER BY position, document_id`, setID)
	if err != nil {
		return nil, false
	}
	defer rows.Close()
	var stickers []model.Sticker
	for rows.Next() {
		var (
			sticker model.Sticker
			dcID    int
			thumb   string
		)
		if err := rows.Scan(
			&sticker.DocumentID, &sticker.AccessHash, &sticker.FileReference, &dcID,
			&sticker.MimeType, &sticker.Width, &sticker.Height, &sticker.Emoji, &thumb,
		); err != nil {
			return nil, false
		}
		sticker.Location = model.MediaLocation{
			Kind:          model.LocationDocument,
			PhotoID:       sticker.DocumentID,
			AccessHash:    sticker.AccessHash,
			FileReference: append([]byte(nil), sticker.FileReference...),
			DCID:          dcID,
		}
		if thumb != "" {
			sticker.Thumb = model.MediaLocation{
				Kind:          model.LocationDocument,
				PhotoID:       sticker.DocumentID,
				AccessHash:    sticker.AccessHash,
				FileReference: append([]byte(nil), sticker.FileReference...),
				ThumbSize:     thumb,
				DCID:          dcID,
			}
		}
		stickers = append(stickers, sticker)
	}
	if rows.Err() != nil {
		return nil, false
	}
	return stickers, len(stickers) > 0
}

func marshalReactions(reactions []model.MessageReaction) string {
	if len(reactions) == 0 {
		return "[]"
	}
	data, err := json.Marshal(reactions)
	if err != nil {
		return "[]"
	}
	return string(data)
}

func unmarshalReactions(raw string) []model.MessageReaction {
	if raw == "" {
		return nil
	}
	var reactions []model.MessageReaction
	if err := json.Unmarshal([]byte(raw), &reactions); err != nil {
		return nil
	}
	return reactions
}

func (s *Store) SaveCustomEmoji(docs []model.Sticker) {
	copies := make([]model.Sticker, 0, len(docs))
	for _, doc := range docs {
		if doc.DocumentID == 0 {
			continue
		}
		doc.FileReference = append([]byte(nil), doc.FileReference...)
		doc.Location.FileReference = append([]byte(nil), doc.Location.FileReference...)
		doc.Thumb.FileReference = append([]byte(nil), doc.Thumb.FileReference...)
		copies = append(copies, doc)
	}
	if len(copies) == 0 {
		return
	}
	s.schedule(func(ctx context.Context) error {
		tx, err := s.db.BeginTx(ctx, nil)
		if err != nil {
			return err
		}
		defer tx.Rollback()
		for _, doc := range copies {
			if _, err := tx.ExecContext(ctx, `
INSERT INTO custom_emoji_docs(
    document_id, access_hash, file_reference, dc_id, mime_type,
    width, height, emoji, thumb_size, updated_at
) VALUES(?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
ON CONFLICT(document_id) DO UPDATE SET
    access_hash = excluded.access_hash,
    file_reference = excluded.file_reference,
    dc_id = excluded.dc_id,
    mime_type = excluded.mime_type,
    width = excluded.width,
    height = excluded.height,
    emoji = excluded.emoji,
    thumb_size = excluded.thumb_size,
    updated_at = excluded.updated_at`,
				doc.DocumentID, doc.AccessHash, doc.FileReference, doc.Location.DCID,
				doc.MimeType, doc.Width, doc.Height, doc.Emoji, doc.Thumb.ThumbSize, time.Now().Unix(),
			); err != nil {
				return err
			}
		}
		return tx.Commit()
	})
}

func (s *Store) LoadCustomEmoji(ids []int64) ([]model.Sticker, bool) {
	if s == nil || len(ids) == 0 {
		return nil, false
	}
	out := make([]model.Sticker, 0, len(ids))
	for _, id := range ids {
		var (
			doc   model.Sticker
			dcID  int
			thumb string
		)
		err := s.db.QueryRow(`
SELECT document_id, access_hash, file_reference, dc_id, mime_type, width, height, emoji, thumb_size
FROM custom_emoji_docs WHERE document_id = ?`, id).
			Scan(&doc.DocumentID, &doc.AccessHash, &doc.FileReference, &dcID, &doc.MimeType, &doc.Width, &doc.Height, &doc.Emoji, &thumb)
		if err != nil {
			continue
		}
		doc.Location = model.MediaLocation{
			Kind: model.LocationDocument, PhotoID: doc.DocumentID, AccessHash: doc.AccessHash,
			FileReference: append([]byte(nil), doc.FileReference...), DCID: dcID,
		}
		if thumb != "" {
			doc.Thumb = model.MediaLocation{
				Kind: model.LocationDocument, PhotoID: doc.DocumentID, AccessHash: doc.AccessHash,
				FileReference: append([]byte(nil), doc.FileReference...), ThumbSize: thumb, DCID: dcID,
			}
		}
		out = append(out, doc)
	}
	return out, len(out) > 0
}
