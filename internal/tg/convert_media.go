package tg

import (
	"strings"
	"time"

	"github.com/alimy/graem/internal/model"
	"github.com/gotd/td/tg"
)

func (c *Client) parseMedia(media tg.MessageMediaClass, es entitySet) model.Media {
	switch v := media.(type) {
	case *tg.MessageMediaPhoto:
		photo, ok := v.Photo.AsNotEmpty()
		if !ok {
			return model.Media{Kind: model.MediaPhoto, Spoiler: v.Spoiler}
		}
		w, h, thumb := photoSize(photo.Sizes)
		loc := model.MediaLocation{
			Kind:          model.LocationPhoto,
			PhotoID:       photo.ID,
			AccessHash:    photo.AccessHash,
			FileReference: append([]byte(nil), photo.FileReference...),
			ThumbSize:     thumb,
			DCID:          photo.DCID,
		}
		media := model.Media{Kind: model.MediaPhoto, Location: loc, Width: w, Height: h, Spoiler: v.Spoiler}
		if v.LivePhoto {
			if video, ok := v.GetVideo(); ok {
				if doc, ok := video.AsNotEmpty(); ok {
					media.HasLiveVideo = true
					media.LiveSize = doc.Size
					media.LiveVideo = model.MediaLocation{
						Kind:          model.LocationDocument,
						PhotoID:       doc.ID,
						AccessHash:    doc.AccessHash,
						FileReference: append([]byte(nil), doc.FileReference...),
						DCID:          doc.DCID,
					}
					for _, attr := range doc.Attributes {
						if a, ok := attr.(*tg.DocumentAttributeVideo); ok {
							media.LiveDuration = int(a.Duration)
						}
					}
				}
			}
		}
		if v.Spoiler {
			if small := photoThumbSize(photo.Sizes); small != "" {
				media.Thumb = model.MediaLocation{
					Kind:          model.LocationPhoto,
					PhotoID:       photo.ID,
					AccessHash:    photo.AccessHash,
					FileReference: append([]byte(nil), photo.FileReference...),
					ThumbSize:     small,
					DCID:          photo.DCID,
				}
			}
		}
		return media
	case *tg.MessageMediaDocument:
		doc, ok := v.Document.AsNotEmpty()
		if !ok {
			return model.Media{Kind: model.MediaFile, Spoiler: v.Spoiler}
		}
		m := model.Media{
			Kind:     mediaKind(doc, v),
			Spoiler:  v.Spoiler,
			FileName: fileName(doc),
			MimeType: doc.MimeType,
			Size:     doc.Size,
			Location: model.MediaLocation{
				Kind:          model.LocationDocument,
				AccessHash:    doc.AccessHash,
				FileReference: append([]byte(nil), doc.FileReference...),
				DCID:          doc.DCID,
			},
		}
		m.Location.PhotoID = doc.ID
		if w, h, thumb := documentThumb(doc.Thumbs); thumb != "" {
			m.Thumb = model.MediaLocation{
				Kind:          model.LocationDocument,
				PhotoID:       doc.ID,
				AccessHash:    doc.AccessHash,
				FileReference: append([]byte(nil), doc.FileReference...),
				ThumbSize:     thumb,
				DCID:          doc.DCID,
			}
			m.Width, m.Height = w, h
		}
		for _, attr := range doc.Attributes {
			switch a := attr.(type) {
			case *tg.DocumentAttributeFilename:
				m.FileName = a.FileName
			case *tg.DocumentAttributeImageSize:
				if m.Width == 0 {
					m.Width, m.Height = a.W, a.H
				}
			case *tg.DocumentAttributeVideo:
				m.Duration = int(a.Duration)
				if m.Width == 0 {
					m.Width, m.Height = a.W, a.H
				}
			case *tg.DocumentAttributeAudio:
				m.Duration = a.Duration
				m.Waveform = decodeWaveform(a.Waveform)
				m.Title = a.Title
				if a.Performer != "" {
					m.Title = strings.TrimSpace(a.Title + " — " + a.Performer)
				}
			case *tg.DocumentAttributeSticker:
				m.Kind = model.MediaSticker
			}
		}
		return m
	case *tg.MessageMediaWebPage:
		page, ok := v.Webpage.(*tg.WebPage)
		if !ok {
			return model.Media{Kind: model.MediaWebPage}
		}
		webPage := model.Media{
			Kind:        model.MediaWebPage,
			Title:       page.Title,
			Description: page.Description,
			SiteName:    page.SiteName,
			URL:         page.URL,
			WebPageType: page.Type,
			Author:      page.Author,
		}
		if page.Photo != nil {
			if photo, ok := page.Photo.AsNotEmpty(); ok {
				w, h, thumb := photoSize(photo.Sizes)
				webPage.Width, webPage.Height = w, h
				webPage.Location = model.MediaLocation{
					Kind:          model.LocationPhoto,
					PhotoID:       photo.ID,
					AccessHash:    photo.AccessHash,
					FileReference: append([]byte(nil), photo.FileReference...),
					ThumbSize:     thumb,
					DCID:          photo.DCID,
				}
				webPage.Thumb = webPage.Location
				webPage.Thumb.ThumbSize = thumb
			}
		} else if page.Document != nil {
			if doc, ok := page.Document.AsNotEmpty(); ok {
				webPage.MimeType = doc.MimeType
				webPage.Duration = int(page.Duration)
				if w, h, thumb := documentThumb(doc.Thumbs); thumb != "" {
					webPage.Width, webPage.Height = w, h
					webPage.Thumb = model.MediaLocation{
						Kind:          model.LocationDocument,
						PhotoID:       doc.ID,
						AccessHash:    doc.AccessHash,
						FileReference: append([]byte(nil), doc.FileReference...),
						ThumbSize:     thumb,
						DCID:          doc.DCID,
					}
				}
			}
		}
		return webPage
	case *tg.MessageMediaEmpty:
		return model.Media{}
	case *tg.MessageMediaUnsupported:
		return model.Media{Kind: model.MediaUnsupported}
	case *tg.MessageMediaGeo:
		return model.Media{Kind: model.MediaGeo, GeoLat: geoLat(v.Geo), GeoLong: geoLong(v.Geo)}
	case *tg.MessageMediaVenue:
		return model.Media{
			Kind: model.MediaVenue, GeoLat: geoLat(v.Geo), GeoLong: geoLong(v.Geo),
			VenueTitle: v.Title, VenueAddress: v.Address,
		}
	case *tg.MessageMediaContact:
		return model.Media{
			Kind:         model.MediaContact,
			ContactName:  strings.TrimSpace(v.FirstName + " " + v.LastName),
			ContactFirst: v.FirstName,
			ContactLast:  v.LastName,
			ContactPhone: v.PhoneNumber,
		}
	case *tg.MessageMediaPoll:
		poll := pollFromTG(v.Poll, v.Results)
		return model.Media{Kind: model.MediaPoll, Poll: &poll}
	case *tg.MessageMediaToDo:
		todo := &model.TodoList{
			Title:             v.Todo.Title.Text,
			OthersCanAppend:   v.Todo.OthersCanAppend,
			OthersCanComplete: v.Todo.OthersCanComplete,
		}
		done := make(map[int]bool, len(v.Completions))
		for _, completion := range v.Completions {
			done[completion.ID] = true
		}
		for _, item := range v.Todo.List {
			todo.Items = append(todo.Items, model.TodoItem{
				ID: item.ID, Text: item.Title.Text, Done: done[item.ID],
			})
		}
		return model.Media{Kind: model.MediaTodo, Todo: todo}
	case *tg.MessageMediaDice:
		return model.Media{
			Kind:         model.MediaDice,
			DiceValue:    v.Value,
			DiceEmoticon: v.Emoticon,
		}
	case *tg.MessageMediaPaidMedia:
		paid := model.Media{
			Kind:      model.MediaPaidMedia,
			PaidStars: v.StarsAmount,
			PaidCount: len(v.ExtendedMedia),
		}
		for _, raw := range v.ExtendedMedia {
			item, ok := raw.(*tg.MessageExtendedMedia)
			if !ok {
				continue
			}
			paid.PaidUnlocked = true
			if inner := c.parseMedia(item.Media, es); inner.Kind != model.MediaNone {
				paid.PaidItems = append(paid.PaidItems, inner)
			}
		}
		return paid
	case *tg.MessageMediaStory:
		peerKey := keyFromPeer(v.Peer)
		if peerKey != "" {
			c.peerRef(peerKey, es)
		}
		return model.Media{
			Kind:         model.MediaStory,
			StoryPeer:    peerKey,
			StoryID:      v.ID,
			StoryMention: v.ViaMention,
		}
	case *tg.MessageMediaGiveaway:
		until := time.Time{}
		if v.UntilDate > 0 {
			until = time.Unix(int64(v.UntilDate), 0)
		}
		return model.Media{
			Kind:             model.MediaGiveaway,
			Description:      v.PrizeDescription,
			GiveawayQuantity: v.Quantity,
			GiveawayMonths:   v.Months,
			GiveawayStars:    v.Stars,
			GiveawayUntil:    until,
			GiveawayOnlyNew:  v.OnlyNewSubscribers,
		}
	case *tg.MessageMediaGiveawayResults:
		return model.Media{
			Kind:              model.MediaGiveawayResults,
			GiveawayWinners:   v.WinnersCount,
			GiveawayUnclaimed: v.UnclaimedCount,
			GiveawayRefunded:  v.Refunded,
			GiveawayMonths:    v.Months,
			GiveawayStars:     v.Stars,
		}
	case *tg.MessageMediaInvoice:
		return model.Media{
			Kind:              model.MediaInvoice,
			Title:             v.Title,
			Description:       v.Description,
			Currency:          v.Currency,
			TotalAmount:       v.TotalAmount,
			ReceiptMsgID:      v.ReceiptMsgID,
			InvoiceTest:       v.Test,
			ShippingRequested: v.ShippingAddressRequested,
		}
	case *tg.MessageMediaGame:
		game := v.Game
		media := model.Media{
			Kind:           model.MediaGame,
			Title:          game.Title,
			Description:    game.Description,
			GameID:         game.ID,
			GameAccessHash: game.AccessHash,
			GameShortName:  game.ShortName,
		}
		if game.Photo != nil {
			if photo, ok := game.Photo.AsNotEmpty(); ok {
				w, h, thumb := photoSize(photo.Sizes)
				media.Width, media.Height = w, h
				media.Location = model.MediaLocation{
					Kind:          model.LocationPhoto,
					PhotoID:       photo.ID,
					AccessHash:    photo.AccessHash,
					FileReference: append([]byte(nil), photo.FileReference...),
					ThumbSize:     thumb,
					DCID:          photo.DCID,
				}
				media.Thumb = media.Location
				media.Thumb.ThumbSize = thumb
			}
		}
		return media
	default:
		return model.Media{Kind: model.MediaUnsupported}
	}
}

