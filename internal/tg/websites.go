package tg

import (
	"context"
	"time"

	"github.com/alimy/graem/internal/model"
)

func (c *Client) LoadWebAuthorizations() ([]model.WebAuthorization, error) {
	if !c.ready.Load() {
		return nil, errString("telegram client is not ready")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	res, err := c.api.AccountGetWebAuthorizations(ctx)
	if err != nil {
		return nil, err
	}
	titles := map[int64]string{}
	es := newEntitySet(0).absorb(res.Users, nil, nil)
	for _, user := range es.users {
		if p := peerFromUser(user); p != nil {
			titles[p.ID] = p.DisplayName()
			c.rememberPeer(p)
		}
	}
	out := make([]model.WebAuthorization, 0, len(res.Authorizations))
	for _, item := range res.Authorizations {
		entry := model.WebAuthorization{
			Hash:        item.Hash,
			BotID:       item.BotID,
			BotTitle:    titles[item.BotID],
			Domain:      item.Domain,
			Browser:     item.Browser,
			Platform:    item.Platform,
			DateCreated: time.Unix(int64(item.DateCreated), 0),
			DateActive:  time.Unix(int64(item.DateActive), 0),
			IP:          item.IP,
			Region:      item.Region,
		}
		out = append(out, entry)
	}
	return out, nil
}

func (c *Client) TerminateWebAuthorization(hash int64) error {
	if !c.ready.Load() {
		return errString("telegram client is not ready")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	_, err := c.api.AccountResetWebAuthorization(ctx, hash)
	return err
}

func (c *Client) TerminateOtherWebAuthorizations() error {
	if !c.ready.Load() {
		return errString("telegram client is not ready")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	_, err := c.api.AccountResetWebAuthorizations(ctx)
	return err
}
