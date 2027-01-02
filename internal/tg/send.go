package tg

import (
	"context"
	"encoding/binary"
	"fmt"
	"mime"
	"path/filepath"
	"strings"
	"time"

	"github.com/alimy/graem/internal/model"
	"github.com/gotd/td/telegram/message"
	"github.com/gotd/td/telegram/message/styling"
	"github.com/gotd/td/telegram/uploader"
	"github.com/gotd/td/tg"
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
	return c.sendText(peer, text, nil, replyTo, topicID, false, 0)
}

func (c *Client) SendTextSilent(peer *model.Peer, text string, replyTo, topicID int) int64 {
	return c.sendText(peer, text, nil, replyTo, topicID, true, 0)
}

func (c *Client) SendTextStyled(peer *model.Peer, text string, entities []model.Entity, replyTo, topicID int, silent bool, effect int64) int64 {
	return c.sendText(peer, text, entities, replyTo, topicID, silent, effect)
}

func entityClassFromModel(e model.Entity) tg.MessageEntityClass {
	switch e.Kind {
	case model.EntityBold:
		return &tg.MessageEntityBold{Offset: e.Offset, Length: e.Length}
	case model.EntityItalic:
		return &tg.MessageEntityItalic{Offset: e.Offset, Length: e.Length}
	case model.EntityUnderline:
		return &tg.MessageEntityUnderline{Offset: e.Offset, Length: e.Length}
	case model.EntityStrike:
		return &tg.MessageEntityStrike{Offset: e.Offset, Length: e.Length}
	case model.EntityCode:
		return &tg.MessageEntityCode{Offset: e.Offset, Length: e.Length}
	case model.EntityPre:
		return &tg.MessageEntityPre{Offset: e.Offset, Length: e.Length}
	case model.EntityBlockquote:
		return &tg.MessageEntityBlockquote{Offset: e.Offset, Length: e.Length}
	case model.EntitySpoiler:
		return &tg.MessageEntitySpoiler{Offset: e.Offset, Length: e.Length}
	case model.EntityLink:
		if e.URL != "" {
			return &tg.MessageEntityTextURL{Offset: e.Offset, Length: e.Length, URL: e.URL}
		}
		return &tg.MessageEntityURL{Offset: e.Offset, Length: e.Length}
	default:
		return nil
	}
}

func messageEntitiesFromModel(entities []model.Entity) []tg.MessageEntityClass {
	if len(entities) == 0 {
		return nil
	}
	out := make([]tg.MessageEntityClass, 0, len(entities))
	for _, e := range entities {
		if ec := entityClassFromModel(e); ec != nil {
			out = append(out, ec)
		}
	}
	return out
}

