package appui

import (
	"testing"

	"github.com/alimy/graem/internal/i18n"
	"github.com/alimy/graem/internal/model"
)

func TestLocalizedMessagePreviews(t *testing.T) {
	defer i18n.SetLang(i18n.EN)
	i18n.SetLang(i18n.ZH)
	a := &App{}
	photo := model.NewMessage()
	photo.Media = model.Media{Kind: model.MediaPhoto}
	if got := a.messagePreview(photo); got != "图片" {
		t.Fatalf("photo preview = %q", got)
	}
	pinned := model.NewMessage()
	pinned.Service = true
	pinned.ServiceKind = "*tg.MessageActionPinMessage"
	pinned.ServiceText = "pinned a message"
	if got := a.messagePreview(pinned); got != "置顶了一条消息" {
		t.Fatalf("pinned preview = %q", got)
	}
	created := model.NewMessage()
	created.Service = true
	created.ServiceKind = "*tg.MessageActionChatCreate"
	created.ServiceText = "created the group Team"
	if got := a.messagePreview(created); got != "创建了群组 Team" {
		t.Fatalf("created preview = %q", got)
	}
	ttl := model.NewMessage()
	ttl.Service = true
	ttl.ServiceKind = "*tg.MessageActionSetMessagesTTL"
	ttl.ServiceText = "set messages to auto-delete after 60 seconds"
	if got := a.messagePreview(ttl); got != "消息将在 60 秒后自动删除" {
		t.Fatalf("ttl preview = %q", got)
	}
}
