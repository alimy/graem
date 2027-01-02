package tg

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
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
		if points, graphErr := loadStatsGraph(ctx, c.api, res.GrowthGraph); graphErr == nil {
			stats.Graph = points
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
	if points, graphErr := loadStatsGraph(ctx, c.api, res.GrowthGraph); graphErr == nil {
		stats.Graph = points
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

func loadStatsGraph(ctx context.Context, api *tg.Client, graph tg.StatsGraphClass) ([]model.ChannelStatPoint, error) {
	for attempt := 0; attempt < 10; attempt++ {
		switch value := graph.(type) {
		case *tg.StatsGraph:
			return parseStatsGraphJSON(value.JSON.Data)
		case *tg.StatsGraphAsync:
			if strings.TrimSpace(value.Token) == "" {
				return nil, errors.New("empty stats graph token")
			}
			if attempt > 0 {
				select {
				case <-ctx.Done():
					return nil, ctx.Err()
				case <-time.After(750 * time.Millisecond):
				}
			}
			res, err := api.StatsLoadAsyncGraph(ctx, &tg.StatsLoadAsyncGraphRequest{Token: value.Token})
			if err != nil {
				return nil, err
			}
			graph = res
		case *tg.StatsGraphError:
			return nil, errors.New(value.Error)
		case nil:
			return nil, errors.New("missing stats graph")
		default:
			return nil, errors.New("unknown stats graph")
		}
	}
	return nil, errors.New("stats graph is still generating")
}

func parseStatsGraphJSON(raw string) ([]model.ChannelStatPoint, error) {
	if strings.TrimSpace(raw) == "" {
		return nil, errors.New("empty stats graph json")
	}
	var root struct {
		Columns [][]json.RawMessage `json:"columns"`
	}
	if err := json.Unmarshal([]byte(raw), &root); err != nil {
		return nil, err
	}
	var xs, ys []float64
	for _, column := range root.Columns {
		if len(column) < 2 {
			continue
		}
		var id string
		if err := json.Unmarshal(column[0], &id); err != nil {
			continue
		}
		values := make([]float64, 0, len(column)-1)
		for _, item := range column[1:] {
			var v float64
			if err := json.Unmarshal(item, &v); err != nil {
				var text string
				if json.Unmarshal(item, &text) != nil {
					values = nil
					break
				}
				if _, err := fmt.Sscan(text, &v); err != nil {
					values = nil
					break
				}
			}
			values = append(values, v)
		}
		if values == nil {
			continue
		}
		if id == "x" {
			xs = values
		} else if ys == nil {
			ys = values
		}
	}
	if len(xs) == 0 || len(ys) == 0 || len(xs) != len(ys) {
		return nil, errors.New("stats graph columns mismatch")
	}
	points := make([]model.ChannelStatPoint, 0, len(xs))
	for i := range xs {
		points = append(points, model.ChannelStatPoint{X: xs[i], Y: ys[i]})
	}
	return points, nil
}