func (c *Client) sendText(peer *model.Peer, text string, entities []model.Entity, replyTo, topicID int, silent bool, effect int64) int64 {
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
		if silent {
			req.SetSilent(true)
		}
		if effect != 0 {
			req.SetEffect(effect)
		}
		if tgEntities := messageEntitiesFromModel(entities); len(tgEntities) > 0 {
			req.SetEntities(tgEntities)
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

func (c *Client) ComposeWithAI(text string, proofread, emojify bool, translateTo string) (string, error) {
	if !c.ready.Load() || strings.TrimSpace(text) == "" {
		return "", errString("AI compose is unavailable")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	req := &tg.MessagesComposeMessageWithAIRequest{
		Text: tg.TextWithEntities{Text: text},
	}
	if proofread {
		req.SetProofread(true)
	}
	if emojify {
		req.SetEmojify(true)
	}
	if translateTo != "" {
		req.SetTranslateToLang(translateTo)
	}
	req.SetFlags()
	res, err := c.api.MessagesComposeMessageWithAI(ctx, req)
	if err != nil {
		return "", err
	}
	return res.ResultText.Text, nil
}

func (c *Client) TranscribeVoice(peer *model.Peer, msgID int) (string, error) {
	if !c.ready.Load() || peer == nil || msgID <= 0 {
		return "", errString("voice transcription is unavailable")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	input, err := inputPeer(peer)
	if err != nil {
		return "", err
	}
	res, err := c.api.MessagesTranscribeAudio(ctx, &tg.MessagesTranscribeAudioRequest{
		Peer:  input,
		MsgID: msgID,
	})
	if err != nil {
		return "", err
	}
	return res.Text, nil
}

func (c *Client) SummarizeMessage(peer *model.Peer, msgID int) (string, error) {
	if !c.ready.Load() || peer == nil || msgID <= 0 {
		return "", errString("AI summary is unavailable")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	input, err := inputPeer(peer)
	if err != nil {
		return "", err
	}
	req := &tg.MessagesSummarizeTextRequest{Peer: input, ID: msgID}
	res, err := c.api.MessagesSummarizeText(ctx, req)
	if err != nil {
		return "", err
	}
	return res.Text, nil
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

func (c *Client) SendFile(peer *model.Peer, path, caption string, replyTo, topicID int, spoiler bool) {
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
			media := message.UploadedPhoto(file, opts...)
			if spoiler {
				media = media.Spoiler(true)
			}
			res, err = builder.Media(ctx, media)
		default:
			doc := message.File(file, opts...).Filename(filepath.Base(path))
			if typ := mime.TypeByExtension(ext); typ != "" {
				doc = doc.MIME(typ)
			}
			if spoiler {
				doc = doc.Spoiler(true)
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

func (c *Client) SendAudio(peer *model.Peer, path, caption string, replyTo, topicID int) {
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
			c.log.Zap.Warn("upload audio", zapString("path", path), zapErr(err))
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
		base := filepath.Base(path)
		title := strings.TrimSuffix(base, filepath.Ext(base))
		media := message.Audio(file, opts...).Filename(base).Title(title)
		res, err := builder.Media(ctx, media)
		if err != nil {
			c.log.Zap.Warn("send audio", zapString("path", path), zapErr(err))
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

func (c *Client) ClosePoll(peer *model.Peer, msgID int, poll *model.Poll) {
	if peer == nil || msgID <= 0 || poll == nil || poll.ID == 0 || !c.ready.Load() {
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
		answers := make([]tg.PollAnswerClass, 0, len(poll.Answers))
		correct := make([]int, 0, len(poll.Answers))
		for _, answer := range poll.Answers {
			if len(answer.Option) == 0 {
				continue
			}
			if poll.Quiz && answer.Correct {
				correct = append(correct, len(answers))
			}
			answers = append(answers, &tg.PollAnswer{
				Text:   tg.TextWithEntities{Text: answer.Text},
				Option: append([]byte(nil), answer.Option...),
			})
		}
		raw := tg.Poll{
			ID:                    poll.ID,
			Closed:                true,
			PublicVoters:          poll.Public,
			MultipleChoice:        poll.Multiple,
			Quiz:                  poll.Quiz,
			OpenAnswers:           poll.OpenAnswers,
			RevotingDisabled:      poll.RevotingDisabled,
			ShuffleAnswers:        poll.ShuffleAnswers,
			HideResultsUntilClose: poll.HideResultsUntilClose,
			SubscribersOnly:       poll.SubscribersOnly,
			Question:              tg.TextWithEntities{Text: poll.Question},
			Answers:               answers,
		}
		raw.SetFlags()
		media := &tg.InputMediaPoll{Poll: raw}
		if poll.Quiz && len(correct) > 0 {
			media.SetCorrectAnswers(correct)
			if poll.Solution != "" {
				media.SetSolution(poll.Solution)
			}
		}
		req := &tg.MessagesEditMessageRequest{
			Peer:  input,
			ID:    msgID,
			Media: media,
		}
		res, err := c.api.MessagesEditMessage(ctx, req)
		if err != nil {
			c.log.Zap.Warn("close poll", zapString("peer", string(peer.Key)), zapErr(err))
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
