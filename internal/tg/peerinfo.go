package tg

import (
	"context"
	"strings"
	"time"

	"github.com/gotd/td/tg"

	"github.com/alimy/graem/internal/model"
)

func (c *Client) EditPeerInfo(peer *model.Peer, title, about string) {
	if peer == nil || (!peer.IsGroup && !peer.IsChannel) {
		return
	}
	title = strings.TrimSpace(title)
	about = strings.TrimSpace(about)
	if title == "" {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		if title != peer.Title {
			var (
				res tg.UpdatesClass
				err error
			)
			if peer.IsChannel {
				input, inputErr := inputChannel(peer)
				if inputErr != nil {
					c.handler.OnError(inputErr)
					return
				}
				res, err = c.api.ChannelsEditTitle(ctx, &tg.ChannelsEditTitleRequest{
					Channel: input,
					Title:   title,
				})
			} else {
				res, err = c.api.MessagesEditChatTitle(ctx, &tg.MessagesEditChatTitleRequest{
					ChatID: peer.ID,
					Title:  title,
				})
			}
			if err != nil {
				c.log.Zap.Warn("edit peer title", zapString("peer", string(peer.Key)), zapErr(err))
				c.handler.OnError(err)
				return
			}
			c.consumeUpdates(res)
		}
		if about != peer.Bio {
			input, err := inputPeer(peer)
			if err != nil {
				c.handler.OnError(err)
				return
			}
			_, err = c.api.MessagesEditChatAbout(ctx, &tg.MessagesEditChatAboutRequest{
				Peer:  input,
				About: about,
			})
			if err != nil {
				c.log.Zap.Warn("edit peer about", zapString("peer", string(peer.Key)), zapErr(err))
				c.handler.OnError(err)
				return
			}
		}
		c.handler.OnPeerInfo(peer.Key, title, about)
	}()
}
