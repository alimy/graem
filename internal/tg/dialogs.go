package tg

import (
	"context"
	"sort"
	"time"

	"github.com/gotd/td/tg"

	"github.com/alimy/graem/internal/model"
)

func (c *Client) LoadDialogs() {
	if !c.ready.Load() {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
		defer cancel()
		c.loadDialogs(ctx)
	}()
}

func (c *Client) loadDialogs(ctx context.Context) {
	dialogs, peers, err := c.fetchDialogs(ctx, 0)
	if err != nil {
		c.log.Zap.Warn("load dialogs", zapErr(err))
		c.handler.OnError(err)
		return
	}
	archived, archivedPeers, archiveErr := c.fetchDialogs(ctx, 1)
	if archiveErr != nil {
		c.log.Zap.Debug("load archived dialogs", zapErr(archiveErr))
	} else {
		dialogs = append(dialogs, archived...)
		peers = append(peers, archivedPeers...)
	}
	sort.SliceStable(dialogs, func(i, j int) bool {
		if dialogs[i].Pinned != dialogs[j].Pinned {
			return dialogs[i].Pinned
		}
		return dialogs[i].LastDate.After(dialogs[j].LastDate)
	})
	c.handler.OnDialogs(dialogs, peers)
}

func (c *Client) fetchDialogs(ctx context.Context, folderID int) ([]*model.Dialog, []*model.Peer, error) {
	req := &tg.MessagesGetDialogsRequest{
		Limit:      100,
		OffsetPeer: &tg.InputPeerEmpty{},
		Hash:       0,
	}
	if folderID > 0 {
		req.SetFolderID(folderID)
	}
	res, err := c.api.MessagesGetDialogs(ctx, req)
	if err != nil {
		return nil, nil, err
	}

	var (
		dialogs  []tg.DialogClass
		users    []tg.UserClass
		chats    []tg.ChatClass
		messages []tg.MessageClass
	)
	switch v := res.(type) {
	case *tg.MessagesDialogs:
		dialogs, users, chats, messages = v.Dialogs, v.Users, v.Chats, v.Messages
	case *tg.MessagesDialogsSlice:
		dialogs, users, chats, messages = v.Dialogs, v.Users, v.Chats, v.Messages
	default:
		return nil, nil, nil
	}

	es := newEntitySet(0).absorb(users, chats)
	peers := make([]*model.Peer, 0, len(users)+len(chats))
	for _, u := range es.users {
		p := peerFromUser(u)
		c.rememberPeer(p)
		peers = append(peers, p)
	}
	for _, ch := range es.chats {
		p := peerFromChat(ch)
		c.rememberPeer(p)
		peers = append(peers, p)
	}
	for _, ch := range es.channels {
		p := peerFromChannel(ch)
		c.rememberPeer(p)
		peers = append(peers, p)
	}

	lastByPeer := map[model.PeerKey]tg.MessageClass{}
	for _, mc := range messages {
		switch m := mc.(type) {
		case *tg.Message:
			key := keyFromPeer(m.PeerID)
			if key != "" {
				lastByPeer[key] = m
			}
		case *tg.MessageService:
			key := keyFromPeer(m.PeerID)
			if key != "" {
				lastByPeer[key] = m
			}
		}
	}

	out := make([]*model.Dialog, 0, len(dialogs))
	for _, dc := range dialogs {
		d, ok := dc.(*tg.Dialog)
		if !ok {
			continue
		}
		key := keyFromPeer(d.Peer)
		if key == "" {
			continue
		}
		peer := c.peerRef(key, es)
		if peer == nil {
			continue
		}
		dialog := model.NewDialog(peer)
		dialog.Pinned = d.Pinned
		dialog.Unread = d.UnreadCount
		dialog.Mentions = d.UnreadMentionsCount
		dialog.UnreadReactions = d.UnreadReactionsCount
		dialog.UnreadPollVotes = d.UnreadPollVotesCount
		dialog.ReadInboxMaxID = d.ReadInboxMaxID
		dialog.ReadOutboxMaxID = d.ReadOutboxMaxID
		dialog.TopMessageID = d.TopMessage
		dialog.FolderID = d.FolderID
		dialog.TTLPeriod = d.TTLPeriod
		dialog.NotifySilent = d.NotifySettings.Flags.Has(1) && d.NotifySettings.Silent
		dialog.ApplyNotify(notifySettingsFrom(d.NotifySettings))
		if draft, ok := d.GetDraft(); ok {
			if dm, ok := draft.(*tg.DraftMessage); ok {
				dialog.Draft = dm.Message
				dialog.DraftEntities = parseEntities(dm.Entities)
				if style, ok := dm.GetAiStyle(); ok {
					dialog.AIStyle = parseInputAIComposeStyle(style)
				}
				if reply, ok := dm.ReplyTo.(*tg.InputReplyToMessage); ok {
					dialog.DraftReplyTo = reply.ReplyToMsgID
				}
			}
		}
		if last := lastByPeer[key]; last != nil {
			if msg := c.parseMessage(last, es); msg != nil && msg.ID == d.TopMessage {
				dialog.LastText = model.PreviewText(msg)
				dialog.LastDate = msg.Date
				dialog.LastOut = msg.Out
				dialog.LastKind = messageKind(msg)
				if msg.Service {
					dialog.LastKind = "service"
				}
				if !msg.Out && !msg.Service && peer.IsGroup {
					if from := c.peerRef(msg.From, es); from != nil {
						dialog.LastSender = from.DisplayName()
					}
				}
			}
		}
		out = append(out, dialog)
	}

	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Pinned != out[j].Pinned {
			return out[i].Pinned
		}
		return out[i].LastDate.After(out[j].LastDate)
	})
	return out, peers, nil
}

func messageKind(m *model.Message) string {
	if m == nil {
		return ""
	}
	if m.Media.Kind != model.MediaNone {
		switch m.Media.Kind {
		case model.MediaPhoto:
			return "photo"
		case model.MediaVideo:
			return "video"
		case model.MediaVoice:
			return "voice"
		case model.MediaAudio:
			return "audio"
		case model.MediaSticker:
			return "sticker"
		case model.MediaFile:
			return "file"
		case model.MediaWebPage:
			return "webpage"
		}
	}
	return ""
}

func (c *Client) SetArchived(peer *model.Peer, archived bool) {
	if peer == nil || !c.ready.Load() {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		input, err := inputPeer(peer)
		if err != nil {
			c.handler.OnError(err)
			return
		}
		folderID := 0
		if archived {
			folderID = 1
		}
		res, err := c.api.FoldersEditPeerFolders(ctx, []tg.InputFolderPeer{{
			Peer:     input,
			FolderID: folderID,
		}})
		if err != nil {
			c.log.Zap.Warn("archive peer", zapString("peer", string(peer.Key)), zapBool("archived", archived), zapErr(err))
			c.handler.OnError(err)
			return
		}
		c.consumeUpdates(res)
		c.handler.OnArchived(peer.Key, archived)
	}()
}

func (c *Client) MarkDialogUnread(peer *model.Peer, unread bool) {
	if peer == nil || !c.ready.Load() {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		input, err := inputPeer(peer)
		if err != nil {
			c.handler.OnError(err)
			return
		}
		_, err = c.api.MessagesMarkDialogUnread(ctx, &tg.MessagesMarkDialogUnreadRequest{
			Unread: unread,
			Peer:   &tg.InputDialogPeer{Peer: input},
		})
		if err != nil {
			c.log.Zap.Warn("mark dialog unread", zapString("peer", string(peer.Key)), zapBool("unread", unread), zapErr(err))
			c.handler.OnError(err)
		}
	}()
}
