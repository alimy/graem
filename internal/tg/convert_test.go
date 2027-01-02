package tg

import (
	"testing"
	"time"

	"github.com/gotd/td/tg"

	"github.com/alimy/graem/internal/model"
)

func testClient() *Client {
	return &Client{peers: map[model.PeerKey]*model.Peer{}}
}

func TestParseUserMessage(t *testing.T) {
	alice := &tg.User{ID: 8, AccessHash: 99, FirstName: "Alice"}
	es := newEntitySet(1)
	es.users[alice.ID] = alice
	c := testClient()
	msg := &tg.Message{
		ID:       5,
		PeerID:   &tg.PeerUser{UserID: 7},
		FromID:   &tg.PeerUser{UserID: 8},
		Date:     1700000000,
		Message:  "hello",
		Entities: []tg.MessageEntityClass{&tg.MessageEntityBold{Offset: 0, Length: 2}},
		ReplyTo:  &tg.MessageReplyHeader{ReplyToMsgID: 3},
		Media: &tg.MessageMediaPhoto{Photo: &tg.Photo{
			ID:            1,
			AccessHash:    2,
			FileReference: []byte{1},
			Sizes:         []tg.PhotoSizeClass{&tg.PhotoSize{Type: "m", W: 320, H: 240, Size: 1000}},
		}},
	}
	got := c.parseUserMessage(msg, es)
	if got == nil {
		t.Fatal("nil message")
	}
	if got.ID != 5 || got.Peer != model.UserKey(7) || got.From != model.UserKey(8) {
		t.Fatalf("ids = %d %s %s", got.ID, got.Peer, got.From)
	}
	if got.ReplyToID != 3 {
		t.Fatalf("reply = %d", got.ReplyToID)
	}
	if len(got.Entities) != 1 || got.Entities[0].Kind != model.EntityBold {
		t.Fatalf("entities = %+v", got.Entities)
	}
	if got.Media.Kind != model.MediaPhoto || got.Media.Location.PhotoID != 1 || got.Media.Width != 320 {
		t.Fatalf("media = %+v", got.Media)
	}
}

func TestParseMediaSpoiler(t *testing.T) {
	c := testClient()
	photo := c.parseMedia(&tg.MessageMediaPhoto{
		Spoiler: true,
		Photo: &tg.Photo{
			ID: 3, AccessHash: 4,
			Sizes: []tg.PhotoSizeClass{
				&tg.PhotoSize{Type: "s", W: 90, H: 90},
				&tg.PhotoSize{Type: "m", W: 320, H: 240},
			},
		},
	}, newEntitySet(0))
	if photo.Kind != model.MediaPhoto || !photo.Spoiler || photo.Thumb.ThumbSize != "s" {
		t.Fatalf("photo = %+v", photo)
	}
	doc := c.parseMedia(&tg.MessageMediaDocument{
		Spoiler: true,
		Document: &tg.Document{
			ID: 5, AccessHash: 6, MimeType: "video/mp4",
			Attributes: []tg.DocumentAttributeClass{
				&tg.DocumentAttributeVideo{W: 640, H: 480, Duration: 3},
			},
		},
	}, newEntitySet(0))
	if doc.Kind != model.MediaVideo || !doc.Spoiler {
		t.Fatalf("doc = %+v", doc)
	}
}

type peerCaptureHandler struct {
	recordingHandler
	peers []*model.Peer
}

func (h *peerCaptureHandler) OnPeers(peers []*model.Peer) {
	h.peers = append(h.peers, peers...)
}

