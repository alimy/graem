package tg

import (
	"context"
	"path/filepath"
	"strings"
	"time"

	"github.com/gotd/td/telegram/uploader"
	"github.com/gotd/td/tg"

	"github.com/alimy/graem/internal/model"
)

func (c *Client) SendStory(peer *model.Peer, path, caption string, pinned bool, privacy string, selected []*model.Peer, areas []model.StoryArea) error {
	if !c.ready.Load() || peer == nil || strings.TrimSpace(path) == "" {
		return errString("story is unavailable")
	}
	ext := strings.ToLower(filepath.Ext(path))
	switch ext {
	case ".jpg", ".jpeg", ".png", ".webp":
	default:
		return errString("only image stories are supported right now")
	}
	input, err := inputPeer(peer)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	u := uploader.NewUploader(c.api).WithThreads(4)
	file, err := u.FromPath(ctx, path)
	if err != nil {
		return err
	}
	media := &tg.InputMediaUploadedPhoto{File: file}
	var rules []tg.InputPrivacyRuleClass
	switch privacy {
	case "contacts":
		rules = []tg.InputPrivacyRuleClass{&tg.InputPrivacyValueAllowContacts{}}
	case "close_friends":
		rules = []tg.InputPrivacyRuleClass{&tg.InputPrivacyValueAllowCloseFriends{}}
	case "selected":
		users := make([]tg.InputUserClass, 0, len(selected))
		for _, peer := range selected {
			if peer == nil || peer.Kind != model.PeerUser {
				continue
			}
			if inputUser, err := inputUser(peer); err == nil {
				users = append(users, inputUser)
			}
		}
		if len(users) == 0 {
			return errString("select at least one person for story privacy")
		}
		rules = []tg.InputPrivacyRuleClass{&tg.InputPrivacyValueAllowUsers{Users: users}}
	default:
		rules = []tg.InputPrivacyRuleClass{&tg.InputPrivacyValueAllowAll{}}
	}
	req := &tg.StoriesSendStoryRequest{
		Peer:         input,
		Media:        media,
		RandomID:     int64(randomID()),
		Pinned:       pinned,
		PrivacyRules: rules,
	}
	req.SetPeriod(86400)
	if text := strings.TrimSpace(caption); text != "" {
		plain, entities := model.ParseMarkdown(text)
		if plain == "" {
			plain = text
		}
		req.SetCaption(plain)
		if tgEntities := messageEntitiesFromModel(entities); len(tgEntities) > 0 {
			req.SetEntities(tgEntities)
		}
	}
	if mediaAreas := storyMediaAreas(areas); len(mediaAreas) > 0 {
		req.SetMediaAreas(mediaAreas)
	}
	res, err := c.api.StoriesSendStory(ctx, req)
	if err != nil {
		return err
	}
	c.consumeUpdates(res)
	return nil
}

func storyMediaAreas(areas []model.StoryArea) []tg.MediaAreaClass {
	out := make([]tg.MediaAreaClass, 0, len(areas))
	for _, area := range areas {
		coords := tg.MediaAreaCoordinates{X: area.X, Y: area.Y, W: area.W, H: area.H, Rotation: area.Rotation}
		if area.Radius > 0 {
			coords.SetRadius(area.Radius)
		}
		switch area.Kind {
		case "url":
			if strings.TrimSpace(area.URL) == "" {
				continue
			}
			out = append(out, &tg.MediaAreaURL{Coordinates: coords, URL: strings.TrimSpace(area.URL)})
		case "weather":
			req := tg.MediaAreaWeather{Coordinates: coords, Emoji: area.Emoji, TemperatureC: area.Temperature}
			out = append(out, &req)
		case "location":
			out = append(out, &tg.MediaAreaGeoPoint{
				Coordinates: coords,
				Geo:         &tg.GeoPoint{Long: area.Lon, Lat: area.Lat},
			})
		case "reaction":
			var reaction tg.ReactionClass
			switch {
			case area.DocumentID != 0:
				reaction = &tg.ReactionCustomEmoji{DocumentID: area.DocumentID}
			case area.Emoji != "":
				reaction = &tg.ReactionEmoji{Emoticon: area.Emoji}
			default:
				continue
			}
			out = append(out, &tg.MediaAreaSuggestedReaction{Coordinates: coords, Reaction: reaction})
		}
	}
	return out
}
