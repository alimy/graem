package tg

import (
	"context"
	"sort"
	"time"

	"github.com/gotd/td/tg"

	"github.com/alimy/graem/internal/model"
)

func (c *Client) LoadPinnedMessages(peer *model.Peer) ([]*model.Message, []*model.Peer, error) {
	if !c.ready.Load() || peer == nil {
		return nil, nil, errString("pinned messages are unavailable")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	input, err := inputPeer(peer)
	if err != nil {
		return nil, nil, err
	}
	res, err := c.api.MessagesSearch(ctx, &tg.MessagesSearchRequest{
		Peer:   input,
		Q:      "",
		Filter: &tg.InputMessagesFilterPinned{},
		Limit:  100,
	})
	if err != nil {
		return nil, nil, err
	}
	raw, es, peers, _ := c.collectMessages(res)
	msgs := make([]*model.Message, 0, len(raw))
	for _, mc := range raw {
		if msg := c.parseMessage(mc, es); msg != nil && !msg.Service {
			msg.Pinned = true
			msgs = append(msgs, msg)
		}
	}
	sort.SliceStable(msgs, func(i, j int) bool { return msgs[i].ID < msgs[j].ID })
	return msgs, peers, nil
}

func (c *Client) UnpinAllMessages(peer *model.Peer) error {
	if !c.ready.Load() || peer == nil {
		return errString("unpin is unavailable")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	input, err := inputPeer(peer)
	if err != nil {
		return err
	}
	_, err = c.api.MessagesUnpinAllMessages(ctx, &tg.MessagesUnpinAllMessagesRequest{Peer: input})
	return err
}
