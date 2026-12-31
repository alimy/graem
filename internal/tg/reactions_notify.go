package tg

import (
	"context"
	"time"

	"github.com/gotd/td/tg"

	"github.com/alimy/graem/internal/model"
)

func reactionNotifyFromTG(raw tg.ReactionNotificationsFromClass) model.ReactionNotifyFrom {
	switch raw.(type) {
	case *tg.ReactionNotificationsFromContacts:
		return model.ReactionNotifyContacts
	case *tg.ReactionNotificationsFromAll:
		return model.ReactionNotifyAll
	default:
		return model.ReactionNotifyNone
	}
}

func reactionNotifyToTG(value model.ReactionNotifyFrom) tg.ReactionNotificationsFromClass {
	switch value {
	case model.ReactionNotifyContacts:
		return &tg.ReactionNotificationsFromContacts{}
	case model.ReactionNotifyAll:
		return &tg.ReactionNotificationsFromAll{}
	default:
		return nil
	}
}

func (c *Client) LoadReactionsNotifySettings() (model.ReactionNotifySettings, error) {
	var out model.ReactionNotifySettings
	if !c.ready.Load() {
		return out, errString("reaction notification settings are unavailable")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	res, err := c.api.AccountGetReactionsNotifySettings(ctx)
	if err != nil {
		return out, err
	}
	out.ShowPreviews = res.ShowPreviews
	if raw, ok := res.GetMessagesNotifyFrom(); ok {
		out.MessagesFrom = reactionNotifyFromTG(raw)
	}
	if raw, ok := res.GetStoriesNotifyFrom(); ok {
		out.StoriesFrom = reactionNotifyFromTG(raw)
	}
	if raw, ok := res.GetPollVotesNotifyFrom(); ok {
		out.PollVotesFrom = reactionNotifyFromTG(raw)
	}
	return out, nil
}

func (c *Client) SetReactionsNotifySettings(settings model.ReactionNotifySettings) {
	if !c.ready.Load() {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		raw := tg.ReactionsNotifySettings{
			Sound:        &tg.NotificationSoundDefault{},
			ShowPreviews: settings.ShowPreviews,
		}
		if from := reactionNotifyToTG(settings.MessagesFrom); from != nil {
			raw.SetMessagesNotifyFrom(from)
		}
		if from := reactionNotifyToTG(settings.StoriesFrom); from != nil {
			raw.SetStoriesNotifyFrom(from)
		}
		if from := reactionNotifyToTG(settings.PollVotesFrom); from != nil {
			raw.SetPollVotesNotifyFrom(from)
		}
		if _, err := c.api.AccountSetReactionsNotifySettings(ctx, raw); err != nil {
			c.log.Zap.Warn("set reactions notify settings", zapErr(err))
		}
	}()
}
