package tg

import (
	"context"
	"time"

	"github.com/gotd/td/tg"

	"github.com/alimy/graem/internal/model"
)

func (c *Client) LoadStars() (model.StarsState, error) {
	if !c.ready.Load() {
		return model.StarsState{}, errString("telegram client is not ready")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	var state model.StarsState
	status, err := c.api.PaymentsGetStarsStatus(ctx, &tg.PaymentsGetStarsStatusRequest{
		Peer: &tg.InputPeerSelf{},
	})
	if err != nil {
		return state, err
	}
	if amount, ok := status.Balance.(*tg.StarsAmount); ok && amount != nil {
		state.Balance = amount.Amount
	}
	if tonRes, tonErr := c.api.PaymentsGetStarsStatus(ctx, &tg.PaymentsGetStarsStatusRequest{
		Peer: &tg.InputPeerSelf{},
		Ton:  true,
	}); tonErr == nil && tonRes != nil {
		if amount, ok := tonRes.Balance.(*tg.StarsTonAmount); ok && amount != nil {
			state.TonBalance = amount.Amount
		}
	}
	if options, optionErr := c.api.PaymentsGetStarsTopupOptions(ctx); optionErr == nil {
		for _, opt := range options {
			state.Topup = append(state.Topup, model.StarsTopup{
				Stars:    opt.Stars,
				Currency: opt.Currency,
				Amount:   opt.Amount,
			})
		}
	}
	if history, ok := status.GetHistory(); ok {
		for _, tr := range history {
			entry := model.StarsTransaction{
				ID:      tr.ID,
				Date:    time.Unix(int64(tr.Date), 0),
				Refund:  tr.Refund,
				Pending: tr.Pending,
				Failed:  tr.Failed,
			}
			if amount, ok := tr.Amount.(*tg.StarsAmount); ok && amount != nil {
				entry.Amount = amount.Amount
			}
			if title, ok := tr.GetTitle(); ok {
				entry.Title = title
			}
			if desc, ok := tr.GetDescription(); ok {
				entry.Description = desc
			}
			state.Transactions = append(state.Transactions, entry)
		}
	}
	promo, err := c.api.HelpGetPremiumPromo(ctx)
	if err == nil && promo != nil {
		state.PremiumText = promo.StatusText
		for _, option := range promo.PeriodOptions {
			state.Premium = append(state.Premium, model.PremiumOption{
				Months:   option.Months,
				Currency: option.Currency,
				Amount:   option.Amount,
				BotURL:   option.BotURL,
				Current:  option.Current,
			})
		}
	}
	return state, nil
}
