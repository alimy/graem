package appui

import (
	"fmt"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/i18n"
	"github.com/alimy/graem/internal/model"
)

func (a *App) openAdminLog(peer *model.Peer) {
	if peer == nil || peer.Kind != model.PeerChannel || a.service == nil {
		return
	}
	a.adminLogPeer = peer.Key
	a.adminLogQuery.Set("")
	a.adminLogFilter.Set("all")
	a.adminLogItems.Set(nil)
	a.adminLogErr.Set("")
	a.adminLogOpen.Set(true)
	a.loadAdminLog()
}

func (a *App) closeAdminLog() {
	a.adminLogOpen.Set(false)
	a.adminLogGen++
	a.adminLogLoading.Set(false)
}

func (a *App) loadAdminLog() {
	peer := a.reg.Peer(a.adminLogPeer)
	if peer == nil || a.service == nil {
		return
	}
	a.adminLogGen++
	gen := a.adminLogGen
	query := a.adminLogQuery.Peek()
	a.adminLogLoading.Set(true)
	a.adminLogErr.Set("")
	go func() {
		events, peers, err := a.service.LoadAdminLog(peer, query)
		a.postUI(func() {
			if gen != a.adminLogGen || a.adminLogPeer != peer.Key {
				return
			}
			a.adminLogLoading.Set(false)
			if err != nil {
				a.adminLogErr.Set(err.Error())
				return
			}
			a.applyPeers(peers, true)
			a.adminLogItems.Set(events)
		})
	}()
}

func (a *App) adminLogDialog() {
	ui.Dialog(a.adminLogOpen, func(panel ui.Element) {
		panel.Label(i18n.T("adminLog.title"))
		panel.Style(
			s.Width(s.Percent(92)), s.MaxWidth(560), s.Height(s.Percent(82)), s.MaxHeight(680),
			s.Padding(16), s.Gap(8),
		)
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Text(i18n.T("adminLog.title")).Style(
				s.FontSize(19), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text), s.Grow(1),
			)
			a.iconButton(iconClose, 32, a.closeAdminLog)
		})
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(6)).Children(func() {
			ui.TextInput(a.adminLogQuery).
				Placeholder(i18n.T("adminLog.search")).
				MaxLength(128).
				OnSubmit(a.loadAdminLog).
				Style(profileField).
				Label(i18n.T("adminLog.search"))
			ui.Dynamic(func() {
				ui.MenuButton(i18n.T("adminLog.filter."+a.adminLogFilter.Get()), func(m *ui.Menu) {
					styleMenu(m)
					for _, key := range adminLogFilters {
						key := key
						m.Item(i18n.T("adminLog.filter." + key)).Radio(a.adminLogFilter.Get() == key).
							OnClick(func() { a.adminLogFilter.Set(key) })
					}
				})
			})
			ui.Button(i18n.T("adminLog.refresh")).Style(s.Height(32)).OnClick(a.loadAdminLog)
		})
		ui.Dynamic(func() {
			a.adminLogLoading.Get()
			a.adminLogErr.Get()
			a.adminLogItems.Get()
			if a.adminLogLoading.Get() {
				ui.Row().Style(s.Width(s.Fill), s.Height(160), s.Align(s.Center), s.Justify(s.Center), s.Gap(8)).Children(func() {
					ui.Spinner()
					ui.Text(i18n.T("adminLog.loading")).Style(searchHintText)
				})
				return
			}
			if errText := a.adminLogErr.Get(); errText != "" {
				ui.Column().Style(s.Width(s.Fill), s.Height(160), s.Align(s.Center), s.Justify(s.Center), s.Gap(8)).Children(func() {
					ui.Text(i18n.T("adminLog.failed")).Style(s.FontSize(12), s.TextColor(s.Palette.Danger))
					ui.Text(errText).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.MaxLines(2))
					ui.Button(i18n.T("adminLog.refresh")).Style(s.Height(28)).OnClick(a.loadAdminLog)
				})
				return
			}
			events := a.filteredAdminLogEvents()
			if len(events) == 0 {
				ui.Column().Style(s.Width(s.Fill), s.Height(140), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
					ui.Text(i18n.T("adminLog.empty")).Style(searchHintText)
				})
				return
			}
			ui.ScrollView().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
					for _, event := range events {
						a.adminLogRow(event)
					}
				})
			})
		})
	})
}

