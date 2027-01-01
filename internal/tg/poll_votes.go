package tg

import (
	"context"
	"time"

	"github.com/gotd/td/tg"

	"github.com/alimy/graem/internal/model"
)

func (c *Client) LoadPollVotes(peer *model.Peer, msgID int, option []byte) ([]model.PollVoter, error) {
	if !c.ready.Load() || peer == nil || msgID <= 0 {
		return nil, errString("poll votes are unavailable")
	}
	input, err := inputPeer(peer)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	req := &tg.MessagesGetPollVotesRequest{Peer: input, ID: msgID, Limit: 200}
	if len(option) > 0 {
		req.SetOption(option)
	}
	req.SetFlags()
	res, err := c.api.MessagesGetPollVotes(ctx, req)
	if err != nil {
		return nil, err
	}
	es := newEntitySet(0).absorb(res.Users, res.Chats)
	out := make([]model.PollVoter, 0, len(res.Votes))
	for _, raw := range res.Votes {
		voter := model.PollVoter{}
		switch vote := raw.(type) {
		case *tg.MessagePeerVote:
			voter.Peer = c.peerFromClass(vote.Peer, es)
			voter.Option = append([]byte(nil), vote.Option...)
			voter.Date = time.Unix(int64(vote.Date), 0)
		case *tg.MessagePeerVoteInputOption:
			voter.Peer = c.peerFromClass(vote.Peer, es)
			voter.Option = append([]byte(nil), option...)
			voter.Date = time.Unix(int64(vote.Date), 0)
		}
		if voter.Peer != nil {
			out = append(out, voter)
		}
	}
	return out, nil
}
