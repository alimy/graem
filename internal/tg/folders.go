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
		color, hasColor := f.GetColor()
		folders = append(folders, model.Folder{
			ID:       f.ID,
			Title:    f.Title.Text,
			Emoticon: emoticon,
			Color:    color,
			HasColor: hasColor,
			Filters: model.FolderFilters{
				Contacts:        f.Contacts,
				NonContacts:     f.NonContacts,
				Groups:          f.Groups,
				Broadcasts:      f.Broadcasts,
				Bots:            f.Bots,
				ExcludeMuted:    f.ExcludeMuted,
				ExcludeRead:     f.ExcludeRead,
				ExcludeArchived: f.ExcludeArchived,
			},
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

func (c *Client) UpdateFolderRules(folderID int, rules model.FolderFilters) {
	if folderID <= 1 || !c.ready.Load() {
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
		filter.SetContacts(rules.Contacts)
		filter.SetNonContacts(rules.NonContacts)
		filter.SetGroups(rules.Groups)
		filter.SetBroadcasts(rules.Broadcasts)
		filter.SetBots(rules.Bots)
		filter.SetExcludeMuted(rules.ExcludeMuted)
		filter.SetExcludeRead(rules.ExcludeRead)
		filter.SetExcludeArchived(rules.ExcludeArchived)
		filter.SetFlags()
		req := &tg.MessagesUpdateDialogFilterRequest{ID: folderID}
		req.SetFilter(filter)
		if _, err := c.api.MessagesUpdateDialogFilter(ctx, req); err != nil {
			c.log.Zap.Warn("update folder rules", zapInt("folder", folderID), zapErr(err))
			c.handler.OnError(err)
			return
		}
		c.loadFolders(ctx)
	}()
}

func (c *Client) CreateFolder(title, emoticon string, peers []*model.Peer) {
	title = strings.TrimSpace(title)
	if title == "" || !c.ready.Load() {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		res, err := c.api.MessagesGetDialogFilters(ctx)
		if err != nil {
			c.handler.OnError(err)
			return
		}
		used := map[int]bool{}
		for _, raw := range res.Filters {
			switch filter := raw.(type) {
			case *tg.DialogFilter:
				used[filter.ID] = true
			case *tg.DialogFilterChatlist:
				used[filter.ID] = true
			}
		}
		id := 0
		for candidate := 2; candidate < 256; candidate++ {
			if !used[candidate] {
				id = candidate
				break
			}
		}
		if id == 0 {
			c.handler.OnError(errString("no free folder id"))
			return
		}
		filter := &tg.DialogFilter{
			ID:    id,
			Title: tg.TextWithEntities{Text: title},
		}
		if emoticon = strings.TrimSpace(emoticon); emoticon != "" {
			filter.SetEmoticon(emoticon)
		}
		for _, peer := range peers {
			if peer == nil {
				continue
			}
			input, inputErr := inputPeer(peer)
			if inputErr != nil {
				c.handler.OnError(inputErr)
				return
			}
			filter.IncludePeers = append(filter.IncludePeers, input)
		}
		req := &tg.MessagesUpdateDialogFilterRequest{ID: id}
		req.SetFilter(filter)
		if _, err := c.api.MessagesUpdateDialogFilter(ctx, req); err != nil {
			c.log.Zap.Warn("create folder", zapString("title", title), zapErr(err))
			c.handler.OnError(err)
			return
		}
		c.loadFolders(ctx)
	}()
}

func (c *Client) ReorderFolders(ids []int) {
	if len(ids) < 2 || !c.ready.Load() {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		if _, err := c.api.MessagesUpdateDialogFiltersOrder(ctx, ids); err != nil {
			c.log.Zap.Warn("reorder folders", zapErr(err))
			c.handler.OnError(err)
			return
		}
		c.handler.OnFoldersOrder(ids)
	}()
}

func (c *Client) SetFolderColor(folderID, color int) {
	if folderID <= 1 || color < 0 || color > 7 || !c.ready.Load() {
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
		filter.SetColor(color)
		req := &tg.MessagesUpdateDialogFilterRequest{ID: folderID}
		req.SetFilter(filter)
		if _, err := c.api.MessagesUpdateDialogFilter(ctx, req); err != nil {
			c.log.Zap.Warn("set folder color", zapInt("folder", folderID), zapErr(err))
			c.handler.OnError(err)
			return
		}
		c.handler.OnFolderColor(folderID, color)
	}()
}