func TestEmitServiceActionPeers(t *testing.T) {
	h := &peerCaptureHandler{}
	c := &Client{peers: map[model.PeerKey]*model.Peer{}, handler: h}
	community := &model.Peer{
		Key: model.ChannelKey(55), Kind: model.PeerChannel, ID: 55,
		AccessHash: 9, Title: "Design Hub",
	}
	c.rememberPeer(community)
	msg := model.NewMessage()
	msg.Service = true
	msg.ServiceAction = model.ServiceAction{
		Kind: model.ServiceActionChatJoinedViaCommunity, Target: community.Key,
	}
	c.emitServiceActionPeers([]*model.Message{msg})
	if len(h.peers) != 1 || h.peers[0].Key != community.Key {
		t.Fatalf("emitted peers = %+v", h.peers)
	}
	h.peers = nil
	placeholder := &model.Peer{Key: model.ChannelKey(66), Kind: model.PeerChannel, ID: 66}
	c.rememberPeer(placeholder)
	msg.ServiceAction.Target = placeholder.Key
	c.emitServiceActionPeers([]*model.Message{msg})
	if len(h.peers) != 0 {
		t.Fatalf("placeholder peer emitted: %+v", h.peers)
	}
}

func TestParseInlineButtonMarkup(t *testing.T) {
	c := testClient()
	msg := &tg.Message{
		ID:      5,
		PeerID:  &tg.PeerUser{UserID: 7},
		FromID:  &tg.PeerUser{UserID: 8},
		Date:    1700000000,
		Message: "choose",
		ReplyMarkup: &tg.ReplyInlineMarkup{
			Rows: []tg.KeyboardInlineButtonRow{
				{Buttons: []tg.KeyboardInlineButton{
					{Text: "Site", Type: &tg.InlineButtonTypeURL{URL: "https://example.com"}},
					{Text: "App", Type: &tg.InlineButtonTypeWebView{URL: "https://t.me/app"}},
				}},
				{Buttons: []tg.KeyboardInlineButton{
					{Text: "Act", Type: &tg.InlineButtonTypeCallback{Data: []byte{1, 2}}},
					{Text: "Copy", Type: &tg.InlineButtonTypeCopy{CopyText: "hello"}},
				}},
			},
		},
	}
	got := c.parseUserMessage(msg, newEntitySet(0))
	if got == nil || len(got.Buttons) != 2 || len(got.Buttons[0]) != 2 || len(got.Buttons[1]) != 2 {
		t.Fatalf("buttons = %+v", got)
	}
	if got.Buttons[0][0].URL != "https://example.com" || got.Buttons[0][1].URL != "https://t.me/app" || !got.Buttons[0][1].WebApp {
		t.Fatalf("url buttons = %+v", got.Buttons[0])
	}
	if string(got.Buttons[1][0].Callback) != string([]byte{1, 2}) || got.Buttons[1][1].CopyText != "hello" {
		t.Fatalf("action buttons = %+v", got.Buttons[1])
	}
	reply := c.parseUserMessage(&tg.Message{
		ID:      6,
		PeerID:  &tg.PeerUser{UserID: 7},
		FromID:  &tg.PeerUser{UserID: 8},
		Date:    1700000000,
		Message: "menu",
		ReplyMarkup: &tg.ReplyKeyboardMarkup{Rows: []tg.KeyboardButtonRow{
			{Buttons: []tg.KeyboardButton{
				{Text: "Send Me", Type: &tg.ButtonTypeDefault{}},
				{Text: "Mini App", Type: &tg.ButtonTypeSimpleWebView{URL: "https://t.me/app"}},
			}},
		}},
	}, newEntitySet(0))
	if reply == nil || len(reply.Buttons) != 1 || len(reply.Buttons[0]) != 2 {
		t.Fatalf("reply buttons = %+v", reply)
	}
	if reply.Buttons[0][0].SendText != "Send Me" || reply.Buttons[0][1].URL != "https://t.me/app" ||
		!reply.Buttons[0][1].WebApp {
		t.Fatalf("reply keyboard = %+v", reply.Buttons[0])
	}
}

