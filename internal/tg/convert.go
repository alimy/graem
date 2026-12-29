package tg

import (
	"fmt"
	"strings"
	"time"

	"github.com/gotd/td/tg"

	"github.com/alimy/graem/internal/model"
)

type entitySet struct {
	users    map[int64]*tg.User
	chats    map[int64]*tg.Chat
	channels map[int64]*tg.Channel
}

func newEntitySet(count int) entitySet {
	return entitySet{
		users:    make(map[int64]*tg.User, count),
		chats:    make(map[int64]*tg.Chat, count),
		channels: make(map[int64]*tg.Channel, count),
	}
}

func (e entitySet) absorb(classes ...any) entitySet {
	for _, class := range classes {
		switch v := class.(type) {
		case []tg.UserClass:
			for _, u := range v {
				if user, ok := u.(*tg.User); ok {
					e.users[user.ID] = user
				}
			}
		case []tg.ChatClass:
			for _, c := range v {
				switch chat := c.(type) {
				case *tg.Chat:
					e.chats[chat.ID] = chat
				case *tg.Channel:
					e.channels[chat.ID] = chat
				}
			}
		case tg.Entities:
			for _, u := range v.Users {
				e.users[u.ID] = u
			}
			for _, ch := range v.Chats {
				e.chats[ch.ID] = ch
			}
			for _, ch := range v.Channels {
				e.channels[ch.ID] = ch
			}
		}
	}
	return e
}

func keyFromPeer(p tg.PeerClass) model.PeerKey {
	switch v := p.(type) {
	case *tg.PeerUser:
		return model.UserKey(v.UserID)
	case *tg.PeerChat:
		return model.ChatKey(v.ChatID)
	case *tg.PeerChannel:
		return model.ChannelKey(v.ChannelID)
	default:
		return ""
	}
}

func keyFromDialogPeer(p tg.DialogPeerClass) model.PeerKey {
	switch v := p.(type) {
	case *tg.DialogPeer:
		return keyFromPeer(v.Peer)
	default:
		return ""
	}
}

func keyFromNotifyPeer(p tg.NotifyPeerClass) model.PeerKey {
	switch v := p.(type) {
	case *tg.NotifyPeer:
		return keyFromPeer(v.Peer)
	default:
		return ""
	}
}

func notifySettingsFrom(s tg.PeerNotifySettings) model.NotifySettings {
	out := model.NotifySettings{ShowPreviews: true, Sound: true}
	if s.Flags.Has(0) {
		out.ShowPreviews = s.ShowPreviews
	}
	if s.Flags.Has(2) {
		until := time.Unix(int64(s.MuteUntil), 0)
		if until.After(time.Now()) {
			out.MuteUntil = until
		}
	}
	if sound, ok := s.GetOtherSound(); ok {
		if _, none := sound.(*tg.NotificationSoundNone); none {
			out.Sound = false
		}
	}
	return out
}

func peerFromUser(u *tg.User) *model.Peer {
	if u == nil {
		return nil
	}
	name := strings.TrimSpace(strings.TrimSpace(u.FirstName) + " " + strings.TrimSpace(u.LastName))
	if name == "" {
		name = u.Username
	}
	if name == "" {
		name = "Deleted account"
	}
	p := &model.Peer{
		Key:           model.UserKey(u.ID),
		Kind:          model.PeerUser,
		ID:            u.ID,
		AccessHash:    u.AccessHash,
		Title:         name,
		Username:      u.Username,
		Phone:         u.Phone,
		IsBot:         u.Bot,
		IsSelf:        u.Self,
		IsVerified:    u.Verified,
		IsDeleted:     u.Deleted,
		IsContact:     u.Contact,
		MutualContact: u.MutualContact,
		IsSupport:     u.Support,
		IsPremium:     u.Premium,
		IsScam:        u.Scam,
		IsFake:        u.Fake,
		LangCode:      u.LangCode,
	}
	for _, username := range u.Usernames {
		if username.Username != "" {
			p.Usernames = append(p.Usernames, username.Username)
		}
	}
	switch photo := u.Photo.(type) {
	case *tg.UserProfilePhoto:
		p.PhotoID = photo.PhotoID
		p.PhotoDCID = photo.DCID
		p.PhotoHasVideo = photo.HasVideo
		p.PhotoStripped = append([]byte(nil), photo.StrippedThumb...)
	case *tg.UserProfilePhotoEmpty:
	}
	applyUserStatus(p, u.Status)
	return p
}

func applyUserStatus(p *model.Peer, status tg.UserStatusClass) {
	switch v := status.(type) {
	case *tg.UserStatusOnline:
		p.Online = true
		p.LastSeen = time.Unix(int64(v.Expires), 0)
	case *tg.UserStatusOffline:
		p.Online = false
		p.LastSeen = time.Unix(int64(v.WasOnline), 0)
	case *tg.UserStatusRecently:
		p.Online = false
	case *tg.UserStatusLastWeek:
		p.Online = false
	case *tg.UserStatusLastMonth:
		p.Online = false
	}
}

