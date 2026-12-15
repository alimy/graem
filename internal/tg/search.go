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

type searchState struct {
	query      string
	peer       model.PeerKey
	seq        int
	nextRate   int
	offsetPeer tg.InputPeerClass
	offsetID   int
	valid      bool
}

func (c *Client) SearchMessages(query string) {
	c.startGlobalSearch(query, false)
}

func (c *Client) SearchMessagesMore(query string) {
	c.startGlobalSearch(query, true)
}

func (c *Client) startGlobalSearch(query string, more bool) {
	query = strings.TrimSpace(query)
	if query == "" {
		return
	}
	if !c.ready.Load() {
		c.handler.OnSearchFailed(query, errString("not connected"), more)
		return
	}
	if !more {
		c.searchMu.Lock()
		c.globalSearch = searchState{query: query, seq: c.globalSearch.seq + 1}
		c.searchMu.Unlock()
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		c.searchMessages(ctx, query, more)
	}()
}

func (c *Client) searchMessages(ctx context.Context, query string, more bool) {
	state := searchState{query: query}
	if more {
		c.searchMu.Lock()
		state = c.globalSearch
		c.searchMu.Unlock()
		if !state.valid || state.query != query {
			c.handler.OnSearchResults(query, nil, true, true)
			return
		}
	} else {
		c.searchMu.Lock()
		state = c.globalSearch
		c.searchMu.Unlock()
	}
	req := &tg.MessagesSearchGlobalRequest{
		Q:      query,
		Filter: &tg.InputMessagesFilterEmpty{},
		Limit:  searchLimit,
	}
	if more {
		req.OffsetRate = state.nextRate
		req.OffsetPeer = state.offsetPeer
		req.OffsetID = state.offsetID
	} else {
		req.OffsetPeer = &tg.InputPeerEmpty{}
	}
	res, err := c.api.MessagesSearchGlobal(ctx, req)
	if err != nil {
		c.log.Zap.Warn("search messages", zapString("query", query), zapErr(err))
		c.handler.OnSearchFailed(query, err, more)
		return
	}

	msgs, next, count := c.parseSearchMessages(res, nil)
	next.query = query
	next.seq = state.seq
	if !more {
		c.searchMu.Lock()
		if c.globalSearch.seq == next.seq {
			next.seq = c.globalSearch.seq
			c.globalSearch = next
		}
		c.searchMu.Unlock()
	} else {
		c.searchMu.Lock()
		if c.globalSearch.seq == state.seq {
			next.seq = state.seq
			c.globalSearch = next
		}
		c.searchMu.Unlock()
	}
	done := count < searchLimit || !next.valid
	c.handler.OnSearchResults(query, msgs, done, more)
}

func (c *Client) SearchChat(peer *model.Peer, query string) {
	c.startChatSearch(peer, query, false)
}

func (c *Client) SearchChatMore(peer *model.Peer, query string) {
	c.startChatSearch(peer, query, true)
}

func (c *Client) startChatSearch(peer *model.Peer, query string, more bool) {
	query = strings.TrimSpace(query)
	if query == "" || peer == nil {
		return
	}
	if !c.ready.Load() {
		c.handler.OnChatSearchFailed(peer.Key, query, errString("not connected"), more)
		return
	}
	if !more {
		c.searchMu.Lock()
		c.chatSearch = searchState{query: query, peer: peer.Key, seq: c.chatSearch.seq + 1}
		c.searchMu.Unlock()
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		c.searchChat(ctx, peer, query, more)
	}()
}

func (c *Client) searchChat(ctx context.Context, peer *model.Peer, query string, more bool) {
	state := searchState{query: query, peer: peer.Key}
	if more {
		c.searchMu.Lock()
		state = c.chatSearch
		c.searchMu.Unlock()
		if !state.valid || state.query != query || state.peer != peer.Key {
			c.handler.OnChatSearchResults(peer.Key, query, nil, true, true)
			return
		}
	} else {
		c.searchMu.Lock()
		state = c.chatSearch
		c.searchMu.Unlock()
	}
	input, err := inputPeer(peer)
	if err != nil {
		c.handler.OnChatSearchFailed(peer.Key, query, err, more)
		return
	}
	req := &tg.MessagesSearchRequest{
		Peer:   input,
		Q:      query,
		Filter: &tg.InputMessagesFilterEmpty{},
		Limit:  searchLimit,
	}
	if more {
		req.OffsetID = state.offsetID
	}
	res, err := c.api.MessagesSearch(ctx, req)
	if err != nil {
		c.log.Zap.Warn("search chat", zapString("peer", string(peer.Key)), zapString("query", query), zapErr(err))
		c.handler.OnChatSearchFailed(peer.Key, query, err, more)
		return
	}
	msgs, next, count := c.parseSearchMessages(res, peer)
	next.query = query
	next.peer = peer.Key
	next.seq = state.seq
	c.searchMu.Lock()
	if c.chatSearch.seq == state.seq {
		next.seq = state.seq
		c.chatSearch = next
	}
	c.searchMu.Unlock()
	done := count < searchLimit || !next.valid
	c.handler.OnChatSearchResults(peer.Key, query, msgs, done, more)
}

func (c *Client) parseSearchMessages(res tg.MessagesMessagesClass, fallback *model.Peer) ([]*model.Message, searchState, int) {
	raw, es, peers, notModified := c.collectMessages(res)
	if notModified {
		return nil, searchState{}, 0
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
	return msgs, c.nextSearchState(res, msgs, fallback), len(raw)
}

func (c *Client) nextSearchState(res tg.MessagesMessagesClass, msgs []*model.Message, fallback *model.Peer) searchState {
	if len(msgs) == 0 {
		return searchState{}
	}
	var nextRate int
	switch v := res.(type) {
	case *tg.MessagesMessages:
		return searchState{}
	case *tg.MessagesMessagesSlice:
		if rate, ok := v.GetNextRate(); ok {
			nextRate = rate
		}
	case *tg.MessagesChannelMessages:
	default:
		return searchState{}
	}
	last := msgs[len(msgs)-1]
	if nextRate == 0 {
		nextRate = int(last.Date.Unix())
	}
	state := searchState{
		nextRate: nextRate,
		offsetID: last.ID,
		valid:    true,
	}
	if fallback != nil {
		state.peer = fallback.Key
		if input, err := inputPeer(fallback); err == nil {
			state.offsetPeer = input
		}
	}
	if state.offsetPeer == nil {
		if p := c.cachedPeer(last.Peer); p != nil {
			if input, err := inputPeer(p); err == nil {
				state.offsetPeer = input
			}
		}
	}
	if state.offsetPeer == nil {
		return searchState{}
	}
	return state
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
