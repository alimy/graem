package tg

import (
	"context"
	"time"

	"github.com/gotd/td/tg"

	"github.com/alimy/graem/internal/model"
)

func (c *Client) ExportInviteLink(peer *model.Peer) (string, error) {
	if !c.ready.Load() || peer == nil {
		return "", errString("telegram client is not ready")
	}
	input, err := inputPeer(peer)
	if err != nil {
		return "", err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	raw, err := c.api.MessagesExportChatInvite(ctx, &tg.MessagesExportChatInviteRequest{
		Peer: input,
	})
	if err != nil {
		return "", err
	}
	invite, ok := raw.(*tg.ChatInviteExported)
	if !ok || invite.Link == "" {
		return "", errString("no invite link")
	}
	return invite.Link, nil
}
