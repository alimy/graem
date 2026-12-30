package tg

import (
	"context"
	"strings"
	"time"

	"github.com/gotd/td/telegram/auth"
	"github.com/gotd/td/tg"

	"github.com/alimy/graem/internal/model"
)

func (c *Client) TransferChatOwner(peer, member *model.Peer, password string) error {
	if !c.ready.Load() || peer == nil || member == nil || member.Kind != model.PeerUser {
		return errString("ownership transfer is unavailable")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	peerInput, err := inputPeer(peer)
	if err != nil {
		return err
	}
	userInput, err := inputUser(member)
	if err != nil {
		return err
	}
	pw, err := c.api.AccountGetPassword(ctx)
	if err != nil {
		return err
	}
	var check tg.InputCheckPasswordSRPClass = &tg.InputCheckPasswordEmpty{}
	if pw.HasPassword {
		if strings.TrimSpace(password) == "" {
			return errString("two-step verification password is required")
		}
		check, err = auth.PasswordHashFor([]byte(password))(ctx, pw)
		if err != nil {
			return err
		}
	}
	res, err := c.api.MessagesEditChatCreator(ctx, &tg.MessagesEditChatCreatorRequest{
		Peer:     peerInput,
		UserID:   userInput,
		Password: check,
	})
	if err != nil {
		return err
	}
	c.consumeUpdates(res)
	return nil
}
