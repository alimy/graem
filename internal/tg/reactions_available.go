package tg

import (
	"context"
	"strings"
	"time"

	"github.com/gotd/td/tg"
)

func (c *Client) LoadAvailableReactions() ([]string, error) {
	if !c.ready.Load() {
		return nil, errString("reactions are unavailable")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	res, err := c.api.MessagesGetAvailableReactions(ctx, 0)
	if err != nil {
		return nil, err
	}
	list, ok := res.(*tg.MessagesAvailableReactions)
	if !ok {
		return nil, nil
	}
	out := make([]string, 0, len(list.Reactions))
	seen := map[string]bool{}
	for _, reaction := range list.Reactions {
		if reaction.Inactive {
			continue
		}
		emoji := strings.TrimSpace(reaction.Reaction)
		if emoji == "" || seen[emoji] {
			continue
		}
		seen[emoji] = true
		out = append(out, emoji)
	}
	return out, nil
}
