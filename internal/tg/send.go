package tg

import (
	"context"
	"encoding/binary"
	"fmt"
	"mime"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/gotd/td/telegram/message"
	"github.com/gotd/td/telegram/message/styling"
	"github.com/gotd/td/telegram/uploader"
	"github.com/gotd/td/tg"

	"github.com/alimy/graem/internal/model"
)

func (c *Client) SendReaction(peer *model.Peer, msgID int, emoji string, documentID int64) {
	if peer == nil || msgID <= 0 || !c.ready.Load() {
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
		req := &tg.MessagesSendReactionRequest{
			Peer:        input,
			MsgID:       msgID,
			AddToRecent: true,
		}
		switch {
		case documentID != 0:
			req.Reaction = []tg.ReactionClass{&tg.ReactionCustomEmoji{DocumentID: documentID}}
		case emoji != "":
			req.Reaction = []tg.ReactionClass{&tg.ReactionEmoji{Emoticon: emoji}}
		}
		res, err := c.api.MessagesSendReaction(ctx, req)
		if err != nil {
			c.log.Zap.Warn("send reaction", zapString("peer", string(peer.Key)), zapInt("msg_id", msgID), zapErr(err))
			c.handler.OnError(err)
			return
		}
		c.consumeUpdates(res)
	}()
}

func (c *Client) SendText(peer *model.Peer, text string, replyTo, topicID int) int64 {
	id := randomID()
	if peer == nil || strings.TrimSpace(text) == "" {
		return id
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		input, err := inputPeer(peer)
		if err != nil {
			c.handler.OnSendFailed(id, err)
			return
		}
		req := &tg.MessagesSendMessageRequest{
			Peer:     input,
			Message:  text,
			RandomID: id,
		}
		if reply := inputReply(replyTo, topicID); reply != nil {
			req.ReplyTo = reply
		}
		res, err := c.api.MessagesSendMessage(ctx, req)
		if err != nil {
			c.log.Zap.Warn("send message", zapString("peer", string(peer.Key)), zapErr(err))
			c.handler.OnSendFailed(id, err)
			c.handler.OnError(err)
			return
		}
		c.consumeUpdates(res)
	}()
	return id
}

func (c *Client) SendTextScheduled(peer *model.Peer, text string, when time.Time, replyTo, topicID, repeat int) int64 {
	id := randomID()
	if peer == nil || strings.TrimSpace(text) == "" || when.Unix() <= time.Now().Unix() {
		return id
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		input, err := inputPeer(peer)
		if err != nil {
			c.handler.OnError(err)
			return
		}
		req := &tg.MessagesSendMessageRequest{
			Peer:     input,
			Message:  text,
			RandomID: id,
		}
		req.SetScheduleDate(int(when.Unix()))
		if repeat > 0 {
			req.SetScheduleRepeatPeriod(repeat)
		}
		if reply := inputReply(replyTo, topicID); reply != nil {
			req.ReplyTo = reply
		}
		res, err := c.api.MessagesSendMessage(ctx, req)
		if err != nil {
			c.log.Zap.Warn("schedule message", zapString("peer", string(peer.Key)), zapErr(err))
			c.handler.OnError(err)
			return
		}
		c.consumeUpdates(res)
		c.handler.OnScheduled(peer.Key)
	}()
	return id
}

