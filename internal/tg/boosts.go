package tg

import (
	"context"
	"time"

	"github.com/alimy/graem/internal/model"
)

func (c *Client) LoadChannelBoosts(peer *model.Peer) (*model.ChannelBoosts, error) {
	if !c.ready.Load() || peer == nil || peer.Kind != model.PeerChannel {
		return nil, errString("channel boosts are unavailable")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	input, err := inputPeer(peer)
	if err != nil {
		return nil, err
	}
	res, err := c.api.PremiumGetBoostsStatus(ctx, input)
	if err != nil {
		return nil, err
	}
	status := &model.ChannelBoosts{
		Level:              res.Level,
		Boosts:             res.Boosts,
		CurrentLevelBoosts: res.CurrentLevelBoosts,
		MyBoost:            res.MyBoost,
		BoostURL:           res.BoostURL,
	}
	if next, ok := res.GetNextLevelBoosts(); ok {
		status.NextLevelBoosts = next
	}
	if gift, ok := res.GetGiftBoosts(); ok {
		status.GiftBoosts = gift
	}
	return status, nil
}
