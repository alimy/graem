package tg

import (
	"context"
	"time"

	"github.com/alimy/graem/internal/model"
)

func (c *Client) LoadAuthorizations() ([]model.Authorization, error) {
	if !c.ready.Load() {
		return nil, errString("telegram client is not ready")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	raw, err := c.api.AccountGetAuthorizations(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]model.Authorization, 0, len(raw.Authorizations))
	for _, item := range raw.Authorizations {
		var created, active time.Time
		if item.DateCreated > 0 {
			created = time.Unix(int64(item.DateCreated), 0)
		}
		if item.DateActive > 0 {
			active = time.Unix(int64(item.DateActive), 0)
		}
		out = append(out, model.Authorization{
			Hash:            item.Hash,
			Current:         item.Current,
			DeviceModel:     item.DeviceModel,
			Platform:        item.Platform,
			SystemVersion:   item.SystemVersion,
			AppName:         item.AppName,
			AppVersion:      item.AppVersion,
			IP:              item.IP,
			Country:         item.Country,
			PasswordPending: item.PasswordPending,
			DateCreated:     created,
			DateActive:      active,
		})
	}
	return out, nil
}

func (c *Client) TerminateAuthorization(hash int64) error {
	if !c.ready.Load() || hash == 0 {
		return errString("telegram client is not ready")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	_, err := c.api.AccountResetAuthorization(ctx, hash)
	return err
}

func (c *Client) TerminateOtherAuthorizations() error {
	if !c.ready.Load() {
		return errString("telegram client is not ready")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	raw, err := c.api.AccountGetAuthorizations(ctx)
	if err != nil {
		return err
	}
	var firstErr error
	for _, item := range raw.Authorizations {
		if item.Current || item.Hash == 0 {
			continue
		}
		if _, err := c.api.AccountResetAuthorization(ctx, item.Hash); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	return firstErr
}
