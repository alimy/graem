package tg

import (
	"context"
	"time"

	"github.com/gotd/td/tg"

	"github.com/alimy/graem/internal/model"
)

func groupPermissionsFromRights(rights tg.ChatBannedRights) model.GroupPermissions {
	return model.GroupPermissions{
		SendMessages: !rights.SendMessages,
		SendMedia:    !rights.SendMedia,
		SendStickers: !rights.SendStickers,
		SendGifs:     !rights.SendGifs,
		SendInline:   !rights.SendInline,
		EmbedLinks:   !rights.EmbedLinks,
		SendPolls:    !rights.SendPolls,
		ChangeInfo:   !rights.ChangeInfo,
		InviteUsers:  !rights.InviteUsers,
		PinMessages:  !rights.PinMessages,
		ManageTopics: !rights.ManageTopics,
	}
}

func groupRightsFromPermissions(perms model.GroupPermissions) tg.ChatBannedRights {
	return tg.ChatBannedRights{
		SendMessages: !perms.SendMessages,
		SendMedia:    !perms.SendMedia,
		SendStickers: !perms.SendStickers,
		SendGifs:     !perms.SendGifs,
		SendInline:   !perms.SendInline,
		EmbedLinks:   !perms.EmbedLinks,
		SendPolls:    !perms.SendPolls,
		ChangeInfo:   !perms.ChangeInfo,
		InviteUsers:  !perms.InviteUsers,
		PinMessages:  !perms.PinMessages,
		ManageTopics: !perms.ManageTopics,
	}
}

func (c *Client) LoadGroupSettings(peer *model.Peer) (model.GroupPermissions, int, error) {
	perms := model.DefaultGroupPermissions()
	if !c.ready.Load() || peer == nil {
		return perms, 0, errString("group settings are unavailable")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	slowMode := 0
	var chats []tg.ChatClass
	if peer.Kind == model.PeerChannel {
		input, err := inputChannel(peer)
		if err != nil {
			return perms, 0, err
		}
		full, err := c.api.ChannelsGetFullChannel(ctx, input)
		if err != nil {
			return perms, 0, err
		}
		chats = full.Chats
		if detail, ok := full.FullChat.(*tg.ChannelFull); ok {
			if seconds, ok := detail.GetSlowmodeSeconds(); ok {
				slowMode = seconds
			}
		}
	} else if peer.Kind == model.PeerChat {
		full, err := c.api.MessagesGetFullChat(ctx, peer.ID)
		if err != nil {
			return perms, 0, err
		}
		chats = full.Chats
	} else {
		return perms, 0, errString("group settings are only available for groups")
	}
	for _, raw := range chats {
		var rights tg.ChatBannedRights
		var ok bool
		switch chat := raw.(type) {
		case *tg.Channel:
			if chat.ID == peer.ID {
				rights, ok = chat.GetDefaultBannedRights()
			}
		case *tg.Chat:
			if chat.ID == peer.ID {
				rights, ok = chat.GetDefaultBannedRights()
			}
		}
		if ok {
			perms = groupPermissionsFromRights(rights)
		}
		break
	}
	return perms, slowMode, nil
}

func (c *Client) SaveGroupPermissions(peer *model.Peer, perms model.GroupPermissions) error {
	if !c.ready.Load() || peer == nil || (!peer.IsGroup && !peer.IsChannel) {
		return errString("group settings are unavailable")
	}
	input, err := inputPeer(peer)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	res, err := c.api.MessagesEditChatDefaultBannedRights(ctx, &tg.MessagesEditChatDefaultBannedRightsRequest{
		Peer:         input,
		BannedRights: groupRightsFromPermissions(perms),
	})
	if err != nil {
		return err
	}
	c.consumeUpdates(res)
	return nil
}

func (c *Client) SetSlowMode(peer *model.Peer, seconds int) error {
	if !c.ready.Load() || peer == nil || peer.Kind != model.PeerChannel || seconds < 0 {
		return errString("slow mode is unavailable")
	}
	input, err := inputChannel(peer)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	res, err := c.api.ChannelsToggleSlowMode(ctx, &tg.ChannelsToggleSlowModeRequest{
		Channel: input,
		Seconds: seconds,
	})
	if err != nil {
		return err
	}
	c.consumeUpdates(res)
	return nil
}
