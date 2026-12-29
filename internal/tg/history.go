package tg

import (
	"context"
	"sort"
	"time"

	"github.com/gotd/td/tg"

	"github.com/alimy/graem/internal/model"
)

func (c *Client) LoadHistory(peer *model.Peer, topicID, offsetID int, limit int) {
	if !c.ready.Load() || peer == nil {
		return
	}
	if limit <= 0 {
		limit = 50
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		c.loadHistory(ctx, peer, topicID, offsetID, limit)
	}()
}

func (c *Client) loadHistory(ctx context.Context, peer *model.Peer, topicID, offsetID, limit int) {
	input, err := inputPeer(peer)
	if err != nil {
		c.handler.OnHistoryFailed(peer.Key, topicID, offsetID != 0)
		return
	}
	var res tg.MessagesMessagesClass
	if peer.IsForum && topicID > 0 {
		res, err = c.api.MessagesGetReplies(ctx, &tg.MessagesGetRepliesRequest{
			Peer:     input,
			MsgID:    topicID,
			OffsetID: offsetID,
			Limit:    limit,
			Hash:     0,
		})
	} else {
		res, err = c.api.MessagesGetHistory(ctx, &tg.MessagesGetHistoryRequest{
			Peer:     input,
			OffsetID: offsetID,
			Limit:    limit,
			Hash:     0,
		})
	}
	if err != nil {
		c.log.Zap.Warn("load history", zapString("peer", string(peer.Key)), zapInt("topic", topicID), zapErr(err))
		c.handler.OnHistoryFailed(peer.Key, topicID, offsetID != 0)
		c.handler.OnError(err)
		return
	}

	raw, es, peers, notModified := c.collectMessages(res)
	if notModified {
		c.handler.OnHistory(peer.Key, topicID, nil, true, offsetID != 0)
		return
	}
	if len(peers) > 0 {
		c.handler.OnPeers(peers)
	}

	msgs := make([]*model.Message, 0, len(raw))
	for _, mc := range raw {
		if msg := c.parseMessage(mc, es); msg != nil {
			msgs = append(msgs, msg)
		}
	}
	c.emitServiceActionPeers(msgs)
	sort.SliceStable(msgs, func(i, j int) bool {
		if msgs[i].ID != msgs[j].ID {
			return msgs[i].ID < msgs[j].ID
		}
		return msgs[i].Date.Before(msgs[j].Date)
	})
	done := len(raw) < limit
	c.handler.OnHistory(peer.Key, topicID, msgs, done, offsetID != 0)
}

func (c *Client) collectMessages(res tg.MessagesMessagesClass) ([]tg.MessageClass, entitySet, []*model.Peer, bool) {
	var (
		raw   []tg.MessageClass
		users []tg.UserClass
		chats []tg.ChatClass
	)
	switch v := res.(type) {
	case *tg.MessagesMessages:
		raw, users, chats = v.Messages, v.Users, v.Chats
	case *tg.MessagesMessagesSlice:
		raw, users, chats = v.Messages, v.Users, v.Chats
	case *tg.MessagesChannelMessages:
		raw, users, chats = v.Messages, v.Users, v.Chats
	case *tg.MessagesMessagesNotModified:
		return nil, newEntitySet(0), nil, true
	}

	es := newEntitySet(0).absorb(users, chats)
	peers := make([]*model.Peer, 0, len(users)+len(chats))
	for _, u := range es.users {
		p := peerFromUser(u)
		c.rememberPeer(p)
		peers = append(peers, p)
	}
	for _, ch := range es.chats {
		p := peerFromChat(ch)
		c.rememberPeer(p)
		peers = append(peers, p)
	}
	for _, ch := range es.channels {
		p := peerFromChannel(ch)
		c.rememberPeer(p)
		peers = append(peers, p)
	}
	return raw, es, peers, false
}
