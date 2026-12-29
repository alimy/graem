package appui

import (
	"testing"

	"github.com/alimy/graem/internal/i18n"
	"github.com/alimy/graem/internal/model"
)

func TestServiceActionJoinedAndLeft(t *testing.T) {
	defer i18n.SetLang(i18n.EN)
	i18n.SetLang(i18n.ZH)
	reg := model.NewRegistry()
	group := &model.Peer{Key: model.ChatKey(10), Kind: model.PeerChat, ID: 10, Title: "Team", IsGroup: true}
	alice := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Alice"}
	bob := &model.Peer{Key: model.UserKey(8), Kind: model.PeerUser, ID: 8, Title: "Bob"}
	reg.UpsertPeer(group)
	reg.UpsertPeer(alice)
	reg.UpsertPeer(bob)
	a := &App{reg: reg}
	message := func(kind model.ServiceActionKind, users ...model.PeerKey) *model.Message {
		m := model.NewMessage()
		m.Service = true
		m.Peer = group.Key
		m.From = alice.Key
		m.ServiceAction = model.ServiceAction{Kind: kind, Users: users}
		return m
	}
	joined := message(model.ServiceActionChatAddUser, alice.Key)
	if got := a.serviceText(joined); got != "Alice 加入了群组" {
		t.Fatalf("joined text = %q", got)
	}
	parts := a.serviceActionParts(joined)
	if len(parts) == 0 || parts[0].Peer != alice.Key {
		t.Fatalf("joined parts = %+v", parts)
	}
	community := message(model.ServiceActionChatJoinedViaCommunity)
	community.ServiceAction.Target = bob.Key
	parts = a.serviceActionParts(community)
	foundTarget := false
	for _, part := range parts {
		if part.Peer == bob.Key {
			foundTarget = true
		}
	}
	if !foundTarget {
		t.Fatalf("community parts = %+v", parts)
	}
	missing := message(model.ServiceActionChatJoinedViaCommunity)
	missing.ServiceAction.Target = model.ChannelKey(999)
	parts = a.serviceActionParts(missing)
	foundFallback := false
	for _, part := range parts {
		if part.Peer == missing.ServiceAction.Target && part.Text == "某个社区" {
			foundFallback = true
		}
	}
	if !foundFallback {
		t.Fatalf("missing community fallback parts = %+v", parts)
	}
	if got := a.serviceText(message(model.ServiceActionChatDeleteUser, alice.Key)); got != "Alice 离开了群组" {
		t.Fatalf("left text = %q", got)
	}
	if got := a.serviceText(message(model.ServiceActionChatAddUser, bob.Key)); got != "Alice 添加了 Bob" {
		t.Fatalf("added text = %q", got)
	}
	if got := a.serviceText(message(model.ServiceActionChatDeleteUser, bob.Key)); got != "Alice 移除了 Bob" {
		t.Fatalf("removed text = %q", got)
	}
	gift := message(model.ServiceActionGiftPremium)
	gift.ServiceAction.GiftDays = 90
	if got := a.serviceText(gift); got != "Alice 赠送了 90 天 Premium" {
		t.Fatalf("gift text = %q", got)
	}
	call := message(model.ServiceActionPhoneCall)
	call.ServiceAction.CallMissed = true
	call.ServiceAction.CallDuration = 65
	if got := a.serviceText(call); got != "Alice 未接来电 · 1:05" {
		t.Fatalf("call text = %q", got)
	}
}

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
