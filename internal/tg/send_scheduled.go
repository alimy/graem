package tg

import (
	"context"
	"sort"
	"time"

	"github.com/alimy/graem/internal/model"
	"github.com/gotd/td/tg"
)

func (c *Client) LoadScheduled(peer *model.Peer) {
	if peer == nil {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		input, err := inputPeer(peer)
		if err != nil {
			c.handler.OnError(err)
			return
		}
		res, err := c.api.MessagesGetScheduledHistory(ctx, &tg.MessagesGetScheduledHistoryRequest{
			Peer: input,
			Hash: 0,
		})
		if err != nil {
			c.log.Zap.Warn("load scheduled messages", zapString("peer", string(peer.Key)), zapErr(err))
			c.handler.OnError(err)
			return
		}
		raw, es, peers, notModified := c.collectMessages(res)
		if notModified {
			c.handler.OnScheduledMessages(peer.Key, nil)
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
		sort.SliceStable(msgs, func(i, j int) bool {
			return model.LessMessage(msgs[i], msgs[j])
		})
		c.handler.OnScheduledMessages(peer.Key, msgs)
	}()
}

func (c *Client) DeleteScheduled(peer *model.Peer, ids []int) {
	if peer == nil || len(ids) == 0 {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		input, err := inputPeer(peer)
		if err != nil {
			c.handler.OnError(err)
			return
		}
		res, err := c.api.MessagesDeleteScheduledMessages(ctx, &tg.MessagesDeleteScheduledMessagesRequest{
			Peer: input,
			ID:   ids,
		})
		if err != nil {
			c.log.Zap.Warn("delete scheduled messages", zapString("peer", string(peer.Key)), zapErr(err))
			c.handler.OnError(err)
			return
		}
		c.consumeUpdates(res)
		c.handler.OnScheduledRemoved(peer.Key, ids)
	}()
}

func (c *Client) SendScheduledNow(peer *model.Peer, ids []int) {
	if peer == nil || len(ids) == 0 {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		input, err := inputPeer(peer)
		if err != nil {
			c.handler.OnError(err)
			return
		}
		res, err := c.api.MessagesSendScheduledMessages(ctx, &tg.MessagesSendScheduledMessagesRequest{
			Peer: input,
			ID:   ids,
		})
		if err != nil {
			c.log.Zap.Warn("send scheduled messages", zapString("peer", string(peer.Key)), zapErr(err))
			c.handler.OnError(err)
			return
		}
		c.consumeUpdates(res)
		c.handler.OnScheduledRemoved(peer.Key, ids)
	}()
}

func inputReply(replyTo, topicID int) *tg.InputReplyToMessage {
	if topicID > 1 {
		reply := &tg.InputReplyToMessage{ReplyToMsgID: replyTo}
		reply.SetTopMsgID(topicID)
		return reply
	}
	if replyTo > 0 {
		return &tg.InputReplyToMessage{ReplyToMsgID: replyTo}
	}
	return nil
}

func (c *Client) VotePoll(peer *model.Peer, msgID int, options [][]byte) {
	if peer == nil || msgID <= 0 || len(options) == 0 || !c.ready.Load() {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		input, err := inputPeer(peer)
		if err != nil {
			c.handler.OnError(err)
			return
		}
		res, err := c.api.MessagesSendVote(ctx, &tg.MessagesSendVoteRequest{
			Peer:    input,
			MsgID:   msgID,
			Options: options,
		})
		if err != nil {
			c.log.Zap.Warn("vote poll", zapString("peer", string(peer.Key)), zapInt("message", msgID), zapErr(err))
			c.handler.OnError(err)
			return
		}
		c.consumeUpdates(res)
	}()
}
