package appui

import (
	"strconv"
	"strings"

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