func TestParseStoryItem(t *testing.T) {
	c := testClient()
	peer := &model.Peer{Key: model.UserKey(8), Kind: model.PeerUser, ID: 8, Title: "Alice"}
	item := &tg.StoryItem{
		ID:      9,
		Date:    1700000000,
		Caption: "story caption",
		FromID:  &tg.PeerUser{UserID: 8},
		Media: &tg.MessageMediaPhoto{
			Spoiler: true,
			Photo: &tg.Photo{
				ID: 3, AccessHash: 4,
				Sizes: []tg.PhotoSizeClass{&tg.PhotoSize{Type: "m", W: 320, H: 480}},
			},
		},
	}
	msg := c.parseStoryItem(item, peer, newEntitySet(0))
	if msg == nil || msg.ID != 9 || msg.StoryID != 9 || msg.Peer != peer.Key || msg.From != peer.Key ||
		msg.Text != "story caption" || msg.Date.Unix() != 1700000000 ||
		msg.Media.Kind != model.MediaPhoto || msg.Media.Width != 320 || !msg.Media.Spoiler {
		t.Fatalf("story message = %+v", msg)
	}
	video := &tg.StoryItem{
		ID:   10,
		Date: 1700000001,
		Media: &tg.MessageMediaDocument{
			Document: &tg.Document{
				ID: 5, AccessHash: 6, MimeType: "video/mp4",
				Attributes: []tg.DocumentAttributeClass{
					&tg.DocumentAttributeVideo{W: 640, H: 480, Duration: 5},
				},
			},
		},
	}
	msg = c.parseStoryItem(video, peer, newEntitySet(0))
	if msg == nil || msg.Media.Kind != model.MediaVideo || msg.Media.Duration != 5 {
		t.Fatalf("story video = %+v", msg)
	}
	if msg := c.parseStoryItem(&tg.StoryItem{ID: 11, Media: &tg.MessageMediaPoll{}}, peer, newEntitySet(0)); msg != nil {
		t.Fatalf("unsupported story accepted: %+v", msg)
	}
}

func TestParseForumTopicMessage(t *testing.T) {
	c := testClient()
	header := &tg.MessageReplyHeader{ForumTopic: true}
	header.SetReplyToTopID(42)
	msg := &tg.Message{
		ID:      8,
		PeerID:  &tg.PeerChannel{ChannelID: 20},
		Date:    1700000000,
		Message: "topic message",
		ReplyTo: header,
	}
	got := c.parseUserMessage(msg, newEntitySet(0))
	if got == nil || got.TopicID != 42 {
		t.Fatalf("topic = %+v", got)
	}
}

func TestMediaKindGIF(t *testing.T) {
	if got := mediaKind(&tg.Document{MimeType: "image/gif"}, nil); got != model.MediaGif {
		t.Fatalf("gif kind = %v", got)
	}
	if got := mediaKind(&tg.Document{MimeType: "image/apng"}, nil); got != model.MediaGif {
		t.Fatalf("apng kind = %v", got)
	}
	if got := mediaKind(&tg.Document{MimeType: "image/png"}, nil); got != model.MediaFile {
		t.Fatalf("png kind = %v", got)
	}
}

func TestParsePollMedia(t *testing.T) {
	c := testClient()
	media := &tg.MessageMediaPoll{
		Poll: tg.Poll{
			ID:             7,
			Question:       tg.TextWithEntities{Text: "Lunch?"},
			MultipleChoice: true,
			Creator:        true,
			OpenAnswers:    true,
			Answers: []tg.PollAnswerClass{
				&tg.PollAnswer{Text: tg.TextWithEntities{Text: "Yes"}, Option: []byte("a")},
				&tg.PollAnswer{Text: tg.TextWithEntities{Text: "No"}, Option: []byte("b")},
			},
		},
		Results: tg.PollResults{
			Results:     []tg.PollAnswerVoters{{Option: []byte("a"), Voters: 7, Chosen: true}},
			TotalVoters: 10,
		},
	}
	media.Results.SetTotalVoters(10)
	if total, ok := media.Results.GetTotalVoters(); !ok || total != 10 {
		t.Fatalf("media total = %d %v", total, ok)
	}
	direct := pollFromTG(media.Poll, media.Results)
	if direct.Total != 10 {
		t.Fatalf("direct poll total = %d", direct.Total)
	}
	got := c.parseMedia(media, newEntitySet(0))
	if got.Kind != model.MediaPoll || got.Poll == nil || got.Poll.Question != "Lunch?" ||
		!got.Poll.Multiple || !got.Poll.Creator || !got.Poll.OpenAnswers || got.Poll.Total != 10 || len(got.Poll.Answers) != 2 ||
		!got.Poll.Answers[0].Chosen || got.Poll.Answers[0].Voters != 7 {
		t.Fatalf("poll = %+v", got.Poll)
	}
}

