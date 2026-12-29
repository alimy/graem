package appui

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/i18n"
	"github.com/alimy/graem/internal/model"
)

func (a *App) messagePreview(m *model.Message) string {
	if m == nil {
		return ""
	}
	if m.Service {
		return a.serviceText(m)
	}
	if m.Text != "" {
		return model.PreviewText(m)
	}
	switch m.Media.Kind {
	case model.MediaPhoto:
		return i18n.T("chat.photo")
	case model.MediaVideo:
		return i18n.T("chat.video")
	case model.MediaVoice:
		return i18n.T("chat.voice")
	case model.MediaSticker:
		return i18n.T("chat.sticker")
	case model.MediaGif:
		return i18n.T("chat.gif")
	case model.MediaAudio:
		if m.Media.Title != "" {
			return m.Media.Title
		}
		return i18n.T("chat.audio")
	case model.MediaFile:
		if m.Media.FileName != "" {
			return m.Media.FileName
		}
		return i18n.T("chat.file")
	case model.MediaWebPage:
		if m.Media.Title != "" {
			return m.Media.Title
		}
		return i18n.T("chat.webpage")
	case model.MediaPoll:
		if m.Media.Poll != nil && m.Media.Poll.Question != "" {
			return m.Media.Poll.Question
		}
		return i18n.T("chat.poll.anonymous")
	case model.MediaTodo:
		if m.Media.Todo != nil && m.Media.Todo.Title != "" {
			return m.Media.Todo.Title
		}
		return i18n.T("chat.todo")
	case model.MediaDice:
		if m.Media.DiceEmoticon != "" {
			return m.Media.DiceEmoticon
		}
		return i18n.T("chat.dice")
	case model.MediaGame:
		if m.Media.Title != "" {
			return m.Media.Title
		}
		return i18n.T("chat.game")
	case model.MediaInvoice:
		if m.Media.Title != "" {
			return m.Media.Title
		}
		return i18n.T("chat.invoice")
	case model.MediaGiveaway:
		return i18n.T("chat.giveaway")
	case model.MediaGiveawayResults:
		return i18n.T("chat.giveawayResults")
	case model.MediaStory:
		return i18n.T("chat.story")
	case model.MediaPaidMedia:
		return i18n.T("chat.paidMedia")
	case model.MediaGeo:
		return i18n.T("chat.location")
	case model.MediaVenue:
		if m.Media.VenueTitle != "" {
			return m.Media.VenueTitle
		}
		return i18n.T("chat.venue")
	case model.MediaContact:
		if m.Media.ContactName != "" {
			return m.Media.ContactName
		}
		return i18n.T("chat.contact")
	default:
		return model.PreviewText(m)
	}
}

func (a *App) serviceText(m *model.Message) string {
	if m == nil {
		return ""
	}
	if text := a.serviceActionText(m); text != "" {
		return text
	}
	switch m.ServiceKind {
	case "*tg.MessageActionPinMessage":
		return i18n.T("chat.service.pin")
	case "*tg.MessageActionHistoryClear":
		return i18n.T("chat.service.historyClear")
	case "*tg.MessageActionChatJoinedByLink":
		return i18n.T("chat.service.joined")
	case "*tg.MessageActionChatEditPhoto", "*tg.MessageActionChatDeletePhoto":
		return i18n.T("chat.service.photo")
	case "*tg.MessageActionPhoneCall":
		return i18n.T("chat.service.call")
	case "*tg.MessageActionGroupCall":
		return i18n.T("chat.service.groupCall")
	case "*tg.MessageActionGroupCallScheduled":
		return i18n.T("chat.service.scheduledCall")
	case "*tg.MessageActionSetMessagesTTL":
		if seconds := serviceSeconds(m.ServiceText); seconds > 0 {
			return i18n.Tf("chat.service.ttl", seconds)
		}
	}
	text := strings.TrimSpace(m.ServiceText)
	switch {
	case strings.HasPrefix(text, "created the group "):
		return i18n.Tf("chat.service.createdGroup", strings.TrimPrefix(text, "created the group "))
	case strings.HasPrefix(text, "created the channel "):
		return i18n.Tf("chat.service.createdChannel", strings.TrimPrefix(text, "created the channel "))
	case strings.HasPrefix(text, "changed the group name to "):
		return i18n.Tf("chat.service.renamedGroup", strings.TrimPrefix(text, "changed the group name to "))
	case text == "added members":
		return i18n.T("chat.service.addedMembers")
	case strings.HasPrefix(text, "added "):
		return i18n.Tf("chat.service.added", serviceName(strings.TrimPrefix(text, "added ")))
	case strings.HasPrefix(text, "removed "):
		return i18n.Tf("chat.service.removed", serviceName(strings.TrimPrefix(text, "removed ")))
	case strings.HasPrefix(text, "set messages to auto-delete after "):
		if seconds := serviceSeconds(text); seconds > 0 {
			return i18n.Tf("chat.service.ttl", seconds)
		}
	}
	if text != "" {
		return text
	}
	return i18n.T("chat.service.generic")
}

