package tg

import (
	"context"
	"time"

	"github.com/gotd/td/tg"

	"github.com/alimy/graem/internal/model"
)

func (c *Client) LoadCommonChats(peer *model.Peer) ([]*model.Peer, error) {
	if !c.ready.Load() || peer == nil || peer.Kind != model.PeerUser {
		return nil, errString("common chats are unavailable")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	input, err := inputUser(peer)
	if err != nil {
		return nil, err
	}
	res, err := c.api.MessagesGetCommonChats(ctx, &tg.MessagesGetCommonChatsRequest{
		UserID: input,
		Limit:  50,
	})
	if err != nil {
		return nil, err
	}
	return c.chatsFromMessagesChats(res), nil
}

func (c *Client) LoadSimilarChannels(peer *model.Peer) ([]*model.Peer, error) {
	if !c.ready.Load() || peer == nil || peer.Kind != model.PeerChannel {
		return nil, errString("similar channels are unavailable")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	input, err := inputChannel(peer)
	if err != nil {
		return nil, err
	}
	res, err := c.api.ChannelsGetChannelRecommendations(ctx, &tg.ChannelsGetChannelRecommendationsRequest{Channel: input})
	if err != nil {
		return nil, err
	}
	return c.chatsFromMessagesChats(res), nil
}

func (c *Client) chatsFromMessagesChats(res tg.MessagesChatsClass) []*model.Peer {
	if res == nil || res.Zero() {
		return nil
	}
	var raw []tg.ChatClass
	switch v := res.(type) {
	case *tg.MessagesChats:
		raw = v.Chats
	case *tg.MessagesChatsSlice:
		raw = v.Chats
	default:
		return nil
	}
	out := make([]*model.Peer, 0, len(raw))
	for _, item := range raw {
		var peer *model.Peer
		switch chat := item.(type) {
		case *tg.Channel:
			peer = peerFromChannel(chat)
		case *tg.Chat:
			peer = peerFromChat(chat)
		}
		if peer == nil {
			continue
		}
		c.rememberPeer(peer)
		out = append(out, peer)
	}
	return out
}
