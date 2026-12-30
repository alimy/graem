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

func (c *Client) SendStory(peer *model.Peer, path, caption string, pinned bool, privacy string) error {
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
	var rule tg.InputPrivacyRuleClass = &tg.InputPrivacyValueAllowAll{}
	switch privacy {
	case "contacts":
		rule = &tg.InputPrivacyValueAllowContacts{}
	case "close_friends":
		rule = &tg.InputPrivacyValueAllowCloseFriends{}
	}
	req := &tg.StoriesSendStoryRequest{
		Peer:         input,
		Media:        media,
		RandomID:     int64(randomID()),
		Pinned:       pinned,
		PrivacyRules: []tg.InputPrivacyRuleClass{rule},
	}
	req.SetPeriod(86400)
	if text := strings.TrimSpace(caption); text != "" {
		req.SetCaption(text)
	}
	res, err := c.api.StoriesSendStory(ctx, req)
	if err != nil {
		return err
	}
	c.consumeUpdates(res)
	return nil
}
