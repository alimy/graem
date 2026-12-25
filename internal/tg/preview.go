package tg

import (
	"context"
	"time"

	"github.com/gotd/td/tg"

	"github.com/alimy/graem/internal/model"
)

func (c *Client) LoadPeerPreview(peer *model.Peer) (*model.PeerPreview, error) {
	if !c.ready.Load() || peer == nil {
		return nil, errString("telegram client is not ready")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	var full *tg.MessagesChatFull
	var err error
	switch peer.Kind {
	case model.PeerChannel:
		input, inputErr := inputChannel(peer)
		if inputErr != nil {
			return nil, inputErr
		}
		full, err = c.api.ChannelsGetFullChannel(ctx, input)
	case model.PeerChat:
		full, err = c.api.MessagesGetFullChat(ctx, peer.ID)
	default:
		return nil, errString("peer preview is only available for groups and channels")
	}
	if err != nil {
		return nil, err
	}
	preview := &model.PeerPreview{Peer: peer}
	for _, raw := range full.Chats {
		var updated *model.Peer
		switch chat := raw.(type) {
		case *tg.Channel:
			updated = peerFromChannel(chat)
		case *tg.Chat:
			updated = peerFromChat(chat)
		}
		if updated != nil && updated.Key == peer.Key {
			preview.Peer = updated
			c.rememberPeer(updated)
		}
	}
	switch detail := full.FullChat.(type) {
	case *tg.ChannelFull:
		preview.About = detail.About
		if count, ok := detail.GetParticipantsCount(); ok {
			preview.Members = count
		}
	case *tg.ChatFull:
		preview.About = detail.About
	}
	if preview.Members == 0 {
		preview.Members = preview.Peer.Members
	}
	if input, inputErr := inputPeer(preview.Peer); inputErr == nil {
		if raw, historyErr := c.api.MessagesGetHistory(ctx, &tg.MessagesGetHistoryRequest{
			Peer:  input,
			Limit: 5,
		}); historyErr == nil {
			messages, es, _, _ := c.collectMessages(raw)
			for _, message := range messages {
				if parsed := c.parseMessage(message, es); parsed != nil {
					preview.Messages = append(preview.Messages, parsed)
				}
			}
		}
	}
	return preview, nil
}

func (c *Client) JoinPeer(peer *model.Peer) error {
	if !c.ready.Load() || peer == nil || peer.Kind != model.PeerChannel {
		return errString("this chat cannot be joined")
	}
	input, err := inputChannel(peer)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	result, err := c.api.ChannelsJoinChannel(ctx, &tg.ChannelsJoinChannelRequest{Channel: input})
	if err != nil {
		return err
	}
	if ok, isOK := result.(*tg.MessagesChatInviteJoinResultOk); isOK {
		c.consumeUpdates(ok.Updates)
	}
	return nil
}
