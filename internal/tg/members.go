package tg

import (
	"context"
	"strings"
	"time"

	"github.com/gotd/td/tg"

	"github.com/alimy/graem/internal/model"
)

type memberRole struct {
	creator bool
	rights  model.AdminRights
	rank    string
	canEdit bool
}

func (c *Client) LoadMembers(peer *model.Peer) {
	if peer == nil || !peer.IsChannel {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		input, err := inputChannel(peer)
		if err != nil {
			c.handler.OnError(err)
			return
		}
		res, err := c.api.ChannelsGetParticipants(ctx, &tg.ChannelsGetParticipantsRequest{
			Channel: input,
			Filter:  &tg.ChannelParticipantsRecent{},
			Offset:  0,
			Limit:   200,
			Hash:    0,
		})
		if err != nil {
			c.log.Zap.Warn("load members", zapString("peer", string(peer.Key)), zapErr(err))
			c.handler.OnError(err)
			return
		}
		participants, ok := res.(*tg.ChannelsChannelParticipants)
		if !ok {
			c.handler.OnMembers(peer.Key, nil, 0, false)
			return
		}
		roles := make(map[int64]memberRole)
		var admins []tg.UserClass
		if adminRes, adminErr := c.api.ChannelsGetParticipants(ctx, &tg.ChannelsGetParticipantsRequest{
			Channel: input,
			Filter:  &tg.ChannelParticipantsAdmins{},
			Offset:  0,
			Limit:   200,
			Hash:    0,
		}); adminErr == nil {
			if list, ok := adminRes.(*tg.ChannelsChannelParticipants); ok {
				admins = list.Users
				for _, raw := range list.Participants {
					if userID, role, ok := memberRoleOf(raw); ok {
						roles[userID] = role
					}
				}
			}
		} else {
			c.log.Zap.Debug("load admins", zapString("peer", string(peer.Key)), zapErr(adminErr))
		}
		canManage := false
		if self := c.self; self != nil {
			if role, ok := roles[self.ID]; ok {
				canManage = role.creator || role.canEdit
			} else if selfInput, inputErr := inputPeer(self); inputErr == nil {
				if participant, selfErr := c.api.ChannelsGetParticipant(ctx, &tg.ChannelsGetParticipantRequest{
					Channel:     input,
					Participant: selfInput,
				}); selfErr == nil && participant != nil {
					if _, role, ok := memberRoleOf(participant.Participant); ok {
						canManage = role.creator || role.canEdit
					}
				}
			}
		}
		es := newEntitySet(0).absorb(participants.Users, participants.Chats, admins)
		members := make([]*model.Peer, 0, len(es.users))
		seen := make(map[int64]bool, len(es.users))
		add := func(user *tg.User) {
			if user == nil || seen[user.ID] {
				return
			}
			seen[user.ID] = true
			member := peerFromUser(user)
			if member == nil {
				return
			}
			if role, ok := roles[user.ID]; ok {
				member.IsAdmin = true
				member.IsCreator = role.creator
				member.AdminRights = role.rights
				member.AdminRank = role.rank
			}
			c.rememberPeer(member)
			members = append(members, member)
		}
		for _, raw := range participants.Users {
			if user, ok := raw.(*tg.User); ok {
				add(user)
			}
		}
		for _, raw := range admins {
			if user, ok := raw.(*tg.User); ok {
				add(user)
			}
		}
		c.handler.OnMembers(peer.Key, members, participants.Count, canManage)
	}()
}

func memberRoleOf(raw tg.ChannelParticipantClass) (int64, memberRole, bool) {
	switch participant := raw.(type) {
	case *tg.ChannelParticipantCreator:
		rank, _ := participant.GetRank()
		return participant.UserID, memberRole{
			creator: true,
			rights:  adminRightsFromTG(participant.AdminRights),
			rank:    rank,
			canEdit: true,
		}, true
	case *tg.ChannelParticipantAdmin:
		rank, _ := participant.GetRank()
		return participant.UserID, memberRole{
			rights:  adminRightsFromTG(participant.AdminRights),
			rank:    rank,
			canEdit: participant.CanEdit || participant.AdminRights.AddAdmins,
		}, true
	default:
		return 0, memberRole{}, false
	}
}

func adminRightsFromTG(rights tg.ChatAdminRights) model.AdminRights {
	return model.AdminRights{
		ChangeInfo:            rights.ChangeInfo,
		PostMessages:          rights.PostMessages,
		EditMessages:          rights.EditMessages,
		DeleteMessages:        rights.DeleteMessages,
		BanUsers:              rights.BanUsers,
		InviteUsers:           rights.InviteUsers,
		PinMessages:           rights.PinMessages,
		AddAdmins:             rights.AddAdmins,
		Anonymous:             rights.Anonymous,
		ManageCall:            rights.ManageCall,
		Other:                 rights.Other,
		ManageTopics:          rights.ManageTopics,
		PostStories:           rights.PostStories,
		EditStories:           rights.EditStories,
		DeleteStories:         rights.DeleteStories,
		ManageDirectMessages:  rights.ManageDirectMessages,
		ManageRanks:           rights.ManageRanks,
		ManageLinkedPeers:     rights.ManageLinkedPeers,
		ManageWelcomeMessages: rights.ManageWelcomeMessages,
	}
}