func peerFromChat(ch *tg.Chat) *model.Peer {
	if ch == nil {
		return nil
	}
	p := &model.Peer{
		Key:       model.ChatKey(ch.ID),
		Kind:      model.PeerChat,
		ID:        ch.ID,
		Title:     ch.Title,
		Members:   ch.ParticipantsCount,
		IsGroup:   true,
		IsDeleted: ch.Deactivated,
		Date:      ch.Date,
		Version:   ch.Version,
	}
	switch photo := ch.Photo.(type) {
	case *tg.ChatPhoto:
		p.PhotoID = photo.PhotoID
		p.PhotoDCID = photo.DCID
		p.PhotoHasVideo = photo.HasVideo
		p.PhotoStripped = append([]byte(nil), photo.StrippedThumb...)
	case *tg.ChatPhotoEmpty:
	}
	return p
}

func peerFromChannel(ch *tg.Channel) *model.Peer {
	if ch == nil {
		return nil
	}
	p := &model.Peer{
		Key:        model.ChannelKey(ch.ID),
		Kind:       model.PeerChannel,
		ID:         ch.ID,
		AccessHash: ch.AccessHash,
		Title:      ch.Title,
		Username:   ch.Username,
		Members:    ch.ParticipantsCount,
		IsVerified: ch.Verified,
		IsGroup:    ch.Megagroup,
		IsChannel:  ch.Broadcast,
		IsDeleted:  ch.Left,
		IsForum:    ch.Forum,
		Date:       ch.Date,
	}
	for _, username := range ch.Usernames {
		if username.Username != "" {
			p.Usernames = append(p.Usernames, username.Username)
		}
	}
	switch photo := ch.Photo.(type) {
	case *tg.ChatPhoto:
		p.PhotoID = photo.PhotoID
		p.PhotoDCID = photo.DCID
		p.PhotoHasVideo = photo.HasVideo
		p.PhotoStripped = append([]byte(nil), photo.StrippedThumb...)
	case *tg.ChatPhotoEmpty:
	}
	return p
}

func (c *Client) rememberPeer(p *model.Peer) {
	if p == nil || p.Key == "" {
		return
	}
	c.peerMu.Lock()
	c.peers[p.Key] = p
	c.peerMu.Unlock()
}

func (c *Client) cachedPeer(key model.PeerKey) *model.Peer {
	c.peerMu.RLock()
	defer c.peerMu.RUnlock()
	return c.peers[key]
}

func (c *Client) peersFromEntities(e tg.Entities) []*model.Peer {
	es := newEntitySet(0).absorb(e)
	var out []*model.Peer
	for _, u := range es.users {
		p := peerFromUser(u)
		c.rememberPeer(p)
		out = append(out, p)
	}
	for _, ch := range es.chats {
		p := peerFromChat(ch)
		c.rememberPeer(p)
		out = append(out, p)
	}
	for _, ch := range es.channels {
		p := peerFromChannel(ch)
		c.rememberPeer(p)
		out = append(out, p)
	}
	return out
}

func (c *Client) peerRef(key model.PeerKey, es entitySet) *model.Peer {
	if key == "" {
		return nil
	}
	switch key.Kind() {
	case model.PeerUser:
		if u, ok := es.users[key.ID()]; ok {
			p := peerFromUser(u)
			c.rememberPeer(p)
			return p
		}
	case model.PeerChat:
		if ch, ok := es.chats[key.ID()]; ok {
			p := peerFromChat(ch)
			c.rememberPeer(p)
			return p
		}
	case model.PeerChannel:
		if ch, ok := es.channels[key.ID()]; ok {
			p := peerFromChannel(ch)
			c.rememberPeer(p)
			return p
		}
	}
	if p := c.cachedPeer(key); p != nil {
		return p
	}
	p := &model.Peer{Key: key, Kind: key.Kind(), ID: key.ID()}
	c.rememberPeer(p)
	return p
}

func (c *Client) peerFromClass(p tg.PeerClass, es entitySet) *model.Peer {
	return c.peerRef(keyFromPeer(p), es)
}

func inputPeer(p *model.Peer) (tg.InputPeerClass, error) {
	if p == nil {
		return nil, fmt.Errorf("no peer")
	}
	switch p.Kind {
	case model.PeerSelf:
		return &tg.InputPeerSelf{}, nil
	case model.PeerUser:
		if p.IsSelf {
			return &tg.InputPeerSelf{}, nil
		}
		if p.AccessHash == 0 {
			return nil, fmt.Errorf("user %d has no access hash", p.ID)
		}
		return &tg.InputPeerUser{UserID: p.ID, AccessHash: p.AccessHash}, nil
	case model.PeerChat:
		return &tg.InputPeerChat{ChatID: p.ID}, nil
	case model.PeerChannel:
		if p.AccessHash == 0 {
			return nil, fmt.Errorf("channel %d has no access hash", p.ID)
		}
		return &tg.InputPeerChannel{ChannelID: p.ID, AccessHash: p.AccessHash}, nil
	default:
		return nil, fmt.Errorf("unknown peer kind %d", p.Kind)
	}
}

