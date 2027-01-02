package tg

import (
	"fmt"
	"strings"
	"time"

	"github.com/alimy/graem/internal/model"
	"github.com/gotd/td/tg"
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
	if muted, ok := s.GetStoriesMuted(); ok {
		out.StoriesMuted = muted
		out.StoriesSet = muted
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
		IsCloseFriend: u.CloseFriend,
		IsSupport:     u.Support,
		IsPremium:     u.Premium,
		IsScam:        u.Scam,
		IsFake:        u.Fake,
		LangCode:      u.LangCode,
		WriteKnown:    true,
		AllowTexts:    true,
		AllowMedia:    true,
		AllowStickers: true,
		AllowGifs:     true,
		AllowInline:   true,
		AllowPolls:    true,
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
		Key:           model.ChatKey(ch.ID),
		Kind:          model.PeerChat,
		ID:            ch.ID,
		Title:         ch.Title,
		Members:       ch.ParticipantsCount,
		IsGroup:       true,
		IsDeleted:     ch.Deactivated,
		Date:          ch.Date,
		Version:       ch.Version,
		WriteKnown:    true,
		AllowTexts:    true,
		AllowMedia:    true,
		AllowStickers: true,
		AllowGifs:     true,
		AllowInline:   true,
		AllowPolls:    true,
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
		Left:       ch.Left,
		WriteKnown: true,
	}
	if ch.Broadcast {
		p.CanPostMessages = false
	} else {
		p.AllowTexts = true
		p.AllowMedia = true
		p.AllowStickers = true
		p.AllowGifs = true
		p.AllowInline = true
		p.AllowPolls = true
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
	if replies, ok := m.GetReplies(); ok && replies.Comments {
		msg.RepliesComments = true
		msg.Replies = replies.Replies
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
		msg.FwdFromPeer, msg.FwdFromMsgID = forwardTarget(m.FwdFrom)
	}
	if botID, ok := m.GetViaBotID(); ok && botID != 0 {
		msg.ViaBot = model.UserKey(botID)
	}
	if m.PostAuthor != "" {
		msg.PostAuthor = m.PostAuthor
	}
	if m.Media != nil {
		msg.Media = c.parseMedia(m.Media, es)
	}
	if m.ReplyMarkup != nil {
		msg.Buttons = parseMessageButtons(m.ReplyMarkup)
	}
	return msg
}

func parseMessageButtons(markup tg.ReplyMarkupClass) [][]model.MessageButton {
	switch value := markup.(type) {
	case *tg.ReplyInlineMarkup:
		out := make([][]model.MessageButton, 0, len(value.Rows))
		for _, row := range value.Rows {
			buttons := make([]model.MessageButton, 0, len(row.Buttons))
			for _, raw := range row.Buttons {
				button := model.MessageButton{Text: raw.Text}
				switch typ := raw.Type.(type) {
				case *tg.InlineButtonTypeURL:
					button.URL = typ.URL
				case *tg.InlineButtonTypeWebView:
					button.URL = typ.URL
					button.WebApp = true
				case *tg.InlineButtonTypeURLAuth:
					button.URL = typ.URL
				case *tg.InlineButtonTypeCallback:
					button.Callback = append([]byte(nil), typ.Data...)
				case *tg.InlineButtonTypeCopy:
					button.CopyText = typ.CopyText
				default:
					continue
				}
				buttons = append(buttons, button)
			}
			if len(buttons) > 0 {
				out = append(out, buttons)
			}
		}
		return out
	case *tg.ReplyKeyboardMarkup:
		out := make([][]model.MessageButton, 0, len(value.Rows))
		for _, row := range value.Rows {
			buttons := make([]model.MessageButton, 0, len(row.Buttons))
			for _, raw := range row.Buttons {
				button := model.MessageButton{Text: raw.Text}
				switch typ := raw.Type.(type) {
				case *tg.ButtonTypeDefault:
					button.SendText = raw.Text
				case *tg.ButtonTypeSimpleWebView:
					button.URL = typ.URL
					button.WebApp = true
				default:
					continue
				}
				buttons = append(buttons, button)
			}
			if len(buttons) > 0 {
				out = append(out, buttons)
			}
		}
		return out
	default:
		return nil
	}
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

func forwardTarget(f tg.MessageFwdHeader) (model.PeerKey, int) {
	if peer, ok := f.GetSavedFromPeer(); ok {
		if key := keyFromPeer(peer); key != "" {
			if id, ok := f.GetSavedFromMsgID(); ok && id > 0 {
				return key, id
			}
			return key, 0
		}
	}
	if peer, ok := f.GetFromID(); ok {
		if key := keyFromPeer(peer); key != "" {
			if id, ok := f.GetChannelPost(); ok && id > 0 {
				return key, id
			}
			return key, 0
		}
	}
	return "", 0
}
