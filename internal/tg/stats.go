package tg

import (
	"context"
	"time"

	"github.com/gotd/td/tg"

	"github.com/alimy/graem/internal/model"
)

func statMetric(key string, v tg.StatsAbsValueAndPrev) model.ChannelStatMetric {
	return model.ChannelStatMetric{Key: key, Current: v.Current, Previous: v.Previous}
}

func (c *Client) LoadChannelStats(peer *model.Peer) (*model.ChannelStats, []*model.Peer, error) {
	if !c.ready.Load() || peer == nil || peer.Kind != model.PeerChannel {
		return nil, nil, errString("channel statistics are unavailable")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	var stats *model.ChannelStats
	if peer.IsChannel {
		input, err := inputChannel(peer)
		if err != nil {
			return nil, nil, err
		}
		res, err := c.api.StatsGetBroadcastStats(ctx, &tg.StatsGetBroadcastStatsRequest{Channel: input})
		if err != nil {
			return nil, nil, err
		}
		stats = &model.ChannelStats{
			Broadcast:  true,
			PeriodFrom: time.Unix(int64(res.Period.MinDate), 0),
			PeriodTo:   time.Unix(int64(res.Period.MaxDate), 0),
			Metrics: []model.ChannelStatMetric{
				statMetric("followers", res.Followers),
				statMetric("viewsPerPost", res.ViewsPerPost),
				statMetric("sharesPerPost", res.SharesPerPost),
				statMetric("reactionsPerPost", res.ReactionsPerPost),
				statMetric("viewsPerStory", res.ViewsPerStory),
				statMetric("sharesPerStory", res.SharesPerStory),
				statMetric("reactionsPerStory", res.ReactionsPerStory),
			},
		}
		if res.EnabledNotifications.Total != 0 {
			stats.Metrics = append(stats.Metrics, model.ChannelStatMetric{
				Key:     "notifications",
				Current: res.EnabledNotifications.Part / res.EnabledNotifications.Total * 100,
				Percent: true,
			})
		}
		return stats, nil, nil
	}
	input, err := inputChannel(peer)
	if err != nil {
		return nil, nil, err
	}
	res, err := c.api.StatsGetMegagroupStats(ctx, &tg.StatsGetMegagroupStatsRequest{Channel: input})
	if err != nil {
		return nil, nil, err
	}
	stats = &model.ChannelStats{
		PeriodFrom: time.Unix(int64(res.Period.MinDate), 0),
		PeriodTo:   time.Unix(int64(res.Period.MaxDate), 0),
		Metrics: []model.ChannelStatMetric{
			statMetric("members", res.Members),
			statMetric("messages", res.Messages),
			statMetric("viewers", res.Viewers),
			statMetric("posters", res.Posters),
		},
	}
	es := newEntitySet(0).absorb(res.Users, nil, nil)
	var peers []*model.Peer
	for _, u := range es.users {
		if p := peerFromUser(u); p != nil {
			c.rememberPeer(p)
			peers = append(peers, p)
		}
	}
	for _, poster := range res.TopPosters {
		stats.TopMembers = append(stats.TopMembers, model.ChannelTopMember{
			Peer:  model.UserKey(poster.UserID),
			Value: int64(poster.Messages),
		})
	}
	return stats, peers, nil
}
