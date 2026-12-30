package tg

import (
	"context"
	"strings"
	"time"

	"github.com/gotd/td/tg"

	"github.com/alimy/graem/internal/model"
)

func (c *Client) registerUpdates(d *tg.UpdateDispatcher) {
	d.OnNewMessage(func(ctx context.Context, e tg.Entities, u *tg.UpdateNewMessage) error {
		c.onNewMessage(e, u.Message)
		return nil
	})
	d.OnNewChannelMessage(func(ctx context.Context, e tg.Entities, u *tg.UpdateNewChannelMessage) error {
		c.onNewMessage(e, u.Message)
		return nil
	})
	d.OnEditMessage(func(ctx context.Context, e tg.Entities, u *tg.UpdateEditMessage) error {
		c.onEditMessage(e, u.Message)
		return nil
	})
	d.OnEditChannelMessage(func(ctx context.Context, e tg.Entities, u *tg.UpdateEditChannelMessage) error {
		c.onEditMessage(e, u.Message)
		return nil
	})
	d.OnDeleteMessages(func(ctx context.Context, e tg.Entities, u *tg.UpdateDeleteMessages) error {
		c.emitEntities(e)
		c.handler.OnDeleteMessages("", u.Messages)
		return nil
	})
	d.OnDeleteChannelMessages(func(ctx context.Context, e tg.Entities, u *tg.UpdateDeleteChannelMessages) error {
		c.emitEntities(e)
		c.handler.OnDeleteMessages(model.ChannelKey(u.ChannelID), u.Messages)
		return nil
	})
	d.OnMessageID(func(ctx context.Context, e tg.Entities, u *tg.UpdateMessageID) error {
		c.handler.OnMessageID(u.RandomID, u.ID)
		return nil
	})
	d.OnMessageExtendedMedia(func(ctx context.Context, e tg.Entities, u *tg.UpdateMessageExtendedMedia) error {
		c.emitEntities(e)
		es := newEntitySet(0).absorb(e)
		peer := keyFromPeer(u.Peer)
		if peer != "" {
			c.handler.OnPaidMediaUnlocked(peer, u.MsgID, c.parseExtendedMedia(u.ExtendedMedia, es))
		}
		return nil
	})
	d.OnMessageReactions(func(ctx context.Context, e tg.Entities, u *tg.UpdateMessageReactions) error {
		c.emitEntities(e)
		peer := keyFromPeer(u.Peer)
		if peer == "" {
			return nil
		}
		c.handler.OnMessageReactions(peer, u.MsgID, parseReactions(u.Reactions))
		return nil
	})
	d.OnReadHistoryInbox(func(ctx context.Context, e tg.Entities, u *tg.UpdateReadHistoryInbox) error {
		c.emitEntities(e)
		c.handler.OnReadInbox(keyFromPeer(u.Peer), u.MaxID, u.StillUnreadCount)
		return nil
	})
	d.OnReadHistoryOutbox(func(ctx context.Context, e tg.Entities, u *tg.UpdateReadHistoryOutbox) error {
		c.emitEntities(e)
		c.handler.OnReadOutbox(keyFromPeer(u.Peer), u.MaxID)
		return nil
	})
	d.OnReadChannelInbox(func(ctx context.Context, e tg.Entities, u *tg.UpdateReadChannelInbox) error {
		c.emitEntities(e)
		c.handler.OnReadInbox(model.ChannelKey(u.ChannelID), u.MaxID, u.StillUnreadCount)
		return nil
	})
	d.OnReadChannelOutbox(func(ctx context.Context, e tg.Entities, u *tg.UpdateReadChannelOutbox) error {
		c.emitEntities(e)
		c.handler.OnReadOutbox(model.ChannelKey(u.ChannelID), u.MaxID)
		return nil
	})
	d.OnUserTyping(func(ctx context.Context, e tg.Entities, u *tg.UpdateUserTyping) error {
		c.emitEntities(e)
		peer := model.UserKey(u.UserID)
		c.handler.OnTyping(peer, peer, typingUntil(u.Action), c.peerName(peer))
		return nil
	})
	d.OnChatUserTyping(func(ctx context.Context, e tg.Entities, u *tg.UpdateChatUserTyping) error {
		c.emitEntities(e)
		peer := model.ChatKey(u.ChatID)
		from := keyFromPeer(u.FromID)
		if from == "" {
			return nil
		}
		c.handler.OnTyping(peer, from, typingUntil(u.Action), c.peerName(from))
		return nil
	})
	d.OnChannelUserTyping(func(ctx context.Context, e tg.Entities, u *tg.UpdateChannelUserTyping) error {
		c.emitEntities(e)
		peer := model.ChannelKey(u.ChannelID)
		from := keyFromPeer(u.FromID)
		if from == "" {
			return nil
		}
		c.handler.OnTyping(peer, from, typingUntil(u.Action), c.peerName(from))
		return nil
	})
	d.OnUserName(func(ctx context.Context, e tg.Entities, u *tg.UpdateUserName) error {
		key := model.UserKey(u.UserID)
		p := c.cachedPeer(key)
		if p == nil {
			p = &model.Peer{Key: key, Kind: model.PeerUser, ID: u.UserID}
		} else {
			cp := *p
			p = &cp
		}
		p.FirstName = u.FirstName
		p.LastName = u.LastName
		p.Title = strings.TrimSpace(strings.TrimSpace(u.FirstName) + " " + strings.TrimSpace(u.LastName))
		if p.Title == "" {
			p.Title = p.Username
		}
		for _, username := range u.Usernames {
			if username.Active {
				p.Username = username.Username
				break
			}
		}
		if p.Username == "" && len(u.Usernames) > 0 {
			p.Username = u.Usernames[0].Username
		}
		if p.Title == "" {
			p.Title = p.Username
		}
		c.rememberPeer(p)
		c.handler.OnPeers([]*model.Peer{p})
		return nil
	})
	d.OnUserPhone(func(ctx context.Context, e tg.Entities, u *tg.UpdateUserPhone) error {
		key := model.UserKey(u.UserID)
		p := c.cachedPeer(key)
		if p == nil {
			p = &model.Peer{Key: key, Kind: model.PeerUser, ID: u.UserID}
		} else {
			cp := *p
			p = &cp
		}
		p.Phone = u.Phone
		c.rememberPeer(p)
		c.handler.OnPeers([]*model.Peer{p})
		return nil
	})
	d.OnUserStatus(func(ctx context.Context, e tg.Entities, u *tg.UpdateUserStatus) error {
		c.emitEntities(e)
		online, seen := statusOf(u.Status)
		c.handler.OnUserStatus(model.UserKey(u.UserID), online, seen)
		return nil
	})
	d.OnPinnedMessages(func(ctx context.Context, e tg.Entities, u *tg.UpdatePinnedMessages) error {
		c.emitEntities(e)
		c.handler.OnPinnedMessages(keyFromPeer(u.Peer), u.Messages, u.Pinned)
		return nil
	})
	d.OnPinnedChannelMessages(func(ctx context.Context, e tg.Entities, u *tg.UpdatePinnedChannelMessages) error {
		c.emitEntities(e)
		c.handler.OnPinnedMessages(model.ChannelKey(u.ChannelID), u.Messages, u.Pinned)
		return nil
	})
	d.OnDialogPinned(func(ctx context.Context, e tg.Entities, u *tg.UpdateDialogPinned) error {
		c.emitEntities(e)
		c.handler.OnDialogPinned(keyFromDialogPeer(u.Peer), u.Pinned)
		return nil
	})
	d.OnPinnedDialogs(func(ctx context.Context, e tg.Entities, u *tg.UpdatePinnedDialogs) error {
		c.emitEntities(e)
		for _, peer := range u.Order {
			c.handler.OnDialogPinned(keyFromDialogPeer(peer), true)
		}
		return nil
	})
	d.OnNotifySettings(func(ctx context.Context, e tg.Entities, u *tg.UpdateNotifySettings) error {
		c.emitEntities(e)
		if key := keyFromNotifyPeer(u.Peer); key != "" {
			c.handler.OnNotifySettings(key, notifySettingsFrom(u.NotifySettings))
		}
		return nil
	})
}