func TestParseScheduledRepeat(t *testing.T) {
	c := testClient()
	msg := &tg.Message{
		ID:      9,
		PeerID:  &tg.PeerUser{UserID: 7},
		Date:    1700000000,
		Message: "repeat",
	}
	msg.SetScheduleRepeatPeriod(86400)
	got := c.parseUserMessage(msg, newEntitySet(0))
	if got == nil || got.RepeatPeriod != 86400 {
		t.Fatalf("repeat = %+v", got)
	}
}

func TestParseDocumentAndService(t *testing.T) {
	es := newEntitySet(0)
	c := testClient()
	doc := &tg.Document{
		ID:         10,
		AccessHash: 11,
		MimeType:   "application/pdf",
		Size:       2048,
		Attributes: []tg.DocumentAttributeClass{
			&tg.DocumentAttributeFilename{FileName: "report.pdf"},
		},
	}
	msg := &tg.Message{
		ID:      6,
		PeerID:  &tg.PeerChannel{ChannelID: 20},
		Date:    1700000000,
		Message: "",
		Media:   &tg.MessageMediaDocument{Document: doc},
	}
	got := c.parseUserMessage(msg, es)
	if got == nil || got.Media.Kind != model.MediaFile || got.Media.FileName != "report.pdf" || got.Media.Size != 2048 {
		t.Fatalf("document = %+v", got)
	}

	service := &tg.MessageService{
		ID:     7,
		PeerID: &tg.PeerChannel{ChannelID: 20},
		Date:   1700000000,
		Action: &tg.MessageActionChatEditTitle{Title: "Renamed"},
	}
	gotService := c.parseServiceMessage(service, es)
	if gotService == nil || !gotService.Service || gotService.ServiceText == "" {
		t.Fatalf("service = %+v", gotService)
	}
	if gotService.ServiceAction.Kind != model.ServiceActionChatEditTitle || gotService.ServiceAction.Title != "Renamed" {
		t.Fatalf("service action = %+v", gotService.ServiceAction)
	}

	joined := c.parseServiceMessage(&tg.MessageService{
		ID:     8,
		PeerID: &tg.PeerChat{ChatID: 20},
		FromID: &tg.PeerUser{UserID: 7},
		Date:   1700000000,
		Action: &tg.MessageActionChatAddUser{Users: []int64{7}},
	}, es)
	if joined == nil || joined.ServiceAction.Kind != model.ServiceActionChatAddUser ||
		len(joined.ServiceAction.Users) != 1 || joined.ServiceAction.Users[0] != model.UserKey(7) {
		t.Fatalf("joined action = %+v", joined)
	}

	left := c.parseServiceMessage(&tg.MessageService{
		ID:     9,
		PeerID: &tg.PeerChat{ChatID: 20},
		FromID: &tg.PeerUser{UserID: 7},
		Date:   1700000000,
		Action: &tg.MessageActionChatDeleteUser{UserID: 7},
	}, es)
	if left == nil || left.ServiceAction.Kind != model.ServiceActionChatDeleteUser ||
		len(left.ServiceAction.Users) != 1 || left.ServiceAction.Users[0] != model.UserKey(7) {
		t.Fatalf("left action = %+v", left)
	}
}