func inputChannel(p *model.Peer) (tg.InputChannelClass, error) {
	if p == nil || p.Kind != model.PeerChannel {
		return nil, fmt.Errorf("peer is not a channel")
	}
	return &tg.InputChannel{ChannelID: p.ID, AccessHash: p.AccessHash}, nil
}

func inputUser(p *model.Peer) (tg.InputUserClass, error) {
	if p == nil || p.Kind != model.PeerUser {
		return nil, fmt.Errorf("peer is not a user")
	}
	if p.IsSelf {
		return &tg.InputUserSelf{}, nil
	}
	return &tg.InputUser{UserID: p.ID, AccessHash: p.AccessHash}, nil
}

func (c *Client) parseMessage(mc tg.MessageClass, es entitySet) *model.Message {
	switch v := mc.(type) {
	case *tg.Message:
		return c.parseUserMessage(v, es)
	case *tg.MessageService:
		return c.parseServiceMessage(v, es)
	default:
		return nil
	}
}

func (c *Client) parseUserMessage(m *tg.Message, es entitySet) *model.Message {
	if m == nil {
		return nil
	}
	peerKey := keyFromPeer(m.PeerID)
	if peerKey == "" {
		return nil
	}
	fromKey := keyFromPeer(m.FromID)
	if fromKey == "" && m.Post {
		fromKey = peerKey
	}
	msg := model.NewMessage()
	msg.ID = m.ID
	msg.Peer = peerKey
	msg.From = fromKey
	msg.Date = time.Unix(int64(m.Date), 0)
	msg.Text = m.Message
	msg.Out = m.Out
	msg.Pinned = m.Pinned
	msg.GroupedID = m.GroupedID
	msg.TTLPeriod = m.TTLPeriod
	msg.State = model.StateSent
	if m.Out {
		msg.State = model.StateSent
	}
	msg.Entities = parseEntities(m.Entities)
	if reactions, ok := m.GetReactions(); ok {
		msg.Reactions = parseReactions(reactions)
	}
	if header, ok := m.ReplyTo.(*tg.MessageReplyHeader); ok {
		msg.ReplyToID = header.ReplyToMsgID
		msg.TopicID = replyTopicID(header)
	}
	if repeat, ok := m.GetScheduleRepeatPeriod(); ok {
		msg.RepeatPeriod = repeat
	}
	if m.EditDate > 0 {
		msg.EditDate = time.Unix(int64(m.EditDate), 0)
	}
	msg.Views = m.Views
	if m.FwdFrom.FromID != nil || m.FwdFrom.FromName != "" || m.FwdFrom.SavedFromPeer != nil {
		msg.FwdFrom = forwardName(m.FwdFrom, c, es)
	}
	if m.PostAuthor != "" {
		msg.PostAuthor = m.PostAuthor
	}
	if m.Media != nil {
		msg.Media = c.parseMedia(m.Media, es)
	}
	return msg
}

func parseReactions(reactions tg.MessageReactions) []model.MessageReaction {
	out := make([]model.MessageReaction, 0, len(reactions.Results))
	for _, count := range reactions.Results {
		if count.Count <= 0 {
			continue
		}
		reaction := model.MessageReaction{Count: count.Count}
		switch value := count.Reaction.(type) {
		case *tg.ReactionEmoji:
			reaction.Emoji = value.Emoticon
		case *tg.ReactionCustomEmoji:
			reaction.DocumentID = value.DocumentID
		}
		if reaction.Emoji == "" && reaction.DocumentID == 0 {
			continue
		}
		_, reaction.Chosen = count.GetChosenOrder()
		out = append(out, reaction)
	}
	return out
}

func forwardName(f tg.MessageFwdHeader, c *Client, es entitySet) string {
	if f.FromName != "" {
		return f.FromName
	}
	if f.FromID != nil {
		if p := c.peerFromClass(f.FromID, es); p != nil {
			return p.DisplayName()
		}
	}
	if f.SavedFromName != "" {
		return f.SavedFromName
	}
	return ""
}

