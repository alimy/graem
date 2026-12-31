package appui

import (
	"strings"
	"time"

	"github.com/alimy/graem/internal/i18n"
	"github.com/alimy/graem/internal/model"
	"github.com/alimy/graem/internal/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (a *App) searchDialog() {
	ui.Dialog(a.searchOpen, func(panel ui.Element) {
		panel.Label(i18n.T("search.title"))
		panel.Style(
			s.Width(s.Percent(92)), s.MaxWidth(720),
			s.Height(s.Percent(74)), s.MaxHeight(680),
			s.Padding(18), s.Gap(10),
		)
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Text(i18n.T("search.title")).Style(
				s.FontSize(19), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text), s.Grow(1),
			)
			a.iconButton(iconClose, 32, a.closeGlobalSearch)
		})
		ui.Show(func() bool { return a.searchPeer != "" }, func() {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(6)).Children(func() {
				a.searchScopeChip("chat", i18n.T("search.thisChat"))
				a.searchScopeChip("global", i18n.T("search.global"))
			})
		})
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(6)).Children(func() {
			a.searchFilterChip(model.SearchFilterAll, i18n.T("search.filter.all"))
			a.searchFilterChip(model.SearchFilterPhotos, i18n.T("search.filter.photos"))
			a.searchFilterChip(model.SearchFilterVideos, i18n.T("search.filter.videos"))
			a.searchFilterChip(model.SearchFilterFiles, i18n.T("search.filter.files"))
			a.searchFilterChip(model.SearchFilterLinks, i18n.T("search.filter.links"))
		})
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(6)).Children(func() {
			ui.Show(func() bool {
				return a.searchScope.Get() == "chat" && a.searchFromAvailable()
			}, func() {
				a.searchOptionChip(
					func() string { return i18n.Tf("search.fromChip", a.searchFromLabel()) },
					func() bool { return a.searchFrom.Get() != "" },
					a.openSearchFromPicker,
					nil,
				)
			})
			a.searchOptionChip(
				func() string { return i18n.Tf("search.dateChip", a.searchDateLabel()) },
				func() bool { return a.searchDate.Get() != "any" },
				nil,
				a.openSearchDateMenu,
			)
			ui.Show(func() bool { return a.searchScope.Get() == "global" }, func() {
				a.searchOptionChip(
					func() string { return i18n.Tf("search.folderChip", a.searchFolderLabel()) },
					func() bool { return a.searchFolder.Get() >= 0 },
					nil,
					a.openSearchFolderMenu,
				)
			})
		})
		ui.TextInput(a.searchQuery).
			Placeholder(func() string {
				if a.searchScope.Get() == "chat" {
					return i18n.T("search.chatPlaceholder")
				}
				return i18n.T("search.placeholder")
			}).
			OnChange(func() { a.searchChanged(a.searchQuery.Peek()) }).
			OnSubmit(a.submitSearch).
			Style(searchDialogField).
			Label(i18n.T("search.placeholder")).
			Ref(&a.searchDialogEl)
		a.searchSuggestionsView()
		ui.Box().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(func() {
			ui.Show(func() bool { return a.searchLoading.Get() }, func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(8)).Children(func() {
					ui.Spinner()
					ui.Text(i18n.T("search.loading")).Style(searchHintText)
				})
			}, func() {
				ui.Show(func() bool {
					return a.searchError.Get() != ""
				}, func() {
					ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(6)).Children(func() {
						ui.Text(func() string { return a.searchError.Get() }).Style(searchHintText)
						ui.Text(i18n.T("search.hint")).Style(searchHintText)
					})
				}, func() {
					a.searchResultsView()
				})
			})
		})
	})
}

func (a *App) searchScopeChip(scope, label string) {
	ui.Box().Style(
		searchScopeChipStyle,
		s.Background(func() s.Color {
			if a.searchScope.Get() == scope {
				return theme.Accent
			}
			return s.Palette.Surface
		}),
	).Children(func() {
		ui.Text(label).Style(
			s.FontSize(12), s.FontWeight(s.Semibold),
			s.TextColor(func() s.Color {
				if a.searchScope.Get() == scope {
					return s.Palette.AccentText
				}
				return s.Palette.TextMuted
			}),
		)
	}).OnClick(func() { a.searchScopeChanged(scope) })
}

func (a *App) searchFilterChip(filter model.SearchFilter, label string) {
	ui.Box().Style(
		searchScopeChipStyle,
		s.Background(func() s.Color {
			if a.searchFilter.Get() == filter {
				return s.Palette.SurfacePressed
			}
			return s.Transparent
		}),
	).Children(func() {
		ui.Text(label).Style(
			s.FontSize(12), s.FontWeight(s.Semibold),
			s.TextColor(func() s.Color {
				if a.searchFilter.Get() == filter {
					return s.Palette.Text
				}
				return s.Palette.TextMuted
			}),
		)
	}).OnClick(func() { a.searchFilterChanged(filter) })
}