func mediaKind(doc *tg.Document, media *tg.MessageMediaDocument) model.MediaKind {
	mime := strings.ToLower(doc.MimeType)
	if mime == "application/x-tgsticker" {
		return model.MediaSticker
	}
	if mime == "image/gif" || mime == "image/apng" {
		return model.MediaGif
	}
	if media != nil {
		if media.Voice {
			return model.MediaVoice
		}
		if media.Video || media.Round {
			return model.MediaVideo
		}
	}
	for _, attr := range doc.Attributes {
		switch a := attr.(type) {
		case *tg.DocumentAttributeSticker:
			return model.MediaSticker
		case *tg.DocumentAttributeVideo:
			return model.MediaVideo
		case *tg.DocumentAttributeAudio:
			if a.Voice {
				return model.MediaVoice
			}
			return model.MediaAudio
		}
	}
	if strings.HasPrefix(doc.MimeType, "image/") {
		return model.MediaFile
	}
	if strings.HasPrefix(doc.MimeType, "audio/") {
		return model.MediaAudio
	}
	if strings.HasPrefix(doc.MimeType, "video/") {
		return model.MediaVideo
	}
	return model.MediaFile
}

func fileName(doc *tg.Document) string {
	for _, attr := range doc.Attributes {
		if a, ok := attr.(*tg.DocumentAttributeFilename); ok {
			return a.FileName
		}
	}
	return ""
}