func TestParseWebPagePreview(t *testing.T) {
	es := newEntitySet(0)
	c := testClient()
	media := c.parseMedia(&tg.MessageMediaWebPage{Webpage: &tg.WebPage{
		URL:         "https://example.com/article",
		DisplayURL:  "example.com/article",
		Type:        "article",
		SiteName:    "Example",
		Title:       "A useful article",
		Description: "A short summary.",
	}}, es)
	if media.Kind != model.MediaWebPage || media.URL != "https://example.com/article" ||
		media.SiteName != "Example" || media.Title != "A useful article" ||
		media.Description != "A short summary." || media.WebPageType != "article" {
		t.Fatalf("web page = %+v", media)
	}
}

func TestParseDiceAndGame(t *testing.T) {
	es := newEntitySet(0)
	c := testClient()
	dice := c.parseMedia(&tg.MessageMediaDice{Value: 4, Emoticon: "🎲"}, es)
	if dice.Kind != model.MediaDice || dice.DiceValue != 4 || dice.DiceEmoticon != "🎲" {
		t.Fatalf("dice = %+v", dice)
	}
	game := c.parseMedia(&tg.MessageMediaGame{Game: tg.Game{
		ID: 7, AccessHash: 8, ShortName: "2048", Title: "2048", Description: "Join the tiles",
	}}, es)
	if game.Kind != model.MediaGame || game.GameID != 7 || game.GameAccessHash != 8 ||
		game.GameShortName != "2048" || game.Title != "2048" {
		t.Fatalf("game = %+v", game)
	}
}

func TestParseGiftActions(t *testing.T) {
	es := newEntitySet(0)
	c := testClient()
	premium := c.parseServiceMessage(&tg.MessageService{
		ID:     1,
		PeerID: &tg.PeerUser{UserID: 2},
		FromID: &tg.PeerUser{UserID: 2},
		Date:   1700000000,
		Action: &tg.MessageActionGiftPremium{Days: 90, Amount: 300, Currency: "USD"},
	}, es)
	if premium == nil || premium.ServiceAction.Kind != model.ServiceActionGiftPremium ||
		premium.ServiceAction.GiftDays != 90 || premium.ServiceAction.GiftCurrency != "USD" {
		t.Fatalf("premium gift = %+v", premium)
	}
	stars := c.parseServiceMessage(&tg.MessageService{
		ID:     2,
		PeerID: &tg.PeerUser{UserID: 2},
		FromID: &tg.PeerUser{UserID: 2},
		Date:   1700000000,
		Action: &tg.MessageActionGiftStars{Stars: 100},
	}, es)
	if stars == nil || stars.ServiceAction.Kind != model.ServiceActionGiftStars ||
		stars.ServiceAction.GiftStars != 100 {
		t.Fatalf("stars gift = %+v", stars)
	}
}

func TestParseCallAction(t *testing.T) {
	es := newEntitySet(0)
	c := testClient()
	message := c.parseServiceMessage(&tg.MessageService{
		ID:     1,
		PeerID: &tg.PeerUser{UserID: 2},
		FromID: &tg.PeerUser{UserID: 2},
		Date:   1700000000,
		Action: &tg.MessageActionPhoneCall{
			Video:    true,
			Duration: 65,
			Reason:   &tg.PhoneCallDiscardReasonMissed{},
		},
	}, es)
	if message == nil || message.ServiceAction.Kind != model.ServiceActionPhoneCall ||
		!message.ServiceAction.CallVideo || message.ServiceAction.CallDuration != 65 ||
		!message.ServiceAction.CallMissed {
		t.Fatalf("call action = %+v", message)
	}
}

