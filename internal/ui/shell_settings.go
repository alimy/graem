package appui

import (
	"time"

	"github.com/alimy/graem/internal/config"
	"github.com/alimy/graem/internal/i18n"
	"github.com/alimy/graem/internal/model"
)

func (a *App) openSettings() {
	if !a.ready.Get() {
		return
	}
	a.settingsOpen.Set(true)
	a.settingsQuery.Set("")
	if a.hooks.OpenWindow == nil {
		a.setInfoOpen(false)
		a.narrowChat.Set(true)
		return
	}
	if a.settingsWin == nil {
		a.settingsWin = a.hooks.OpenWindow(WindowSpec{
			Title:    config.AppDisplay + " · " + i18n.T("settings.title"),
			Width:    960,
			Height:   720,
			OnClosed: a.settingsWindowClosed,
		}, a.settingsWindowView)
	} else {
		a.settingsWin.Focus()
	}
}

func (a *App) closeSettings() {
	a.settingsOpen.Set(false)
	win := a.settingsWin
	a.settingsWin = nil
	a.settingsCtx = nil
	if win != nil {
		win.Close()
	}
}

func (a *App) settingsWindowClosed() {
	a.settingsWin = nil
	a.settingsCtx = nil
	a.settingsOpen.Set(false)
	a.profileOpen.Set(false)
	a.proxyOpen.Set(false)
	a.passcodeOpen.Set(false)
	a.cloudThemesOpen.Set(false)
}

func (a *App) inlineSettings() bool {
	return a.settingsOpen.Get() && a.hooks.OpenWindow == nil
}

func (a *App) toggleInfoPanel() {
	if a.selected.Peek() == "" {
		return
	}
	a.setInfoOpen(!a.infoOpen.Peek())
}

func (a *App) switchChat(delta int) {
	dialogs := a.folderDialogs()
	if len(dialogs) == 0 {
		return
	}
	cur := -1
	key := a.selected.Peek()
	for i, d := range dialogs {
		if string(d.Peer.Key) == key {
			cur = i
			break
		}
	}
	next := 0
	if cur >= 0 {
		next = (cur + delta + len(dialogs)) % len(dialogs)
	}
	a.openChat(dialogs[next].Peer.Key)
}

func (a *App) selectedPeer() *model.Peer {
	key := a.selected.Peek()
	if key == "" {
		return nil
	}
	return a.reg.Peer(model.PeerKey(key))
}

func (a *App) selectedDialog() *model.Dialog {
	key := a.selected.Peek()
	if key == "" {
		return nil
	}
	return a.reg.Dialog(model.PeerKey(key))
}

func (a *App) currentHistory() *model.History {
	key := a.selected.Peek()
	if key == "" {
		return nil
	}
	return a.reg.Histories[model.PeerKey(key)]
}

func (a *App) scrollToEnd() {
	list := a.msgList
	if list == nil {
		return
	}
	if a.ctx == nil {
		return
	}
	a.ctx.After(30*time.Millisecond, func() {
		if list.Valid() {
			list.ScrollToEnd()
		}
	})
}

func (a *App) loadOlder() {
	peer := a.selectedPeer()
	h := a.currentHistory()
	if peer == nil || h == nil || h.Loading || h.LoadedAll || len(h.Messages) == 0 {
		return
	}
	offset := 0
	for _, m := range h.Messages {
		if m.ID > 0 {
			offset = m.ID
			break
		}
	}
	if offset == 0 {
		return
	}
	h.Loading = true
	h.Rebuild()
	a.service.LoadHistory(peer, a.topicIDFor(peer), offset, 50)
}