func parseEntities(entities []tg.MessageEntityClass) []model.Entity {
	out := make([]model.Entity, 0, len(entities))
	for _, raw := range entities {
		if raw == nil {
			continue
		}
		offset, length := raw.GetOffset(), raw.GetLength()
		entity := model.Entity{Offset: offset, Length: length}
		switch v := raw.(type) {
		case *tg.MessageEntityBold:
			entity.Kind = model.EntityBold
		case *tg.MessageEntityItalic:
			entity.Kind = model.EntityItalic
		case *tg.MessageEntityUnderline:
			entity.Kind = model.EntityUnderline
		case *tg.MessageEntityStrike:
			entity.Kind = model.EntityStrike
		case *tg.MessageEntityCode:
			entity.Kind = model.EntityCode
		case *tg.MessageEntityPre:
			entity.Kind = model.EntityPre
		case *tg.MessageEntityBlockquote:
			entity.Kind = model.EntityBlockquote
		case *tg.MessageEntitySpoiler:
			entity.Kind = model.EntitySpoiler
		case *tg.MessageEntityTextURL:
			entity.Kind = model.EntityLink
			entity.URL = v.URL
		case *tg.MessageEntityURL:
			entity.Kind = model.EntityLink
		case *tg.MessageEntityMention:
			entity.Kind = model.EntityMention
		case *tg.MessageEntityHashtag:
			entity.Kind = model.EntityHashtag
		case *tg.MessageEntityEmail:
			entity.Kind = model.EntityEmail
		case *tg.MessageEntityPhone:
			entity.Kind = model.EntityPhone
		case *tg.MessageEntityMentionName:
			entity.Kind = model.EntityMention
			entity.UserID = v.UserID
		case *tg.MessageEntityCustomEmoji:
			entity.Kind = model.EntityCustomEmoji
			entity.UserID = v.DocumentID
		default:
			continue
		}
		out = append(out, entity)
	}
	return out
}

func (c *Client) parseServiceMessage(m *tg.MessageService, es entitySet) *model.Message {
	if m == nil {
		return nil
	}
	peerKey := keyFromPeer(m.PeerID)
	if peerKey == "" {
		return nil
	}
	msg := model.NewMessage()
	msg.ID = m.ID
	msg.Peer = peerKey
	msg.From = keyFromPeer(m.FromID)
	msg.Date = time.Unix(int64(m.Date), 0)
	msg.Out = m.Out
	msg.Service = true
	msg.State = model.StateSent
	msg.ServiceKind = fmt.Sprintf("%T", m.Action)
	msg.ServiceText = serviceText(m.Action, c, es)
	msg.ServiceAction = serviceAction(m.Action)
	c.rememberServiceActionPeers(msg, es)
	msg.TTLPeriod = m.TTLPeriod
	if header, ok := m.ReplyTo.(*tg.MessageReplyHeader); ok {
		msg.TopicID = replyTopicID(header)
	}
	return msg
}

func replyTopicID(header *tg.MessageReplyHeader) int {
	if header == nil || !header.ForumTopic {
		return 0
	}
	if top, ok := header.GetReplyToTopID(); ok && top > 0 {
		return top
	}
	if header.ReplyToMsgID > 0 {
		return header.ReplyToMsgID
	}
	return 0
}

func (c *Client) emitServiceActionPeers(messages []*model.Message) {
	if c.handler == nil {
		return
	}
	seen := make(map[model.PeerKey]bool, len(messages))
	var out []*model.Peer
	add := func(key model.PeerKey) {
		if key == "" || seen[key] {
			return
		}
		seen[key] = true
		peer := c.cachedPeer(key)
		if peer == nil || (peer.Title == "" && peer.Username == "" && peer.AccessHash == 0) {
			return
		}
		out = append(out, peer)
	}
	for _, msg := range messages {
		if msg == nil || !msg.Service {
			continue
		}
		add(msg.From)
		for _, key := range msg.ServiceAction.Users {
			add(key)
		}
		add(msg.ServiceAction.Target)
	}
	if len(out) > 0 {
		c.handler.OnPeers(out)
	}
}

func (c *Client) rememberServiceActionPeers(msg *model.Message, es entitySet) {
	if msg.From != "" {
		c.peerRef(msg.From, es)
	}
	for _, key := range msg.ServiceAction.Users {
		c.peerRef(key, es)
	}
	if msg.ServiceAction.Target != "" {
		c.peerRef(msg.ServiceAction.Target, es)
	}
}