func adminRightsToTG(rights model.AdminRights) tg.ChatAdminRights {
	out := tg.ChatAdminRights{}
	out.SetChangeInfo(rights.ChangeInfo)
	out.SetPostMessages(rights.PostMessages)
	out.SetEditMessages(rights.EditMessages)
	out.SetDeleteMessages(rights.DeleteMessages)
	out.SetBanUsers(rights.BanUsers)
	out.SetInviteUsers(rights.InviteUsers)
	out.SetPinMessages(rights.PinMessages)
	out.SetAddAdmins(rights.AddAdmins)
	out.SetAnonymous(rights.Anonymous)
	out.SetManageCall(rights.ManageCall)
	out.SetOther(rights.Other)
	out.SetManageTopics(rights.ManageTopics)
	out.SetPostStories(rights.PostStories)
	out.SetEditStories(rights.EditStories)
	out.SetDeleteStories(rights.DeleteStories)
	out.SetManageDirectMessages(rights.ManageDirectMessages)
	out.SetManageRanks(rights.ManageRanks)
	out.SetManageLinkedPeers(rights.ManageLinkedPeers)
	out.SetManageWelcomeMessages(rights.ManageWelcomeMessages)
	return out
}

func (c *Client) PromoteMember(peer, member *model.Peer, rights model.AdminRights, rank string) {
	if peer == nil || member == nil || !peer.IsChannel || member.Kind != model.PeerUser || member.IsCreator {
		return
	}
	rank = strings.TrimSpace(rank)
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		channel, err := inputChannel(peer)
		if err != nil {
			c.handler.OnError(err)
			return
		}
		user, err := inputUser(member)
		if err != nil {
			c.handler.OnError(err)
			return
		}
		req := &tg.ChannelsEditAdminRequest{
			Channel:     channel,
			UserID:      user,
			AdminRights: adminRightsToTG(rights),
		}
		req.SetRank(rank)
		res, err := c.api.ChannelsEditAdmin(ctx, req)
		if err != nil {
			c.log.Zap.Warn("promote member", zapString("peer", string(peer.Key)), zapString("member", string(member.Key)), zapErr(err))
			c.handler.OnError(err)
			return
		}
		c.consumeUpdates(res)
		c.handler.OnMemberPromoted(peer.Key, member.Key, rights, rank)
	}()
}

func (c *Client) DemoteMember(peer, member *model.Peer) {
	if peer == nil || member == nil || !peer.IsChannel || member.Kind != model.PeerUser || member.IsCreator {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		channel, err := inputChannel(peer)
		if err != nil {
			c.handler.OnError(err)
			return
		}
		user, err := inputUser(member)
		if err != nil {
			c.handler.OnError(err)
			return
		}
		req := &tg.ChannelsEditAdminRequest{
			Channel:     channel,
			UserID:      user,
			AdminRights: tg.ChatAdminRights{},
		}
		req.SetRank("")
		res, err := c.api.ChannelsEditAdmin(ctx, req)
		if err != nil {
			c.log.Zap.Warn("demote member", zapString("peer", string(peer.Key)), zapString("member", string(member.Key)), zapErr(err))
			c.handler.OnError(err)
			return
		}
		c.consumeUpdates(res)
		c.handler.OnMemberDemoted(peer.Key, member.Key)
	}()
}

func (c *Client) RemoveMember(peer, member *model.Peer) {
	if peer == nil || member == nil || !peer.IsChannel || member.Kind != model.PeerUser {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		channel, err := inputChannel(peer)
		if err != nil {
			c.handler.OnError(err)
			return
		}
		user, err := inputPeer(member)
		if err != nil {
			c.handler.OnError(err)
			return
		}
		rights := tg.ChatBannedRights{}
		rights.SetViewMessages(true)
		res, err := c.api.ChannelsEditBanned(ctx, &tg.ChannelsEditBannedRequest{
			Channel:      channel,
			Participant:  user,
			BannedRights: rights,
		})
		if err != nil {
			c.log.Zap.Warn("remove member", zapString("peer", string(peer.Key)), zapString("member", string(member.Key)), zapErr(err))
			c.handler.OnError(err)
			return
		}
		c.consumeUpdates(res)
		c.handler.OnMemberRemoved(peer.Key, member.Key)
	}()
}
