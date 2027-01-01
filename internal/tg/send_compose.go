package tg

import (
	"context"
	"strings"
	"time"

	"github.com/alimy/graem/internal/model"
	"github.com/gotd/td/telegram/uploader"
	"github.com/gotd/td/tg"
)

func (c *Client) SendContact(peer, contact *model.Peer, caption string, replyTo, topicID int) {
	if peer == nil || contact == nil || contact.Phone == "" || !c.ready.Load() {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		input, err := inputPeer(peer)
		if err != nil {
			c.handler.OnError(err)
			return
		}
		first := strings.TrimSpace(contact.FirstName)
		last := strings.TrimSpace(contact.LastName)
		if first == "" && last == "" {
			first = strings.TrimSpace(contact.Title)
		}
		name := strings.TrimSpace(first + " " + last)
		vcard := "BEGIN:VCARD\nVERSION:3.0\nFN:" + name +
			"\nTEL;TYPE=CELL:" + contact.Phone + "\nEND:VCARD"
		req := &tg.MessagesSendMediaRequest{
			Peer: input,
			Media: &tg.InputMediaContact{
				PhoneNumber: contact.Phone,
				FirstName:   first,
				LastName:    last,
				Vcard:       vcard,
			},
			Message:  strings.TrimSpace(caption),
			RandomID: randomID(),
		}
		if reply := inputReply(replyTo, topicID); reply != nil {
			req.ReplyTo = reply
		}
		res, err := c.api.MessagesSendMedia(ctx, req)
		if err != nil {
			c.log.Zap.Warn("send contact", zapString("peer", string(peer.Key)), zapErr(err))
			c.handler.OnError(err)
			return
		}
		c.consumeUpdates(res)
	}()
}

func (c *Client) UpdateProfile(first, last, bio string) {
	first = strings.TrimSpace(first)
	if first == "" {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		res, err := c.api.AccountUpdateProfile(ctx, &tg.AccountUpdateProfileRequest{
			FirstName: first,
			LastName:  strings.TrimSpace(last),
			About:     strings.TrimSpace(bio),
		})
		if err != nil {
			c.log.Zap.Warn("update profile", zapErr(err))
			c.handler.OnError(err)
			return
		}
		if user, ok := res.(*tg.User); ok {
			c.handler.OnUsername(user.Username)
			if p := peerFromUser(user); p != nil {
				c.rememberPeer(p)
				c.handler.OnPeers([]*model.Peer{p})
			}
		}
	}()
}

func (c *Client) UploadProfilePhoto(path string) {
	if path == "" {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		defer cancel()
		u := uploader.NewUploader(c.api).WithThreads(4)
		file, err := u.FromPath(ctx, path)
		if err != nil {
			c.log.Zap.Warn("upload profile photo", zapString("path", path), zapErr(err))
			c.handler.OnError(err)
			return
		}
		res, err := c.api.PhotosUploadProfilePhoto(ctx, &tg.PhotosUploadProfilePhotoRequest{File: file})
		if err != nil {
			c.log.Zap.Warn("set profile photo", zapErr(err))
			c.handler.OnError(err)
			return
		}
		es := newEntitySet(0).absorb(res.Users)
		for _, user := range es.users {
			if !user.Self {
				continue
			}
			if p := peerFromUser(user); p != nil {
				c.rememberPeer(p)
				c.handler.OnPeers([]*model.Peer{p})
			}
			break
		}
	}()
}

func (c *Client) CheckUsername(username string) (bool, error) {
	if !c.ready.Load() {
		return false, errString("telegram client is not ready")
	}
	username = strings.TrimPrefix(strings.TrimSpace(username), "@")
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	return c.api.AccountCheckUsername(ctx, username)
}

func (c *Client) UpdateUsername(username string) {
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		res, err := c.api.AccountUpdateUsername(ctx, strings.TrimSpace(username))
		if err != nil {
			c.log.Zap.Warn("update username", zapErr(err))
			c.handler.OnError(err)
			return
		}
		if user, ok := res.(*tg.User); ok {
			if p := peerFromUser(user); p != nil {
				c.rememberPeer(p)
				c.handler.OnPeers([]*model.Peer{p})
			}
		}
	}()
}

