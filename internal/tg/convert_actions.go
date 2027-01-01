package tg

import (
	"fmt"
	"time"

	"github.com/alimy/graem/internal/model"
	"github.com/gotd/td/tg"
)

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
