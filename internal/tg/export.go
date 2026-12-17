package tg

import (
	"context"
	"errors"
	"sort"
	"time"

	"github.com/gotd/td/tg"

	"github.com/alimy/graem/internal/model"
)

func (c *Client) ExportHistory(peer *model.Peer, since time.Time) ([]*model.Message, []*model.Peer, error) {
	if peer == nil {
		return nil, nil, errors.New("export: no peer")
	}
	if !c.ready.Load() {
		return nil, nil, errors.New("export: telegram client is not ready")
	}
	input, err := inputPeer(peer)
	if err != nil {
		return nil, nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()

	seenPeers := map[model.PeerKey]*model.Peer{peer.Key: peer}
	var messages []*model.Message
	offsetID := 0
	for page := 0; page < 10000; page++ {
		res, err := c.api.MessagesGetHistory(ctx, &tg.MessagesGetHistoryRequest{
			Peer:     input,
			OffsetID: offsetID,
			Limit:    100,
			Hash:     0,
		})
		if err != nil {
			return nil, nil, err
		}
		raw, es, peers, notModified := c.collectMessages(res)
		if notModified || len(raw) == 0 {
			break
		}
		for _, p := range peers {
			if p != nil {
				seenPeers[p.Key] = p
			}
		}
		stop := false
		for _, mc := range raw {
			msg := c.parseMessage(mc, es)
			if msg == nil {
				continue
			}
			if !since.IsZero() && msg.Date.Before(since) {
				stop = true
				continue
			}
			messages = append(messages, msg)
		}
		if stop || len(raw) < 100 {
			break
		}
		last := rawMessageID(raw[len(raw)-1])
		if last <= 0 || last == offsetID {
			break
		}
		offsetID = last
	}
	sort.SliceStable(messages, func(i, j int) bool {
		if !messages[i].Date.Equal(messages[j].Date) {
			return messages[i].Date.Before(messages[j].Date)
		}
		return messages[i].ID < messages[j].ID
	})
	participants := make([]*model.Peer, 0, len(seenPeers))
	for _, p := range seenPeers {
		participants = append(participants, p)
	}
	sort.SliceStable(participants, func(i, j int) bool {
		return participants[i].DisplayName() < participants[j].DisplayName()
	})
	return messages, participants, nil
}

func rawMessageID(mc tg.MessageClass) int {
	switch v := mc.(type) {
	case *tg.Message:
		return v.ID
	case *tg.MessageService:
		return v.ID
	default:
		return 0
	}
}
