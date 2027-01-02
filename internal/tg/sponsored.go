package tg

import (
	"context"
	"time"

	"github.com/gotd/td/tg"

	"github.com/alimy/graem/internal/model"
)

func (c *Client) LoadSponsoredMessages(peer *model.Peer) (*model.SponsoredMessages, error) {
	if !c.ready.Load() || peer == nil {
		return nil, errString("sponsored messages are unavailable")
	}
	input, err := inputPeer(peer)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	res, err := c.api.MessagesGetSponsoredMessages(ctx, &tg.MessagesGetSponsoredMessagesRequest{Peer: input})
	if err != nil {
		return nil, err
	}
	list, ok := res.(*tg.MessagesSponsoredMessages)
	if !ok {
		return &model.SponsoredMessages{}, nil
	}
	es := newEntitySet(0).absorb(list.Users, list.Chats)
	out := &model.SponsoredMessages{PostsBetween: list.PostsBetween}
	for _, raw := range list.Messages {
		out.Messages = append(out.Messages, c.parseSponsoredMessage(raw, es))
	}
	return out, nil
}

func (c *Client) parseSponsoredMessage(raw tg.SponsoredMessage, es entitySet) model.SponsoredMessage {
	message := model.SponsoredMessage{
		RandomID:       append([]byte(nil), raw.RandomID...),
		URL:            raw.URL,
		Title:          raw.Title,
		Text:           raw.Message,
		Entities:       parseEntities(raw.Entities),
		ButtonText:     raw.ButtonText,
		Recommended:    raw.Recommended,
		CanReport:      raw.CanReport,
		SponsorInfo:    raw.SponsorInfo,
		AdditionalInfo: raw.AdditionalInfo,
	}
	if media, ok := raw.GetMedia(); ok {
		message.Media = c.parseMedia(media, es)
	}
	return message
}

func (c *Client) ViewSponsoredMessage(randomID []byte) {
	if !c.ready.Load() || len(randomID) == 0 {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if _, err := c.api.MessagesViewSponsoredMessage(ctx, randomID); err != nil {
			c.log.Zap.Debug("view sponsored message", zapErr(err))
		}
	}()
}

func (c *Client) ClickSponsoredMessage(randomID []byte) {
	if !c.ready.Load() || len(randomID) == 0 {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		req := &tg.MessagesClickSponsoredMessageRequest{RandomID: randomID}
		if _, err := c.api.MessagesClickSponsoredMessage(ctx, req); err != nil {
			c.log.Zap.Debug("click sponsored message", zapErr(err))
		}
	}()
}

func (c *Client) ReportSponsoredMessage(randomID, option []byte) (*model.SponsoredReportResult, error) {
	if !c.ready.Load() || len(randomID) == 0 {
		return nil, errString("sponsored messages are unavailable")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	res, err := c.api.MessagesReportSponsoredMessage(ctx, &tg.MessagesReportSponsoredMessageRequest{
		RandomID: randomID,
		Option:   option,
	})
	if err != nil {
		return nil, err
	}
	out := &model.SponsoredReportResult{}
	switch v := res.(type) {
	case *tg.ChannelsSponsoredMessageReportResultChooseOption:
		out.Kind = model.SponsoredReportChooseOption
		out.Title = v.Title
		for _, opt := range v.Options {
			out.Options = append(out.Options, model.SponsoredReportOption{
				Text:   opt.Text,
				Option: append([]byte(nil), opt.Option...),
			})
		}
	case *tg.ChannelsSponsoredMessageReportResultReported:
		out.Kind = model.SponsoredReportReported
	case *tg.ChannelsSponsoredMessageReportResultAdsHidden:
		out.Kind = model.SponsoredReportAdsHidden
	default:
		return nil, errString("unexpected sponsored report result")
	}
	return out, nil
}
