package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"sort"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/model"
)

type Snapshot struct {
	Peers   []*model.Peer
	Dialogs []*model.Dialog
	Folders []model.Folder
}

func (s *Store) LoadSnapshot(ctx context.Context) (Snapshot, error) {
	peers, err := loadPeers(ctx, s.db)
	if err != nil {
		return Snapshot{}, err
	}
	dialogs, err := loadDialogs(ctx, s.db, peers)
	if err != nil {
		return Snapshot{}, err
	}
	folders, err := loadFolders(ctx, s.db)
	if err != nil {
		return Snapshot{}, err
	}
	return Snapshot{Peers: peers, Dialogs: dialogs, Folders: folders}, nil
}

func loadFolders(ctx context.Context, db *sql.DB) ([]model.Folder, error) {
	rows, err := db.QueryContext(ctx,
		`SELECT folder_id, title, emoticon, color, has_color FROM folders ORDER BY position, folder_id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var folders []model.Folder
	for rows.Next() {
		var folder model.Folder
		var hasColor int
		if err := rows.Scan(&folder.ID, &folder.Title, &folder.Emoticon, &folder.Color, &hasColor); err != nil {
			return nil, err
		}
		folder.HasColor = hasColor != 0
		folders = append(folders, folder)
	}
	return folders, rows.Err()
}

func loadPeers(ctx context.Context, db *sql.DB) ([]*model.Peer, error) {
	rows, err := db.QueryContext(ctx, `
SELECT peer_kind, peer_id, access_hash, title, first_name, last_name, username,
       phone, about, note, lang_code, invite_link, date, version, members, last_seen,
       photo_id, photo_dc_id, photo_stripped, photo_has_video, online, blocked,
       is_self, is_contact, mutual_contact, is_bot, is_verified, is_deleted,
       is_group, is_channel, is_forum, is_support, is_premium, is_scam, is_fake
FROM peers`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var peers []*model.Peer
	byKey := map[[2]int64]*model.Peer{}
	users := map[int64]*model.Peer{}
	for rows.Next() {
		var (
			kind, lastSeen, photoDCID, date, version, members int
			id, accessHash, photoID                           int64
			title, first, last, username, phone, about        string
			note, langCode, inviteLink                        string
			photoStripped                                     []byte
			photoHasVideo, online, blocked, isSelf, isContact int
			mutual, isBot, verified, deleted, group, channel  int
			forum, support, premium, scam, fake               int
		)
		if err := rows.Scan(
			&kind, &id, &accessHash, &title, &first, &last, &username,
			&phone, &about, &note, &langCode, &inviteLink, &date, &version, &members, &lastSeen,
			&photoID, &photoDCID, &photoStripped, &photoHasVideo, &online, &blocked,
			&isSelf, &isContact, &mutual, &isBot, &verified, &deleted,
			&group, &channel, &forum, &support, &premium, &scam, &fake,
		); err != nil {
			return nil, err
		}
		key := peerKey(kind, id)
		if key == "" {
			continue
		}
		p := &model.Peer{
			Key:           key,
			Kind:          key.Kind(),
			ID:            id,
			AccessHash:    accessHash,
			Title:         title,
			FirstName:     first,
			LastName:      last,
			Username:      username,
			Phone:         phone,
			Bio:           about,
			Note:          note,
			LangCode:      langCode,
			InviteLink:    inviteLink,
			Date:          date,
			Version:       version,
			Members:       members,
			PhotoID:       photoID,
			PhotoDCID:     photoDCID,
			PhotoStripped: photoStripped,
			PhotoHasVideo: photoHasVideo != 0,
			Online:        online != 0,
			Blocked:       blocked != 0,
			IsSelf:        isSelf != 0,
			IsContact:     isContact != 0,
			MutualContact: mutual != 0,
			IsBot:         isBot != 0,
			IsVerified:    verified != 0,
			IsDeleted:     deleted != 0,
			IsGroup:       group != 0,
			IsChannel:     channel != 0,
			IsForum:       forum != 0,
			IsSupport:     support != 0,
			IsPremium:     premium != 0,
			IsScam:        scam != 0,
			IsFake:        fake != 0,
			Sig:           ui.NewSignal(0),
		}
		if lastSeen > 0 {
			p.LastSeen = time.Unix(int64(lastSeen), 0)
		}
		peers = append(peers, p)
		byKey[[2]int64{int64(kind), id}] = p
		if kind == 1 || kind == 4 {
			users[id] = p
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if err := loadUsernames(ctx, db, byKey); err != nil {
		return nil, err
	}
	if err := loadContacts(ctx, db, users); err != nil {
		return nil, err
	}
	return peers, nil
}

func loadUsernames(ctx context.Context, db *sql.DB, peers map[[2]int64]*model.Peer) error {
	rows, err := db.QueryContext(ctx, `SELECT peer_kind, peer_id, username FROM peer_usernames ORDER BY username`)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var kind int
		var id int64
		var username string
		if err := rows.Scan(&kind, &id, &username); err != nil {
			return err
		}
		if p := peers[[2]int64{int64(kind), id}]; p != nil {
			p.Usernames = append(p.Usernames, username)
		}
	}
	return rows.Err()
}

func loadContacts(ctx context.Context, db *sql.DB, peers map[int64]*model.Peer) error {
	rows, err := db.QueryContext(ctx, `SELECT user_id, mutual, phone FROM contacts`)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var id int64
		var mutual int
		var phone string
		if err := rows.Scan(&id, &mutual, &phone); err != nil {
			return err
		}
		if p := peers[id]; p != nil {
			p.IsContact = true
			p.MutualContact = mutual != 0
			if p.Phone == "" {
				p.Phone = phone
			}
		}
	}
	return rows.Err()
}

func loadDialogs(ctx context.Context, db *sql.DB, peers []*model.Peer) ([]*model.Dialog, error) {
	byKey := make(map[[2]int64]*model.Peer, len(peers))
	for _, p := range peers {
		byKey[[2]int64{int64(peerKind(p.Key)), p.ID}] = p
	}
	rows, err := db.QueryContext(ctx, `
SELECT peer_kind, peer_id, folder_id, pinned, unread_count, unread_mentions,
       unread_reactions, unread_poll_votes, read_inbox_max_id, read_outbox_max_id,
       top_message_id, last_message_date, last_message_text, last_message_sender,
       last_message_out, last_message_kind, muted_until, notify_silent, notify_previews,
       notify_sound, ttl_period
FROM dialogs`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var dialogs []*model.Dialog
	for rows.Next() {
		var (
			kind, folder, pinned, unread, mentions   int
			id                                       int64
			reactions, pollVotes                     int
			readIn, readOut, top, lastDate           int
			mutedUntil, silent, previews, sound, ttl int
			lastOut                                  int
			lastText, lastSender, lastKind           string
		)
		if err := rows.Scan(
			&kind, &id, &folder, &pinned, &unread, &mentions,
			&reactions, &pollVotes, &readIn, &readOut,
			&top, &lastDate, &lastText, &lastSender,
			&lastOut, &lastKind, &mutedUntil, &silent, &previews,
			&sound, &ttl,
		); err != nil {
			return nil, err
		}
		p := byKey[[2]int64{int64(kind), id}]
		if p == nil {
			continue
		}
		d := model.NewDialog(p)
		d.FolderID = folder
		d.Pinned = pinned != 0
		d.Unread = unread
		d.Mentions = mentions
		d.UnreadReactions = reactions
		d.UnreadPollVotes = pollVotes
		d.ReadInboxMaxID = readIn
		d.ReadOutboxMaxID = readOut
		d.TopMessageID = top
		if lastDate > 0 {
			d.LastDate = time.Unix(int64(lastDate), 0)
		}
		d.LastText = lastText
		d.LastSender = lastSender
		d.LastOut = lastOut != 0
		d.LastKind = lastKind
		d.Muted = mutedUntil > int(time.Now().Unix())
		if mutedUntil > 0 {
			d.MuteUntil = time.Unix(int64(mutedUntil), 0)
		}
		d.NotifySilent = silent != 0
		d.ShowPreviews = previews != 0
		d.NotifySound = sound != 0
		d.TTLPeriod = ttl
		dialogs = append(dialogs, d)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if err := loadDrafts(ctx, db, dialogs); err != nil {
		return nil, err
	}
	sort.SliceStable(dialogs, func(i, j int) bool {
		if dialogs[i].Pinned != dialogs[j].Pinned {
			return dialogs[i].Pinned
		}
		if !dialogs[i].LastDate.Equal(dialogs[j].LastDate) {
			return dialogs[i].LastDate.After(dialogs[j].LastDate)
		}
		return dialogs[i].TopMessageID > dialogs[j].TopMessageID
	})
	return dialogs, nil
}

func loadDrafts(ctx context.Context, db *sql.DB, dialogs []*model.Dialog) error {
	byKey := make(map[[2]int64]*model.Dialog, len(dialogs))
	for _, d := range dialogs {
		byKey[[2]int64{int64(peerKind(d.Peer.Key)), d.Peer.ID}] = d
	}
	rows, err := db.QueryContext(ctx, `SELECT peer_kind, peer_id, text, entities_json, reply_to_id FROM drafts`)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var kind int
		var id int64
		var text, entitiesJSON string
		var reply int
		if err := rows.Scan(&kind, &id, &text, &entitiesJSON, &reply); err != nil {
			return err
		}
		d := byKey[[2]int64{int64(kind), id}]
		if d == nil {
			continue
		}
		d.Draft = text
		d.DraftReplyTo = reply
		_ = json.Unmarshal([]byte(entitiesJSON), &d.DraftEntities)
	}
	return rows.Err()
}

func (s *Store) LoadMessages(ctx context.Context, peer model.PeerKey, limit int) ([]*model.Message, error) {
	if limit <= 0 {
		limit = 100
	}
	kind := peerKind(peer)
	rows, err := s.db.QueryContext(ctx, `
SELECT msg_id, from_kind, from_id, date, text, is_out, reply_to_msg_id,
       edit_date, pinned, views, forwards, fwd_from, post_author, grouped_id,
       service, service_kind, service_text, service_action_json, ttl_period, state, random_id, reactions_json,
       translation, translation_lang, translation_shown
FROM messages
WHERE peer_kind = ? AND peer_id = ?
ORDER BY date DESC, msg_id DESC
LIMIT ?`, kind, peer.ID(), limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	messages := make([]*model.Message, 0, limit)
	for rows.Next() {
		m := model.NewMessage()
		var date, editDate, fromKind, state int
		var fromID int64
		var replyID, pinned, views, forwards, ttl int
		var grouped int64
		var out, serviceFlag int
		var randomID int64
		var text, fwdFrom, postAuthor, serviceKind, serviceText, serviceActionJSON, reactionsJSON string
		var translation, translationLang string
		var translationShown int
		if err := rows.Scan(
			&m.ID, &fromKind, &fromID, &date, &text, &out, &replyID,
			&editDate, &pinned, &views, &forwards, &fwdFrom, &postAuthor, &grouped,
			&serviceFlag, &serviceKind, &serviceText, &serviceActionJSON, &ttl, &state, &randomID, &reactionsJSON,
			&translation, &translationLang, &translationShown,
		); err != nil {
			return nil, err
		}
		m.Peer = peer
		m.From = peerKey(fromKind, fromID)
		m.Date = time.Unix(int64(date), 0)
		m.Text = text
		m.Out = out != 0
		m.ReplyToID = replyID
		if editDate > 0 {
			m.EditDate = time.Unix(int64(editDate), 0)
		}
		m.Pinned = pinned != 0
		m.Views = views
		m.Forwards = forwards
		m.FwdFrom = fwdFrom
		m.PostAuthor = postAuthor
		m.GroupedID = grouped
		m.Service = serviceFlag != 0
		m.ServiceKind = serviceKind
		m.ServiceText = serviceText
		if serviceActionJSON != "" {
			_ = json.Unmarshal([]byte(serviceActionJSON), &m.ServiceAction)
		}
		m.TTLPeriod = ttl
		m.State = model.MessageState(state)
		m.RandomID = randomID
		m.Reactions = unmarshalReactions(reactionsJSON)
		m.Translation = translation
		m.TranslationLang = translationLang
		m.ShowTranslation = translationShown != 0
		messages = append(messages, m)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for i, j := 0, len(messages)-1; i < j; i, j = i+1, j-1 {
		messages[i], messages[j] = messages[j], messages[i]
	}
	if len(messages) == 0 {
		return messages, nil
	}
	minID, maxID := messages[0].ID, messages[0].ID
	byID := make(map[int]*model.Message, len(messages))
	for _, m := range messages {
		byID[m.ID] = m
		if m.ID < minID {
			minID = m.ID
		}
		if m.ID > maxID {
			maxID = m.ID
		}
	}
	if err := loadMessageEntities(ctx, s.db, peer, minID, maxID, byID); err != nil {
		return nil, err
	}
	if err := loadMessageMedia(ctx, s.db, peer, minID, maxID, byID); err != nil {
		return nil, err
	}
	var readOut int
	_ = s.db.QueryRowContext(ctx,
		`SELECT read_outbox_max_id FROM dialogs WHERE peer_kind = ? AND peer_id = ?`,
		kind, peer.ID(),
	).Scan(&readOut)
	if readOut > 0 {
		for _, m := range messages {
			if m.Out && m.ID <= readOut {
				m.State = model.StateRead
			}
		}
	}
	return messages, nil
}

func loadMessageEntities(ctx context.Context, db *sql.DB, peer model.PeerKey, minID, maxID int, messages map[int]*model.Message) error {
	rows, err := db.QueryContext(ctx, `
SELECT msg_id, entity_kind, offset, length, url, user_id
FROM message_entities
WHERE peer_kind = ? AND peer_id = ? AND msg_id >= ? AND msg_id <= ?
ORDER BY msg_id, entity_index`,
		peerKind(peer), peer.ID(), minID, maxID,
	)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var id, kind, offset, length int
		var url string
		var userID int64
		if err := rows.Scan(&id, &kind, &offset, &length, &url, &userID); err != nil {
			return err
		}
		if m := messages[id]; m != nil {
			m.Entities = append(m.Entities, model.Entity{
				Kind:   model.EntityKind(kind),
				Offset: offset,
				Length: length,
				URL:    url,
				UserID: userID,
			})
		}
	}
	return rows.Err()
}

func loadMessageMedia(ctx context.Context, db *sql.DB, peer model.PeerKey, minID, maxID int, messages map[int]*model.Message) error {
	rows, err := db.QueryContext(ctx, `
SELECT mm.msg_id, mm.media_kind, mm.photo_id, mm.document_id,
       mm.location_thumb_size, mm.thumb_size, mm.width, mm.height, mm.duration,
       mm.waveform, mm.file_name, mm.mime_type, mm.size, mm.title, mm.description, mm.site_name,
       mm.url, mm.webpage_type, mm.author,
       mm.dice_value, mm.dice_emoticon, mm.game_id, mm.game_access_hash, mm.game_short_name,
       mm.invoice_currency, mm.invoice_total, mm.invoice_receipt_id, mm.invoice_test, mm.invoice_shipping,
       mm.giveaway_quantity, mm.giveaway_months, mm.giveaway_stars, mm.giveaway_until,
       mm.giveaway_winners, mm.giveaway_unclaimed, mm.giveaway_refunded, mm.giveaway_only_new,
       mm.story_peer, mm.story_id, mm.story_mention, mm.spoiler,
       mm.paid_stars, mm.paid_count, mm.paid_unlocked,
       p.access_hash, p.file_reference, p.dc_id, p.width, p.height,
       d.access_hash, d.file_reference, d.dc_id, d.width, d.height
FROM message_media mm
LEFT JOIN photos p ON p.photo_id = mm.photo_id AND mm.photo_id != 0
LEFT JOIN documents d ON d.document_id = mm.document_id AND mm.document_id != 0
WHERE mm.peer_kind = ? AND mm.peer_id = ? AND mm.msg_id >= ? AND mm.msg_id <= ?`,
		peerKind(peer), peer.ID(), minID, maxID,
	)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var (
			id, kind                              int
			photoID, documentID                   int64
			locationThumb, thumb                  string
			width, height, duration, size         int
			fileName, mimeType, title, desc, site string
			webURL, webType, author               string
			diceEmoticon, gameShortName           string
			diceValue                             int
			gameID, gameAccessHash                int64
			invoiceCurrency                       string
			invoiceTotal, invoiceReceipt          int64
			invoiceTest, invoiceShipping          int
			giveawayQuantity, giveawayMonths      int
			giveawayStars, giveawayUntil          int64
			giveawayWinners, giveawayUnclaimed    int
			giveawayRefunded, giveawayOnlyNew     int
			storyPeer                             string
			storyID, storyMention                 int
			spoiler                               int
			paidStars                             int64
			paidCount, paidUnlocked               int
			waveform                              []byte
			photoAccess, photoDC, pW, pH          sql.NullInt64
			photoRef                              []byte
			docAccess, docDC, dW, dH              sql.NullInt64
			docRef                                []byte
		)
		if err := rows.Scan(
			&id, &kind, &photoID, &documentID,
			&locationThumb, &thumb, &width, &height, &duration, &waveform,
			&fileName, &mimeType, &size, &title, &desc, &site,
			&webURL, &webType, &author,
			&diceValue, &diceEmoticon, &gameID, &gameAccessHash, &gameShortName,
			&invoiceCurrency, &invoiceTotal, &invoiceReceipt, &invoiceTest, &invoiceShipping,
			&giveawayQuantity, &giveawayMonths, &giveawayStars, &giveawayUntil,
			&giveawayWinners, &giveawayUnclaimed, &giveawayRefunded, &giveawayOnlyNew,
			&storyPeer, &storyID, &storyMention, &spoiler,
			&paidStars, &paidCount, &paidUnlocked,
			&photoAccess, &photoRef, &photoDC, &pW, &pH,
			&docAccess, &docRef, &docDC, &dW, &dH,
		); err != nil {
			return err
		}
		m := messages[id]
		if m == nil {
			continue
		}
		media := model.Media{
			Kind:              model.MediaKind(kind),
			FileName:          fileName,
			MimeType:          mimeType,
			Size:              int64(size),
			Width:             width,
			Height:            height,
			Duration:          duration,
			Waveform:          waveform,
			Title:             title,
			Description:       desc,
			SiteName:          site,
			URL:               webURL,
			WebPageType:       webType,
			Author:            author,
			DiceValue:         diceValue,
			DiceEmoticon:      diceEmoticon,
			GameID:            gameID,
			GameAccessHash:    gameAccessHash,
			GameShortName:     gameShortName,
			Currency:          invoiceCurrency,
			TotalAmount:       invoiceTotal,
			ReceiptMsgID:      int(invoiceReceipt),
			InvoiceTest:       invoiceTest != 0,
			ShippingRequested: invoiceShipping != 0,
			GiveawayQuantity:  giveawayQuantity,
			GiveawayMonths:    giveawayMonths,
			GiveawayStars:     giveawayStars,
			GiveawayUntil:     timeFromUnix(giveawayUntil),
			GiveawayWinners:   giveawayWinners,
			GiveawayUnclaimed: giveawayUnclaimed,
			GiveawayRefunded:  giveawayRefunded != 0,
			GiveawayOnlyNew:   giveawayOnlyNew != 0,
			StoryPeer:         model.PeerKey(storyPeer),
			StoryID:           storyID,
			StoryMention:      storyMention != 0,
			Spoiler:           spoiler != 0,
			PaidStars:         paidStars,
			PaidCount:         paidCount,
			PaidUnlocked:      paidUnlocked != 0,
		}
		if photoID != 0 {
			media.Location = model.MediaLocation{
				Kind:          model.LocationPhoto,
				PhotoID:       photoID,
				AccessHash:    photoAccess.Int64,
				FileReference: photoRef,
				ThumbSize:     locationThumb,
				DCID:          int(photoDC.Int64),
			}
			if thumb != "" {
				media.Thumb = model.MediaLocation{
					Kind:          model.LocationPhoto,
					PhotoID:       photoID,
					AccessHash:    photoAccess.Int64,
					FileReference: photoRef,
					ThumbSize:     thumb,
					DCID:          int(photoDC.Int64),
				}
			}
		} else if documentID != 0 {
			media.Location = model.MediaLocation{
				Kind:          model.LocationDocument,
				PhotoID:       documentID,
				AccessHash:    docAccess.Int64,
				FileReference: docRef,
				DCID:          int(docDC.Int64),
			}
			if thumb != "" {
				media.Thumb = model.MediaLocation{
					Kind:          model.LocationDocument,
					PhotoID:       documentID,
					AccessHash:    docAccess.Int64,
					FileReference: docRef,
					ThumbSize:     thumb,
					DCID:          int(docDC.Int64),
				}
			}
		}
		m.Media = media
	}
	return rows.Err()
}

func timeFromUnix(value int64) time.Time {
	if value <= 0 {
		return time.Time{}
	}
	return time.Unix(value, 0)
}

func (s *Store) LoadTopics(peer model.PeerKey) ([]model.Topic, bool) {
	if s == nil || peerKind(peer) == 0 {
		return nil, false
	}
	rows, err := s.db.Query(
		`SELECT topic_id, title, icon_color, icon_emoji_id, closed, pinned, unread, top_message
		 FROM topics WHERE peer_kind = ? AND peer_id = ? ORDER BY position, topic_id`,
		peerKind(peer), peer.ID(),
	)
	if err != nil {
		return nil, false
	}
	defer rows.Close()
	var topics []model.Topic
	for rows.Next() {
		var (
			topic          model.Topic
			closed, pinned int
		)
		if err := rows.Scan(&topic.ID, &topic.Title, &topic.IconColor, &topic.IconEmojiID,
			&closed, &pinned, &topic.Unread, &topic.TopMessage); err != nil {
			return nil, false
		}
		topic.Closed = closed != 0
		topic.Pinned = pinned != 0
		topics = append(topics, topic)
	}
	if rows.Err() != nil {
		return nil, false
	}
	return topics, len(topics) > 0
}