func photoSize(sizes []tg.PhotoSizeClass) (w, h int, thumb string) {
	best := -1
	for _, size := range sizes {
		var sw, sh int
		var st string
		switch v := size.(type) {
		case *tg.PhotoSize:
			sw, sh, st = v.W, v.H, v.Type
		case *tg.PhotoSizeProgressive:
			sw, sh, st = v.W, v.H, v.Type
		case *tg.PhotoCachedSize:
			sw, sh, st = v.W, v.H, v.Type
		case *tg.PhotoStrippedSize:
			continue
		default:
			continue
		}
		area := sw * sh
		if area > best && sw <= 1280 && sh <= 1280 {
			best, w, h, thumb = area, sw, sh, st
		}
	}
	if best < 0 {
		for _, size := range sizes {
			if v, ok := size.(*tg.PhotoSize); ok {
				return v.W, v.H, v.Type
			}
		}
	}
	return w, h, thumb
}

func photoThumbSize(sizes []tg.PhotoSizeClass) string {
	var (
		small, any      string
		smallArea, area int
	)
	for _, size := range sizes {
		var sw, sh int
		var st string
		switch v := size.(type) {
		case *tg.PhotoSize:
			sw, sh, st = v.W, v.H, v.Type
		case *tg.PhotoSizeProgressive:
			sw, sh, st = v.W, v.H, v.Type
		case *tg.PhotoCachedSize:
			sw, sh, st = v.W, v.H, v.Type
		default:
			continue
		}
		if sw <= 0 || sh <= 0 || st == "" {
			continue
		}
		current := sw * sh
		if any == "" || current < area {
			any, area = st, current
		}
		if sw <= 320 && sh <= 320 && (small == "" || current < smallArea) {
			small, smallArea = st, current
		}
	}
	if small != "" {
		return small
	}
	return any
}

