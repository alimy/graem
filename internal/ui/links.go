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
}

func (a *App) openServicePeer(key model.PeerKey) {
	if key == "" {
		return
	}
	peer := a.reg.Peer(key)
	if peer == nil {
		a.toast(i18n.T("chat.linkUnsupported"))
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
