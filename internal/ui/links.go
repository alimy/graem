package appui

import (
	"net/url"
	"strconv"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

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
	if host != "t.me" && host != "telegram.me" && host != "telegram.dog" {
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
		username == "addemoji" || username == "share" || username == "proxy" || username == "socks" {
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

func normalizeLinkURL(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	lower := strings.ToLower(raw)
	if strings.HasPrefix(lower, "tg://") || strings.HasPrefix(lower, "mailto:") || strings.HasPrefix(lower, "tel:") {
		return raw
	}
	if strings.Contains(lower, "://") {
		return raw
	}
	if strings.HasPrefix(lower, "t.me/") || strings.HasPrefix(lower, "www.t.me/") ||
		strings.HasPrefix(lower, "telegram.me/") || strings.HasPrefix(lower, "www.telegram.me/") ||
		strings.HasPrefix(lower, "telegram.dog/") || strings.HasPrefix(lower, "www.telegram.dog/") {
		return "https://" + raw
	}
	host := raw
	if i := strings.IndexAny(host, "/?#"); i >= 0 {
		host = host[:i]
	}
	if host != "" && !strings.ContainsAny(host, " \t\r\n") && strings.Contains(host, ".") {
		return "https://" + raw
	}
	return raw
}

func parseFolderInviteLink(raw string) (string, bool) {
	raw = normalizeLinkURL(raw)
	if raw == "" {
		return "", false
	}
	if strings.HasPrefix(strings.ToLower(raw), "tg://") {
		u, err := url.Parse(raw)
		if err != nil || strings.ToLower(u.Host) != "addlist" {
			return "", false
		}
		slug := strings.TrimSpace(u.Query().Get("slug"))
		return slug, slug != ""
	}
	u, err := url.Parse(raw)
	if err != nil {
		return "", false
	}
	host := strings.TrimPrefix(strings.ToLower(u.Host), "www.")
	if host != "t.me" && host != "telegram.me" && host != "telegram.dog" {
		return "", false
	}
	parts := strings.Split(strings.Trim(u.Path, "/"), "/")
	if len(parts) < 2 || parts[0] != "addlist" {
		return "", false
	}
	slug := strings.TrimSpace(parts[1])
	return slug, slug != ""
}

func parseStickerPackLink(raw string) (string, bool) {
	raw = normalizeLinkURL(raw)
	if raw == "" {
		return "", false
	}
	lower := strings.ToLower(raw)
	if strings.HasPrefix(lower, "tg://") {
		u, err := url.Parse(raw)
		if err != nil {
			return "", false
		}
		host := strings.ToLower(u.Host)
		if host != "addstickers" && host != "addemoji" {
			return "", false
		}
		name := strings.TrimSpace(u.Query().Get("set"))
		return name, name != ""
	}
	u, err := url.Parse(raw)
	if err != nil {
		return "", false
	}
	host := strings.TrimPrefix(strings.ToLower(u.Host), "www.")
	if host != "t.me" && host != "telegram.me" && host != "telegram.dog" {
		return "", false
	}
	parts := strings.Split(strings.Trim(u.Path, "/"), "/")
	if len(parts) < 2 || (parts[0] != "addstickers" && parts[0] != "addemoji") {
		return "", false
	}
	name := strings.TrimSpace(parts[1])
	return name, name != ""
}

func parseProxyLink(raw string) (string, bool) {
	raw = normalizeLinkURL(raw)
	if raw == "" {
		return "", false
	}
	lower := strings.ToLower(raw)
	if strings.HasPrefix(lower, "tg://") {
		u, err := url.Parse(raw)
		if err != nil {
			return "", false
		}
		switch strings.ToLower(u.Host) {
		case "socks", "proxy", "webproxy":
			return raw, true
		}
		return "", false
	}
	u, err := url.Parse(raw)
	if err != nil {
		return "", false
	}
	host := strings.TrimPrefix(strings.ToLower(u.Host), "www.")
	if host != "t.me" && host != "telegram.me" && host != "telegram.dog" {
		return "", false
	}
	parts := strings.Split(strings.Trim(u.Path, "/"), "/")
	if len(parts) == 0 {
		return "", false
	}
	switch parts[0] {
	case "socks", "proxy", "webproxy":
		return raw, true
	}
	return "", false
}

func (a *App) openExternalLink(raw string) {
	if raw == "" {
		return
	}
	if a.hooks.OpenURL != nil {
		a.hooks.OpenURL(raw)
		return
	}
	_ = mygo.Shell.OpenExternal(raw)
}

func (a *App) openLink(raw string) {
	raw = normalizeLinkURL(raw)
	if raw == "" {
		return
	}
	if hash, ok := parseInviteLink(raw); ok {
		a.openInvitePreview(hash)
		return
	}
	if _, ok := parseFolderInviteLink(raw); ok {
		a.openTelegramLink(raw)
		return
	}
	if _, ok := parseStickerPackLink(raw); ok {
		a.openTelegramLink(raw)
		return
	}
	if _, ok := parseProxyLink(raw); ok {
		a.openTelegramLink(raw)
		return
	}
	if strings.HasPrefix(strings.ToLower(raw), "tg://") {
		a.openTelegramLink(raw)
		return
	}
	if _, _, _, ok := parseTelegramLink(raw); ok {
		a.openTelegramLink(raw)
		return
	}
	lower := strings.ToLower(raw)
	if strings.HasPrefix(lower, "mailto:") || strings.HasPrefix(lower, "tel:") {
		a.openExternalLink(raw)
		return
	}
	if !ui.SafeToOpen(raw) {
		a.toast(i18n.T("chat.linkUnsupported"))
		return
	}
	a.openExternalLink(raw)
}

func (a *App) openTelegramLink(raw string) {
	if !a.ready.Get() {
		return
	}
	raw = normalizeLinkURL(raw)
	if hash, ok := parseInviteLink(raw); ok {
		a.openInvitePreview(hash)
		return
	}
	if slug, ok := parseFolderInviteLink(raw); ok {
		a.openFolderInvite(slug)
		return
	}
	if name, ok := parseStickerPackLink(raw); ok {
		if a.service == nil || !a.service.IsReady() {
			a.toast(i18n.T("auth.connecting"))
			return
		}
		a.openStickerAdd()
		a.stickerAddName.Set(name)
		return
	}
	if link, ok := parseProxyLink(raw); ok {
		a.openProxyImport()
		a.proxyImportText.Set(link)
		return
	}
	if a.openTelegramScheme(raw) {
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
	if a.service == nil || !a.service.IsReady() {
		a.toast(i18n.T("auth.connecting"))
		return
	}
	a.service.ResolveUsername(username, messageID)
}

func (a *App) openTelegramScheme(raw string) bool {
	if !strings.HasPrefix(strings.ToLower(raw), "tg://") {
		return false
	}
	u, err := url.Parse(raw)
	if err != nil {
		return false
	}
	switch strings.ToLower(u.Host) {
	case "user":
		id, err := strconv.ParseInt(strings.TrimSpace(u.Query().Get("id")), 10, 64)
		if err != nil || id <= 0 {
			return false
		}
		peer := a.reg.Peer(model.UserKey(id))
		if peer == nil {
			a.toast(i18n.T("chat.peerUnavailable"))
			return true
		}
		a.openServicePeer(peer.Key)
		return true
	case "openmessage":
		msgID, _ := strconv.Atoi(strings.TrimSpace(u.Query().Get("message_id")))
		var key model.PeerKey
		if id, err := strconv.ParseInt(strings.TrimSpace(u.Query().Get("user_id")), 10, 64); err == nil && id > 0 {
			key = model.UserKey(id)
		} else if id, err := strconv.ParseInt(strings.TrimSpace(u.Query().Get("chat_id")), 10, 64); err == nil && id > 0 {
			if a.reg.Peer(model.ChatKey(id)) != nil {
				key = model.ChatKey(id)
			} else {
				key = model.ChannelKey(id)
			}
		}
		if key == "" {
			return false
		}
		peer := a.reg.Peer(key)
		if peer == nil {
			a.toast(i18n.T("chat.peerUnavailable"))
			return true
		}
		a.openLinkedPeer(peer, msgID)
		return true
	case "join", "resolve", "addstickers", "addemoji", "socks", "proxy", "webproxy":
		return false
	}
	return false
}

func (a *App) openMention(chunk string, userID int64) {
	if !a.ready.Get() {
		return
	}
	if userID != 0 {
		if peer := a.reg.Peer(model.UserKey(userID)); peer != nil {
			a.openServicePeer(peer.Key)
			return
		}
	}
	username := strings.TrimSpace(strings.TrimPrefix(chunk, "@"))
	if username == "" {
		a.toast(i18n.T("chat.peerUnavailable"))
		return
	}
	if a.service == nil || !a.service.IsReady() {
		a.toast(i18n.T("auth.connecting"))
		return
	}
	a.service.ResolveUsername(username, 0)
}

func (a *App) openHashtagSearch(tag string) {
	tag = strings.TrimSpace(tag)
	if tag == "" || !a.ready.Get() {
		return
	}
	if a.selectedPeer() != nil {
		a.openChatSearch()
		a.searchQuery.Set(tag)
		a.submitSearch()
		return
	}
	a.openGlobalSearchFor(tag)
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
	if host != "t.me" && host != "telegram.me" && host != "telegram.dog" {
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