func documentThumb(thumbs []tg.PhotoSizeClass) (w, h int, size string) {
	best := -1
	for _, thumb := range thumbs {
		var sw, sh int
		var st string
		switch v := thumb.(type) {
		case *tg.PhotoSize:
			sw, sh, st = v.W, v.H, v.Type
		case *tg.PhotoSizeProgressive:
			sw, sh, st = v.W, v.H, v.Type
		case *tg.PhotoCachedSize:
			sw, sh, st = v.W, v.H, v.Type
		case *tg.PhotoStrippedSize:
			continue
		default:
			continue
		}
		area := sw * sh
		if area > best && sw <= 800 && sh <= 800 {
			best, w, h, size = area, sw, sh, st
		}
	}
	return w, h, size
}

func (c *Client) parseExtendedMedia(items []tg.MessageExtendedMediaClass, es entitySet) []model.Media {
	out := make([]model.Media, 0, len(items))
	for _, raw := range items {
		item, ok := raw.(*tg.MessageExtendedMedia)
		if !ok || item.Media == nil {
			continue
		}
		if media := c.parseMedia(item.Media, es); media.Kind != model.MediaNone {
			out = append(out, media)
		}
	}
	return out
}

func geoLat(point tg.GeoPointClass) float64 {
	if p, ok := point.(*tg.GeoPoint); ok {
		return p.Lat
	}
	return 0
}

func geoLong(point tg.GeoPointClass) float64 {
	if p, ok := point.(*tg.GeoPoint); ok {
		return p.Long
	}
	return 0
}

func pollFromTG(poll tg.Poll, results tg.PollResults) model.Poll {
	out := model.Poll{
		ID:                    poll.ID,
		Question:              poll.Question.Text,
		Closed:                poll.Closed,
		Multiple:              poll.MultipleChoice,
		Quiz:                  poll.Quiz,
		Public:                poll.PublicVoters,
		Creator:               poll.Creator,
		OpenAnswers:           poll.OpenAnswers,
		RevotingDisabled:      poll.RevotingDisabled,
		ShuffleAnswers:        poll.ShuffleAnswers,
		HideResultsUntilClose: poll.HideResultsUntilClose,
		SubscribersOnly:       poll.SubscribersOnly,
		Solution:              results.Solution,
	}
	if total, ok := results.GetTotalVoters(); ok {
		out.Total = total
	}
	voters := make(map[string]tg.PollAnswerVoters, len(results.Results))
	for _, result := range results.Results {
		voters[string(result.Option)] = result
	}
	for _, raw := range poll.Answers {
		answer, ok := raw.(*tg.PollAnswer)
		if !ok {
			continue
		}
		entry := model.PollAnswer{Text: answer.Text.Text, Option: append([]byte(nil), answer.Option...)}
		if result, ok := voters[string(answer.Option)]; ok {
			entry.Voters = result.Voters
			entry.Chosen = result.Chosen
			entry.Correct = result.Correct
		}
		out.Answers = append(out.Answers, entry)
	}
	return out
}

func pollResultsFromTG(results tg.PollResults) model.Poll {
	out := model.Poll{Solution: results.Solution}
	if total, ok := results.GetTotalVoters(); ok {
		out.Total = total
	}
	for _, result := range results.Results {
		out.Answers = append(out.Answers, model.PollAnswer{
			Option:  append([]byte(nil), result.Option...),
			Voters:  result.Voters,
			Chosen:  result.Chosen,
			Correct: result.Correct,
		})
	}
	return out
}