func (c *Client) emitEntities(e tg.Entities) {
	peers := c.peersFromEntities(e)
	if len(peers) > 0 {
		c.handler.OnPeers(peers)
	}
}

func (c *Client) onNewMessage(e tg.Entities, mc tg.MessageClass) {
	c.emitEntities(e)
	es := newEntitySet(0).absorb(e)
	msg := c.parseMessage(mc, es)
	if msg == nil {
		return
	}
	c.emitServiceActionPeers([]*model.Message{msg})
	c.handler.OnNewMessage(msg)
}

func (c *Client) onEditMessage(e tg.Entities, mc tg.MessageClass) {
	c.emitEntities(e)
	es := newEntitySet(0).absorb(e)
	msg := c.parseMessage(mc, es)
	if msg == nil {
		return
	}
	c.emitServiceActionPeers([]*model.Message{msg})
	c.handler.OnEditMessage(msg)
}

func (c *Client) peerName(key model.PeerKey) string {
	if p := c.cachedPeer(key); p != nil {
		return p.DisplayName()
	}
	return ""
}

func typingUntil(action tg.SendMessageActionClass) time.Time {
	switch action.(type) {
	case *tg.SendMessageCancelAction:
		return time.Time{}
	default:
		return time.Now().Add(6 * time.Second)
	}
}

