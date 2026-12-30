package tg

import (
	"context"
	"sort"
	"time"

	"github.com/gotd/td/tg"

	"github.com/alimy/graem/internal/model"
)

func (c *Client) LoadComments(peer *model.Peer, msgID int) (*model.Comments, []*model.Peer, error) {
	if !c.ready.Load() || peer == nil || msgID <= 0 || peer.Kind != model.PeerChannel {
		return nil, nil, errString("comments are unavailable")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	input, err := inputPeer(peer)
	if err != nil {
		return nil, nil, err
	}
	discussion, err := c.api.MessagesGetDiscussionMessage(ctx, &tg.MessagesGetDiscussionMessageRequest{
		Peer:  input,
		MsgID: msgID,
	})
	if err != nil {
		return nil, nil, err
	}
	es := newEntitySet(0).absorb(discussion.Users, discussion.Chats)
	var peers []*model.Peer
	var discussionPeer *model.Peer
	for _, u := range es.users {
		if p := peerFromUser(u); p != nil {
			c.rememberPeer(p)
			peers = append(peers, p)
		}
	}
	for _, chat := range es.chats {
		if p := peerFromChat(chat); p != nil {
			c.rememberPeer(p)
			peers = append(peers, p)
		}
	}
	for _, chat := range es.channels {
		if p := peerFromChannel(chat); p != nil {
			c.rememberPeer(p)
			peers = append(peers, p)
			if discussionPeer == nil || (peer.LinkedChatID != 0 && p.ID == peer.LinkedChatID) {
				discussionPeer = p
			}
		}
	}
	if discussionPeer == nil {
		return nil, peers, errString("discussion group is unavailable")
	}
	rootID := 0
	rootRaw := tg.MessageClass(nil)
	for _, raw := range discussion.Messages {
		if msg, ok := raw.(*tg.Message); ok && keyFromPeer(msg.PeerID) == discussionPeer.Key {
			rootID = msg.ID
			rootRaw = raw
			break
		}
	}
	if rootID == 0 && len(discussion.Messages) > 0 {
		rootRaw = discussion.Messages[0]
		switch msg := rootRaw.(type) {
		case *tg.Message:
			rootID = msg.ID
		}
	}
	out := &model.Comments{DiscussionPeer: discussionPeer, RootID: rootID}
	if rootRaw != nil {
		if rootMsg := c.parseMessage(rootRaw, es); rootMsg != nil && rootMsg.ID != msgID {
			out.Messages = append(out.Messages, rootMsg)
		}
	}
	if rootID > 0 {
		inputPeerDiscussion, err := inputPeer(discussionPeer)
		if err != nil {
			return nil, peers, err
		}
		res, err := c.api.MessagesGetReplies(ctx, &tg.MessagesGetRepliesRequest{
			Peer:     inputPeerDiscussion,
			MsgID:    rootID,
			OffsetID: 0,
			Limit:    100,
			Hash:     0,
		})
		if err != nil {
			return nil, peers, err
		}
		raw, replyES, replyPeers, _ := c.collectMessages(res)
		es = replyES
		peers = append(peers, replyPeers...)
		seen := map[int]bool{}
		for _, existing := range out.Messages {
			seen[existing.ID] = true
		}
		for _, mc := range raw {
			msg := c.parseMessage(mc, es)
			if msg == nil || seen[msg.ID] {
				continue
			}
			seen[msg.ID] = true
			out.Messages = append(out.Messages, msg)
		}
	}
	sort.SliceStable(out.Messages, func(i, j int) bool {
		return out.Messages[i].ID < out.Messages[j].ID
	})
	out.Total = len(out.Messages)
	return out, peers, nil
}
