package tg

import (
	"context"
	"time"

	"github.com/gotd/td/tg"

	"github.com/alimy/graem/internal/model"
)

func (c *Client) RefreshMessages(peer *model.Peer, ids []int) {
	if peer == nil || len(ids) == 0 || !c.ready.Load() {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		input := make([]tg.InputMessageClass, 0, len(ids))
		for _, id := range ids {
			if id > 0 {
				input = append(input, &tg.InputMessageID{ID: id})
			}
		}
		if len(input) == 0 {
			return
		}
		var res tg.MessagesMessagesClass
		var err error
		if peer.Kind == model.PeerChannel {
			channel, channelErr := inputChannel(peer)
			if channelErr != nil {
				c.handler.OnError(channelErr)
				return
			}
			res, err = c.api.ChannelsGetMessages(ctx, &tg.ChannelsGetMessagesRequest{
				Channel: channel,
				ID:      input,
			})
		} else {
			res, err = c.api.MessagesGetMessages(ctx, input)
		}
		if err != nil {
			c.log.Zap.Warn("refresh messages", zapString("peer", string(peer.Key)), zapErr(err))
			c.handler.OnError(err)
			return
		}
		raw, es, peers, notModified := c.collectMessages(res)
		if notModified {
			return
		}
		if len(peers) > 0 {
			c.handler.OnPeers(peers)
		}
		var msgs []*model.Message
		for _, mc := range raw {
			if msg := c.parseMessage(mc, es); msg != nil {
				msgs = append(msgs, msg)
				c.handler.OnEditMessage(msg)
			}
		}
		c.emitServiceActionPeers(msgs)
	}()
}
