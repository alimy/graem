package tg

import (
	"context"
	"strings"
	"time"

	"github.com/gotd/td/tg"

	"github.com/alimy/graem/internal/model"
)

func (c *Client) ResolveUsername(username string, messageID int) {
	username = strings.TrimPrefix(strings.TrimSpace(username), "@")
	if username == "" {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		res, err := c.api.ContactsResolveUsername(ctx, &tg.ContactsResolveUsernameRequest{
			Username: username,
		})
		if err != nil {
			c.log.Zap.Warn("resolve username", zapString("username", username), zapErr(err))
			c.handler.OnError(err)
			return
		}
		es := newEntitySet(0).absorb(res.Users, res.Chats)
		key := keyFromPeer(res.Peer)
		peer := c.peerRef(key, es)
		if peer == nil {
			c.handler.OnError(errString("could not resolve that link"))
			return
		}
		c.handler.OnPeers([]*model.Peer{peer})
		c.handler.OnLinkResolved(peer, messageID)
	}()
}
