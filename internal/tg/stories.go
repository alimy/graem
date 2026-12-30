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

func (c *Client) SendStory(peer *model.Peer, path, caption string, pinned bool, privacy string, selected []*model.Peer) error {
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
		req.SetCaption(text)
	}
	res, err := c.api.StoriesSendStory(ctx, req)
	if err != nil {
		return err
	}
	c.consumeUpdates(res)
	return nil
}