func serviceAction(action tg.MessageActionClass) model.ServiceAction {
	result := model.ServiceAction{Kind: model.ServiceActionUnknown}
	userKeys := func(ids []int64) []model.PeerKey {
		out := make([]model.PeerKey, 0, len(ids))
		for _, id := range ids {
			if id != 0 {
				out = append(out, model.UserKey(id))
			}
		}
		return out
	}
	switch v := action.(type) {
	case *tg.MessageActionChatCreate:
		result.Kind = model.ServiceActionChatCreate
		result.Title = v.Title
		result.Users = userKeys(v.Users)
	case *tg.MessageActionChannelCreate:
		result.Kind = model.ServiceActionChannelCreate
		result.Title = v.Title
	case *tg.MessageActionChatEditTitle:
		result.Kind = model.ServiceActionChatEditTitle
		result.Title = v.Title
	case *tg.MessageActionChatAddUser:
		result.Kind = model.ServiceActionChatAddUser
		result.Users = userKeys(v.Users)
	case *tg.MessageActionChatDeleteUser:
		result.Kind = model.ServiceActionChatDeleteUser
		result.Users = userKeys([]int64{v.UserID})
	case *tg.MessageActionChatJoinedByLink:
		result.Kind = model.ServiceActionChatJoinedByLink
	case *tg.MessageActionChatJoinedByRequest:
		result.Kind = model.ServiceActionChatJoinedByRequest
	case *tg.MessageActionChatJoinedViaCommunity:
		result.Kind = model.ServiceActionChatJoinedViaCommunity
		result.Target = model.ChannelKey(v.CommunityID)
	case *tg.MessageActionChatMigrateTo:
		result.Kind = model.ServiceActionChatMigrateTo
		result.Target = model.ChannelKey(v.ChannelID)
	case *tg.MessageActionChannelMigrateFrom:
		result.Kind = model.ServiceActionChannelMigrateFrom
		result.Title = v.Title
		result.Target = model.ChatKey(v.ChatID)
	case *tg.MessageActionChatEditPhoto:
		result.Kind = model.ServiceActionChatEditPhoto
	case *tg.MessageActionChatDeletePhoto:
		result.Kind = model.ServiceActionChatDeletePhoto
	case *tg.MessageActionPinMessage:
		result.Kind = model.ServiceActionPinMessage
	case *tg.MessageActionHistoryClear:
		result.Kind = model.ServiceActionHistoryClear
	case *tg.MessageActionSetMessagesTTL:
		result.Kind = model.ServiceActionSetTTL
		result.Period = v.Period
	case *tg.MessageActionPhoneCall:
		result.Kind = model.ServiceActionPhoneCall
		result.CallVideo = v.Video
		result.CallDuration = v.Duration
		switch v.Reason.(type) {
		case *tg.PhoneCallDiscardReasonMissed:
			result.CallMissed = true
		case *tg.PhoneCallDiscardReasonBusy:
			result.CallBusy = true
		}
	case *tg.MessageActionGroupCall:
		result.Kind = model.ServiceActionGroupCall
		result.CallDuration = v.Duration
	case *tg.MessageActionGroupCallScheduled:
		result.Kind = model.ServiceActionGroupCallScheduled
		if v.ScheduleDate > 0 {
			result.ScheduleDate = time.Unix(int64(v.ScheduleDate), 0)
		}
	case *tg.MessageActionGiftPremium:
		result.Kind = model.ServiceActionGiftPremium
		result.GiftDays = v.Days
		result.GiftAmount = v.Amount
		result.GiftCurrency = v.Currency
	case *tg.MessageActionGiftStars:
		result.Kind = model.ServiceActionGiftStars
		result.GiftStars = v.Stars
		result.GiftAmount = v.Amount
		result.GiftCurrency = v.Currency
	case *tg.MessageActionGiftTon:
		result.Kind = model.ServiceActionGiftTon
		result.GiftAmount = v.CryptoAmount
		result.GiftCurrency = "TON"
	}
	return result
}

func serviceText(action tg.MessageActionClass, c *Client, es entitySet) string {
	name := func(id int64) string {
		if p := c.peerRef(model.UserKey(id), es); p != nil && p.Title != "" {
			return p.Title
		}
		return "a user"
	}
	switch v := action.(type) {
	case *tg.MessageActionChatCreate:
		return "created the group " + v.Title
	case *tg.MessageActionChannelCreate:
		return "created the channel " + v.Title
	case *tg.MessageActionChatEditTitle:
		return "changed the group name to " + v.Title
	case *tg.MessageActionChatAddUser:
		if len(v.Users) == 1 {
			return "added " + name(v.Users[0])
		}
		return "added members"
	case *tg.MessageActionChatDeleteUser:
		return "removed " + name(v.UserID)
	case *tg.MessageActionChatJoinedByLink:
		return "joined the group"
	case *tg.MessageActionPinMessage:
		return "pinned a message"
	case *tg.MessageActionHistoryClear:
		return "cleared the history"
	case *tg.MessageActionSetMessagesTTL:
		return fmt.Sprintf("set messages to auto-delete after %d seconds", v.Period)
	case *tg.MessageActionChatEditPhoto, *tg.MessageActionChatDeletePhoto:
		return "changed the group photo"
	case *tg.MessageActionPhoneCall:
		return "phone call"
	case *tg.MessageActionGroupCall:
		return "started a group call"
	case *tg.MessageActionGroupCallScheduled:
		return "scheduled a group call"
	default:
		return "Service message"
	}
}