func (a *App) searchOptionChip(label func() string, active func() bool, onClick func(), menu func(*ui.Menu)) {
	el := ui.Box().Style(
		searchScopeChipStyle,
		s.Direction(s.Horizontal), s.Gap(4),
		s.Background(s.Palette.Surface),
		s.Hover(s.Background(s.Palette.SurfaceHover)),
	)
	el.Children(func() {
		ui.Text(label).Style(
			s.FontSize(12), s.FontWeight(s.Semibold), s.SingleLine(true),
			s.TextColor(func() s.Color {
				if active() {
					return s.Palette.Accent
				}
				return s.Palette.TextMuted
			}),
		)
		ui.Icon(iconDown).Style(s.Width(10), s.Height(10), s.TextColor(s.Palette.TextMuted))
	})
	if menu != nil {
		el.Menu(menu)
	} else if onClick != nil {
		el.OnClick(onClick)
	}
}

func (a *App) searchFromLabel() string {
	key := model.PeerKey(a.searchFrom.Peek())
	if key == "" {
		return i18n.T("search.fromAnyone")
	}
	if peer := a.reg.Peer(key); peer != nil {
		return peer.DisplayName()
	}
	return string(key)
}

func (a *App) searchDateLabel() string {
	switch a.searchDate.Peek() {
	case "week":
		return i18n.T("search.dateWeek")
	case "month":
		return i18n.T("search.dateMonth")
	case "year":
		return i18n.T("search.dateYear")
	default:
		return i18n.T("search.dateAny")
	}
}

func (a *App) searchFolderLabel() string {
	switch id := a.searchFolder.Peek(); id {
	case -1:
		return i18n.T("search.folderAll")
	case 0:
		return i18n.T("chats.title")
	case 1:
		return i18n.T("chats.archive")
	default:
		for _, folder := range a.folders.Peek() {
			if folder.ID == id {
				return searchFolderName(folder)
			}
		}
		return i18n.T("search.folder")
	}
}

func searchFolderName(folder model.Folder) string {
	if folder.Emoticon != "" {
		return folder.Emoticon + " " + folder.Title
	}
	return folder.Title
}

func (a *App) openSearchDateMenu(menu *ui.Menu) {
	styleMenu(menu)
	options := []struct {
		key   string
		label string
	}{
		{key: "any", label: i18n.T("search.dateAny")},
		{key: "week", label: i18n.T("search.dateWeek")},
		{key: "month", label: i18n.T("search.dateMonth")},
		{key: "year", label: i18n.T("search.dateYear")},
	}
	for _, option := range options {
		option := option
		menu.Item(option.label).
			Radio(a.searchDate.Peek() == option.key).
			OnClick(func() { a.setSearchDate(option.key) })
	}
}

func (a *App) openSearchFolderMenu(menu *ui.Menu) {
	styleMenu(menu)
	current := a.searchFolder.Peek()
	menu.Item(i18n.T("search.folderAll")).Radio(current < 0).OnClick(func() { a.setSearchFolder(-1) })
	menu.Separator()
	menu.Item(i18n.T("chats.title")).Radio(current == 0).OnClick(func() { a.setSearchFolder(0) })
	menu.Item(i18n.T("chats.archive")).Radio(current == 1).OnClick(func() { a.setSearchFolder(1) })
	for _, folder := range a.folders.Peek() {
		folder := folder
		menu.Item(searchFolderName(folder)).
			Radio(current == folder.ID).
			OnClick(func() { a.setSearchFolder(folder.ID) })
	}
}

func (a *App) searchFromAvailable() bool {
	peer := a.reg.Peer(a.searchPeer)
	return peer != nil && (peer.Kind == model.PeerUser || peer.IsChannel)
}

func (a *App) openSearchFromPicker() {
	peer := a.reg.Peer(a.searchPeer)
	if peer == nil || a.searchScope.Peek() != "chat" || !a.searchFromAvailable() {
		return
	}
	if !a.service.IsReady() {
		a.toast(i18n.T("auth.connecting"))
		return
	}
	a.searchFromPeer = peer.Key
	a.searchFromSeq++
	seq := a.searchFromSeq
	a.searchFromQuery.Set("")
	a.searchFromList.Set(nil)
	a.searchFromLoading.Set(true)
	a.searchFromOpen.Set(true)
	if peer.IsChannel {
		a.service.LoadMembers(peer)
	} else {
		members := make([]*model.Peer, 0, 2)
		if self := a.reg.Self; self != nil {
			members = append(members, self)
		}
		if peer.Kind == model.PeerUser && !peer.IsSelf {
			members = append(members, peer)
		}
		a.searchFromList.Set(members)
		a.searchFromLoading.Set(false)
	}
	if a.ctx != nil {
		a.ctx.After(50*time.Millisecond, func() {
			if a.searchFromEl.Valid() {
				a.searchFromEl.Focus()
			}
		})
		a.ctx.After(8*time.Second, func() {
			if seq == a.searchFromSeq && a.searchFromOpen.Peek() {
				a.searchFromLoading.Set(false)
			}
		})
	}
}

