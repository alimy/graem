package tg

import (
	"context"
	"strings"
	"time"

	"github.com/gotd/td/tg"

	"github.com/alimy/graem/internal/model"
)

func (c *Client) LoadFolders() {
	if !c.ready.Load() {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		c.loadFolders(ctx)
	}()
}

func (c *Client) loadFolders(ctx context.Context) {
	res, err := c.api.MessagesGetDialogFilters(ctx)
	if err != nil {
		c.log.Zap.Debug("load folders", zapErr(err))
		return
	}
	folders := make([]model.Folder, 0, len(res.Filters))
	for _, raw := range res.Filters {
		f, ok := raw.(*tg.DialogFilter)
		if !ok || f.ID <= 0 || f.ID == 1 {
			continue
		}
		emoticon, _ := f.GetEmoticon()
		folders = append(folders, model.Folder{
			ID:       f.ID,
			Title:    f.Title.Text,
			Emoticon: emoticon,
		})
	}
	c.handler.OnFolders(folders)
}

func (c *Client) LoadFolderDialogs(folderID int) {
	if !c.ready.Load() || folderID <= 1 {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
		defer cancel()
		dialogs, peers, err := c.fetchDialogs(ctx, folderID)
		if err != nil {
			c.log.Zap.Warn("load folder dialogs", zapInt("folder", folderID), zapErr(err))
			c.handler.OnError(err)
			return
		}
		c.handler.OnFolderDialogs(folderID, dialogs, peers)
	}()
}

func (c *Client) DeleteFolder(folderID int) {
	if folderID <= 1 || !c.ready.Load() {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		if _, err := c.api.MessagesUpdateDialogFilter(ctx, &tg.MessagesUpdateDialogFilterRequest{ID: folderID}); err != nil {
			c.log.Zap.Warn("delete folder", zapInt("folder", folderID), zapErr(err))
			c.handler.OnError(err)
			return
		}
		c.handler.OnFolderDeleted(folderID)
	}()
}

func (c *Client) RenameFolder(folderID int, title, emoticon string) {
	if folderID <= 1 || !c.ready.Load() {
		return
	}
	title = strings.TrimSpace(title)
	if title == "" {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		res, err := c.api.MessagesGetDialogFilters(ctx)
		if err != nil {
			c.handler.OnError(err)
			return
		}
		var filter *tg.DialogFilter
		for _, raw := range res.Filters {
			if candidate, ok := raw.(*tg.DialogFilter); ok && candidate.ID == folderID {
				filter = candidate
				break
			}
		}
		if filter == nil {
			c.handler.OnError(errString("folder not found"))
			return
		}
		filter.Title.Text = title
		filter.Title.Entities = nil
		filter.SetEmoticon(strings.TrimSpace(emoticon))
		req := &tg.MessagesUpdateDialogFilterRequest{ID: folderID}
		req.SetFilter(filter)
		if _, err := c.api.MessagesUpdateDialogFilter(ctx, req); err != nil {
			c.log.Zap.Warn("rename folder", zapInt("folder", folderID), zapErr(err))
			c.handler.OnError(err)
			return
		}
		c.handler.OnFolderRenamed(folderID, title, strings.TrimSpace(emoticon))
	}()
}