func TestParsePaidMedia(t *testing.T) {
	es := newEntitySet(0)
	c := testClient()
	media := c.parseMedia(&tg.MessageMediaPaidMedia{
		StarsAmount: 25,
		ExtendedMedia: []tg.MessageExtendedMediaClass{
			&tg.MessageExtendedMediaPreview{W: 100, H: 100},
			&tg.MessageExtendedMediaPreview{W: 100, H: 100},
		},
	}, es)
	if media.Kind != model.MediaPaidMedia || media.PaidStars != 25 || media.PaidCount != 2 || media.PaidUnlocked {
		t.Fatalf("paid media = %+v", media)
	}
	unlocked := c.parseMedia(&tg.MessageMediaPaidMedia{
		StarsAmount: 25,
		ExtendedMedia: []tg.MessageExtendedMediaClass{
			&tg.MessageExtendedMedia{Media: &tg.MessageMediaPhoto{Photo: &tg.Photo{
				ID: 1, AccessHash: 2,
				Sizes: []tg.PhotoSizeClass{&tg.PhotoSize{Type: "m", W: 320, H: 240}},
			}}},
		},
	}, es)
	if !unlocked.PaidUnlocked || len(unlocked.PaidItems) != 1 ||
		unlocked.PaidItems[0].Kind != model.MediaPhoto || unlocked.PaidItems[0].Width != 320 {
		t.Fatalf("unlocked paid media = %+v", unlocked)
	}
	items := c.parseExtendedMedia([]tg.MessageExtendedMediaClass{
		&tg.MessageExtendedMedia{Media: &tg.MessageMediaPhoto{Photo: &tg.Photo{
			ID: 3, AccessHash: 4,
			Sizes: []tg.PhotoSizeClass{&tg.PhotoSize{Type: "m", W: 640, H: 480}},
		}}},
	}, es)
	if len(items) != 1 || items[0].Kind != model.MediaPhoto || items[0].Width != 640 {
		t.Fatalf("extended media = %+v", items)
	}
}

func TestParseStoryMention(t *testing.T) {
	es := newEntitySet(0)
	c := testClient()
	media := c.parseMedia(&tg.MessageMediaStory{
		Peer:       &tg.PeerUser{UserID: 9},
		ID:         42,
		ViaMention: true,
	}, es)
	if media.Kind != model.MediaStory || media.StoryPeer != model.UserKey(9) ||
		media.StoryID != 42 || !media.StoryMention {
		t.Fatalf("story = %+v", media)
	}
}

func TestParseGiveaway(t *testing.T) {
	es := newEntitySet(0)
	c := testClient()
	media := c.parseMedia(&tg.MessageMediaGiveaway{
		Quantity:           5,
		Months:             12,
		Stars:              100,
		UntilDate:          1700000000,
		PrizeDescription:   "Extra stickers",
		OnlyNewSubscribers: true,
	}, es)
	if media.Kind != model.MediaGiveaway || media.GiveawayQuantity != 5 ||
		media.GiveawayMonths != 12 || media.GiveawayStars != 100 ||
		media.GiveawayUntil.IsZero() || media.Description != "Extra stickers" || !media.GiveawayOnlyNew {
		t.Fatalf("giveaway = %+v", media)
	}
	results := c.parseMedia(&tg.MessageMediaGiveawayResults{
		WinnersCount: 5, UnclaimedCount: 2, Refunded: true, Months: 12,
	}, es)
	if results.Kind != model.MediaGiveawayResults || results.GiveawayWinners != 5 ||
		results.GiveawayUnclaimed != 2 || !results.GiveawayRefunded {
		t.Fatalf("giveaway results = %+v", results)
	}
}

func TestParseInvoice(t *testing.T) {
	es := newEntitySet(0)
	c := testClient()
	media := c.parseMedia(&tg.MessageMediaInvoice{
		Title:       "Premium subscription",
		Description: "One month of Premium.",
		Currency:    "USD",
		TotalAmount: 599,
		Test:        true,
	}, es)
	if media.Kind != model.MediaInvoice || media.Title != "Premium subscription" ||
		media.Currency != "USD" || media.TotalAmount != 599 || !media.InvoiceTest {
		t.Fatalf("invoice = %+v", media)
	}
}