func (c *Client) parseMedia(media tg.MessageMediaClass, es entitySet) model.Media {
	switch v := media.(type) {
	case *tg.MessageMediaPhoto:
		photo, ok := v.Photo.AsNotEmpty()
		if !ok {
			return model.Media{Kind: model.MediaPhoto, Spoiler: v.Spoiler}
		}
		w, h, thumb := photoSize(photo.Sizes)
		loc := model.MediaLocation{
			Kind:          model.LocationPhoto,
			PhotoID:       photo.ID,
			AccessHash:    photo.AccessHash,
			FileReference: append([]byte(nil), photo.FileReference...),
			ThumbSize:     thumb,
			DCID:          photo.DCID,
		}
		media := model.Media{Kind: model.MediaPhoto, Location: loc, Width: w, Height: h, Spoiler: v.Spoiler}
		if v.Spoiler {
			if small := photoThumbSize(photo.Sizes); small != "" {
				media.Thumb = model.MediaLocation{
					Kind:          model.LocationPhoto,
					PhotoID:       photo.ID,
					AccessHash:    photo.AccessHash,
					FileReference: append([]byte(nil), photo.FileReference...),
					ThumbSize:     small,
					DCID:          photo.DCID,
				}
			}
		}
		return media
	case *tg.MessageMediaDocument:
		doc, ok := v.Document.AsNotEmpty()
		if !ok {
			return model.Media{Kind: model.MediaFile, Spoiler: v.Spoiler}
		}
		m := model.Media{
			Kind:     mediaKind(doc, v),
			Spoiler:  v.Spoiler,
			FileName: fileName(doc),
			MimeType: doc.MimeType,
			Size:     doc.Size,
			Location: model.MediaLocation{
				Kind:          model.LocationDocument,
				AccessHash:    doc.AccessHash,
				FileReference: append([]byte(nil), doc.FileReference...),
				DCID:          doc.DCID,
			},
		}
		m.Location.PhotoID = doc.ID
		if w, h, thumb := documentThumb(doc.Thumbs); thumb != "" {
			m.Thumb = model.MediaLocation{
				Kind:          model.LocationDocument,
				PhotoID:       doc.ID,
				AccessHash:    doc.AccessHash,
				FileReference: append([]byte(nil), doc.FileReference...),
				ThumbSize:     thumb,
				DCID:          doc.DCID,
			}
			m.Width, m.Height = w, h
		}
		for _, attr := range doc.Attributes {
			switch a := attr.(type) {
			case *tg.DocumentAttributeFilename:
				m.FileName = a.FileName
			case *tg.DocumentAttributeImageSize:
				if m.Width == 0 {
					m.Width, m.Height = a.W, a.H
				}
			case *tg.DocumentAttributeVideo:
				m.Duration = int(a.Duration)
				if m.Width == 0 {
					m.Width, m.Height = a.W, a.H
				}
			case *tg.DocumentAttributeAudio:
				m.Duration = a.Duration
				m.Waveform = decodeWaveform(a.Waveform)
				m.Title = a.Title
				if a.Performer != "" {
					m.Title = strings.TrimSpace(a.Title + " — " + a.Performer)
				}
			case *tg.DocumentAttributeSticker:
				m.Kind = model.MediaSticker
			}
		}
		return m
	case *tg.MessageMediaWebPage:
		page, ok := v.Webpage.(*tg.WebPage)
		if !ok {
			return model.Media{Kind: model.MediaWebPage}
		}
		webPage := model.Media{
			Kind:        model.MediaWebPage,
			Title:       page.Title,
			Description: page.Description,
			SiteName:    page.SiteName,
			URL:         page.URL,
			WebPageType: page.Type,
			Author:      page.Author,
		}
		if page.Photo != nil {
			if photo, ok := page.Photo.AsNotEmpty(); ok {
				w, h, thumb := photoSize(photo.Sizes)
				webPage.Width, webPage.Height = w, h
				webPage.Location = model.MediaLocation{
					Kind:          model.LocationPhoto,
					PhotoID:       photo.ID,
					AccessHash:    photo.AccessHash,
					FileReference: append([]byte(nil), photo.FileReference...),
					ThumbSize:     thumb,
					DCID:          photo.DCID,
				}
				webPage.Thumb = webPage.Location
				webPage.Thumb.ThumbSize = thumb
			}
		} else if page.Document != nil {
			if doc, ok := page.Document.AsNotEmpty(); ok {
				webPage.MimeType = doc.MimeType
				webPage.Duration = int(page.Duration)
				if w, h, thumb := documentThumb(doc.Thumbs); thumb != "" {
					webPage.Width, webPage.Height = w, h
					webPage.Thumb = model.MediaLocation{
						Kind:          model.LocationDocument,
						PhotoID:       doc.ID,
						AccessHash:    doc.AccessHash,
						FileReference: append([]byte(nil), doc.FileReference...),
						ThumbSize:     thumb,
						DCID:          doc.DCID,
					}
				}
			}
		}
		return webPage
	case *tg.MessageMediaEmpty:
		return model.Media{}
	case *tg.MessageMediaUnsupported:
		return model.Media{Kind: model.MediaUnsupported}
	case *tg.MessageMediaGeo:
		return model.Media{Kind: model.MediaGeo, GeoLat: geoLat(v.Geo), GeoLong: geoLong(v.Geo)}
	case *tg.MessageMediaVenue:
		return model.Media{
			Kind: model.MediaVenue, GeoLat: geoLat(v.Geo), GeoLong: geoLong(v.Geo),
			VenueTitle: v.Title, VenueAddress: v.Address,
		}
	case *tg.MessageMediaContact:
		return model.Media{
			Kind:         model.MediaContact,
			ContactName:  strings.TrimSpace(v.FirstName + " " + v.LastName),
			ContactPhone: v.PhoneNumber,
		}
	case *tg.MessageMediaPoll:
		poll := pollFromTG(v.Poll, v.Results)
		return model.Media{Kind: model.MediaPoll, Poll: &poll}
	case *tg.MessageMediaToDo:
		todo := &model.TodoList{
			Title:             v.Todo.Title.Text,
			OthersCanAppend:   v.Todo.OthersCanAppend,
			OthersCanComplete: v.Todo.OthersCanComplete,
		}
		done := make(map[int]bool, len(v.Completions))
		for _, completion := range v.Completions {
			done[completion.ID] = true
		}
		for _, item := range v.Todo.List {
			todo.Items = append(todo.Items, model.TodoItem{
				ID: item.ID, Text: item.Title.Text, Done: done[item.ID],
			})
		}
		return model.Media{Kind: model.MediaTodo, Todo: todo}
	case *tg.MessageMediaDice:
		return model.Media{
			Kind:         model.MediaDice,
			DiceValue:    v.Value,
			DiceEmoticon: v.Emoticon,
		}
	case *tg.MessageMediaPaidMedia:
		paid := model.Media{
			Kind:      model.MediaPaidMedia,
			PaidStars: v.StarsAmount,
			PaidCount: len(v.ExtendedMedia),
		}
		for _, item := range v.ExtendedMedia {
			if _, ok := item.(*tg.MessageExtendedMedia); ok {
				paid.PaidUnlocked = true
				break
			}
		}
		return paid
	case *tg.MessageMediaStory:
		peerKey := keyFromPeer(v.Peer)
		if peerKey != "" {
			c.peerRef(peerKey, es)
		}
		return model.Media{
			Kind:         model.MediaStory,
			StoryPeer:    peerKey,
			StoryID:      v.ID,
			StoryMention: v.ViaMention,
		}
	case *tg.MessageMediaGiveaway:
		until := time.Time{}
		if v.UntilDate > 0 {
			until = time.Unix(int64(v.UntilDate), 0)
		}
		return model.Media{
			Kind:             model.MediaGiveaway,
			Description:      v.PrizeDescription,
			GiveawayQuantity: v.Quantity,
			GiveawayMonths:   v.Months,
			GiveawayStars:    v.Stars,
			GiveawayUntil:    until,
			GiveawayOnlyNew:  v.OnlyNewSubscribers,
		}
	case *tg.MessageMediaGiveawayResults:
		return model.Media{
			Kind:              model.MediaGiveawayResults,
			GiveawayWinners:   v.WinnersCount,
			GiveawayUnclaimed: v.UnclaimedCount,
			GiveawayRefunded:  v.Refunded,
			GiveawayMonths:    v.Months,
			GiveawayStars:     v.Stars,
		}
	case *tg.MessageMediaInvoice:
		return model.Media{
			Kind:              model.MediaInvoice,
			Title:             v.Title,
			Description:       v.Description,
			Currency:          v.Currency,
			TotalAmount:       v.TotalAmount,
			ReceiptMsgID:      v.ReceiptMsgID,
			InvoiceTest:       v.Test,
			ShippingRequested: v.ShippingAddressRequested,
		}
	case *tg.MessageMediaGame:
		game := v.Game
		media := model.Media{
			Kind:           model.MediaGame,
			Title:          game.Title,
			Description:    game.Description,
			GameID:         game.ID,
			GameAccessHash: game.AccessHash,
			GameShortName:  game.ShortName,
		}
		if game.Photo != nil {
			if photo, ok := game.Photo.AsNotEmpty(); ok {
				w, h, thumb := photoSize(photo.Sizes)
				media.Width, media.Height = w, h
				media.Location = model.MediaLocation{
					Kind:          model.LocationPhoto,
					PhotoID:       photo.ID,
					AccessHash:    photo.AccessHash,
					FileReference: append([]byte(nil), photo.FileReference...),
					ThumbSize:     thumb,
					DCID:          photo.DCID,
				}
				media.Thumb = media.Location
				media.Thumb.ThumbSize = thumb
			}
		}
		return media
	default:
		return model.Media{Kind: model.MediaUnsupported}
	}
}

