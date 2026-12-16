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

func (c *Client) RemoveMember(peer, member *model.Peer) {
	if peer == nil || member == nil || !peer.IsChannel || member.Kind != model.PeerUser {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		channel, err := inputChannel(peer)
		if err != nil {
			c.handler.OnError(err)
			return
		}
		user, err := inputPeer(member)
		if err != nil {
			c.handler.OnError(err)
			return
		}
		rights := tg.ChatBannedRights{}
		rights.SetViewMessages(true)
		res, err := c.api.ChannelsEditBanned(ctx, &tg.ChannelsEditBannedRequest{
			Channel:      channel,
			Participant:  user,
			BannedRights: rights,
		})
		if err != nil {
			c.log.Zap.Warn("remove member", zapString("peer", string(peer.Key)), zapString("member", string(member.Key)), zapErr(err))
			c.handler.OnError(err)
			return
		}
		c.consumeUpdates(res)
		c.handler.OnMemberRemoved(peer.Key, member.Key)
	}()
}