func (c *Client) TranslateMessage(peer *model.Peer, msgID int, toLang string) (string, error) {
	if peer == nil || msgID <= 0 || !c.ready.Load() {
		return "", errString("telegram client is not ready")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	input, err := inputPeer(peer)
	if err != nil {
		return "", err
	}
	req := &tg.MessagesTranslateTextRequest{ToLang: toLang}
	req.SetPeer(input)
	req.SetID([]int{msgID})
	res, err := c.api.MessagesTranslateText(ctx, req)
	if err != nil {
		return "", err
	}
	if res == nil || len(res.Result) == 0 {
		return "", errString("empty translation")
	}
	return res.Result[0].Text, nil
}

func (c *Client) EditScheduled(peer *model.Peer, id int, text string, when time.Time, repeat int) {
	if peer == nil || id <= 0 || !c.ready.Load() {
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
		req := &tg.MessagesEditMessageRequest{
			Peer:    input,
			ID:      id,
			Message: text,
		}
		req.SetScheduleDate(int(when.Unix()))
		if repeat > 0 {
			req.SetScheduleRepeatPeriod(repeat)
		}
		res, err := c.api.MessagesEditMessage(ctx, req)
		if err != nil {
			c.log.Zap.Warn("edit scheduled message", zapString("peer", string(peer.Key)), zapInt("id", id), zapErr(err))
			c.handler.OnError(err)
			return
		}
		c.consumeUpdates(res)
		c.handler.OnScheduled(peer.Key)
	}()
}

func (c *Client) ReplaceScheduledMedia(peer *model.Peer, id int, path, caption string, when time.Time, repeat int) {
	if peer == nil || id <= 0 || path == "" || !c.ready.Load() {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
		defer cancel()
		input, err := inputPeer(peer)
		if err != nil {
			c.handler.OnError(err)
			return
		}
		u := uploader.NewUploader(c.api).WithThreads(4)
		file, err := u.FromPath(ctx, path)
		if err != nil {
			c.log.Zap.Warn("upload replacement media", zapString("path", path), zapErr(err))
			c.handler.OnError(err)
			return
		}
		ext := strings.ToLower(filepath.Ext(path))
		var media tg.InputMediaClass
		switch ext {
		case ".jpg", ".jpeg", ".png", ".webp":
			media = &tg.InputMediaUploadedPhoto{File: file}
		default:
			mimeType := mime.TypeByExtension(ext)
			if mimeType == "" {
				mimeType = "application/octet-stream"
			}
			media = &tg.InputMediaUploadedDocument{
				File:      file,
				ForceFile: true,
				MimeType:  mimeType,
				Attributes: []tg.DocumentAttributeClass{
					&tg.DocumentAttributeFilename{FileName: filepath.Base(path)},
				},
			}
		}
		req := &tg.MessagesEditMessageRequest{
			Peer:    input,
			ID:      id,
			Message: caption,
			Media:   media,
		}
		req.SetScheduleDate(int(when.Unix()))
		if repeat > 0 {
			req.SetScheduleRepeatPeriod(repeat)
		}
		res, err := c.api.MessagesEditMessage(ctx, req)
		if err != nil {
			c.log.Zap.Warn("replace scheduled media", zapString("peer", string(peer.Key)), zapInt("id", id), zapErr(err))
			c.handler.OnError(err)
			return
		}
		c.consumeUpdates(res)
		c.handler.OnScheduled(peer.Key)
	}()
}

func (c *Client) SendFile(peer *model.Peer, path, caption string, replyTo, topicID int) {
	if peer == nil || path == "" {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
		defer cancel()
		input, err := inputPeer(peer)
		if err != nil {
			c.handler.OnError(err)
			return
		}
		u := uploader.NewUploader(c.api).WithThreads(4)
		file, err := u.FromPath(ctx, path)
		if err != nil {
			c.log.Zap.Warn("upload file", zapString("path", path), zapErr(err))
			c.handler.OnError(err)
			return
		}
		sender := message.NewSender(c.api).WithUploader(u)
		req := sender.To(input)
		builder := &req.Builder
		switch {
		case topicID > 1 && replyTo > 0:
			builder = builder.Reply(replyTo)
		case topicID > 1:
			builder = builder.Reply(topicID)
		case replyTo > 0:
			builder = builder.Reply(replyTo)
		}
		var opts []message.StyledTextOption
		if strings.TrimSpace(caption) != "" {
			opts = append(opts, styling.Plain(caption))
		}
		ext := strings.ToLower(filepath.Ext(path))
		var res tg.UpdatesClass
		switch ext {
		case ".jpg", ".jpeg", ".png", ".webp":
			res, err = builder.UploadedPhoto(ctx, file, opts...)
		default:
			doc := message.File(file, opts...).Filename(filepath.Base(path))
			if typ := mime.TypeByExtension(ext); typ != "" {
				doc = doc.MIME(typ)
			}
			res, err = builder.Media(ctx, doc)
		}
		if err != nil {
			c.log.Zap.Warn("send file", zapString("path", path), zapErr(err))
			c.handler.OnError(err)
			return
		}
		c.consumeUpdates(res)
	}()
}

func (c *Client) SendLocation(peer *model.Peer, lat, lon float64, title, address, caption string, replyTo, topicID int) {
	if peer == nil || !c.ready.Load() {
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
		point := &tg.InputGeoPoint{Lat: lat, Long: lon}
		var media tg.InputMediaClass
		title = strings.TrimSpace(title)
		address = strings.TrimSpace(address)
		if title != "" || address != "" {
			media = &tg.InputMediaVenue{
				GeoPoint:  point,
				Title:     title,
				Address:   address,
				Provider:  "graem",
				VenueID:   fmt.Sprintf("%.5f,%.5f", lat, lon),
				VenueType: "location",
			}
		} else {
			media = &tg.InputMediaGeoPoint{GeoPoint: point}
		}
		req := &tg.MessagesSendMediaRequest{
			Peer:     input,
			Media:    media,
			Message:  strings.TrimSpace(caption),
			RandomID: randomID(),
		}
		if reply := inputReply(replyTo, topicID); reply != nil {
			req.ReplyTo = reply
		}
		res, err := c.api.MessagesSendMedia(ctx, req)
		if err != nil {
			c.log.Zap.Warn("send location", zapString("peer", string(peer.Key)), zapErr(err))
			c.handler.OnError(err)
			return
		}
		c.consumeUpdates(res)
	}()
}

func (c *Client) CreatePoll(peer *model.Peer, draft model.PollDraft, replyTo, topicID int) {
	if peer == nil || len(draft.Options) < 2 || !c.ready.Load() {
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
		answers := make([]tg.PollAnswerClass, 0, len(draft.Options))
		for _, text := range draft.Options {
			var option [4]byte
			binary.LittleEndian.PutUint32(option[:], uint32(randomID()))
			answers = append(answers, &tg.PollAnswer{
				Text:   tg.TextWithEntities{Text: text},
				Option: option[:],
			})
		}
		poll := tg.Poll{
			ID:             randomID(),
			Question:       tg.TextWithEntities{Text: draft.Question},
			PublicVoters:   !draft.Anonymous,
			MultipleChoice: draft.Multiple,
			Quiz:           draft.Quiz,
			Answers:        answers,
		}
		media := &tg.InputMediaPoll{Poll: poll}
		if draft.Quiz {
			media.SetCorrectAnswers(draft.CorrectAnswers)
			if draft.Solution != "" {
				media.SetSolution(draft.Solution)
			}
		}
		req := &tg.MessagesSendMediaRequest{
			Peer:     input,
			Media:    media,
			RandomID: randomID(),
		}
		if reply := inputReply(replyTo, topicID); reply != nil {
			req.ReplyTo = reply
		}
		res, err := c.api.MessagesSendMedia(ctx, req)
		if err != nil {
			c.log.Zap.Warn("create poll", zapString("peer", string(peer.Key)), zapErr(err))
			c.handler.OnError(err)
			return
		}
		c.consumeUpdates(res)
	}()
}

func (c *Client) CreateTodo(peer *model.Peer, draft model.TodoDraft, replyTo, topicID int) {
	if peer == nil || len(draft.Items) == 0 || !c.ready.Load() {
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
		items := make([]tg.TodoItem, 0, len(draft.Items))
		for i, text := range draft.Items {
			items = append(items, tg.TodoItem{
				ID:    i + 1,
				Title: tg.TextWithEntities{Text: text},
			})
		}
		list := tg.TodoList{
			Title: tg.TextWithEntities{Text: draft.Title},
			List:  items,
		}
		if draft.OthersCanAppend {
			list.SetOthersCanAppend(true)
		}
		if draft.OthersCanComplete {
			list.SetOthersCanComplete(true)
		}
		req := &tg.MessagesSendMediaRequest{
			Peer:     input,
			Media:    &tg.InputMediaTodo{Todo: list},
			RandomID: randomID(),
		}
		if reply := inputReply(replyTo, topicID); reply != nil {
			req.ReplyTo = reply
		}
		res, err := c.api.MessagesSendMedia(ctx, req)
		if err != nil {
			c.log.Zap.Warn("create todo list", zapString("peer", string(peer.Key)), zapErr(err))
			c.handler.OnError(err)
			return
		}
		c.consumeUpdates(res)
	}()
}

func (c *Client) ToggleTodo(peer *model.Peer, msgID int, ids []int, done bool) {
	if peer == nil || msgID <= 0 || len(ids) == 0 || !c.ready.Load() {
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
		req := &tg.MessagesToggleTodoCompletedRequest{
			Peer:  input,
			MsgID: msgID,
		}
		if done {
			req.Completed = ids
		} else {
			req.Incompleted = ids
		}
		res, err := c.api.MessagesToggleTodoCompleted(ctx, req)
		if err != nil {
			c.log.Zap.Warn("toggle todo item", zapString("peer", string(peer.Key)), zapErr(err))
			c.handler.OnError(err)
			return
		}
		c.consumeUpdates(res)
	}()
}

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

func (c *Client) ForwardMessages(to, from *model.Peer, ids []int) {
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
		res, err := c.api.MessagesForwardMessages(ctx, &tg.MessagesForwardMessagesRequest{
			FromPeer: fromInput,
			ToPeer:   toInput,
			ID:       valid,
			RandomID: randomIDs,
		})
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

func (c *Client) LoadScheduled(peer *model.Peer) {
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
		res, err := c.api.MessagesGetScheduledHistory(ctx, &tg.MessagesGetScheduledHistoryRequest{
			Peer: input,
			Hash: 0,
		})
		if err != nil {
			c.log.Zap.Warn("load scheduled messages", zapString("peer", string(peer.Key)), zapErr(err))
			c.handler.OnError(err)
			return
		}
		raw, es, peers, notModified := c.collectMessages(res)
		if notModified {
			c.handler.OnScheduledMessages(peer.Key, nil)
			return
		}
		if len(peers) > 0 {
			c.handler.OnPeers(peers)
		}
		msgs := make([]*model.Message, 0, len(raw))
		for _, mc := range raw {
			if msg := c.parseMessage(mc, es); msg != nil {
				msgs = append(msgs, msg)
			}
		}
		sort.SliceStable(msgs, func(i, j int) bool {
			return model.LessMessage(msgs[i], msgs[j])
		})
		c.handler.OnScheduledMessages(peer.Key, msgs)
	}()
}

func (c *Client) DeleteScheduled(peer *model.Peer, ids []int) {
	if peer == nil || len(ids) == 0 {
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
		res, err := c.api.MessagesDeleteScheduledMessages(ctx, &tg.MessagesDeleteScheduledMessagesRequest{
			Peer: input,
			ID:   ids,
		})
		if err != nil {
			c.log.Zap.Warn("delete scheduled messages", zapString("peer", string(peer.Key)), zapErr(err))
			c.handler.OnError(err)
			return
		}
		c.consumeUpdates(res)
		c.handler.OnScheduledRemoved(peer.Key, ids)
	}()
}

func (c *Client) SendScheduledNow(peer *model.Peer, ids []int) {
	if peer == nil || len(ids) == 0 {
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
		res, err := c.api.MessagesSendScheduledMessages(ctx, &tg.MessagesSendScheduledMessagesRequest{
			Peer: input,
			ID:   ids,
		})
		if err != nil {
			c.log.Zap.Warn("send scheduled messages", zapString("peer", string(peer.Key)), zapErr(err))
			c.handler.OnError(err)
			return
		}
		c.consumeUpdates(res)
		c.handler.OnScheduledRemoved(peer.Key, ids)
	}()
}

func inputReply(replyTo, topicID int) *tg.InputReplyToMessage {
	if topicID > 1 {
		reply := &tg.InputReplyToMessage{ReplyToMsgID: replyTo}
		reply.SetTopMsgID(topicID)
		return reply
	}
	if replyTo > 0 {
		return &tg.InputReplyToMessage{ReplyToMsgID: replyTo}
	}
	return nil
}

func (c *Client) VotePoll(peer *model.Peer, msgID int, options [][]byte) {
	if peer == nil || msgID <= 0 || len(options) == 0 || !c.ready.Load() {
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
		res, err := c.api.MessagesSendVote(ctx, &tg.MessagesSendVoteRequest{
			Peer:    input,
			MsgID:   msgID,
			Options: options,
		})
		if err != nil {
			c.log.Zap.Warn("vote poll", zapString("peer", string(peer.Key)), zapInt("message", msgID), zapErr(err))
			c.handler.OnError(err)
			return
		}
		c.consumeUpdates(res)
	}()
}