func TestKeyFromPeer(t *testing.T) {
	if keyFromPeer(&tg.PeerUser{UserID: 3}) != model.UserKey(3) {
		t.Fatal("user key")
	}
	if keyFromPeer(&tg.PeerChat{ChatID: 4}) != model.ChatKey(4) {
		t.Fatal("chat key")
	}
	if keyFromPeer(&tg.PeerChannel{ChannelID: 5}) != model.ChannelKey(5) {
		t.Fatal("channel key")
	}
}

func TestNotifySettingsFrom(t *testing.T) {
	empty := notifySettingsFrom(tg.PeerNotifySettings{})
	if !empty.ShowPreviews || !empty.Sound || !empty.MuteUntil.IsZero() {
		t.Fatalf("defaults = %+v", empty)
	}

	var raw tg.PeerNotifySettings
	raw.SetShowPreviews(false)
	raw.SetMuteUntil(int(time.Now().Add(time.Hour).Unix()))
	raw.SetOtherSound(&tg.NotificationSoundNone{})
	got := notifySettingsFrom(raw)
	if got.ShowPreviews || got.Sound {
		t.Fatalf("flags ignored: %+v", got)
	}
	if got.MuteUntil.Before(time.Now().Add(50 * time.Minute)) {
		t.Fatalf("mute until = %v", got.MuteUntil)
	}

	var expired tg.PeerNotifySettings
	expired.SetMuteUntil(int(time.Now().Add(-time.Hour).Unix()))
	if until := notifySettingsFrom(expired).MuteUntil; !until.IsZero() {
		t.Fatalf("expired mute = %v", until)
	}
}

func TestParseTodoMedia(t *testing.T) {
	c := testClient()
	media := c.parseMedia(&tg.MessageMediaToDo{
		Todo: tg.TodoList{
			Title: tg.TextWithEntities{Text: "Groceries"},
			List: []tg.TodoItem{
				{ID: 1, Title: tg.TextWithEntities{Text: "Milk"}},
				{ID: 2, Title: tg.TextWithEntities{Text: "Bread"}},
			},
			OthersCanAppend:   true,
			OthersCanComplete: true,
		},
		Completions: []tg.TodoCompletion{{ID: 2}},
	}, newEntitySet(0))
	if media.Kind != model.MediaTodo || media.Todo == nil {
		t.Fatalf("media = %+v", media)
	}
	if media.Todo.Title != "Groceries" || len(media.Todo.Items) != 2 {
		t.Fatalf("todo = %+v", media.Todo)
	}
	if media.Todo.Items[0].Text != "Milk" || media.Todo.Items[0].Done {
		t.Fatalf("first item = %+v", media.Todo.Items[0])
	}
	if !media.Todo.Items[1].Done || !media.Todo.OthersCanAppend || !media.Todo.OthersCanComplete {
		t.Fatalf("todo fields = %+v", media.Todo)
	}
}

func TestParseTGSStickerWithoutAttributes(t *testing.T) {
	c := testClient()
	doc := &tg.Document{
		ID: 7, AccessHash: 8, FileReference: []byte{1, 2},
		MimeType: "application/x-tgsticker",
		DCID:     2,
	}
	media := c.parseMedia(&tg.MessageMediaDocument{
		Document: doc,
	}, newEntitySet(0))
	if media.Kind != model.MediaSticker || media.Location.Kind != model.LocationDocument {
		t.Fatalf("media = %+v", media)
	}
	if media.Location.PhotoID != 7 || string(media.Location.FileReference) != string([]byte{1, 2}) {
		t.Fatalf("location = %+v", media.Location)
	}
}

