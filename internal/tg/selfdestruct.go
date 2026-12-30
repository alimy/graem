package tg

import (
	"context"
	"time"
)

func (c *Client) LoadDefaultHistoryTTL() (int, error) {
	if !c.ready.Load() {
		return 0, errString("telegram client is not ready")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	res, err := c.api.MessagesGetDefaultHistoryTTL(ctx)
	if err != nil {
		return 0, err
	}
	if res == nil {
		return 0, nil
	}
	return res.Period, nil
}

func (c *Client) SetDefaultHistoryTTL(period int) error {
	if !c.ready.Load() {
		return errString("telegram client is not ready")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	_, err := c.api.MessagesSetDefaultHistoryTTL(ctx, period)
	return err
}
