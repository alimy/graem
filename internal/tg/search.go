package tg

import (
	"context"
	"sort"
	"strings"
	"time"

	"github.com/gotd/td/tg"

	"github.com/alimy/graem/internal/model"
)

const searchLimit = 50

func (c *Client) SearchMessages(query string) {
	query = strings.TrimSpace(query)
	if query == "" {
		return
	}
	if !c.ready.Load() {
		c.handler.OnSearchFailed(query, errString("not connected"))
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		c.searchMessages(ctx, query)
	}()
}

func (c *Client) searchMessages(ctx context.Context, query string) {
	res, err := c.api.MessagesSearchGlobal(ctx, &tg.MessagesSearchGlobalRequest{
		Q:          query,
		Filter:     &tg.InputMessagesFilterEmpty{},
		OffsetPeer: &tg.InputPeerEmpty{},
		Limit:      searchLimit,
	})
	if err != nil {
		c.log.Zap.Warn("search messages", zapString("query", query), zapErr(err))
		c.handler.OnSearchFailed(query, err)
		return
	}

	msgs, done := c.parseSearchMessages(res)
	c.handler.OnSearchResults(query, msgs, done)
}

func (c *Client) SearchChat(peer *model.Peer, query string) {
	query = strings.TrimSpace(query)
	if query == "" || peer == nil {
		return
	}
	if !c.ready.Load() {
		c.handler.OnChatSearchFailed(peer.Key, query, errString("not connected"))
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		c.searchChat(ctx, peer, query)
	}()
}

func (c *Client) searchChat(ctx context.Context, peer *model.Peer, query string) {
	input, err := inputPeer(peer)
	if err != nil {
		c.handler.OnChatSearchFailed(peer.Key, query, err)
		return
	}
	res, err := c.api.MessagesSearch(ctx, &tg.MessagesSearchRequest{
		Peer:   input,
		Q:      query,
		Filter: &tg.InputMessagesFilterEmpty{},
		Limit:  searchLimit,
	})
	if err != nil {
		c.log.Zap.Warn("search chat", zapString("peer", string(peer.Key)), zapString("query", query), zapErr(err))
		c.handler.OnChatSearchFailed(peer.Key, query, err)
		return
	}
	msgs, done := c.parseSearchMessages(res)
	c.handler.OnChatSearchResults(peer.Key, query, msgs, done)
}

func (c *Client) parseSearchMessages(res tg.MessagesMessagesClass) ([]*model.Message, bool) {
	raw, es, peers, notModified := c.collectMessages(res)
	if notModified {
		return nil, true
	}
	if len(peers) > 0 {
		c.handler.OnPeers(peers)
	}
	msgs := make([]*model.Message, 0, len(raw))
	for _, mc := range raw {
		if msg := c.parseMessage(mc, es); msg != nil {
			msgs = append(msgs, msg)
		}
	}
	sort.SliceStable(msgs, func(i, j int) bool {
		if !msgs[i].Date.Equal(msgs[j].Date) {
			return msgs[i].Date.After(msgs[j].Date)
		}
		return msgs[i].ID > msgs[j].ID
	})
	return msgs, len(raw) < searchLimit
}

func (c *Client) LoadHistoryAt(peer *model.Peer, targetID int) {
	if !c.ready.Load() || peer == nil || targetID <= 0 {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		c.loadHistoryAt(ctx, peer, targetID)
	}()
}

func (c *Client) loadHistoryAt(ctx context.Context, peer *model.Peer, targetID int) {
	input, err := inputPeer(peer)
	if err != nil {
		c.handler.OnHistoryAt(peer.Key, nil, targetID)
		return
	}
	res, err := c.api.MessagesGetHistory(ctx, &tg.MessagesGetHistoryRequest{
		Peer:      input,
		OffsetID:  targetID + 1,
		AddOffset: -20,
		Limit:     60,
		Hash:      0,
	})
	if err != nil {
		c.log.Zap.Warn("load history around", zapString("peer", string(peer.Key)), zapInt("target", targetID), zapErr(err))
		c.handler.OnHistoryAt(peer.Key, nil, targetID)
		c.handler.OnError(err)
		return
	}

	raw, es, peers, notModified := c.collectMessages(res)
	if notModified {
		c.handler.OnHistoryAt(peer.Key, nil, targetID)
		return
	}
	if len(peers) > 0 {
		c.handler.OnPeers(peers)
	}
	msgs := make([]*model.Message, 0, len(raw))
	for _, mc := range raw {
		if msg := c.parseMessage(mc, es); msg != nil {
			msgs = append(msgs, msg)
		}
	}
	sort.SliceStable(msgs, func(i, j int) bool {
		return model.LessMessage(msgs[i], msgs[j])
	})
	c.handler.OnHistoryAt(peer.Key, msgs, targetID)
}
