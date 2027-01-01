package appui

import (
	"net/url"
	"strconv"
	"strings"

	"github.com/alimy/graem/internal/i18n"
	"github.com/alimy/graem/internal/model"
)

func parseTelegramLink(raw string) (username string, channelID int64, messageID int, ok bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", 0, 0, false
	}
	lower := strings.ToLower(raw)
	if !strings.Contains(lower, "://") &&
		(strings.HasPrefix(lower, "t.me/") || strings.HasPrefix(lower, "www.t.me/") || strings.HasPrefix(lower, "telegram.me/")) {
		raw = "https://" + raw
	}
	if strings.HasPrefix(strings.ToLower(raw), "tg://") {
		u, err := url.Parse(raw)
		if err != nil || strings.ToLower(u.Host) != "resolve" {
			return "", 0, 0, false
		}
		username = strings.TrimSpace(u.Query().Get("domain"))
		if post := strings.TrimSpace(u.Query().Get("post")); post != "" {
			id, err := strconv.Atoi(post)
			if err != nil || id <= 0 {
				return "", 0, 0, false
			}
			messageID = id
		}
		return username, 0, messageID, username != ""
	}
	u, err := url.Parse(raw)
	if err != nil {
		return "", 0, 0, false
	}
	host := strings.ToLower(u.Host)
	host = strings.TrimPrefix(host, "www.")
	if host != "t.me" && host != "telegram.me" {
		return "", 0, 0, false
	}
	path := strings.Trim(u.Path, "/")
	if path == "" {
		return "", 0, 0, false
	}
	parts := strings.Split(path, "/")
	if parts[0] == "s" && len(parts) > 1 {
		parts = parts[1:]
	}
	if len(parts) == 0 {
		return "", 0, 0, false
	}
	if parts[0] == "c" {
		if len(parts) < 2 {
			return "", 0, 0, false
		}
		id, err := strconv.ParseInt(parts[1], 10, 64)
		if err != nil || id <= 0 {
			return "", 0, 0, false
		}
		if len(parts) >= 3 {
			msg, err := strconv.Atoi(parts[2])
			if err != nil || msg <= 0 {
				return "", 0, 0, false
			}
			messageID = msg
		}
		return "", id, messageID, true
	}
	username = parts[0]
	if username == "" || username == "+" || username == "joinchat" || username == "addstickers" ||
		username == "share" || username == "proxy" || username == "socks" {
		return "", 0, 0, false
	}
	if len(parts) >= 2 {
		msg, err := strconv.Atoi(parts[1])
		if err != nil || msg <= 0 {
			return "", 0, 0, false
		}
		messageID = msg
	}
	return username, 0, messageID, true
}

func (a *App) openTelegramLink(raw string) {
	if !a.ready.Get() {
		return
	}
	if hash, ok := parseInviteLink(raw); ok {
		a.openInvitePreview(hash)
		return
	}
	username, channelID, messageID, ok := parseTelegramLink(raw)
	if !ok {
		a.toast(i18n.T("chat.linkUnsupported"))
		return
	}
	if channelID > 0 {
		peer := a.reg.Peer(model.ChannelKey(channelID))
		if peer == nil {
			a.toast(i18n.T("chat.linkUnsupported"))
			return
		}
		a.openLinkedPeer(peer, messageID)
		return
	}
	a.service.ResolveUsername(username, messageID)
}

func (a *App) OnLinkResolved(peer *model.Peer, messageID int) {
	if peer == nil {
		return
	}
	a.openLinkedPeer(peer, messageID)
	if param := a.pendingBotStart; a.pendingBotStart != "" && peer.IsBot {
		a.pendingBotStart = ""
		text := "/start"
		if param != "" {
			text += " " + param
		}
		a.service.SendText(peer, text, 0, a.topicIDFor(peer))
		a.clearComposerAfterSend(peer)
	}
}

func parseInviteLink(raw string) (string, bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", false
	}
	lower := strings.ToLower(raw)
	if strings.HasPrefix(lower, "tg://join") {
		u, err := url.Parse(raw)
		if err != nil || strings.ToLower(u.Host) != "join" {
			return "", false
		}
		hash := strings.TrimSpace(u.Query().Get("invite"))
		return hash, hash != ""
	}
	if !strings.Contains(lower, "://") {
		raw = "https://" + raw
		lower = "https://" + lower
	}
	u, err := url.Parse(raw)
	if err != nil {
		return "", false
	}
	host := strings.TrimPrefix(strings.ToLower(u.Host), "www.")
	if host != "t.me" && host != "telegram.me" {
		return "", false
	}
	parts := strings.Split(strings.Trim(u.Path, "/"), "/")
	if len(parts) == 0 {
		return "", false
	}
	if strings.HasPrefix(parts[0], "+") {
		hash := strings.TrimPrefix(parts[0], "+")
		return hash, hash != ""
	}
	if parts[0] == "joinchat" && len(parts) > 1 {
		hash := parts[1]
		return hash, hash != ""
	}
	return "", false
}

func (a *App) openServicePeer(key model.PeerKey) {
	if key == "" {
		return
	}
	peer := a.reg.Peer(key)
	if peer == nil {
		if key.Kind() == model.PeerChannel || key.Kind() == model.PeerChat {
			peer = a.reg.UpsertPeer(&model.Peer{Key: key, Kind: key.Kind(), ID: key.ID()})
			a.openChatPreview(peer)
			return
		}
		a.toast(i18n.T("chat.peerUnavailable"))
		return
	}
	if key == model.PeerKey(a.selected.Peek()) && (peer.IsGroup || peer.IsChannel) {
		a.setInfoOpen(true)
		return
	}
	if (peer.IsGroup || peer.IsChannel) && a.reg.Dialog(key) == nil {
		a.openChatPreview(peer)
		return
	}
	a.rememberChatForBack()
	a.chatBackPreserve = true
	a.openChat(key)
}

func (a *App) openLinkedPeer(peer *model.Peer, messageID int) {
	if peer == nil {
		return
	}
	a.settingsOpen.Set(false)
	a.searchOpen.Set(false)
	a.setInfoOpen(false)
	a.narrowChat.Set(true)
	if a.selected.Peek() != string(peer.Key) {
		a.rememberChatForBack()
		a.chatBackPreserve = true
	}
	if messageID <= 0 {
		a.selected.Set(string(peer.Key))
		return
	}
	if a.selected.Peek() == string(peer.Key) {
		a.startHistoryAt(peer, messageID)
		return
	}
	a.jumpID = messageID
	a.jumpPeer = peer.Key
	a.selected.Set(string(peer.Key))
}