func mediaKind(doc *tg.Document, media *tg.MessageMediaDocument) model.MediaKind {
	mime := strings.ToLower(doc.MimeType)
	if mime == "application/x-tgsticker" {
		return model.MediaSticker
	}
	if mime == "image/gif" || mime == "image/apng" {
		return model.MediaGif
	}
	if media != nil {
		if media.Voice {
			return model.MediaVoice
		}
		if media.Video || media.Round {
			return model.MediaVideo
		}
	}
	for _, attr := range doc.Attributes {
		switch a := attr.(type) {
		case *tg.DocumentAttributeSticker:
			return model.MediaSticker
		case *tg.DocumentAttributeVideo:
			return model.MediaVideo
		case *tg.DocumentAttributeAudio:
			if a.Voice {
				return model.MediaVoice
			}
			return model.MediaAudio
		}
	}
	if strings.HasPrefix(doc.MimeType, "image/") {
		return model.MediaFile
	}
	if strings.HasPrefix(doc.MimeType, "audio/") {
		return model.MediaAudio
	}
	if strings.HasPrefix(doc.MimeType, "video/") {
		return model.MediaVideo
	}
	return model.MediaFile
}

func fileName(doc *tg.Document) string {
	for _, attr := range doc.Attributes {
		if a, ok := attr.(*tg.DocumentAttributeFilename); ok {
			return a.FileName
		}
	}
	return ""
}

