package tg

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/gotd/td/tg"

	"github.com/alimy/graem/internal/model"
)

func (c *Client) InlineQuery(peer *model.Peer, username, query string) (*model.InlineResults, error) {
	return c.inlineQuery(peer, username, query, "")
}

func (c *Client) InlineQueryPage(peer *model.Peer, username, query, offset string) (*model.InlineResults, error) {
	return c.inlineQuery(peer, username, query, offset)
}

func (c *Client) inlineQuery(peer *model.Peer, username, query, offset string) (*model.InlineResults, error) {
	username = strings.TrimPrefix(strings.TrimSpace(username), "@")
	if peer == nil || username == "" {
		return nil, errors.New("inline: invalid query")
	}
	if !c.ready.Load() {
		return nil, errors.New("inline: telegram client is not ready")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	res, err := c.api.ContactsResolveUsername(ctx, &tg.ContactsResolveUsernameRequest{Username: username})
	if err != nil {
		return nil, err
	}
	var user *tg.User
	for _, raw := range res.Users {
		if u, ok := raw.(*tg.User); ok && u.Bot {
			user = u
			break
		}
	}
	if user == nil {
		return nil, errors.New("inline: that username is not a bot")
	}
	inputPeerValue, err := inputPeer(peer)
	if err != nil {
		return nil, err
	}
	bot, err := c.api.MessagesGetInlineBotResults(ctx, &tg.MessagesGetInlineBotResultsRequest{
		Bot:    &tg.InputUser{UserID: user.ID, AccessHash: user.AccessHash},
		Peer:   inputPeerValue,
		Query:  query,
		Offset: offset,
	})
	if err != nil {
		return nil, err
	}
	out := &model.InlineResults{QueryID: bot.QueryID}
	if next, ok := bot.GetNextOffset(); ok {
		out.NextOffset = next
	}
	if pm, ok := bot.GetSwitchPm(); ok {
		out.SwitchPMText = pm.Text
		out.SwitchPMStart = pm.StartParam
	}
	if web, ok := bot.GetSwitchWebview(); ok {
		out.SwitchWebViewText = web.Text
		out.SwitchWebViewURL = web.URL
	}
	for _, raw := range bot.Results {
		switch v := raw.(type) {
		case *tg.BotInlineResult:
			result := model.InlineResult{ID: v.ID, Type: v.Type, Title: v.Title, Description: v.Description}
			if thumb, ok := v.GetThumb(); ok {
				result.ThumbURL = webDocumentURL(thumb)
			}
			out.Results = append(out.Results, result)
		case *tg.BotInlineMediaResult:
			out.Results = append(out.Results, model.InlineResult{
				ID: v.ID, Type: v.Type, Title: v.Title, Description: v.Description,
			})
		}
	}
	return out, nil
}

func webDocumentURL(doc tg.WebDocumentClass) string {
	switch v := doc.(type) {
	case *tg.WebDocument:
		return v.URL
	case *tg.WebDocumentNoProxy:
		return v.URL
	default:
		return ""
	}
}

func (c *Client) SendInlineResult(peer *model.Peer, queryID int64, resultID string, replyTo, topicID int) int64 {
	id := randomID()
	if peer == nil || queryID == 0 || resultID == "" || !c.ready.Load() {
		return id
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		input, err := inputPeer(peer)
		if err != nil {
			c.handler.OnSendFailed(id, err)
			return
		}
		req := &tg.MessagesSendInlineBotResultRequest{
			Peer:       input,
			QueryID:    queryID,
			ID:         resultID,
			RandomID:   id,
			ClearDraft: true,
		}
		if reply := inputReply(replyTo, topicID); reply != nil {
			req.ReplyTo = reply
		}
		res, err := c.api.MessagesSendInlineBotResult(ctx, req)
		if err != nil {
			c.log.Zap.Warn("send inline result", zapString("peer", string(peer.Key)), zapErr(err))
			c.handler.OnSendFailed(id, err)
			c.handler.OnError(err)
			return
		}
		c.consumeUpdates(res)
	}()
	return id
}
