package tg

import (
	"context"
	"time"

	"github.com/gotd/td/tg"

	"github.com/alimy/graem/internal/model"
)

func notifyInputForKind(kind string) tg.InputNotifyPeerClass {
	switch kind {
	case "groups":
		return &tg.InputNotifyChats{}
	case "channels":
		return &tg.InputNotifyBroadcasts{}
	default:
		return &tg.InputNotifyUsers{}
	}
}

func (c *Client) LoadNotifyDefaults() (model.NotifyDefaults, error) {
	var out model.NotifyDefaults
	if !c.ready.Load() {
		return out, errString("notification settings are unavailable")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	load := func(kind string) (model.NotifySettings, error) {
		res, err := c.api.AccountGetNotifySettings(ctx, notifyInputForKind(kind))
		if err != nil {
			return model.NotifySettings{}, err
		}
		settings := notifySettingsFrom(*res)
		settings.SoundSet = true
		return settings, nil
	}
	var err error
	if out.Users, err = load("users"); err != nil {
		return out, err
	}
	if out.Groups, err = load("groups"); err != nil {
		return out, err
	}
	if out.Channels, err = load("channels"); err != nil {
		return out, err
	}
	return out, nil
}

func (c *Client) SetNotifyDefault(kind string, settings model.NotifySettings) {
	if !c.ready.Load() {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		update := tg.InputPeerNotifySettings{}
		update.SetShowPreviews(settings.ShowPreviews)
		until := 0
		if !settings.MuteUntil.IsZero() {
			until = int(settings.MuteUntil.Unix())
		}
		update.SetMuteUntil(until)
		if settings.SoundSet || !settings.Sound {
			if settings.Sound {
				update.SetSound(&tg.NotificationSoundDefault{})
			} else {
				update.SetSound(&tg.NotificationSoundNone{})
			}
		}
		if _, err := c.api.AccountUpdateNotifySettings(ctx, &tg.AccountUpdateNotifySettingsRequest{
			Peer:     notifyInputForKind(kind),
			Settings: update,
		}); err != nil {
			c.log.Zap.Warn("set default notify settings", zapErr(err))
		}
	}()
}
