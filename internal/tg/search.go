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
	opts       model.SearchOptions
	peer       model.PeerKey
	seq        int
	nextRate   int
	offsetPeer tg.InputPeerClass
	offsetID   int
	valid      bool
}

func (c *Client) SearchMessages(query string, opts model.SearchOptions) {
	c.startGlobalSearch(query, opts, false)
}

func (c *Client) SearchMessagesMore(query string, opts model.SearchOptions) {
	c.startGlobalSearch(query, opts, true)
}

func (c *Client) startGlobalSearch(query string, opts model.SearchOptions, more bool) {
	query = strings.TrimSpace(query)
	opts = normalizeSearchOptions(opts)
	if query == "" {
		return
	}
	if !c.ready.Load() {
		c.handler.OnSearchFailed(query, opts, errString("not connected"), more)
		return
	}
	if !more {
		c.searchMu.Lock()
		c.globalSearch = searchState{query: query, opts: opts, seq: c.globalSearch.seq + 1}
		c.searchMu.Unlock()
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		c.searchMessages(ctx, query, opts, more)
	}()
}

func (c *Client) searchMessages(ctx context.Context, query string, opts model.SearchOptions, more bool) {
	state := searchState{query: query, opts: opts}
	if more {
		c.searchMu.Lock()
		state = c.globalSearch
		c.searchMu.Unlock()
		if !state.valid || state.query != query || state.opts != opts {
			c.handler.OnSearchResults(query, opts, nil, true, true)
			return
		}
	} else {
		c.searchMu.Lock()
		state = c.globalSearch
		c.searchMu.Unlock()
	}
	req := &tg.MessagesSearchGlobalRequest{
		Q:      query,
		Filter: messageFilter(opts.Filter),
		Limit:  searchLimit,
	}
	setSearchDates(&req.MinDate, &req.MaxDate, opts)
	if opts.FolderID >= 0 {
		req.SetFolderID(opts.FolderID)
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
		c.handler.OnSearchFailed(query, opts, err, more)
		return
	}

	msgs, next, count := c.parseSearchMessages(res, nil)
	next.query = query
	next.opts = opts
	next.seq = state.seq
	c.searchMu.Lock()
	current := c.globalSearch.seq == state.seq
	if current {
		c.globalSearch = next
	}
	c.searchMu.Unlock()
	if !current {
		return
	}
	done := count < searchLimit || !next.valid
	c.handler.OnSearchResults(query, opts, msgs, done, more)
}

func (c *Client) SearchChat(peer *model.Peer, query string, opts model.SearchOptions) {
	c.startChatSearch(peer, query, opts, false)
}

func (c *Client) SearchChatMore(peer *model.Peer, query string, opts model.SearchOptions) {
	c.startChatSearch(peer, query, opts, true)
}

func (c *Client) startChatSearch(peer *model.Peer, query string, opts model.SearchOptions, more bool) {
	query = strings.TrimSpace(query)
	opts = normalizeSearchOptions(opts)
	if query == "" || peer == nil {
		return
	}
	if !c.ready.Load() {
		c.handler.OnChatSearchFailed(peer.Key, query, opts, errString("not connected"), more)
		return
	}
	if !more {
		c.searchMu.Lock()
		c.chatSearch = searchState{query: query, opts: opts, peer: peer.Key, seq: c.chatSearch.seq + 1}
		c.searchMu.Unlock()
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		c.searchChat(ctx, peer, query, opts, more)
	}()
}

func (c *Client) searchChat(ctx context.Context, peer *model.Peer, query string, opts model.SearchOptions, more bool) {
	state := searchState{query: query, opts: opts, peer: peer.Key}
	if more {
		c.searchMu.Lock()
		state = c.chatSearch
		c.searchMu.Unlock()
		if !state.valid || state.query != query || state.opts != opts || state.peer != peer.Key {
			c.handler.OnChatSearchResults(peer.Key, query, opts, nil, true, true)
			return
		}
	} else {
		c.searchMu.Lock()
		state = c.chatSearch
		c.searchMu.Unlock()
	}
	input, err := inputPeer(peer)
	if err != nil {
		c.handler.OnChatSearchFailed(peer.Key, query, opts, err, more)
		return
	}
	req := &tg.MessagesSearchRequest{
		Peer:   input,
		Q:      query,
		Filter: messageFilter(opts.Filter),
		Limit:  searchLimit,
	}
	setSearchDates(&req.MinDate, &req.MaxDate, opts)
	if opts.From != "" {
		from := c.cachedPeer(opts.From)
		if from == nil {
			c.handler.OnChatSearchFailed(peer.Key, query, opts, errString("sender is not available"), more)
			return
		}
		fromInput, inputErr := inputPeer(from)
		if inputErr != nil {
			c.handler.OnChatSearchFailed(peer.Key, query, opts, inputErr, more)
			return
		}
		req.SetFromID(fromInput)
	}
	if more {
		req.OffsetID = state.offsetID
	}
	res, err := c.api.MessagesSearch(ctx, req)
	if err != nil {
		c.log.Zap.Warn("search chat", zapString("peer", string(peer.Key)), zapString("query", query), zapErr(err))
		c.handler.OnChatSearchFailed(peer.Key, query, opts, err, more)
		return
	}
	msgs, next, count := c.parseSearchMessages(res, peer)
	next.query = query
	next.opts = opts
	next.peer = peer.Key
	next.seq = state.seq
	c.searchMu.Lock()
	current := c.chatSearch.seq == state.seq
	if current {
		c.chatSearch = next
	}
	c.searchMu.Unlock()
	if !current {
		return
	}
	done := count < searchLimit || !next.valid
	c.handler.OnChatSearchResults(peer.Key, query, opts, msgs, done, more)
}