func photoSize(sizes []tg.PhotoSizeClass) (w, h int, thumb string) {
	best := -1
	for _, size := range sizes {
		var sw, sh int
		var st string
		switch v := size.(type) {
		case *tg.PhotoSize:
			sw, sh, st = v.W, v.H, v.Type
		case *tg.PhotoSizeProgressive:
			sw, sh, st = v.W, v.H, v.Type
		case *tg.PhotoCachedSize:
			sw, sh, st = v.W, v.H, v.Type
		case *tg.PhotoStrippedSize:
			continue
		default:
			continue
		}
		area := sw * sh
		if area > best && sw <= 1280 && sh <= 1280 {
			best, w, h, thumb = area, sw, sh, st
		}
	}
	if best < 0 {
		for _, size := range sizes {
			if v, ok := size.(*tg.PhotoSize); ok {
				return v.W, v.H, v.Type
			}
		}
	}
	return w, h, thumb
}

func photoThumbSize(sizes []tg.PhotoSizeClass) string {
	var (
		small, any      string
		smallArea, area int
	)
	for _, size := range sizes {
		var sw, sh int
		var st string
		switch v := size.(type) {
		case *tg.PhotoSize:
			sw, sh, st = v.W, v.H, v.Type
		case *tg.PhotoSizeProgressive:
			sw, sh, st = v.W, v.H, v.Type
		case *tg.PhotoCachedSize:
			sw, sh, st = v.W, v.H, v.Type
		default:
			continue
		}
		if sw <= 0 || sh <= 0 || st == "" {
			continue
		}
		current := sw * sh
		if any == "" || current < area {
			any, area = st, current
		}
		if sw <= 320 && sh <= 320 && (small == "" || current < smallArea) {
			small, smallArea = st, current
		}
	}
	if small != "" {
		return small
	}
	return any
}

func documentThumb(thumbs []tg.PhotoSizeClass) (w, h int, size string) {
	best := -1
	for _, thumb := range thumbs {
		var sw, sh int
		var st string
		switch v := thumb.(type) {
		case *tg.PhotoSize:
			sw, sh, st = v.W, v.H, v.Type
		case *tg.PhotoSizeProgressive:
			sw, sh, st = v.W, v.H, v.Type
		case *tg.PhotoCachedSize:
			sw, sh, st = v.W, v.H, v.Type
		case *tg.PhotoStrippedSize:
			continue
		default:
			continue
		}
		area := sw * sh
		if area > best && sw <= 800 && sh <= 800 {
			best, w, h, size = area, sw, sh, st
		}
	}
	return w, h, size
}

func geoLat(point tg.GeoPointClass) float64 {
	if p, ok := point.(*tg.GeoPoint); ok {
		return p.Lat
	}
	return 0
}

func geoLong(point tg.GeoPointClass) float64 {
	if p, ok := point.(*tg.GeoPoint); ok {
		return p.Long
	}
	return 0
}

func pollFromTG(poll tg.Poll, results tg.PollResults) model.Poll {
	out := model.Poll{
		ID:       poll.ID,
		Question: poll.Question.Text,
		Closed:   poll.Closed,
		Multiple: poll.MultipleChoice,
		Quiz:     poll.Quiz,
		Public:   poll.PublicVoters,
		Solution: results.Solution,
	}
	if total, ok := results.GetTotalVoters(); ok {
		out.Total = total
	}
	voters := make(map[string]tg.PollAnswerVoters, len(results.Results))
	for _, result := range results.Results {
		voters[string(result.Option)] = result
	}
	for _, raw := range poll.Answers {
		answer, ok := raw.(*tg.PollAnswer)
		if !ok {
			continue
		}
		entry := model.PollAnswer{Text: answer.Text.Text, Option: append([]byte(nil), answer.Option...)}
		if result, ok := voters[string(answer.Option)]; ok {
			entry.Voters = result.Voters
			entry.Chosen = result.Chosen
			entry.Correct = result.Correct
		}
		out.Answers = append(out.Answers, entry)
	}
	return out
}

func pollResultsFromTG(results tg.PollResults) model.Poll {
	out := model.Poll{Solution: results.Solution}
	if total, ok := results.GetTotalVoters(); ok {
		out.Total = total
	}
	for _, result := range results.Results {
		out.Answers = append(out.Answers, model.PollAnswer{
			Option:  append([]byte(nil), result.Option...),
			Voters:  result.Voters,
			Chosen:  result.Chosen,
			Correct: result.Correct,
		})
	}
	return out
}
