package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"time"

	"github.com/alimy/graem/internal/model"
)

func peerKind(k model.PeerKey) int {
	switch k.Kind() {
	case model.PeerUser:
		return 1
	case model.PeerChat:
		return 2
	case model.PeerChannel:
		return 3
	case model.PeerSelf:
		return 4
	default:
		return 0
	}
}

func peerKey(kind int, id int64) model.PeerKey {
	switch kind {
	case 1, 4:
		return model.UserKey(id)
	case 2:
		return model.ChatKey(id)
	case 3:
		return model.ChannelKey(id)
	default:
		return ""
	}
}

func clonePeer(p *model.Peer) *model.Peer {
	if p == nil {
		return nil
	}
	cp := *p
	cp.Sig = nil
	cp.Usernames = append([]string(nil), p.Usernames...)
	cp.PhotoStripped = append([]byte(nil), p.PhotoStripped...)
	return &cp
}

func cloneDialog(d *model.Dialog) *model.Dialog {
	if d == nil {
		return nil
	}
	cp := *d
	cp.Sig = nil
	cp.DraftEntities = append([]model.Entity(nil), d.DraftEntities...)
	return &cp
}

func cloneMessage(m *model.Message) *model.Message {
	if m == nil {
		return nil
	}
	cp := *m
	cp.Rev = nil
	cp.Entities = append([]model.Entity(nil), m.Entities...)
	cp.Media.Location.FileReference = append([]byte(nil), m.Media.Location.FileReference...)
	cp.Media.Thumb.FileReference = append([]byte(nil), m.Media.Thumb.FileReference...)
	return &cp
}

func (s *Store) SavePeers(peers []*model.Peer) {
	copies := make([]*model.Peer, 0, len(peers))
	for _, p := range peers {
		if p != nil && peerKind(p.Key) != 0 {
			copies = append(copies, clonePeer(p))
		}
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
		for _, p := range copies {
			if err := upsertPeerTx(ctx, tx, p); err != nil {
				return err
			}
		}
		return tx.Commit()
	})
}

func (s *Store) SaveContacts(peers []*model.Peer, replace bool) {
	copies := make([]*model.Peer, 0, len(peers))
	for _, p := range peers {
		if p != nil && p.Kind == model.PeerUser {
			p = clonePeer(p)
			p.IsContact = true
			copies = append(copies, p)
		}
	}
	s.schedule(func(ctx context.Context) error {
		tx, err := s.db.BeginTx(ctx, nil)
		if err != nil {
			return err
		}
		defer tx.Rollback()
		if replace {
			if _, err := tx.ExecContext(ctx, `DELETE FROM contacts`); err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, `UPDATE peers SET is_contact = 0, mutual_contact = 0`); err != nil {
				return err
			}
		}
		for _, p := range copies {
			if err := upsertPeerTx(ctx, tx, p); err != nil {
				return err
			}
			if err := upsertContactTx(ctx, tx, p); err != nil {
				return err
			}
		}
		return tx.Commit()
	})
}

func (s *Store) SaveDialogs(dialogs []*model.Dialog) {
	copies := make([]*model.Dialog, 0, len(dialogs))
	for _, d := range dialogs {
		if d != nil && d.Peer != nil && peerKind(d.Peer.Key) != 0 {
			copies = append(copies, cloneDialog(d))
		}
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
		for _, d := range copies {
			if err := upsertDialogTx(ctx, tx, d); err != nil {
				return err
			}
		}
		return tx.Commit()
	})
}

func (s *Store) SaveDialog(d *model.Dialog) {
	if d == nil || d.Peer == nil {
		return
	}
	copy := cloneDialog(d)
	s.schedule(func(ctx context.Context) error {
		tx, err := s.db.BeginTx(ctx, nil)
		if err != nil {
			return err
		}
		defer tx.Rollback()
		if err := upsertDialogTx(ctx, tx, copy); err != nil {
			return err
		}
		return tx.Commit()
	})
}

