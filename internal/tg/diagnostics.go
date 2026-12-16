package tg

import (
	"context"
	"time"
)

func (c *Client) TestConnection() {
	go func() {
		if !c.ready.Load() {
			c.handler.OnConnectionCheck(0, errString("not connected"))
			return
		}
		ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		defer cancel()
		start := time.Now()
		_, err := c.api.HelpGetConfig(ctx)
		c.handler.OnConnectionCheck(time.Since(start), err)
	}()
}
