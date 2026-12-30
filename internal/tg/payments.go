package tg

import (
	"context"
	"strings"
	"time"

	"github.com/gotd/td/tg"

	"github.com/alimy/graem/internal/model"
)

func (c *Client) PayMessage(peer *model.Peer, msgID int) error {
	if !c.ready.Load() || peer == nil || msgID <= 0 {
		return errString("payment is unavailable")
	}
	input, err := inputPeer(peer)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	invoice := &tg.InputInvoiceMessage{Peer: input, MsgID: msgID}
	form, err := c.api.PaymentsGetPaymentForm(ctx, &tg.PaymentsGetPaymentFormRequest{Invoice: invoice})
	if err != nil {
		return err
	}
	var formID int64
	var details tg.Invoice
	switch value := form.(type) {
	case *tg.PaymentsPaymentForm:
		formID, details = value.FormID, value.Invoice
	case *tg.PaymentsPaymentFormStarGift:
		formID, details = value.FormID, value.Invoice
	default:
		return errString("unsupported payment form")
	}
	if !strings.EqualFold(details.Currency, "XTR") {
		return errString("this payment method is not supported in-app yet")
	}
	if formID == 0 {
		return errString("payment form is unavailable")
	}
	result, err := c.api.PaymentsSendStarsForm(ctx, &tg.PaymentsSendStarsFormRequest{
		FormID:  formID,
		Invoice: invoice,
	})
	if err != nil {
		return err
	}
	switch value := result.(type) {
	case *tg.PaymentsPaymentResult:
		c.consumeUpdates(value.Updates)
		return nil
	case *tg.PaymentsPaymentVerificationNeeded:
		if value.URL != "" {
			return errString("payment verification required: " + value.URL)
		}
		return errString("payment verification required")
	default:
		return nil
	}
}
