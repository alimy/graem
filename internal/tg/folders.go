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

func keyFromInputPeer(p tg.InputPeerClass) model.PeerKey {
	switch v := p.(type) {
	case *tg.InputPeerUser:
		return model.UserKey(v.UserID)
	case *tg.InputPeerChat:
		return model.ChatKey(v.ChatID)
	case *tg.InputPeerChannel:
		return model.ChannelKey(v.ChannelID)
	case *tg.InputPeerSelf:
		return model.SelfKey()
	case *tg.InputPeerUserFromMessage:
		return model.UserKey(v.UserID)
	case *tg.InputPeerChannelFromMessage:
		return model.ChannelKey(v.ChannelID)
	default:
		return ""
	}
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
		filters := model.FolderFilters{
			Contacts:        f.Contacts,
			NonContacts:     f.NonContacts,
			Groups:          f.Groups,
			Broadcasts:      f.Broadcasts,
			Bots:            f.Bots,
			ExcludeMuted:    f.ExcludeMuted,
			ExcludeRead:     f.ExcludeRead,
			ExcludeArchived: f.ExcludeArchived,
		}
		for _, peer := range f.IncludePeers {
			if key := keyFromInputPeer(peer); key != "" {
				filters.IncludePeers = append(filters.IncludePeers, key)
			}
		}
		for _, peer := range f.ExcludePeers {
			if key := keyFromInputPeer(peer); key != "" {
				filters.ExcludePeers = append(filters.ExcludePeers, key)
			}
		}
		folders = append(folders, model.Folder{
			ID:       f.ID,
			Title:    f.Title.Text,
			Emoticon: emoticon,
			Color:    color,
			HasColor: hasColor,
			Filters:  filters,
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
		filter.IncludePeers = c.folderPeerInputs(filter.IncludePeers, rules.IncludePeers)
		filter.ExcludePeers = c.folderPeerInputs(filter.ExcludePeers, rules.ExcludePeers)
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

func (c *Client) folderPeerInputs(existing []tg.InputPeerClass, keys []model.PeerKey) []tg.InputPeerClass {
	want := map[model.PeerKey]bool{}
	for _, key := range keys {
		if key != "" {
			want[key] = true
		}
	}
	seen := map[model.PeerKey]bool{}
	out := make([]tg.InputPeerClass, 0, len(keys))
	for _, input := range existing {
		key := keyFromInputPeer(input)
		if key == "" || !want[key] || seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, input)
	}
	for _, key := range keys {
		if key == "" || seen[key] {
			continue
		}
		peer := c.cachedPeer(key)
		if peer == nil {
			continue
		}
		input, err := inputPeer(peer)
		if err != nil {
			continue
		}
		seen[key] = true
		out = append(out, input)
	}
	return out
}

func (c *Client) CreateFolder(title, emoticon string, peers []*model.Peer, filters model.FolderFilters) {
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
		filter.SetContacts(filters.Contacts)
		filter.SetNonContacts(filters.NonContacts)
		filter.SetGroups(filters.Groups)
		filter.SetBroadcasts(filters.Broadcasts)
		filter.SetBots(filters.Bots)
		filter.SetExcludeMuted(filters.ExcludeMuted)
		filter.SetExcludeRead(filters.ExcludeRead)
		filter.SetExcludeArchived(filters.ExcludeArchived)
		filter.SetFlags()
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

func (c *Client) ExportFolderInvite(folderID int, peers []*model.Peer, title string) (string, error) {
	if !c.ready.Load() || folderID <= 0 {
		return "", errString("folder invite is unavailable")
	}
	inputs := make([]tg.InputPeerClass, 0, len(peers))
	for _, peer := range peers {
		if peer == nil || peer.Kind == model.PeerUser || peer.Kind == model.PeerSelf {
			continue
		}
		input, err := inputPeer(peer)
		if err == nil {
			inputs = append(inputs, input)
		}
	}
	if len(inputs) == 0 {
		return "", errString("folder link needs at least one chat")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	res, err := c.api.ChatlistsExportChatlistInvite(ctx, &tg.ChatlistsExportChatlistInviteRequest{
		Chatlist: tg.InputChatlistDialogFilter{FilterID: folderID},
		Title:    strings.TrimSpace(title),
		Peers:    inputs,
	})
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(res.Invite.URL), nil
}

func (c *Client) CheckFolderInvite(slug string) (*model.FolderInvite, []*model.Peer, error) {
	slug = strings.TrimSpace(slug)
	if !c.ready.Load() || slug == "" {
		return nil, nil, errString("folder invite is unavailable")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	res, err := c.api.ChatlistsCheckChatlistInvite(ctx, slug)
	if err != nil {
		return nil, nil, err
	}
	out := &model.FolderInvite{}
	switch value := res.(type) {
	case *tg.ChatlistsChatlistInvite:
		out.Title = value.Title.Text
		out.Emoticon = value.Emoticon
		es := newEntitySet(len(value.Users) + len(value.Chats))
		es.absorb(value.Chats, value.Users)
		for _, raw := range value.Peers {
			if peer := c.peerFromClass(raw, es); peer != nil {
				out.Peers = append(out.Peers, peer)
			}
		}
	case *tg.ChatlistsChatlistInviteAlready:
		out.Already = true
		out.FilterID = value.FilterID
		es := newEntitySet(len(value.Users) + len(value.Chats))
		es.absorb(value.Chats, value.Users)
		for _, raw := range value.MissingPeers {
			if peer := c.peerFromClass(raw, es); peer != nil {
				out.Peers = append(out.Peers, peer)
			}
		}
		for _, raw := range value.AlreadyPeers {
			if peer := c.peerFromClass(raw, es); peer != nil {
				out.Peers = append(out.Peers, peer)
			}
		}
	default:
		return nil, nil, errString("unexpected folder invite response")
	}
	for _, peer := range out.Peers {
		if peer != nil {
			c.rememberPeer(peer)
		}
	}
	return out, append([]*model.Peer(nil), out.Peers...), nil
}

func (c *Client) JoinFolderInvite(slug string, peers []*model.Peer) error {
	slug = strings.TrimSpace(slug)
	if !c.ready.Load() || slug == "" {
		return errString("folder invite is unavailable")
	}
	inputs := make([]tg.InputPeerClass, 0, len(peers))
	for _, peer := range peers {
		if peer == nil {
			continue
		}
		input, err := inputPeer(peer)
		if err == nil {
			inputs = append(inputs, input)
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	res, err := c.api.ChatlistsJoinChatlistInvite(ctx, &tg.ChatlistsJoinChatlistInviteRequest{
		Slug:  slug,
		Peers: inputs,
	})
	if err != nil {
		return err
	}
	c.consumeUpdates(res)
	c.LoadDialogs()
	return nil
}

func (c *Client) LoadFolderInvites(folderID int) ([]model.FolderLink, error) {
	if !c.ready.Load() || folderID <= 0 {
		return nil, errString("folder invites are unavailable")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	res, err := c.api.ChatlistsGetExportedInvites(ctx, tg.InputChatlistDialogFilter{FilterID: folderID})
	if err != nil {
		return nil, err
	}
	out := make([]model.FolderLink, 0, len(res.Invites))
	for _, invite := range res.Invites {
		out = append(out, model.FolderLink{
			URL:       strings.TrimSpace(invite.URL),
			Title:     invite.Title,
			PeerCount: len(invite.Peers),
		})
	}
	return out, nil
}

func (c *Client) DeleteFolderInvite(folderID int, slug string) error {
	slug = strings.TrimSpace(slug)
	if !c.ready.Load() || folderID <= 0 || slug == "" {
		return errString("folder invite is unavailable")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	_, err := c.api.ChatlistsDeleteExportedInvite(ctx, &tg.ChatlistsDeleteExportedInviteRequest{
		Chatlist: tg.InputChatlistDialogFilter{FilterID: folderID},
		Slug:     slug,
	})
	return err
}