func serviceName(name string) string {
	if name == "a user" {
		return i18n.T("chat.service.aUser")
	}
	return name
}

func serviceSeconds(text string) int {
	text = strings.TrimPrefix(text, "set messages to auto-delete after ")
	fields := strings.Fields(text)
	if len(fields) == 0 {
		return 0
	}
	seconds, _ := strconv.Atoi(fields[0])
	return seconds
}

type servicePart struct {
	Text string
	Peer model.PeerKey
}

func (a *App) serviceActionText(m *model.Message) string {
	parts := a.serviceActionParts(m)
	if len(parts) == 0 {
		return ""
	}
	var b strings.Builder
	for _, part := range parts {
		b.WriteString(part.Text)
	}
	return b.String()
}

func (a *App) serviceRuns(m *model.Message) {
	parts := a.serviceActionParts(m)
	if len(parts) == 0 {
		ui.Text(a.serviceText(m))
		return
	}
	for _, part := range parts {
		if part.Peer == "" {
			ui.Text(part.Text)
			continue
		}
		key := part.Peer
		el := ui.Link(part.Text, "graem://peer/"+string(key)).Style(s.TextColor(s.Palette.Accent))
		el.OnClick(func() { a.openServicePeer(key) })
	}
}

func (a *App) serviceActionParts(m *model.Message) []servicePart {
	action := m.ServiceAction
	if action.Kind == model.ServiceActionUnknown {
		return nil
	}
	name := func(key model.PeerKey) servicePart {
		if peer := a.reg.Peer(key); peer != nil && (peer.Title != "" || peer.Username != "") {
			return servicePart{Text: peer.DisplayName(), Peer: key}
		}
		if key == "" {
			return servicePart{Text: i18n.T("chat.service.aUser")}
		}
		switch key.Kind() {
		case model.PeerUser:
			return servicePart{Text: i18n.T("chat.service.aUser"), Peer: key}
		case model.PeerChannel, model.PeerChat:
			return servicePart{Text: i18n.T("chat.service.aChat"), Peer: key}
		default:
			return servicePart{Text: fmt.Sprintf("#%d", key.ID()), Peer: key}
		}
	}
	communityName := func(key model.PeerKey) servicePart {
		part := name(key)
		if peer := a.reg.Peer(key); key != "" && (peer == nil || (peer.Title == "" && peer.Username == "")) {
			part.Text = i18n.T("chat.service.aCommunity")
		}
		return part
	}
	actor := name(m.From)
	joinGroup := i18n.T("service.joinedGroup")
	leftGroup := i18n.T("service.leftGroup")
	if peer := a.reg.Peer(m.Peer); peer != nil && peer.IsChannel && !peer.IsGroup {
		joinGroup = i18n.T("service.joinedChannel")
		leftGroup = i18n.T("service.leftChannel")
	}
	template := func(key string, values map[string]servicePart) []servicePart {
		return renderServiceTemplate(i18n.T(key), values)
	}
	switch action.Kind {
	case model.ServiceActionChatCreate:
		return template("service.createdGroup", map[string]servicePart{
			"actor": actor,
			"title": {Text: action.Title},
		})
	case model.ServiceActionChannelCreate:
		return template("service.createdChannel", map[string]servicePart{
			"actor": actor,
			"title": {Text: action.Title},
		})
	case model.ServiceActionChatEditTitle:
		return template("service.renamedGroup", map[string]servicePart{
			"actor": actor,
			"title": {Text: action.Title},
		})
	case model.ServiceActionChatAddUser:
		if len(action.Users) == 1 && action.Users[0] == m.From {
			return renderServiceTemplate(joinGroup, map[string]servicePart{"actor": actor})
		}
		if len(action.Users) == 1 {
			return template("service.added", map[string]servicePart{
				"actor":  actor,
				"target": name(action.Users[0]),
			})
		}
		return template("service.addedMembers", map[string]servicePart{"actor": actor})
	case model.ServiceActionChatDeleteUser:
		if len(action.Users) == 1 && action.Users[0] == m.From {
			return renderServiceTemplate(leftGroup, map[string]servicePart{"actor": actor})
		}
		if len(action.Users) == 1 {
			return template("service.removed", map[string]servicePart{
				"actor":  actor,
				"target": name(action.Users[0]),
			})
		}
		return template("service.removed", map[string]servicePart{
			"actor":  actor,
			"target": {Text: i18n.T("chat.service.aUser")},
		})
	case model.ServiceActionChatJoinedByLink:
		return template("service.joinedByLink", map[string]servicePart{"actor": actor})
	case model.ServiceActionChatJoinedByRequest:
		return template("service.joinedRequest", map[string]servicePart{"actor": actor})
	case model.ServiceActionChatJoinedViaCommunity:
		return template("service.viaCommunity", map[string]servicePart{
			"actor":  actor,
			"target": communityName(action.Target),
		})
	case model.ServiceActionChatMigrateTo:
		return template("service.migratedTo", map[string]servicePart{
			"target": name(action.Target),
		})
	case model.ServiceActionChannelMigrateFrom:
		return template("service.migratedFrom", map[string]servicePart{
			"target": name(action.Target),
		})
	case model.ServiceActionChatEditPhoto, model.ServiceActionChatDeletePhoto:
		return template("service.photo", map[string]servicePart{"actor": actor})
	case model.ServiceActionPinMessage:
		return template("service.pin", map[string]servicePart{"actor": actor})
	case model.ServiceActionHistoryClear:
		return template("service.historyClear", map[string]servicePart{"actor": actor})
	case model.ServiceActionSetTTL:
		return template("service.ttl", map[string]servicePart{
			"actor":  actor,
			"period": {Text: fmt.Sprint(action.Period)},
		})
	case model.ServiceActionPhoneCall:
		label := "service.callOutgoing"
		if action.CallMissed {
			label = "service.callMissed"
		} else if action.CallBusy {
			label = "service.callBusy"
		} else if !m.Out {
			label = "service.callIncoming"
		}
		if action.CallVideo {
			label = "service.callVideo"
		}
		parts := template(label, map[string]servicePart{"actor": actor})
		if action.CallDuration > 0 {
			parts = append(parts, servicePart{Text: " · " + model.DurationLabel(action.CallDuration)})
		}
		return parts
	case model.ServiceActionGroupCall:
		label := "service.groupCall"
		if action.CallDuration > 0 {
			label = "service.groupCallEnded"
		}
		parts := template(label, map[string]servicePart{"actor": actor})
		if action.CallDuration > 0 {
			parts = append(parts, servicePart{Text: " · " + model.DurationLabel(action.CallDuration)})
		}
		return parts
	case model.ServiceActionGroupCallScheduled:
		return template("service.scheduledCall", map[string]servicePart{
			"actor": actor,
			"date":  {Text: i18n.DateLabel(action.ScheduleDate, time.Now())},
		})
	case model.ServiceActionGiftPremium:
		return template("service.giftPremium", map[string]servicePart{
			"actor": actor,
			"days":  {Text: fmt.Sprint(action.GiftDays)},
		})
	case model.ServiceActionGiftStars:
		return template("service.giftStars", map[string]servicePart{
			"actor": actor,
			"stars": {Text: fmt.Sprint(action.GiftStars)},
		})
	case model.ServiceActionGiftTon:
		return template("service.giftTon", map[string]servicePart{
			"actor":  actor,
			"amount": {Text: fmt.Sprintf("%.4f", float64(action.GiftAmount)/1e9)},
		})
	}
	return nil
}

func renderServiceTemplate(template string, values map[string]servicePart) []servicePart {
	var out []servicePart
	for template != "" {
		start := strings.IndexByte(template, '{')
		if start < 0 {
			out = append(out, servicePart{Text: template})
			break
		}
		end := strings.IndexByte(template[start:], '}')
		if end < 0 {
			out = append(out, servicePart{Text: template})
			break
		}
		end += start
		if start > 0 {
			out = append(out, servicePart{Text: template[:start]})
		}
		if value, ok := values[template[start+1:end]]; ok {
			out = append(out, value)
		}
		template = template[end+1:]
	}
	return out
}
