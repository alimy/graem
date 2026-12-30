package tg

import (
	"context"
	"crypto/rand"
	"time"

	"github.com/gotd/td/telegram/auth"

	"github.com/alimy/graem/internal/model"
)

func (c *Client) LoadTwoStepState() (model.TwoStepState, error) {
	if !c.ready.Load() {
		return model.TwoStepState{}, errString("telegram client is not ready")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	password, err := c.api.AccountGetPassword(ctx)
	if err != nil {
		return model.TwoStepState{}, err
	}
	state := model.TwoStepState{
		Enabled:     password.HasPassword,
		Hint:        password.Hint,
		HasRecovery: password.HasRecovery,
	}
	if pattern, ok := password.GetLoginEmailPattern(); ok {
		state.LoginEmail = pattern
	}
	if pattern, ok := password.GetEmailUnconfirmedPattern(); ok {
		state.PendingEmail = pattern
	}
	if passkeys, passErr := c.api.AccountGetPasskeys(ctx); passErr == nil && passkeys != nil {
		for _, passkey := range passkeys.Passkeys {
			if passkey.ID == "" {
				continue
			}
			entry := model.Passkey{ID: passkey.ID, Name: passkey.Name}
			if passkey.Date > 0 {
				entry.Date = time.Unix(int64(passkey.Date), 0)
			}
			state.Passkeys = append(state.Passkeys, entry)
		}
	}
	return state, nil
}

func (c *Client) DeletePasskey(id string) error {
	if !c.ready.Load() || id == "" {
		return errString("passkey is unavailable")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	_, err := c.api.AccountDeletePasskey(ctx, id)
	return err
}

func (c *Client) UpdateTwoStepPassword(current, next, hint string) error {
	if !c.ready.Load() {
		return errString("telegram client is not ready")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	client := auth.NewClient(c.api, rand.Reader, c.cfg.APIID, c.cfg.APIHash)
	return client.UpdatePassword(ctx, next, auth.UpdatePasswordOptions{
		Hint: hint,
		Password: func(context.Context) (string, error) {
			return current, nil
		},
	})
}
