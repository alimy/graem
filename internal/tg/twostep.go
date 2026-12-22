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
	return model.TwoStepState{Enabled: password.HasPassword, Hint: password.Hint}, nil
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
