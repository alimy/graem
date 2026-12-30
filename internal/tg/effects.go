package tg

import (
	"context"
	"time"

	"github.com/alimy/graem/internal/model"
)

func (c *Client) LoadAvailableEffects() ([]model.MessageEffect, error) {
	if !c.ready.Load() {
		return nil, errString("telegram client is not ready")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	res, err := c.api.MessagesGetAvailableEffects(ctx, 0)
	if err != nil {
		return nil, err
	}
	modified, ok := res.AsModified()
	if !ok {
		return nil, nil
	}
	out := make([]model.MessageEffect, 0, len(modified.Effects))
	for _, e := range modified.Effects {
		out = append(out, model.MessageEffect{
			ID:      e.ID,
			Emoji:   e.Emoticon,
			Premium: e.PremiumRequired,
		})
	}
	return out, nil
}