func (s *Store) SaveDraft(peer model.PeerKey, text string, entities []model.Entity, replyTo int) {
	if peerKind(peer) == 0 {
		return
	}
	entitiesJSON, _ := json.Marshal(entities)
	if entitiesJSON == nil {
		entitiesJSON = []byte("[]")
	}
	s.schedule(func(ctx context.Context) error {
		if text == "" && len(entities) == 0 && replyTo == 0 {
			_, err := s.db.ExecContext(ctx,
				`DELETE FROM drafts WHERE peer_kind = ? AND peer_id = ?`,
				peerKind(peer), peer.ID(),
			)
			return err
		}
		_, err := s.db.ExecContext(ctx,
			`INSERT INTO drafts(peer_kind, peer_id, text, entities_json, reply_to_id, updated_at)
			 VALUES(?, ?, ?, ?, ?, ?)
			 ON CONFLICT(peer_kind, peer_id) DO UPDATE SET
			   text = excluded.text,
			   entities_json = excluded.entities_json,
			   reply_to_id = excluded.reply_to_id,
			   updated_at = excluded.updated_at`,
			peerKind(peer), peer.ID(), text, string(entitiesJSON), replyTo, time.Now().Unix(),
		)
		return err
	})
}

func (s *Store) SaveMessages(peer model.PeerKey, messages []*model.Message) {
	if peerKind(peer) == 0 {
		return
	}
	copies := make([]*model.Message, 0, len(messages))
	for _, m := range messages {
		if m != nil && m.ID > 0 {
			copies = append(copies, cloneMessage(m))
		}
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
		if err := ensurePeerTx(ctx, tx, peer); err != nil {
			return err
		}
		for _, m := range copies {
			if err := upsertMessageTx(ctx, tx, m); err != nil {
				return err
			}
		}
		return tx.Commit()
	})
}

func (s *Store) DeleteMessages(peer model.PeerKey, ids []int) {
	if peerKind(peer) == 0 || len(ids) == 0 {
		return
	}
	copies := append([]int(nil), ids...)
	s.schedule(func(ctx context.Context) error {
		tx, err := s.db.BeginTx(ctx, nil)
		if err != nil {
			return err
		}
		defer tx.Rollback()
		for _, id := range copies {
			if _, err := tx.ExecContext(ctx,
				`DELETE FROM messages WHERE peer_kind = ? AND peer_id = ? AND msg_id = ?`,
				peerKind(peer), peer.ID(), id,
			); err != nil {
				return err
			}
		}
		return tx.Commit()
	})
}

func (s *Store) ClearHistory(peer model.PeerKey) {
	if peerKind(peer) == 0 {
		return
	}
	s.schedule(func(ctx context.Context) error {
		tx, err := s.db.BeginTx(ctx, nil)
		if err != nil {
			return err
		}
		defer tx.Rollback()
		if _, err := tx.ExecContext(ctx,
			`DELETE FROM messages WHERE peer_kind = ? AND peer_id = ?`,
			peerKind(peer), peer.ID(),
		); err != nil {
			return err
		}
		if err := updateDialogEmptyTx(ctx, tx, peer); err != nil {
			return err
		}
		return tx.Commit()
	})
}

func (s *Store) DeleteChat(peer model.PeerKey) {
	if peerKind(peer) == 0 {
		return
	}
	s.schedule(func(ctx context.Context) error {
		if peer.Kind() == model.PeerUser {
			if _, err := s.db.ExecContext(ctx, `DELETE FROM contacts WHERE user_id = ?`, peer.ID()); err != nil {
				return err
			}
		}
		_, err := s.db.ExecContext(ctx,
			`DELETE FROM peers WHERE peer_kind = ? AND peer_id = ?`,
			peerKind(peer), peer.ID(),
		)
		return err
	})
}

func ensurePeerTx(ctx context.Context, tx *sql.Tx, key model.PeerKey) error {
	kind := peerKind(key)
	if kind == 0 {
		return nil
	}
	_, err := tx.ExecContext(ctx,
		`INSERT INTO peers(peer_kind, peer_id, title, updated_at)
		 VALUES(?, ?, ?, ?)
		 ON CONFLICT(peer_kind, peer_id) DO NOTHING`,
		kind, key.ID(), string(key), time.Now().Unix(),
	)
	return err
}

