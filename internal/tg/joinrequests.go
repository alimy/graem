package tg

import (
	"context"
	"sort"
	"time"

	"github.com/gotd/td/tg"

	"github.com/alimy/graem/internal/model"
)

func (c *Client) LoadJoinRequests(peer *model.Peer) {
	if peer == nil {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		input, err := inputPeer(peer)
		if err != nil {
			c.handler.OnError(err)
			return
		}
		res, err := c.api.MessagesGetChatInviteImporters(ctx, &tg.MessagesGetChatInviteImportersRequest{
			Requested: true,
			Peer:      input,
			Limit:     100,
		})
		if err != nil {
			c.log.Zap.Warn("load join requests", zapString("peer", string(peer.Key)), zapErr(err))
			c.handler.OnError(err)
			return
		}
		es := newEntitySet(0).absorb(res.Users)
		requests := make([]model.JoinRequest, 0, len(res.Importers))
		for _, importer := range res.Importers {
			user, ok := es.users[importer.UserID]
			if !ok {
				continue
			}
			member := peerFromUser(user)
			if member == nil {
				continue
			}
			c.rememberPeer(member)
			about, _ := importer.GetAbout()
			requests = append(requests, model.JoinRequest{
				User:  member,
				About: about,
				Date:  time.Unix(int64(importer.Date), 0),
			})
		}
		sort.SliceStable(requests, func(i, j int) bool {
			return requests[i].Date.Before(requests[j].Date)
		})
		c.handler.OnJoinRequests(peer.Key, requests, res.Count)
	}()
}

func (c *Client) ResolveJoinRequest(peer, user *model.Peer, approve bool) {
	if peer == nil || user == nil {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		input, err := inputPeer(peer)
		if err != nil {
			c.handler.OnError(err)
			return
		}
		userInput, err := inputUser(user)
		if err != nil {
			c.handler.OnError(err)
			return
		}
		res, err := c.api.MessagesHideChatJoinRequest(ctx, &tg.MessagesHideChatJoinRequestRequest{
			Approved: approve,
			Peer:     input,
			UserID:   userInput,
		})
		if err != nil {
			c.log.Zap.Warn("resolve join request", zapString("peer", string(peer.Key)), zapString("user", string(user.Key)), zapErr(err))
			c.handler.OnError(err)
			return
		}
		c.consumeUpdates(res)
		c.handler.OnJoinRequestResolved(peer.Key, user.Key, approve)
	}()
}