func setSearchDates(minDate, maxDate *int, opts model.SearchOptions) {
	if !opts.MinDate.IsZero() {
		*minDate = int(opts.MinDate.Unix())
	}
	if !opts.MaxDate.IsZero() {
		*maxDate = int(opts.MaxDate.Unix())
	}
}

func normalizeSearchOptions(opts model.SearchOptions) model.SearchOptions {
	opts.Filter = normalizeSearchFilter(opts.Filter)
	if opts.FolderID < -1 {
		opts.FolderID = -1
	}
	return opts
}

func normalizeSearchFilter(filter model.SearchFilter) model.SearchFilter {
	switch filter {
	case model.SearchFilterPhotos, model.SearchFilterVideos, model.SearchFilterMedia,
		model.SearchFilterFiles, model.SearchFilterLinks, model.SearchFilterVoice,
		model.SearchFilterAudio:
		return filter
	default:
		return model.SearchFilterAll
	}
}

func messageFilter(filter model.SearchFilter) tg.MessagesFilterClass {
	switch filter {
	case model.SearchFilterPhotos:
		return &tg.InputMessagesFilterPhotos{}
	case model.SearchFilterVideos:
		return &tg.InputMessagesFilterVideo{}
	case model.SearchFilterMedia:
		return &tg.InputMessagesFilterPhotoVideo{}
	case model.SearchFilterFiles:
		return &tg.InputMessagesFilterDocument{}
	case model.SearchFilterLinks:
		return &tg.InputMessagesFilterURL{}
	case model.SearchFilterVoice:
		return &tg.InputMessagesFilterVoice{}
	case model.SearchFilterAudio:
		return &tg.InputMessagesFilterMusic{}
	default:
		return &tg.InputMessagesFilterEmpty{}
	}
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
	c.emitServiceActionPeers(msgs)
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

func (c *Client) LoadHistoryAt(peer *model.Peer, topicID, targetID int) {
	if !c.ready.Load() || peer == nil || targetID <= 0 {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		c.loadHistoryAt(ctx, peer, topicID, targetID)
	}()
}

func (c *Client) loadHistoryAt(ctx context.Context, peer *model.Peer, topicID, targetID int) {
	input, err := inputPeer(peer)
	if err != nil {
		c.handler.OnHistoryAt(peer.Key, topicID, nil, targetID)
		return
	}
	var res tg.MessagesMessagesClass
	if peer.IsForum && topicID > 0 {
		res, err = c.api.MessagesGetReplies(ctx, &tg.MessagesGetRepliesRequest{
			Peer:      input,
			MsgID:     topicID,
			OffsetID:  targetID + 1,
			AddOffset: -20,
			Limit:     60,
			Hash:      0,
		})
	} else {
		res, err = c.api.MessagesGetHistory(ctx, &tg.MessagesGetHistoryRequest{
			Peer:      input,
			OffsetID:  targetID + 1,
			AddOffset: -20,
			Limit:     60,
			Hash:      0,
		})
	}
	if err != nil {
		c.log.Zap.Warn("load history around", zapString("peer", string(peer.Key)), zapInt("topic", topicID), zapInt("target", targetID), zapErr(err))
		c.handler.OnHistoryAt(peer.Key, topicID, nil, targetID)
		c.handler.OnError(err)
		return
	}

	raw, es, peers, notModified := c.collectMessages(res)
	if notModified {
		c.handler.OnHistoryAt(peer.Key, topicID, nil, targetID)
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
	c.emitServiceActionPeers(msgs)
	sort.SliceStable(msgs, func(i, j int) bool {
		return model.LessMessage(msgs[i], msgs[j])
	})
	c.handler.OnHistoryAt(peer.Key, topicID, msgs, targetID)
}

const sharedMediaLimit = 40

func (c *Client) LoadSharedMedia(peer *model.Peer, filter model.SearchFilter, offsetID int) ([]*model.Message, bool, error) {
	if !c.ready.Load() || peer == nil {
		return nil, true, errString("telegram client is not ready")
	}
	filter = normalizeSearchFilter(filter)
	input, err := inputPeer(peer)
	if err != nil {
		return nil, true, err
	}
	req := &tg.MessagesSearchRequest{
		Peer:   input,
		Filter: messageFilter(filter),
		Limit:  sharedMediaLimit,
	}
	if offsetID > 0 {
		req.OffsetID = offsetID
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	res, err := c.api.MessagesSearch(ctx, req)
	if err != nil {
		return nil, true, err
	}
	msgs, next, count := c.parseSearchMessages(res, peer)
	done := count < sharedMediaLimit || !next.valid
	return msgs, done, nil
}