func upsertPeerTx(ctx context.Context, tx *sql.Tx, p *model.Peer) error {
	kind := peerKind(p.Key)
	if kind == 0 {
		return nil
	}
	_, err := tx.ExecContext(ctx, `
INSERT INTO peers(
    peer_kind, peer_id, access_hash, title, first_name, last_name, username,
    phone, about, note, lang_code, invite_link, date, version, members, last_seen,
    photo_id, photo_dc_id, photo_stripped, photo_has_video, online, blocked,
    is_self, is_contact, mutual_contact, is_bot, is_verified, is_deleted,
    is_group, is_channel, is_forum, is_support, is_premium, is_scam, is_fake,
    updated_at
) VALUES(?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
ON CONFLICT(peer_kind, peer_id) DO UPDATE SET
    access_hash = CASE WHEN excluded.access_hash != 0 THEN excluded.access_hash ELSE peers.access_hash END,
    title = CASE WHEN excluded.title != '' THEN excluded.title ELSE peers.title END,
    first_name = CASE WHEN excluded.first_name != '' THEN excluded.first_name ELSE peers.first_name END,
    last_name = CASE WHEN excluded.last_name != '' THEN excluded.last_name ELSE peers.last_name END,
    username = CASE WHEN excluded.username != '' THEN excluded.username ELSE peers.username END,
    phone = CASE WHEN excluded.phone != '' THEN excluded.phone ELSE peers.phone END,
    about = CASE WHEN excluded.about != '' THEN excluded.about ELSE peers.about END,
    note = CASE WHEN excluded.note != '' THEN excluded.note ELSE peers.note END,
    lang_code = CASE WHEN excluded.lang_code != '' THEN excluded.lang_code ELSE peers.lang_code END,
    invite_link = CASE WHEN excluded.invite_link != '' THEN excluded.invite_link ELSE peers.invite_link END,
    date = CASE WHEN excluded.date != 0 THEN excluded.date ELSE peers.date END,
    version = CASE WHEN excluded.version != 0 THEN excluded.version ELSE peers.version END,
    members = CASE WHEN excluded.members != 0 THEN excluded.members ELSE peers.members END,
    last_seen = CASE WHEN excluded.last_seen != 0 THEN excluded.last_seen ELSE peers.last_seen END,
    photo_id = CASE WHEN excluded.photo_id != 0 THEN excluded.photo_id ELSE peers.photo_id END,
    photo_dc_id = CASE WHEN excluded.photo_dc_id != 0 THEN excluded.photo_dc_id ELSE peers.photo_dc_id END,
    photo_stripped = CASE WHEN excluded.photo_stripped IS NOT NULL THEN excluded.photo_stripped ELSE peers.photo_stripped END,
    photo_has_video = excluded.photo_has_video,
    online = excluded.online,
    blocked = excluded.blocked,
    is_self = peers.is_self OR excluded.is_self,
    is_contact = peers.is_contact OR excluded.is_contact,
    mutual_contact = peers.mutual_contact OR excluded.mutual_contact,
    is_bot = peers.is_bot OR excluded.is_bot,
    is_verified = peers.is_verified OR excluded.is_verified,
    is_deleted = peers.is_deleted OR excluded.is_deleted,
    is_group = peers.is_group OR excluded.is_group,
    is_channel = peers.is_channel OR excluded.is_channel,
    is_forum = peers.is_forum OR excluded.is_forum,
    is_support = peers.is_support OR excluded.is_support,
    is_premium = peers.is_premium OR excluded.is_premium,
    is_scam = peers.is_scam OR excluded.is_scam,
    is_fake = peers.is_fake OR excluded.is_fake,
    updated_at = excluded.updated_at`,
		kind, p.ID, p.AccessHash, p.Title, p.FirstName, p.LastName, p.Username,
		p.Phone, p.Bio, p.Note, p.LangCode, p.InviteLink, p.Date, p.Version, p.Members, unixOrZero(p.LastSeen),
		p.PhotoID, p.PhotoDCID, p.PhotoStripped, boolInt(p.PhotoHasVideo), boolInt(p.Online),
		boolInt(p.Blocked), boolInt(p.IsSelf), boolInt(p.IsContact), boolInt(p.MutualContact), boolInt(p.IsBot),
		boolInt(p.IsVerified), boolInt(p.IsDeleted), boolInt(p.IsGroup), boolInt(p.IsChannel),
		boolInt(p.IsForum), boolInt(p.IsSupport), boolInt(p.IsPremium), boolInt(p.IsScam),
		boolInt(p.IsFake), time.Now().Unix(),
	)
	if err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM peer_usernames WHERE peer_kind = ? AND peer_id = ?`, kind, p.ID); err != nil {
		return err
	}
	for _, username := range p.Usernames {
		if username == "" {
			continue
		}
		if _, err := tx.ExecContext(ctx,
			`INSERT OR IGNORE INTO peer_usernames(peer_kind, peer_id, username) VALUES(?, ?, ?)`,
			kind, p.ID, username,
		); err != nil {
			return err
		}
	}
	if p.IsContact || p.MutualContact {
		if err := upsertContactTx(ctx, tx, p); err != nil {
			return err
		}
	}
	return nil
}

func upsertContactTx(ctx context.Context, tx *sql.Tx, p *model.Peer) error {
	if p == nil || p.Kind != model.PeerUser {
		return nil
	}
	_, err := tx.ExecContext(ctx, `
INSERT INTO contacts(user_id, contact, mutual, first_name, last_name, phone, updated_at)
VALUES(?, 1, ?, ?, ?, ?, ?)
ON CONFLICT(user_id) DO UPDATE SET
    contact = 1,
    mutual = excluded.mutual,
    first_name = excluded.first_name,
    last_name = excluded.last_name,
    phone = excluded.phone,
    updated_at = excluded.updated_at`,
		p.ID, boolInt(p.MutualContact), p.FirstName, p.LastName, p.Phone, time.Now().Unix(),
	)
	return err
}

func upsertDialogTx(ctx context.Context, tx *sql.Tx, d *model.Dialog) error {
	kind := peerKind(d.Peer.Key)
	if kind == 0 {
		return nil
	}
	if err := ensurePeerTx(ctx, tx, d.Peer.Key); err != nil {
		return err
	}
	_, err := tx.ExecContext(ctx, `
INSERT INTO dialogs(
    peer_kind, peer_id, folder_id, pinned, unread_count, unread_mentions,
    unread_reactions, unread_poll_votes, read_inbox_max_id, read_outbox_max_id,
    top_message_id, last_message_date, last_message_text, last_message_sender,
    last_message_out, last_message_kind, muted_until, notify_silent, notify_previews,
    notify_sound, ttl_period, updated_at
) VALUES(?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
ON CONFLICT(peer_kind, peer_id) DO UPDATE SET
    folder_id = excluded.folder_id,
    pinned = excluded.pinned,
    unread_count = excluded.unread_count,
    unread_mentions = excluded.unread_mentions,
    unread_reactions = excluded.unread_reactions,
    unread_poll_votes = excluded.unread_poll_votes,
    read_inbox_max_id = excluded.read_inbox_max_id,
    read_outbox_max_id = excluded.read_outbox_max_id,
    top_message_id = excluded.top_message_id,
    last_message_date = excluded.last_message_date,
    last_message_text = excluded.last_message_text,
    last_message_sender = excluded.last_message_sender,
    last_message_out = excluded.last_message_out,
    last_message_kind = excluded.last_message_kind,
    muted_until = excluded.muted_until,
    notify_silent = excluded.notify_silent,
    notify_previews = excluded.notify_previews,
    notify_sound = excluded.notify_sound,
    ttl_period = excluded.ttl_period,
    updated_at = excluded.updated_at`,
		kind, d.Peer.ID, d.FolderID, boolInt(d.Pinned), d.Unread, d.Mentions,
		d.UnreadReactions, d.UnreadPollVotes, d.ReadInboxMaxID, d.ReadOutboxMaxID,
		d.TopMessageID, unixOrZero(d.LastDate), d.LastText, d.LastSender,
		boolInt(d.LastOut), d.LastKind, unixOrZero(d.MuteUntil), boolInt(d.NotifySilent),
		boolInt(d.ShowPreviews), boolInt(d.NotifySound), d.TTLPeriod, time.Now().Unix(),
	)
	return err
}

func updateDialogEmptyTx(ctx context.Context, tx *sql.Tx, peer model.PeerKey) error {
	_, err := tx.ExecContext(ctx,
		`UPDATE dialogs SET unread_count = 0, unread_mentions = 0, unread_reactions = 0,
		 unread_poll_votes = 0, top_message_id = 0, last_message_date = 0,
		 last_message_text = '', last_message_sender = '', last_message_kind = ''
		 WHERE peer_kind = ? AND peer_id = ?`,
		peerKind(peer), peer.ID(),
	)
	return err
}

func upsertMessageTx(ctx context.Context, tx *sql.Tx, m *model.Message) error {
	kind := peerKind(m.Peer)
	if kind == 0 || m.ID <= 0 {
		return nil
	}
	if err := ensurePeerTx(ctx, tx, m.Peer); err != nil {
		return err
	}
	fromKind := peerKind(m.From)
	_, err := tx.ExecContext(ctx, `
INSERT INTO messages(
    peer_kind, peer_id, msg_id, from_kind, from_id, date, text, is_out,
    reply_to_msg_id, edit_date, pinned, views, forwards, fwd_from, post_author,
    grouped_id, service, service_kind, service_text, service_action_json, ttl_period, state, random_id,
    reactions_json, translation, translation_lang, translation_shown
) VALUES(?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
ON CONFLICT(peer_kind, peer_id, msg_id) DO UPDATE SET
    from_kind = excluded.from_kind,
    from_id = excluded.from_id,
    date = excluded.date,
    text = excluded.text,
    is_out = excluded.is_out,
    reply_to_msg_id = excluded.reply_to_msg_id,
    edit_date = excluded.edit_date,
    pinned = excluded.pinned,
    views = excluded.views,
    forwards = excluded.forwards,
    fwd_from = excluded.fwd_from,
    post_author = excluded.post_author,
    grouped_id = excluded.grouped_id,
    service = excluded.service,
    service_kind = excluded.service_kind,
    service_text = excluded.service_text,
    service_action_json = excluded.service_action_json,
    ttl_period = excluded.ttl_period,
    state = excluded.state,
    random_id = excluded.random_id,
    reactions_json = excluded.reactions_json,
    translation = excluded.translation,
    translation_lang = excluded.translation_lang,
    translation_shown = excluded.translation_shown`,
		kind, m.Peer.ID(), m.ID, fromKind, m.From.ID(), unixOrZero(m.Date), m.Text, boolInt(m.Out),
		m.ReplyToID, unixOrZero(m.EditDate), boolInt(m.Pinned), m.Views, m.Forwards, m.FwdFrom, m.PostAuthor,
		m.GroupedID, boolInt(m.Service), m.ServiceKind, m.ServiceText, marshalServiceAction(m.ServiceAction), m.TTLPeriod, int(m.State), m.RandomID,
		marshalReactions(m.Reactions), m.Translation, m.TranslationLang, boolInt(m.ShowTranslation),
	)
	if err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx,
		`DELETE FROM message_entities WHERE peer_kind = ? AND peer_id = ? AND msg_id = ?`,
		kind, m.Peer.ID(), m.ID,
	); err != nil {
		return err
	}
	for i, entity := range m.Entities {
		if _, err := tx.ExecContext(ctx, `
INSERT INTO message_entities(
    peer_kind, peer_id, msg_id, entity_index, entity_kind, offset, length, url, user_id
) VALUES(?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			kind, m.Peer.ID(), m.ID, i, int(entity.Kind), entity.Offset, entity.Length, entity.URL, entity.UserID,
		); err != nil {
			return err
		}
	}
	if _, err := tx.ExecContext(ctx,
		`DELETE FROM message_media WHERE peer_kind = ? AND peer_id = ? AND msg_id = ?`,
		kind, m.Peer.ID(), m.ID,
	); err != nil {
		return err
	}
	if m.Media.Kind != model.MediaNone {
		if err := upsertMediaTx(ctx, tx, m); err != nil {
			return err
		}
	}
	return nil
}

func upsertMediaTx(ctx context.Context, tx *sql.Tx, m *model.Message) error {
	kind := peerKind(m.Peer)
	media := m.Media
	var photoID, documentID int64
	switch media.Location.Kind {
	case model.LocationPhoto:
		photoID = media.Location.PhotoID
	case model.LocationDocument:
		documentID = media.Location.PhotoID
	}
	switch media.Location.Kind {
	case model.LocationPhoto:
		if photoID != 0 {
			if _, err := tx.ExecContext(ctx, `
INSERT INTO photos(photo_id, access_hash, file_reference, dc_id, date, width, height)
VALUES(?, ?, ?, ?, ?, ?, ?)
ON CONFLICT(photo_id) DO UPDATE SET
    access_hash = excluded.access_hash,
    file_reference = excluded.file_reference,
    dc_id = excluded.dc_id,
    width = excluded.width,
    height = excluded.height`,
				photoID, media.Location.AccessHash, media.Location.FileReference,
				media.Location.DCID, unixOrZero(m.Date), media.Width, media.Height,
			); err != nil {
				return err
			}
		}
	case model.LocationDocument:
		if documentID != 0 {
			if _, err := tx.ExecContext(ctx, `
INSERT INTO documents(
    document_id, access_hash, file_reference, dc_id, date, mime_type, size,
    file_name, duration, width, height, is_voice, is_video, is_audio, is_sticker, is_round
) VALUES(?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
ON CONFLICT(document_id) DO UPDATE SET
    access_hash = excluded.access_hash,
    file_reference = excluded.file_reference,
    dc_id = excluded.dc_id,
    mime_type = excluded.mime_type,
    size = excluded.size,
    file_name = excluded.file_name,
    duration = excluded.duration,
    width = excluded.width,
    height = excluded.height,
    is_voice = excluded.is_voice,
    is_video = excluded.is_video,
    is_audio = excluded.is_audio,
    is_sticker = excluded.is_sticker,
    is_round = excluded.is_round`,
				documentID, media.Location.AccessHash, media.Location.FileReference,
				media.Location.DCID, unixOrZero(m.Date), media.MimeType, media.Size,
				media.FileName, media.Duration, media.Width, media.Height,
				boolInt(media.Kind == model.MediaVoice), boolInt(media.Kind == model.MediaVideo),
				boolInt(media.Kind == model.MediaAudio), boolInt(media.Kind == model.MediaSticker),
				0,
			); err != nil {
				return err
			}
		}
	}
	_, err := tx.ExecContext(ctx, `
INSERT INTO message_media(
    peer_kind, peer_id, msg_id, media_kind, photo_id, document_id,
    location_thumb_size, thumb_size, thumb_width, thumb_height,
    width, height, duration, waveform, file_name, mime_type, size, title, description, site_name,
    url, webpage_type, author, dice_value, dice_emoticon, game_id, game_access_hash, game_short_name,
    invoice_currency, invoice_total, invoice_receipt_id, invoice_test, invoice_shipping,
    giveaway_quantity, giveaway_months, giveaway_stars, giveaway_until, giveaway_winners,
    giveaway_unclaimed, giveaway_refunded, giveaway_only_new,
    story_peer, story_id, story_mention, spoiler, paid_stars, paid_count, paid_unlocked
) VALUES(?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
ON CONFLICT(peer_kind, peer_id, msg_id) DO UPDATE SET
    media_kind = excluded.media_kind,
    photo_id = excluded.photo_id,
    document_id = excluded.document_id,
    location_thumb_size = excluded.location_thumb_size,
    thumb_size = excluded.thumb_size,
    thumb_width = excluded.thumb_width,
    thumb_height = excluded.thumb_height,
    width = excluded.width,
    height = excluded.height,
    duration = excluded.duration,
    waveform = excluded.waveform,
    file_name = excluded.file_name,
    mime_type = excluded.mime_type,
    size = excluded.size,
    title = excluded.title,
    description = excluded.description,
    site_name = excluded.site_name,
    url = excluded.url,
    webpage_type = excluded.webpage_type,
    author = excluded.author,
    dice_value = excluded.dice_value,
    dice_emoticon = excluded.dice_emoticon,
    game_id = excluded.game_id,
    game_access_hash = excluded.game_access_hash,
    game_short_name = excluded.game_short_name,
    invoice_currency = excluded.invoice_currency,
    invoice_total = excluded.invoice_total,
    invoice_receipt_id = excluded.invoice_receipt_id,
    invoice_test = excluded.invoice_test,
    invoice_shipping = excluded.invoice_shipping,
    giveaway_quantity = excluded.giveaway_quantity,
    giveaway_months = excluded.giveaway_months,
    giveaway_stars = excluded.giveaway_stars,
    giveaway_until = excluded.giveaway_until,
    giveaway_winners = excluded.giveaway_winners,
    giveaway_unclaimed = excluded.giveaway_unclaimed,
    giveaway_refunded = excluded.giveaway_refunded,
    giveaway_only_new = excluded.giveaway_only_new,
    story_peer = excluded.story_peer,
    story_id = excluded.story_id,
    story_mention = excluded.story_mention,
    spoiler = excluded.spoiler,
    paid_stars = excluded.paid_stars,
    paid_count = excluded.paid_count,
    paid_unlocked = excluded.paid_unlocked`,
		kind, m.Peer.ID(), m.ID, int(media.Kind), photoID, documentID,
		media.Location.ThumbSize, media.Thumb.ThumbSize, 0, 0,
		media.Width, media.Height, media.Duration, media.Waveform, media.FileName, media.MimeType, media.Size,
		media.Title, media.Description, media.SiteName, media.URL, media.WebPageType, media.Author,
		media.DiceValue, media.DiceEmoticon, media.GameID, media.GameAccessHash, media.GameShortName,
		media.Currency, media.TotalAmount, media.ReceiptMsgID, boolInt(media.InvoiceTest), boolInt(media.ShippingRequested),
		media.GiveawayQuantity, media.GiveawayMonths, media.GiveawayStars, unixOrZero(media.GiveawayUntil),
		media.GiveawayWinners, media.GiveawayUnclaimed, boolInt(media.GiveawayRefunded), boolInt(media.GiveawayOnlyNew),
		string(media.StoryPeer), media.StoryID, boolInt(media.StoryMention), boolInt(media.Spoiler),
		media.PaidStars, media.PaidCount, boolInt(media.PaidUnlocked),
	)
	return err
}

func marshalServiceAction(action model.ServiceAction) string {
	if action.Kind == model.ServiceActionUnknown && action.Title == "" && len(action.Users) == 0 && action.Target == "" && action.Period == 0 {
		return ""
	}
	data, err := json.Marshal(action)
	if err != nil {
		return ""
	}
	return string(data)
}

func boolInt(v bool) int {
	if v {
		return 1
	}
	return 0
}

func unixOrZero(t time.Time) int64 {
	if t.IsZero() {
		return 0
	}
	return t.Unix()
}

func (s *Store) SaveFolders(folders []model.Folder) {
	copies := append([]model.Folder(nil), folders...)
	s.schedule(func(ctx context.Context) error {
		tx, err := s.db.BeginTx(ctx, nil)
		if err != nil {
			return err
		}
		defer tx.Rollback()
		if _, err := tx.ExecContext(ctx, `DELETE FROM folders`); err != nil {
			return err
		}
		now := time.Now().Unix()
		for i, folder := range copies {
			if folder.ID <= 1 {
				continue
			}
			if _, err := tx.ExecContext(ctx,
				`INSERT INTO folders(folder_id, title, emoticon, color, has_color, position, updated_at)
				 VALUES(?, ?, ?, ?, ?, ?, ?)`,
				folder.ID, folder.Title, folder.Emoticon, folder.Color, boolInt(folder.HasColor), i, now,
			); err != nil {
				return err
			}
		}
		return tx.Commit()
	})
}

func (s *Store) SaveContactNote(peer model.PeerKey, note string) {
	if s == nil || peerKind(peer) == 0 {
		return
	}
	s.schedule(func(ctx context.Context) error {
		_, err := s.db.ExecContext(ctx,
			`UPDATE peers SET note = ?, updated_at = ? WHERE peer_kind = ? AND peer_id = ?`,
			note, time.Now().Unix(), peerKind(peer), peer.ID(),
		)
		return err
	})
}

func (s *Store) SaveTopics(peer model.PeerKey, topics []model.Topic) {
	if s == nil || peerKind(peer) == 0 {
		return
	}
	copies := append([]model.Topic(nil), topics...)
	s.schedule(func(ctx context.Context) error {
		tx, err := s.db.BeginTx(ctx, nil)
		if err != nil {
			return err
		}
		defer tx.Rollback()
		if _, err := tx.ExecContext(ctx,
			`DELETE FROM topics WHERE peer_kind = ? AND peer_id = ?`,
			peerKind(peer), peer.ID(),
		); err != nil {
			return err
		}
		now := time.Now().Unix()
		for i, topic := range copies {
			if topic.ID <= 0 {
				continue
			}
			if _, err := tx.ExecContext(ctx,
				`INSERT INTO topics(peer_kind, peer_id, topic_id, title, icon_color, icon_emoji_id,
				   closed, pinned, unread, top_message, position, updated_at)
				 VALUES(?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
				peerKind(peer), peer.ID(), topic.ID, topic.Title, topic.IconColor, topic.IconEmojiID,
				boolInt(topic.Closed), boolInt(topic.Pinned), topic.Unread, topic.TopMessage, i, now,
			); err != nil {
				return err
			}
		}
		return tx.Commit()
	})
}