func (c *Client) ForwardMessages(to, from *model.Peer, ids []int, opts model.ForwardOptions) {
	if to == nil || from == nil || len(ids) == 0 {
		return
	}
	valid := make([]int, 0, len(ids))
	for _, id := range ids {
		if id > 0 {
			valid = append(valid, id)
		}
	}
	if len(valid) == 0 {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		toInput, err := inputPeer(to)
		if err != nil {
			c.handler.OnError(err)
			return
		}
		fromInput, err := inputPeer(from)
		if err != nil {
			c.handler.OnError(err)
			return
		}
		randomIDs := make([]int64, len(valid))
		for i := range randomIDs {
			randomIDs[i] = randomID()
		}
		req := &tg.MessagesForwardMessagesRequest{
			FromPeer: fromInput,
			ToPeer:   toInput,
			ID:       valid,
			RandomID: randomIDs,
		}
		if opts.Silent {
			req.Silent = true
		}
		if opts.DropAuthor {
			req.DropAuthor = true
		}
		if opts.DropCaptions {
			req.DropMediaCaptions = true
		}
		res, err := c.api.MessagesForwardMessages(ctx, req)
		if err != nil {
			c.log.Zap.Warn("forward messages", zapString("from", string(from.Key)), zapString("to", string(to.Key)), zapErr(err))
			c.handler.OnError(err)
			return
		}
		c.consumeUpdates(res)
		c.handler.OnForwarded(to.Key)
	}()
}

func (c *Client) EditMessage(peer *model.Peer, id int, text string) {
	if peer == nil || id <= 0 {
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
		_, err = c.api.MessagesEditMessage(ctx, &tg.MessagesEditMessageRequest{
			Peer:      input,
			ID:        id,
			Message:   text,
			NoWebpage: true,
		})
		if err != nil {
			c.handler.OnError(err)
		}
	}()
}

func (c *Client) DeleteMessages(peer *model.Peer, ids []int) {
	if peer == nil || len(ids) == 0 {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		if peer.Kind == model.PeerChannel {
			input, err := inputChannel(peer)
			if err != nil {
				c.handler.OnError(err)
				return
			}
			_, err = c.api.ChannelsDeleteMessages(ctx, &tg.ChannelsDeleteMessagesRequest{
				Channel: input,
				ID:      ids,
			})
			if err != nil {
				c.handler.OnError(err)
			}
			return
		}
		_, err := c.api.MessagesDeleteMessages(ctx, &tg.MessagesDeleteMessagesRequest{
			Revoke: true,
			ID:     ids,
		})
		if err != nil {
			c.handler.OnError(err)
		}
	}()
}

func (c *Client) PinMessage(peer *model.Peer, id int, unpin bool) {
	if peer == nil || id <= 0 {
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
		_, err = c.api.MessagesUpdatePinnedMessage(ctx, &tg.MessagesUpdatePinnedMessageRequest{
			Peer:  input,
			ID:    id,
			Unpin: unpin,
		})
		if err != nil {
			c.handler.OnError(err)
		}
	}()
}

func (c *Client) ReadReactions(peer *model.Peer, topicID int) {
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
		req := &tg.MessagesReadReactionsRequest{Peer: input}
		if topicID > 1 {
			req.SetTopMsgID(topicID)
		}
		if _, err := c.api.MessagesReadReactions(ctx, req); err != nil {
			c.log.Zap.Warn("read reactions", zapString("peer", string(peer.Key)), zapErr(err))
			c.handler.OnError(err)
		}
	}()
}

func (c *Client) ReadHistory(peer *model.Peer, maxID int) {
	if peer == nil || maxID <= 0 {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		if peer.Kind == model.PeerChannel {
			input, err := inputChannel(peer)
			if err != nil {
				return
			}
			_, _ = c.api.ChannelsReadHistory(ctx, &tg.ChannelsReadHistoryRequest{
				Channel: input,
				MaxID:   maxID,
			})
			return
		}
		input, err := inputPeer(peer)
		if err != nil {
			return
		}
		_, _ = c.api.MessagesReadHistory(ctx, &tg.MessagesReadHistoryRequest{
			Peer:  input,
			MaxID: maxID,
		})
	}()
}

