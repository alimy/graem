package tg

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/gotd/td/tg"

	"github.com/alimy/graem/internal/model"
)

func participantPeerKey(p tg.ChannelParticipantClass) model.PeerKey {
	switch v := p.(type) {
	case *tg.ChannelParticipant:
		return model.UserKey(v.UserID)
	case *tg.ChannelParticipantSelf:
		return model.UserKey(v.UserID)
	case *tg.ChannelParticipantAdmin:
		return model.UserKey(v.UserID)
	case *tg.ChannelParticipantCreator:
		return model.UserKey(v.UserID)
	case *tg.ChannelParticipantBanned:
		return keyFromPeer(v.Peer)
	case *tg.ChannelParticipantLeft:
		return keyFromPeer(v.Peer)
	default:
		return ""
	}
}

func adminLogMessageText(mc tg.MessageClass) string {
	if m, ok := mc.(*tg.Message); ok {
		return m.Message
	}
	return ""
}

func parseAdminLogEvent(e tg.ChannelAdminLogEvent) model.AdminLogEvent {
	entry := model.AdminLogEvent{
		ID:    e.ID,
		Date:  time.Unix(int64(e.Date), 0),
		Actor: model.UserKey(e.UserID),
	}
	switch v := e.Action.(type) {
	case *tg.ChannelAdminLogEventActionChangeTitle:
		entry.Kind, entry.Prev, entry.New = "change_title", v.PrevValue, v.NewValue
	case *tg.ChannelAdminLogEventActionChangeAbout:
		entry.Kind, entry.Prev, entry.New = "change_about", v.PrevValue, v.NewValue
	case *tg.ChannelAdminLogEventActionChangeUsername:
		entry.Kind, entry.Prev, entry.New = "change_username", v.PrevValue, v.NewValue
	case *tg.ChannelAdminLogEventActionChangePhoto:
		entry.Kind = "change_photo"
	case *tg.ChannelAdminLogEventActionToggleInvites:
		entry.Kind, entry.Value = "toggle_invites", v.NewValue
	case *tg.ChannelAdminLogEventActionToggleSignatures:
		entry.Kind, entry.Value = "toggle_signatures", v.NewValue
	case *tg.ChannelAdminLogEventActionUpdatePinned:
		entry.Kind, entry.New = "pin_message", adminLogMessageText(v.Message)
	case *tg.ChannelAdminLogEventActionEditMessage:
		entry.Kind, entry.Prev, entry.New = "edit_message", adminLogMessageText(v.PrevMessage), adminLogMessageText(v.NewMessage)
	case *tg.ChannelAdminLogEventActionDeleteMessage:
		entry.Kind, entry.Prev = "delete_message", adminLogMessageText(v.Message)
	case *tg.ChannelAdminLogEventActionParticipantJoin:
		entry.Kind, entry.Target = "join", entry.Actor
	case *tg.ChannelAdminLogEventActionParticipantLeave:
		entry.Kind, entry.Target = "leave", entry.Actor
	case *tg.ChannelAdminLogEventActionParticipantInvite:
		entry.Kind, entry.Target = "invite", participantPeerKey(v.Participant)
	case *tg.ChannelAdminLogEventActionParticipantToggleBan:
		entry.Kind, entry.Target = "toggle_ban", participantPeerKey(v.NewParticipant)
	case *tg.ChannelAdminLogEventActionParticipantToggleAdmin:
		entry.Kind, entry.Target = "toggle_admin", participantPeerKey(v.NewParticipant)
	case *tg.ChannelAdminLogEventActionToggleSlowMode:
		entry.Kind, entry.Prev, entry.New = "slow_mode", fmt.Sprint(v.PrevValue), fmt.Sprint(v.NewValue)
	case *tg.ChannelAdminLogEventActionChangeHistoryTTL:
		entry.Kind, entry.Prev, entry.New = "change_ttl", fmt.Sprint(v.PrevValue), fmt.Sprint(v.NewValue)
	case *tg.ChannelAdminLogEventActionDefaultBannedRights:
		entry.Kind = "default_rights"
	default:
		entry.Kind = "other"
		entry.Other = strings.TrimPrefix(fmt.Sprintf("%T", e.Action), "*tg.")
	}
	return entry
}

func (c *Client) LoadAdminLog(peer *model.Peer, query string) ([]model.AdminLogEvent, []*model.Peer, error) {
	if !c.ready.Load() || peer == nil || peer.Kind != model.PeerChannel {
		return nil, nil, errString("admin log is unavailable")
	}
	input, err := inputChannel(peer)
	if err != nil {
		return nil, nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	res, err := c.api.ChannelsGetAdminLog(ctx, &tg.ChannelsGetAdminLogRequest{
		Channel: input,
		Q:       strings.TrimSpace(query),
		Limit:   50,
	})
	if err != nil {
		return nil, nil, err
	}
	es := newEntitySet(0).absorb(res.Users, res.Chats)
	var peers []*model.Peer
	for _, u := range es.users {
		if p := peerFromUser(u); p != nil {
			c.rememberPeer(p)
			peers = append(peers, p)
		}
	}
	for _, ch := range es.chats {
		if p := peerFromChat(ch); p != nil {
			c.rememberPeer(p)
			peers = append(peers, p)
		}
	}
	for _, ch := range es.channels {
		if p := peerFromChannel(ch); p != nil {
			c.rememberPeer(p)
			peers = append(peers, p)
		}
	}
	events := make([]model.AdminLogEvent, 0, len(res.Events))
	for _, e := range res.Events {
		events = append(events, parseAdminLogEvent(e))
	}
	return events, peers, nil
}