func (a *App) closeSearchFromPicker() {
	a.searchFromOpen.Set(false)
}

func (a *App) filteredSearchFrom() []*model.Peer {
	members := a.searchFromList.Get()
	query := strings.ToLower(strings.TrimSpace(a.searchFromQuery.Get()))
	if query == "" {
		return members
	}
	out := make([]*model.Peer, 0, len(members))
	for _, member := range members {
		if member == nil {
			continue
		}
		if strings.Contains(strings.ToLower(member.DisplayName()), query) ||
			strings.Contains(strings.ToLower(member.Username), query) {
			out = append(out, member)
		}
	}
	return out
}

func (a *App) selectSearchFrom(member *model.Peer) {
	if member == nil {
		return
	}
	a.reg.UpsertPeer(member)
	a.searchFrom.Set(string(member.Key))
	a.searchFromOpen.Set(false)
	a.restartSearch()
}

func (a *App) clearSearchFrom() {
	a.searchFrom.Set("")
	a.searchFromOpen.Set(false)
	a.restartSearch()
}

func (a *App) searchFromDialog() {
	ui.Dialog(a.searchFromOpen, func(panel ui.Element) {
		panel.Label(i18n.T("search.fromTitle"))
		panel.Style(
			s.Width(s.Percent(92)), s.MaxWidth(460),
			s.Height(s.Percent(70)), s.MaxHeight(600),
			s.Padding(18), s.Gap(10),
		)
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Text(i18n.T("search.fromTitle")).Style(
				s.FontSize(19), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text), s.Grow(1),
			)
			a.iconButton(iconClose, 32, a.closeSearchFromPicker)
		})
		ui.TextInput(a.searchFromQuery).
			Placeholder(i18n.T("chat.searchMembers")).
			Style(searchDialogField).
			Label(i18n.T("chat.searchMembers")).
			Ref(&a.searchFromEl)
		ui.Row().Style(memberRowStyle).Children(func() {
			ui.Text(i18n.T("search.fromAnyone")).Style(memberName)
			ui.Show(func() bool { return a.searchFrom.Get() == "" }, func() {
				ui.Icon(iconCheck).Style(s.Width(16), s.Height(16), s.TextColor(s.Palette.Accent))
			})
		}).OnClick(a.clearSearchFrom)
		ui.Box().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(func() {
			ui.Show(func() bool { return a.searchFromLoading.Get() }, func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(8)).Children(func() {
					ui.Spinner()
					ui.Text(i18n.T("chats.loading")).Style(searchHintText)
				})
			}, func() {
				ui.List(func() []*model.Peer { return a.filteredSearchFrom() },
					func(member *model.Peer) string {
						if member == nil {
							return ""
						}
						return string(member.Key)
					},
					func(member *model.Peer, _ ui.ListRow) {
						a.searchFromRow(member)
					}).
					EstimatedRowHeight(54).
					RowStyle(s.Of(s.Width(s.Fill), s.Height(54))).
					Style(s.Width(s.Fill), s.Height(s.Fill)).
					Label(i18n.T("search.fromTitle")).
					Children(func() {
						ui.Text(i18n.T("chats.noResults")).Style(searchHintText)
					})
			})
		})
	})
}

func (a *App) searchFromRow(member *model.Peer) {
	if member == nil {
		return
	}
	row := ui.Row().Style(memberRowStyle)
	row.Children(func() {
		a.avatarView(member, 36)
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
			ui.Text(func() string {
				member.Sig.Get()
				return member.DisplayName()
			}).Style(memberName)
			ui.Text(func() string {
				member.Sig.Get()
				if member.Username != "" {
					return "@" + member.Username
				}
				return member.Phone
			}).Style(memberSub)
		})
		ui.Show(func() bool { return a.searchFrom.Get() == string(member.Key) }, func() {
			ui.Icon(iconCheck).Style(s.Width(16), s.Height(16), s.TextColor(s.Palette.Accent))
		})
	})
	row.OnClick(func() { a.selectSearchFrom(member) })
}