func (c *Client) SetTyping(peer *model.Peer, topicID int) {
	if peer == nil || !c.ready.Load() || !c.typingDue() {
		return
	}
	c.setTypingSent()
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		input, err := inputPeer(peer)
		if err != nil {
			return
		}
		req := &tg.MessagesSetTypingRequest{
			Peer:   input,
			Action: &tg.SendMessageTypingAction{},
		}
		if topicID > 1 {
			req.SetTopMsgID(topicID)
		}
		_, _ = c.api.MessagesSetTyping(ctx, req)
	}()
}

func (c *Client) SetNotifySettings(peer *model.Peer, settings model.NotifySettings) {
	if peer == nil {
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
		update := tg.InputPeerNotifySettings{}
		update.SetShowPreviews(settings.ShowPreviews)
		until := 0
		if !settings.MuteUntil.IsZero() {
			until = int(settings.MuteUntil.Unix())
		}
		update.SetMuteUntil(until)
		if settings.SoundSet {
			if settings.Sound {
				update.SetSound(&tg.NotificationSoundDefault{})
			} else {
				update.SetSound(&tg.NotificationSoundNone{})
			}
		}
		if settings.StoriesSet {
			update.SetStoriesMuted(settings.StoriesMuted)
		}
		_, err = c.api.AccountUpdateNotifySettings(ctx, &tg.AccountUpdateNotifySettingsRequest{
			Peer:     &tg.InputNotifyPeer{Peer: input},
			Settings: update,
		})
		if err != nil {
			c.handler.OnError(err)
		}
	}()
}

func (c *Client) DeleteChat(peer *model.Peer, clear bool) {
	if peer == nil {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		switch peer.Kind {
		case model.PeerChannel:
			input, err := inputChannel(peer)
			if err != nil {
				c.handler.OnError(err)
				return
			}
			if clear {
				ip, err := inputPeer(peer)
				if err != nil {
					c.handler.OnError(err)
					return
				}
				_, err = c.api.MessagesDeleteHistory(ctx, &tg.MessagesDeleteHistoryRequest{
					Peer:      ip,
					JustClear: true,
					Revoke:    true,
				})
				if err != nil {
					c.handler.OnError(err)
					return
				}
			} else {
				_, err = c.api.ChannelsLeaveChannel(ctx, input)
				if err != nil {
					c.handler.OnError(err)
					return
				}
			}
		case model.PeerChat:
			_, err := c.api.MessagesDeleteChat(ctx, peer.ID)
			if err != nil {
				c.handler.OnError(err)
				return
			}
		default:
			ip, err := inputPeer(peer)
			if err != nil {
				c.handler.OnError(err)
				return
			}
			_, err = c.api.MessagesDeleteHistory(ctx, &tg.MessagesDeleteHistoryRequest{
				Peer:      ip,
				JustClear: clear,
				Revoke:    true,
			})
			if err != nil {
				c.handler.OnError(err)
				return
			}
		}
		c.handler.OnChatDeleted(peer.Key)
	}()
}

func (c *Client) PinDialog(peer *model.Peer, pinned bool) {
	if peer == nil {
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
		_, err = c.api.MessagesToggleDialogPin(ctx, &tg.MessagesToggleDialogPinRequest{
			Pinned: pinned,
			Peer:   &tg.InputDialogPeer{Peer: input},
		})
		if err != nil {
			c.handler.OnError(err)
		}
	}()
}

func (c *Client) ClearHistory(peer *model.Peer) {
	if peer == nil {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		input, err := inputPeer(peer)
		if err != nil {
			c.handler.OnError(err)
			return
		}
		_, err = c.api.MessagesDeleteHistory(ctx, &tg.MessagesDeleteHistoryRequest{
			Peer:      input,
			JustClear: true,
			Revoke:    true,
		})
		if err != nil {
			c.handler.OnError(err)
		}
	}()
}
