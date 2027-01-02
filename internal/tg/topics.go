package tg

import (
	"context"
	"strings"
	"time"

	"github.com/gotd/td/tg"

	"github.com/alimy/graem/internal/model"
)

func (c *Client) LoadTopics(peer *model.Peer) {
	if peer == nil || !peer.IsForum || !c.ready.Load() {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		c.loadTopics(ctx, peer)
	}()
}

func (c *Client) loadTopics(ctx context.Context, peer *model.Peer) {
	input, err := inputPeer(peer)
	if err != nil {
		c.handler.OnTopicsFailed(peer.Key)
		return
	}
	res, err := c.api.MessagesGetForumTopics(ctx, &tg.MessagesGetForumTopicsRequest{
		Peer:  input,
		Limit: 100,
	})
	if err != nil {
		c.log.Zap.Warn("load topics", zapString("peer", string(peer.Key)), zapErr(err))
		c.handler.OnTopicsFailed(peer.Key)
		return
	}
	topics := make([]*model.Topic, 0, len(res.Topics))
	for _, raw := range res.Topics {
		topic, ok := raw.(*tg.ForumTopic)
		if !ok || topic.ID <= 0 {
			continue
		}
		converted := &model.Topic{
			ID:         topic.ID,
			Title:      topic.Title,
			IconColor:  topic.IconColor,
			Closed:     topic.Closed,
			Pinned:     topic.Pinned,
			Unread:     topic.UnreadCount,
			TopMessage: topic.TopMessage,
		}
		if emojiID, ok := topic.GetIconEmojiID(); ok {
			converted.IconEmojiID = emojiID
		}
		topics = append(topics, converted)
	}
	c.handler.OnTopics(peer.Key, topics)
}

func (c *Client) CreateTopic(peer *model.Peer, title string, iconColor int) {
	title = strings.TrimSpace(title)
	if peer == nil || !peer.IsForum || title == "" || !c.ready.Load() {
		return
	}
	if !validTopicColor(iconColor) {
		iconColor = 0x6FB9F0
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		input, err := inputPeer(peer)
		if err != nil {
			c.handler.OnError(err)
			return
		}
		req := &tg.MessagesCreateForumTopicRequest{
			Peer:     input,
			Title:    title,
			RandomID: randomID(),
		}
		req.SetIconColor(iconColor)
		res, err := c.api.MessagesCreateForumTopic(ctx, req)
		if err != nil {
			c.log.Zap.Warn("create topic", zapString("peer", string(peer.Key)), zapString("title", title), zapErr(err))
			c.handler.OnError(err)
			return
		}
		c.consumeUpdates(res)
		if topic := topicFromUpdates(res, peer.Key); topic != nil {
			c.handler.OnTopicCreated(peer.Key, topic)
			return
		}
		c.loadTopics(ctx, peer)
	}()
}

func topicFromUpdates(res tg.UpdatesClass, peer model.PeerKey) *model.Topic {
	var updates []tg.UpdateClass
	switch value := res.(type) {
	case *tg.Updates:
		updates = value.Updates
	case *tg.UpdatesCombined:
		updates = value.Updates
	default:
		return nil
	}
	for _, raw := range updates {
		var message tg.MessageClass
		switch update := raw.(type) {
		case *tg.UpdateNewChannelMessage:
			message = update.Message
		case *tg.UpdateNewMessage:
			message = update.Message
		}
		service, ok := message.(*tg.MessageService)
		if !ok || keyFromPeer(service.PeerID) != peer {
			continue
		}
		action, ok := service.Action.(*tg.MessageActionTopicCreate)
		if !ok {
			continue
		}
		topic := &model.Topic{
			ID:         service.ID,
			Title:      action.Title,
			IconColor:  action.IconColor,
			TopMessage: service.ID,
		}
		if emojiID, ok := action.GetIconEmojiID(); ok {
			topic.IconEmojiID = emojiID
		}
		return topic
	}
	return nil
}

func (c *Client) RenameTopic(peer *model.Peer, topicID int, title string) error {
	title = strings.TrimSpace(title)
	if !c.ready.Load() || peer == nil || !peer.IsForum || topicID <= 1 || title == "" {
		return errString("topic editing is unavailable")
	}
	input, err := inputPeer(peer)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	req := &tg.MessagesEditForumTopicRequest{Peer: input, TopicID: topicID}
	req.SetTitle(title)
	res, err := c.api.MessagesEditForumTopic(ctx, req)
	if err != nil {
		return err
	}
	c.consumeUpdates(res)
	return nil
}

func (c *Client) SetTopicClosed(peer *model.Peer, topicID int, closed bool) error {
	if !c.ready.Load() || peer == nil || !peer.IsForum || topicID <= 1 {
		return errString("topic editing is unavailable")
	}
	input, err := inputPeer(peer)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	req := &tg.MessagesEditForumTopicRequest{Peer: input, TopicID: topicID}
	req.SetClosed(closed)
	res, err := c.api.MessagesEditForumTopic(ctx, req)
	if err != nil {
		return err
	}
	c.consumeUpdates(res)
	return nil
}

func (c *Client) SetTopicPinned(peer *model.Peer, topicID int, pinned bool) error {
	if !c.ready.Load() || peer == nil || !peer.IsForum || topicID <= 0 {
		return errString("topic editing is unavailable")
	}
	input, err := inputPeer(peer)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	res, err := c.api.MessagesUpdatePinnedForumTopic(ctx, &tg.MessagesUpdatePinnedForumTopicRequest{
		Peer:    input,
		TopicID: topicID,
		Pinned:  pinned,
	})
	if err != nil {
		return err
	}
	c.consumeUpdates(res)
	return nil
}

func validTopicColor(color int) bool {
	switch color {
	case 0x6FB9F0, 0xFFD67E, 0xCB86DB, 0x8EEE98, 0xFF93B2, 0xFB6F5F:
		return true
	default:
		return false
	}
}