func TestParseReactions(t *testing.T) {
	chosen := tg.ReactionCount{Reaction: &tg.ReactionEmoji{Emoticon: "❤️"}, Count: 2}
	chosen.SetChosenOrder(3)
	reactions := parseReactions(tg.MessageReactions{Results: []tg.ReactionCount{
		chosen,
		{Reaction: &tg.ReactionEmoji{Emoticon: "🔥"}, Count: 1},
		{Reaction: &tg.ReactionCustomEmoji{DocumentID: 42}, Count: 5},
	}})
	if len(reactions) != 3 || reactions[0].Emoji != "❤️" || !reactions[0].Chosen || reactions[0].Count != 2 ||
		reactions[1].Emoji != "🔥" || reactions[1].Chosen || reactions[2].DocumentID != 42 || reactions[2].Count != 5 {
		t.Fatalf("reactions = %+v", reactions)
	}
}

func TestParseCustomEmojiEntity(t *testing.T) {
	entities := parseEntities([]tg.MessageEntityClass{
		&tg.MessageEntityCustomEmoji{Offset: 0, Length: 2, DocumentID: 12345},
	})
	if len(entities) != 1 || entities[0].Kind != model.EntityCustomEmoji || entities[0].UserID != 12345 {
		t.Fatalf("custom emoji entity = %+v", entities)
	}
}

func TestParseLivePhotoMedia(t *testing.T) {
	c := testClient()
	raw := &tg.MessageMediaPhoto{
		Photo: &tg.Photo{
			ID: 10, AccessHash: 11,
			Sizes: []tg.PhotoSizeClass{&tg.PhotoSize{Type: "m", W: 640, H: 480}},
		},
	}
	raw.SetLivePhoto(true)
	raw.SetVideo(&tg.Document{
		ID: 20, AccessHash: 21, Size: 1234, DCID: 2,
		FileReference: []byte{7},
		Attributes: []tg.DocumentAttributeClass{
			&tg.DocumentAttributeVideo{Duration: 3.5, W: 640, H: 480},
		},
	})
	media := c.parseMedia(raw, newEntitySet(0))
	if media.Kind != model.MediaPhoto || !media.HasLiveVideo || media.LiveVideo.Kind != model.LocationDocument ||
		media.LiveVideo.PhotoID != 20 || media.LiveVideo.AccessHash != 21 || media.LiveSize != 1234 ||
		media.LiveDuration != 3 || len(media.LiveVideo.FileReference) != 1 {
		t.Fatalf("live photo = %+v", media)
	}
}

func TestParseForwardTarget(t *testing.T) {
	c := testClient()
	hdr := tg.MessageFwdHeader{}
	hdr.SetFromID(&tg.PeerChannel{ChannelID: 42})
	hdr.SetChannelPost(77)
	msg := &tg.Message{
		ID:      9,
		PeerID:  &tg.PeerUser{UserID: 7},
		FromID:  &tg.PeerUser{UserID: 8},
		Date:    1700000000,
		Message: "fwd",
		FwdFrom: hdr,
	}
	got := c.parseUserMessage(msg, newEntitySet(0))
	if got == nil || got.FwdFromPeer != model.ChannelKey(42) || got.FwdFromMsgID != 77 {
		t.Fatalf("forward target = %+v", got)
	}
}

func TestParseMessageCommentsCount(t *testing.T) {
	c := testClient()
	raw := &tg.Message{
		ID:      11,
		PeerID:  &tg.PeerChannel{ChannelID: 42},
		FromID:  &tg.PeerChannel{ChannelID: 42},
		Date:    1700000000,
		Message: "post",
	}
	raw.SetPost(true)
	raw.Replies = tg.MessageReplies{Comments: true, Replies: 7}
	raw.SetReplies(raw.Replies)
	got := c.parseUserMessage(raw, newEntitySet(0))
	if got == nil || !got.RepliesComments || got.Replies != 7 {
		t.Fatalf("comments = %+v", got)
	}
}
