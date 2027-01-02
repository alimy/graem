package tg

import (
	"context"
	"strings"
	"time"

	"github.com/gotd/td/tg"

	"github.com/alimy/graem/internal/model"
)

func (c *Client) InviteMemberByUsername(peer *model.Peer, username string) error {
	if !c.ready.Load() || peer == nil || (peer.Kind != model.PeerChannel && peer.Kind != model.PeerChat) {
		return errString("member invitation is unavailable")
	}
	username = strings.TrimPrefix(strings.TrimSpace(username), "@")
	if username == "" {
		return errString("enter a username to invite")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	resolved, err := c.api.ContactsResolveUsername(ctx, &tg.ContactsResolveUsernameRequest{Username: username})
	if err != nil {
		return err
	}
	var target *model.Peer
	for _, raw := range resolved.Users {
		user, ok := raw.(*tg.User)
		if !ok || user.Bot || user.Deleted {
			continue
		}
		if strings.EqualFold(user.Username, username) || strings.EqualFold(peerUsername(user), username) {
			target = peerFromUser(user)
			break
		}
	}
	if target == nil {
		return errString("user not found")
	}
	input, err := inputUser(target)
	if err != nil {
		return err
	}
	if peer.Kind == model.PeerChannel {
		channel, err := inputChannel(peer)
		if err != nil {
			return err
		}
		res, err := c.api.ChannelsInviteToChannel(ctx, &tg.ChannelsInviteToChannelRequest{
			Channel: channel,
			Users:   []tg.InputUserClass{input},
		})
		if err != nil {
			return err
		}
		c.consumeUpdates(res.Updates)
		return nil
	}
	res, err := c.api.MessagesAddChatUser(ctx, &tg.MessagesAddChatUserRequest{
		ChatID:   peer.ID,
		UserID:   input,
		FwdLimit: 10,
	})
	if err != nil {
		return err
	}
	c.consumeUpdates(res.Updates)
	return nil
}

func peerUsername(user *tg.User) string {
	return user.Username
}

func (c *Client) InviteMembers(peer *model.Peer, members []*model.Peer) error {
	if !c.ready.Load() || peer == nil || (peer.Kind != model.PeerChannel && peer.Kind != model.PeerChat) {
		return errString("member invitation is unavailable")
	}
	inputs := make([]tg.InputUserClass, 0, len(members))
	for _, member := range members {
		if member == nil || member.Kind != model.PeerUser || member.IsSelf || member.IsBot {
			continue
		}
		input, err := inputUser(member)
		if err == nil {
			inputs = append(inputs, input)
		}
	}
	if len(inputs) == 0 {
		return errString("select contacts to invite")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if peer.Kind == model.PeerChannel {
		channel, err := inputChannel(peer)
		if err != nil {
			return err
		}
		res, err := c.api.ChannelsInviteToChannel(ctx, &tg.ChannelsInviteToChannelRequest{
			Channel: channel,
			Users:   inputs,
		})
		if err != nil {
			return err
		}
		c.consumeUpdates(res.Updates)
		return nil
	}
	for _, input := range inputs {
		res, err := c.api.MessagesAddChatUser(ctx, &tg.MessagesAddChatUserRequest{
			ChatID:   peer.ID,
			UserID:   input,
			FwdLimit: 10,
		})
		if err != nil {
			return err
		}
		c.consumeUpdates(res.Updates)
	}
	return nil
}