func (a *App) adminLogRow(event model.AdminLogEvent) {
	ui.Column().Style(s.Width(s.Fill), s.Gap(2), s.Padding(8), s.Radius(8), s.Background(s.Palette.Surface)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(6)).Children(func() {
			ui.Text(a.adminLogPeerName(event.Actor)).Style(
				s.FontSize(12), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text), s.SingleLine(true), s.Grow(1),
			)
			ui.Text(i18n.DateLabel(event.Date, time.Now())+" "+i18n.ClockLabel(event.Date)).Style(
				s.FontSize(11), s.TextColor(s.Palette.TextMuted),
			)
		})
		ui.Text(a.adminLogEventText(event)).Style(
			s.FontSize(12), s.TextColor(s.Palette.Text), s.MaxLines(3),
		)
	})
}

func (a *App) adminLogPeerName(key model.PeerKey) string {
	if key == "" {
		return i18n.T("chat.service.aUser")
	}
	if peer := a.reg.Peer(key); peer != nil {
		peer.Sig.Get()
		return peer.DisplayName()
	}
	return fmt.Sprintf("#%d", key.ID())
}

func (a *App) adminLogEventValue(event model.AdminLogEvent) string {
	switch event.Kind {
	case "change_title", "change_username":
		return event.New
	case "invite", "toggle_ban", "toggle_admin":
		name := a.adminLogPeerName(event.Target)
		if name == "" {
			return i18n.T("chat.service.aUser")
		}
		return name
	case "toggle_invites":
		if event.Value {
			return i18n.T("adminLog.invitesOn")
		}
		return i18n.T("adminLog.invitesOff")
	case "toggle_signatures":
		if event.Value {
			return i18n.T("adminLog.signaturesOn")
		}
		return i18n.T("adminLog.signaturesOff")
	case "slow_mode", "change_ttl":
		return event.New
	default:
		return ""
	}
}

func adminLogI18nKey(kind string) string {
	switch kind {
	case "change_title":
		return "adminLog.changeTitle"
	case "change_about":
		return "adminLog.changeAbout"
	case "change_username":
		return "adminLog.changeUsername"
	case "change_photo":
		return "adminLog.changePhoto"
	case "toggle_invites":
		return "adminLog.invitesOn"
	case "toggle_signatures":
		return "adminLog.signaturesOn"
	case "pin_message":
		return "adminLog.pinMessage"
	case "edit_message":
		return "adminLog.editMessage"
	case "delete_message":
		return "adminLog.deleteMessage"
	case "join":
		return "adminLog.join"
	case "leave":
		return "adminLog.leave"
	case "invite":
		return "adminLog.invite"
	case "toggle_ban":
		return "adminLog.toggleBan"
	case "toggle_admin":
		return "adminLog.toggleAdmin"
	case "slow_mode":
		return "adminLog.slowMode"
	case "change_ttl":
		return "adminLog.ttl"
	case "default_rights":
		return "adminLog.defaultRights"
	default:
		return "adminLog.other"
	}
}

func (a *App) adminLogEventText(event model.AdminLogEvent) string {
	key := adminLogI18nKey(event.Kind)
	switch event.Kind {
	case "change_title", "change_username", "invite", "toggle_ban", "toggle_admin", "slow_mode", "change_ttl":
		return i18n.Tf(key, a.adminLogEventValue(event))
	case "toggle_invites", "toggle_signatures":
		if event.Value {
			if event.Kind == "toggle_invites" {
				return i18n.T("adminLog.invitesOn")
			}
			return i18n.T("adminLog.signaturesOn")
		}
		if event.Kind == "toggle_invites" {
			return i18n.T("adminLog.invitesOff")
		}
		return i18n.T("adminLog.signaturesOff")
	default:
		return i18n.T(key)
	}
}

var adminLogFilters = []string{"all", "info", "messages", "members", "settings"}

func adminLogMatchesFilter(kind, filter string) bool {
	if filter == "" || filter == "all" {
		return true
	}
	switch filter {
	case "info":
		return kind == "change_title" || kind == "change_about" || kind == "change_username" || kind == "change_photo"
	case "messages":
		return kind == "pin_message" || kind == "edit_message" || kind == "delete_message"
	case "members":
		return kind == "join" || kind == "leave" || kind == "invite" || kind == "toggle_ban" || kind == "toggle_admin"
	case "settings":
		return kind == "toggle_invites" || kind == "toggle_signatures" || kind == "slow_mode" || kind == "change_ttl" || kind == "default_rights" || kind == "other"
	default:
		return true
	}
}

func (a *App) filteredAdminLogEvents() []model.AdminLogEvent {
	events := a.adminLogItems.Get()
	filter := a.adminLogFilter.Get()
	if filter == "all" {
		return events
	}
	out := make([]model.AdminLogEvent, 0, len(events))
	for _, event := range events {
		if adminLogMatchesFilter(event.Kind, filter) {
			out = append(out, event)
		}
	}
	return out
}