func statusOf(status tg.UserStatusClass) (bool, time.Time) {
	switch v := status.(type) {
	case *tg.UserStatusOnline:
		return true, time.Unix(int64(v.Expires), 0)
	case *tg.UserStatusOffline:
		return false, time.Unix(int64(v.WasOnline), 0)
	case *tg.UserStatusRecently:
		return false, time.Time{}
	case *tg.UserStatusLastWeek:
		return false, time.Time{}
	case *tg.UserStatusLastMonth:
		return false, time.Time{}
	default:
		return false, time.Time{}
	}
}

func (c *Client) consumeUpdates(res tg.UpdatesClass) {
	var (
		list  []tg.UpdateClass
		users []tg.UserClass
		chats []tg.ChatClass
	)
	switch v := res.(type) {
	case *tg.Updates:
		list, users, chats = v.Updates, v.Users, v.Chats
	case *tg.UpdatesCombined:
		list, users, chats = v.Updates, v.Users, v.Chats
	default:
		return
	}
	es := newEntitySet(0).absorb(users, chats)
	for _, u := range list {
		c.applyUpdate(es, u)
	}
}

func (c *Client) applyUpdate(es entitySet, update tg.UpdateClass) {
	switch v := update.(type) {
	case *tg.UpdateNewMessage:
		if msg := c.parseMessage(v.Message, es); msg != nil {
			c.handler.OnNewMessage(msg)
		}
	case *tg.UpdateNewChannelMessage:
		if msg := c.parseMessage(v.Message, es); msg != nil {
			c.handler.OnNewMessage(msg)
		}
	case *tg.UpdateEditMessage:
		if msg := c.parseMessage(v.Message, es); msg != nil {
			c.handler.OnEditMessage(msg)
		}
	case *tg.UpdateEditChannelMessage:
		if msg := c.parseMessage(v.Message, es); msg != nil {
			c.handler.OnEditMessage(msg)
		}
	case *tg.UpdateDeleteMessages:
		c.handler.OnDeleteMessages("", v.Messages)
	case *tg.UpdateDeleteChannelMessages:
		c.handler.OnDeleteMessages(model.ChannelKey(v.ChannelID), v.Messages)
	case *tg.UpdateMessageID:
		c.handler.OnMessageID(v.RandomID, v.ID)
	case *tg.UpdateMessageExtendedMedia:
		if peer := keyFromPeer(v.Peer); peer != "" {
			c.handler.OnPaidMediaUnlocked(peer, v.MsgID, c.parseExtendedMedia(v.ExtendedMedia, es))
		}
	}
}
