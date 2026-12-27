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

func (c *Client) LoadInviteLinks(peer *model.Peer, allAdmins bool) ([]model.ExportedInvite, error) {
	if !c.ready.Load() || peer == nil {
		return nil, errString("telegram client is not ready")
	}
	input, err := inputPeer(peer)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	admin := tg.InputUserClass(&tg.InputUserSelf{})
	if allAdmins {
		admin = &tg.InputUserEmpty{}
	}
	res, err := c.api.MessagesGetExportedChatInvites(ctx, &tg.MessagesGetExportedChatInvitesRequest{
		Peer:    input,
		AdminID: admin,
		Limit:   100,
	})
	if err != nil {
		return nil, err
	}
	links := make([]model.ExportedInvite, 0, len(res.Invites))
	for _, raw := range res.Invites {
		if invite, ok := exportedInvite(raw); ok {
			links = append(links, invite)
		}
	}
	return links, nil
}

func (c *Client) CreateInviteLink(peer *model.Peer, title string, usageLimit int, expireDate time.Time, requestNeeded bool) (model.ExportedInvite, error) {
	if !c.ready.Load() || peer == nil {
		return model.ExportedInvite{}, errString("telegram client is not ready")
	}
	input, err := inputPeer(peer)
	if err != nil {
		return model.ExportedInvite{}, err
	}
	req := &tg.MessagesExportChatInviteRequest{Peer: input}
	if title != "" {
		req.SetTitle(title)
	}
	if usageLimit > 0 {
		req.SetUsageLimit(usageLimit)
	}
	if requestNeeded {
		req.SetRequestNeeded(true)
	}
	if !expireDate.IsZero() {
		req.SetExpireDate(int(expireDate.Unix()))
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	raw, err := c.api.MessagesExportChatInvite(ctx, req)
	if err != nil {
		return model.ExportedInvite{}, err
	}
	invite, ok := exportedInvite(raw)
	if !ok {
		return model.ExportedInvite{}, errString("no invite link")
	}
	return invite, nil
}

func (c *Client) EditInviteLink(peer *model.Peer, link, title string, usageLimit int, revoke bool) (model.ExportedInvite, error) {
	if !c.ready.Load() || peer == nil {
		return model.ExportedInvite{}, errString("telegram client is not ready")
	}
	input, err := inputPeer(peer)
	if err != nil {
		return model.ExportedInvite{}, err
	}
	req := &tg.MessagesEditExportedChatInviteRequest{Peer: input, Link: link}
	if revoke {
		req.SetRevoked(true)
	} else {
		req.SetTitle(title)
		req.SetUsageLimit(usageLimit)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	res, err := c.api.MessagesEditExportedChatInvite(ctx, req)
	if err != nil {
		return model.ExportedInvite{}, err
	}
	switch value := res.(type) {
	case *tg.MessagesExportedChatInvite:
		invite, _ := exportedInvite(value.Invite)
		return invite, nil
	case *tg.MessagesExportedChatInviteReplaced:
		invite, _ := exportedInvite(value.NewInvite)
		return invite, nil
	default:
		return model.ExportedInvite{}, errString("no invite link")
	}
}

func (c *Client) DeleteInviteLink(peer *model.Peer, link string) error {
	if !c.ready.Load() || peer == nil {
		return errString("telegram client is not ready")
	}
	input, err := inputPeer(peer)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	ok, err := c.api.MessagesDeleteExportedChatInvite(ctx, &tg.MessagesDeleteExportedChatInviteRequest{
		Peer: input,
		Link: link,
	})
	if err != nil {
		return err
	}
	if !ok {
		return errString("could not delete invite link")
	}
	return nil
}

func exportedInvite(raw tg.ExportedChatInviteClass) (model.ExportedInvite, bool) {
	invite, ok := raw.(*tg.ChatInviteExported)
	if !ok || invite.Link == "" {
		return model.ExportedInvite{}, false
	}
	out := model.ExportedInvite{
		Link:          invite.Link,
		Revoked:       invite.Revoked,
		Permanent:     invite.Permanent,
		RequestNeeded: invite.RequestNeeded,
	}
	if title, ok := invite.GetTitle(); ok {
		out.Title = title
	}
	if limit, ok := invite.GetUsageLimit(); ok {
		out.UsageLimit = limit
	}
	if usage, ok := invite.GetUsage(); ok {
		out.Usage = usage
	}
	if requested, ok := invite.GetRequested(); ok {
		out.Requested = requested
	}
	if invite.Date != 0 {
		out.Date = time.Unix(int64(invite.Date), 0)
	}
	if expire, ok := invite.GetExpireDate(); ok && expire != 0 {
		out.ExpireDate = time.Unix(int64(expire), 0)
	}
	return out, true
}
