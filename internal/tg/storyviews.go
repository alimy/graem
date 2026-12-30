package tg

import (
	"context"
	"time"

	"github.com/gotd/td/tg"

	"github.com/alimy/graem/internal/model"
)

func storyReactionEmoji(r tg.ReactionClass) string {
	switch v := r.(type) {
	case *tg.ReactionEmoji:
		return v.Emoticon
	default:
		return ""
	}
}

func (c *Client) LoadStoryViews(peer *model.Peer, storyID int) (*model.StoryViews, []*model.Peer, error) {
	if !c.ready.Load() || peer == nil || storyID <= 0 {
		return nil, nil, errString("story views are unavailable")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	input, err := inputPeer(peer)
	if err != nil {
		return nil, nil, err
	}
	res, err := c.api.StoriesGetStoryViewsList(ctx, &tg.StoriesGetStoryViewsListRequest{
		Peer:  input,
		ID:    storyID,
		Limit: 50,
	})
	if err != nil {
		return nil, nil, err
	}
	views := &model.StoryViews{
		ViewsCount:     res.ViewsCount,
		ForwardsCount:  res.ForwardsCount,
		ReactionsCount: res.ReactionsCount,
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
	for _, raw := range res.Views {
		view, ok := raw.(*tg.StoryView)
		if !ok {
			continue
		}
		entry := model.StoryViewer{
			Peer: model.UserKey(view.UserID),
			Date: time.Unix(int64(view.Date), 0),
		}
		if reaction, ok := view.GetReaction(); ok {
			entry.Emoji = storyReactionEmoji(reaction)
		}
		views.Viewers = append(views.Viewers, entry)
	}
	return views, peers, nil
}

func (c *Client) ExportStoryLink(peer *model.Peer, storyID int) (string, error) {
	if !c.ready.Load() || peer == nil || storyID <= 0 {
		return "", errString("story link is unavailable")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	input, err := inputPeer(peer)
	if err != nil {
		return "", err
	}
	res, err := c.api.StoriesExportStoryLink(ctx, &tg.StoriesExportStoryLinkRequest{Peer: input, ID: storyID})
	if err != nil {
		return "", err
	}
	return res.Link, nil
}

func (c *Client) ReportStory(peer *model.Peer, storyID int, reason string) error {
	if !c.ready.Load() || peer == nil || storyID <= 0 {
		return errString("story report is unavailable")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	input, err := inputPeer(peer)
	if err != nil {
		return err
	}
	_, err = c.api.StoriesReport(ctx, &tg.StoriesReportRequest{
		Peer:    input,
		ID:      []int{storyID},
		Option:  []byte{},
		Message: reason,
	})
	return err
}

func (c *Client) SetPeerStoriesHidden(peer *model.Peer, hidden bool) error {
	if !c.ready.Load() || peer == nil {
		return errString("story visibility is unavailable")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	input, err := inputPeer(peer)
	if err != nil {
		return err
	}
	_, err = c.api.StoriesTogglePeerStoriesHidden(ctx, &tg.StoriesTogglePeerStoriesHiddenRequest{
		Peer:   input,
		Hidden: hidden,
	})
	return err
}
