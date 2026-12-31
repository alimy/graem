package tg

import (
	"context"
	"time"

	"github.com/gotd/td/tg"

	"github.com/alimy/graem/internal/model"
)

func (c *Client) LoadRestrictedMembers(peer *model.Peer) ([]*model.Peer, error) {
	if !c.ready.Load() || peer == nil || peer.Kind != model.PeerChannel {
		return nil, errString("restricted members are unavailable")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	input, err := inputChannel(peer)
	if err != nil {
		return nil, err
	}
	seen := map[int64]bool{}
	var out []*model.Peer
	for _, filter := range []tg.ChannelParticipantsFilterClass{
		&tg.ChannelParticipantsKicked{},
		&tg.ChannelParticipantsBanned{},
	} {
		res, err := c.api.ChannelsGetParticipants(ctx, &tg.ChannelsGetParticipantsRequest{
			Channel: input,
			Filter:  filter,
			Offset:  0,
			Limit:   200,
			Hash:    0,
		})
		if err != nil {
			continue
		}
		list, ok := res.(*tg.ChannelsChannelParticipants)
		if !ok {
			continue
		}
		es := newEntitySet(0).absorb(list.Users, list.Chats)
		for _, u := range es.users {
			if u == nil || seen[u.ID] {
				continue
			}
			seen[u.ID] = true
			if p := peerFromUser(u); p != nil {
				c.rememberPeer(p)
				out = append(out, p)
			}
		}
	}
	return out, nil
}

func (c *Client) UnbanMember(peer, member *model.Peer) error {
	if !c.ready.Load() || peer == nil || member == nil || peer.Kind != model.PeerChannel {
		return errString("unban is unavailable")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	channelInput, err := inputChannel(peer)
	if err != nil {
		return err
	}
	participantInput, err := inputPeer(member)
	if err != nil {
		return err
	}
	rights := &tg.ChatBannedRights{UntilDate: 0}
	rights.SetFlags()
	res, err := c.api.ChannelsEditBanned(ctx, &tg.ChannelsEditBannedRequest{
		Channel:      channelInput,
		Participant:  participantInput,
		BannedRights: *rights,
	})
	if err != nil {
		return err
	}
	c.consumeUpdates(res)
	return nil
}

func (c *Client) RestrictMember(peer, member *model.Peer, until time.Time) error {
	if !c.ready.Load() || peer == nil || member == nil || peer.Kind != model.PeerChannel {
		return errString("member restriction is unavailable")
	}
	channelInput, err := inputChannel(peer)
	if err != nil {
		return err
	}
	participantInput, err := inputPeer(member)
	if err != nil {
		return err
	}
	rights := tg.ChatBannedRights{
		SendMessages: true,
		SendMedia:    true,
		SendStickers: true,
		SendGifs:     true,
		SendInline:   true,
		SendPolls:    true,
	}
	if !until.IsZero() {
		rights.UntilDate = int(until.Unix())
	}
	rights.SetFlags()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	res, err := c.api.ChannelsEditBanned(ctx, &tg.ChannelsEditBannedRequest{
		Channel:      channelInput,
		Participant:  participantInput,
		BannedRights: rights,
	})
	if err != nil {
		return err
	}
	c.consumeUpdates(res)
	return nil
}
