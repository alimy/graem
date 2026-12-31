package tg

import (
	"context"
	"time"

	"github.com/gotd/td/tg"

	"github.com/alimy/graem/internal/model"
)

func (c *Client) LoadPeerPreview(peer *model.Peer) (*model.PeerPreview, error) {
	if !c.ready.Load() || peer == nil {
		return nil, errString("telegram client is not ready")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	var full *tg.MessagesChatFull
	var err error
	switch peer.Kind {
	case model.PeerChannel:
		input, inputErr := inputChannel(peer)
		if inputErr != nil {
			return nil, inputErr
		}
		full, err = c.api.ChannelsGetFullChannel(ctx, input)
	case model.PeerChat:
		full, err = c.api.MessagesGetFullChat(ctx, peer.ID)
	default:
		return nil, errString("peer preview is only available for groups and channels")
	}
	if err != nil {
		return nil, err
	}
	preview := &model.PeerPreview{Peer: peer}
	for _, raw := range full.Chats {
		var updated *model.Peer
		switch chat := raw.(type) {
		case *tg.Channel:
			updated = peerFromChannel(chat)
		case *tg.Chat:
			updated = peerFromChat(chat)
		}
		if updated != nil && updated.Key == peer.Key {
			preview.Peer = updated
			c.rememberPeer(updated)
		}
	}
	switch detail := full.FullChat.(type) {
	case *tg.ChannelFull:
		preview.About = detail.About
		if count, ok := detail.GetParticipantsCount(); ok {
			preview.Members = count
		}
	case *tg.ChatFull:
		preview.About = detail.About
	}
	if preview.Members == 0 {
		preview.Members = preview.Peer.Members
	}
	if input, inputErr := inputPeer(preview.Peer); inputErr == nil {
		if raw, historyErr := c.api.MessagesGetHistory(ctx, &tg.MessagesGetHistoryRequest{
			Peer:  input,
			Limit: 5,
		}); historyErr == nil {
			messages, es, _, _ := c.collectMessages(raw)
			for _, message := range messages {
				if parsed := c.parseMessage(message, es); parsed != nil {
					preview.Messages = append(preview.Messages, parsed)
				}
			}
		}
	}
	return preview, nil
}

func (c *Client) LoadStory(peer *model.Peer, storyID int) (*model.Message, error) {
	if !c.ready.Load() || peer == nil || storyID <= 0 {
		return nil, errString("story is unavailable")
	}
	input, err := inputPeer(peer)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	res, err := c.api.StoriesGetStoriesByID(ctx, &tg.StoriesGetStoriesByIDRequest{
		Peer: input,
		ID:   []int{storyID},
	})
	if err != nil {
		return nil, err
	}
	es := newEntitySet(0).absorb(res.Users, res.Chats)
	for _, raw := range res.Stories {
		item, ok := raw.(*tg.StoryItem)
		if !ok || item.ID != storyID {
			continue
		}
		if msg := c.parseStoryItem(item, peer, es); msg != nil {
			return msg, nil
		}
	}
	return nil, errString("story is unavailable")
}

func (c *Client) LoadPeerStories(peer *model.Peer) ([]*model.Message, error) {
	if !c.ready.Load() || peer == nil {
		return nil, errString("stories are unavailable")
	}
	input, err := inputPeer(peer)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	res, err := c.api.StoriesGetPeerStories(ctx, input)
	if err != nil {
		return nil, err
	}
	if res == nil {
		return nil, nil
	}
	es := newEntitySet(0).absorb(res.Users, res.Chats)
	return c.parseStoryList(res.Stories.Stories, peer, es), nil
}

func (c *Client) parseStoryList(items []tg.StoryItemClass, peer *model.Peer, es entitySet) []*model.Message {
	out := make([]*model.Message, 0, len(items))
	for _, raw := range items {
		item, ok := raw.(*tg.StoryItem)
		if !ok {
			continue
		}
		if msg := c.parseStoryItem(item, peer, es); msg != nil {
			out = append(out, msg)
		}
	}
	return out
}

func (c *Client) LoadStoriesArchive(peer *model.Peer, offsetID, limit int) ([]*model.Message, bool, error) {
	if !c.ready.Load() || peer == nil {
		return nil, true, errString("stories are unavailable")
	}
	if limit <= 0 {
		limit = 30
	}
	input, err := inputPeer(peer)
	if err != nil {
		return nil, true, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	res, err := c.api.StoriesGetStoriesArchive(ctx, &tg.StoriesGetStoriesArchiveRequest{
		Peer:     input,
		OffsetID: offsetID,
		Limit:    limit,
	})
	if err != nil {
		return nil, true, err
	}
	es := newEntitySet(0).absorb(res.Users, res.Chats)
	msgs := c.parseStoryList(res.Stories, peer, es)
	return msgs, len(res.Stories) < limit, nil
}

func (c *Client) DeleteStories(peer *model.Peer, ids []int) error {
	if !c.ready.Load() || peer == nil || len(ids) == 0 {
		return errString("story deletion is unavailable")
	}
	input, err := inputPeer(peer)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	_, err = c.api.StoriesDeleteStories(ctx, &tg.StoriesDeleteStoriesRequest{
		Peer: input,
		ID:   ids,
	})
	return err
}

func (c *Client) ReadStory(peer *model.Peer, storyID int) error {
	if !c.ready.Load() || peer == nil || storyID <= 0 {
		return errString("story is unavailable")
	}
	input, err := inputPeer(peer)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	if _, err := c.api.StoriesReadStories(ctx, &tg.StoriesReadStoriesRequest{
		Peer:  input,
		MaxID: storyID,
	}); err != nil {
		return err
	}
	_, err = c.api.StoriesIncrementStoryViews(ctx, &tg.StoriesIncrementStoryViewsRequest{
		Peer: input,
		ID:   []int{storyID},
	})
	return err
}

func (c *Client) ToggleStoryPinned(peer *model.Peer, storyID int, pinned bool) error {
	if !c.ready.Load() || peer == nil || storyID <= 0 {
		return errString("story is unavailable")
	}
	input, err := inputPeer(peer)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	_, err = c.api.StoriesTogglePinned(ctx, &tg.StoriesTogglePinnedRequest{
		Peer:   input,
		ID:     []int{storyID},
		Pinned: pinned,
	})
	return err
}

func (c *Client) SendStoryReaction(peer *model.Peer, storyID int, emoji string) error {
	if !c.ready.Load() || peer == nil || storyID <= 0 || emoji == "" {
		return errString("story reaction is unavailable")
	}
	input, err := inputPeer(peer)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	req := &tg.StoriesSendReactionRequest{
		Peer:     input,
		StoryID:  storyID,
		Reaction: &tg.ReactionEmoji{Emoticon: emoji},
	}
	req.SetAddToRecent(true)
	res, err := c.api.StoriesSendReaction(ctx, req)
	if err != nil {
		return err
	}
	c.consumeUpdates(res)
	return nil
}

func (c *Client) parseStoryItem(item *tg.StoryItem, peer *model.Peer, es entitySet) *model.Message {
	if item == nil || peer == nil || item.Media == nil {
		return nil
	}
	media := c.parseMedia(item.Media, es)
	if media.Kind != model.MediaPhoto && media.Kind != model.MediaVideo {
		return nil
	}
	msg := model.NewMessage()
	msg.ID = item.ID
	msg.StoryID = item.ID
	msg.Peer = peer.Key
	msg.From = keyFromPeer(item.FromID)
	if msg.From == "" {
		msg.From = peer.Key
	}
	msg.Date = time.Unix(int64(item.Date), 0)
	msg.Pinned = item.Pinned
	msg.Text = item.Caption
	msg.Entities = parseEntities(item.Entities)
	msg.Media = media
	if rawAreas, ok := item.GetMediaAreas(); ok {
		msg.StoryAreas = parseStoryAreas(rawAreas)
	}
	msg.State = model.StateSent
	return msg
}

func (c *Client) JoinPeer(peer *model.Peer) error {
	if !c.ready.Load() || peer == nil || peer.Kind != model.PeerChannel {
		return errString("this chat cannot be joined")
	}
	input, err := inputChannel(peer)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	result, err := c.api.ChannelsJoinChannel(ctx, &tg.ChannelsJoinChannelRequest{Channel: input})
	if err != nil {
		return err
	}
	if ok, isOK := result.(*tg.MessagesChatInviteJoinResultOk); isOK {
		c.consumeUpdates(ok.Updates)
	}
	return nil
}

func (c *Client) CheckInvite(hash string) (*model.PeerPreview, error) {
	if !c.ready.Load() || hash == "" {
		return nil, errString("telegram client is not ready")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	raw, err := c.api.MessagesCheckChatInvite(ctx, hash)
	if err != nil {
		return nil, err
	}
	preview := &model.PeerPreview{InviteHash: hash}
	switch invite := raw.(type) {
	case *tg.ChatInviteAlready:
		preview.Peer = c.peerFromInviteChat(invite.Chat)
		if preview.Peer != nil {
			preview.Title = preview.Peer.DisplayName()
			preview.Members = preview.Peer.Members
		}
	case *tg.ChatInvitePeek:
		preview.Peer = c.peerFromInviteChat(invite.Chat)
		if preview.Peer != nil {
			preview.Title = preview.Peer.DisplayName()
			preview.Members = preview.Peer.Members
		}
	case *tg.ChatInvite:
		preview.Title = invite.Title
		preview.About = invite.About
		preview.Members = invite.ParticipantsCount
		preview.RequestNeeded = invite.RequestNeeded
		preview.Photo = c.previewPhoto(invite.Photo)
	default:
		return nil, errString("unknown invite")
	}
	return preview, nil
}

func (c *Client) JoinInvite(hash string) (*model.Peer, error) {
	if !c.ready.Load() || hash == "" {
		return nil, errString("telegram client is not ready")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	result, err := c.api.MessagesImportChatInvite(ctx, hash)
	if err != nil {
		return nil, err
	}
	ok, isOK := result.(*tg.MessagesChatInviteJoinResultOk)
	if !isOK {
		return nil, errString("invite could not be joined")
	}
	peer := peerFromJoinUpdates(ok.Updates)
	c.consumeUpdates(ok.Updates)
	return peer, nil
}

func (c *Client) peerFromInviteChat(raw tg.ChatClass) *model.Peer {
	switch chat := raw.(type) {
	case *tg.Channel:
		peer := peerFromChannel(chat)
		c.rememberPeer(peer)
		return peer
	case *tg.Chat:
		peer := peerFromChat(chat)
		c.rememberPeer(peer)
		return peer
	}
	return nil
}

func (c *Client) previewPhoto(raw tg.PhotoClass) model.Media {
	if raw == nil {
		return model.Media{}
	}
	photo, ok := raw.AsNotEmpty()
	if !ok {
		return model.Media{}
	}
	w, h, thumb := photoSize(photo.Sizes)
	location := model.MediaLocation{
		Kind:          model.LocationPhoto,
		PhotoID:       photo.ID,
		AccessHash:    photo.AccessHash,
		FileReference: append([]byte(nil), photo.FileReference...),
		ThumbSize:     thumb,
		DCID:          photo.DCID,
	}
	return model.Media{
		Kind:     model.MediaPhoto,
		Width:    w,
		Height:   h,
		Location: location,
		Thumb:    location,
	}
}

func peerFromJoinUpdates(raw tg.UpdatesClass) *model.Peer {
	var chats []tg.ChatClass
	switch updates := raw.(type) {
	case *tg.Updates:
		chats = updates.Chats
	case *tg.UpdatesCombined:
		chats = updates.Chats
	}
	for _, chat := range chats {
		switch value := chat.(type) {
		case *tg.Channel:
			return peerFromChannel(value)
		case *tg.Chat:
			return peerFromChat(value)
		}
	}
	return nil
}

func parseStoryAreas(rawAreas []tg.MediaAreaClass) []model.StoryArea {
	out := make([]model.StoryArea, 0, len(rawAreas))
	for _, raw := range rawAreas {
		switch area := raw.(type) {
		case *tg.MediaAreaURL:
			out = append(out, storyAreaFromCoordinates("url", area.Coordinates, model.StoryArea{URL: area.URL}))
		case *tg.MediaAreaWeather:
			out = append(out, storyAreaFromCoordinates("weather", area.Coordinates, model.StoryArea{
				Emoji: area.Emoji, Temperature: area.TemperatureC,
			}))
		case *tg.MediaAreaGeoPoint:
			item := model.StoryArea{Kind: "location"}
			if geo, ok := area.Geo.(*tg.GeoPoint); ok {
				item.Lat, item.Lon = geo.Lat, geo.Long
			}
			out = append(out, storyAreaFromCoordinates("location", area.Coordinates, item))
		case *tg.MediaAreaVenue:
			item := model.StoryArea{Kind: "venue", Title: area.Title, Address: area.Address}
			if geo, ok := area.Geo.(*tg.GeoPoint); ok {
				item.Lat, item.Lon = geo.Lat, geo.Long
			}
			out = append(out, storyAreaFromCoordinates("venue", area.Coordinates, item))
		case *tg.MediaAreaSuggestedReaction:
			item := model.StoryArea{Kind: "reaction"}
			switch reaction := area.Reaction.(type) {
			case *tg.ReactionEmoji:
				item.Emoji = reaction.Emoticon
			case *tg.ReactionCustomEmoji:
				item.DocumentID = reaction.DocumentID
			default:
				continue
			}
			out = append(out, storyAreaFromCoordinates("reaction", area.Coordinates, item))
		}
	}
	return out
}

func storyAreaFromCoordinates(kind string, coords tg.MediaAreaCoordinates, item model.StoryArea) model.StoryArea {
	item.Kind = kind
	item.X, item.Y, item.W, item.H = coords.X, coords.Y, coords.W, coords.H
	item.Rotation = coords.Rotation
	if radius, ok := coords.GetRadius(); ok {
		item.Radius = radius
	}
	return item
}
