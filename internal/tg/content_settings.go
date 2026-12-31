package tg

import (
	"context"
	"time"

	"github.com/gotd/td/tg"

	"github.com/alimy/graem/internal/model"
)

func (c *Client) LoadContentSettings() (model.ContentSettings, error) {
	var out model.ContentSettings
	if !c.ready.Load() {
		return out, errString("content settings are unavailable")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	res, err := c.api.AccountGetContentSettings(ctx)
	if err != nil {
		return out, err
	}
	out.SensitiveEnabled = res.SensitiveEnabled
	out.SensitiveCanChange = res.SensitiveCanChange
	return out, nil
}

func (c *Client) SetContentSettings(sensitiveEnabled bool) error {
	if !c.ready.Load() {
		return errString("content settings are unavailable")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	req := &tg.AccountSetContentSettingsRequest{}
	req.SetSensitiveEnabled(sensitiveEnabled)
	_, err := c.api.AccountSetContentSettings(ctx, req)
	return err
}
