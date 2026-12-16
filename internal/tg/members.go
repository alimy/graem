package tg

import (
	"context"
	"time"

	"github.com/gotd/td/tg"

	"github.com/alimy/graem/internal/model"
)

func (c *Client) LoadMembers(peer *model.Peer) {
	if peer == nil || !peer.IsChannel {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		input, err := inputChannel(peer)
		if err != nil {
			c.handler.OnError(err)
			return
		}
		res, err := c.api.ChannelsGetParticipants(ctx, &tg.ChannelsGetParticipantsRequest{
			Channel: input,
			Filter:  &tg.ChannelParticipantsRecent{},
			Offset:  0,
			Limit:   200,
			Hash:    0,
		})
		if err != nil {
			c.log.Zap.Warn("load members", zapString("peer", string(peer.Key)), zapErr(err))
			c.handler.OnError(err)
			return
		}
		participants, ok := res.(*tg.ChannelsChannelParticipants)
		if !ok {
			c.handler.OnMembers(peer.Key, nil, 0)
			return
		}
		es := newEntitySet(0).absorb(participants.Users, participants.Chats)
		members := make([]*model.Peer, 0, len(participants.Users))
		for _, user := range es.users {
			member := peerFromUser(user)
			if member == nil {
				continue
			}
			c.rememberPeer(member)
			members = append(members, member)
		}
		c.handler.OnMembers(peer.Key, members, participants.Count)
	}()
}
