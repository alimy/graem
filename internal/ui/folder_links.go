package appui

import (
	"net/url"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/i18n"
	"github.com/alimy/graem/internal/model"
)

func folderLinkSlug(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	if u, err := url.Parse(raw); err == nil {
		parts := strings.Split(strings.Trim(u.Path, "/"), "/")
		if len(parts) > 0 && parts[len(parts)-1] != "" {
			return parts[len(parts)-1]
		}
	}
	i := strings.LastIndexByte(raw, '/')
	if i >= 0 && i+1 < len(raw) {
		return raw[i+1:]
	}
	return raw
}

func (a *App) openFolderLinks(folderID int) {
	if folderID <= 1 || a.service == nil || !a.service.IsReady() {
		return
	}
	a.folderLinksID = folderID
	a.folderLinksOpen.Set(true)
	a.loadFolderLinks()
}

func (a *App) closeFolderLinks() {
	a.folderLinksOpen.Set(false)
	a.folderLinksLoading.Set(false)
	a.folderLinksErr.Set("")
	a.folderLinksData.Set(nil)
	a.folderLinksID = 0
}

func (a *App) loadFolderLinks() {
	folderID := a.folderLinksID
	if folderID <= 1 || a.service == nil {
		return
	}
	a.folderLinksLoading.Set(true)
	a.folderLinksErr.Set("")
	go func() {
		links, err := a.service.LoadFolderInvites(folderID)
		a.postUI(func() {
			if !a.folderLinksOpen.Peek() || a.folderLinksID != folderID {
				return
			}
			a.folderLinksLoading.Set(false)
			if err != nil {
				a.folderLinksErr.Set(i18n.T("folder.linksFailed") + ": " + err.Error())
				return
			}
			a.folderLinksData.Set(links)
		})
	}()
}

func (a *App) deleteFolderLink(folderID int, link model.FolderLink) {
	slug := folderLinkSlug(link.URL)
	if folderID <= 1 || slug == "" || a.service == nil {
		return
	}
	go func() {
		err := a.service.DeleteFolderInvite(folderID, slug)
		a.postUI(func() {
			if !a.folderLinksOpen.Peek() || a.folderLinksID != folderID {
				return
			}
			if err != nil {
				a.toast(i18n.T("folder.linkDeleteFailed"))
				return
			}
			current := a.folderLinksData.Peek()
			out := make([]model.FolderLink, 0, len(current))
			for _, item := range current {
				if item.URL != link.URL {
					out = append(out, item)
				}
			}
			a.folderLinksData.Set(out)
			a.toast(i18n.T("folder.linkDeleted"))
		})
	}()
}

func (a *App) copyFolderLink(url string) {
	if url == "" || a.ctx == nil {
		return
	}
	a.ctx.WriteClipboard(url)
	a.toast(i18n.T("contacts.copied"))
}

func (a *App) folderLinksDialog() {
	ui.Dialog(a.folderLinksOpen, func(panel ui.Element) {
		panel.Label(i18n.T("folder.linksTitle"))
		panel.Style(s.Width(440), s.MaxWidth(s.Percent(92)), s.Padding(18), s.Gap(12))
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Text(i18n.T("folder.linksTitle")).Style(
				s.FontSize(19), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text), s.Grow(1),
			)
			a.iconButton(iconClose, 32, a.closeFolderLinks)
		})
		ui.Show(func() bool { return a.folderLinksLoading.Get() }, func() {
			ui.Row().Style(s.Width(s.Fill), s.Height(90), s.Align(s.Center), s.Justify(s.Center), s.Gap(8)).Children(func() {
				ui.Spinner()
				ui.Text(i18n.T("chats.loading")).Style(searchHintText)
			})
		}, func() {
			ui.Dynamic(func() {
				errText := a.folderLinksErr.Get()
				links := a.folderLinksData.Get()
				if errText != "" {
					ui.Text(errText).Style(s.FontSize(12), s.TextColor(s.Palette.Danger), s.MaxLines(3))
					ui.Button(i18n.T("common.retry")).Style(s.Height(28)).OnClick(a.loadFolderLinks)
					return
				}
				if len(links) == 0 {
					ui.Text(i18n.T("folder.linksEmpty")).Style(
						s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.Padding(8),
					)
					return
				}
				ui.ScrollView().Style(s.Width(s.Fill), s.MaxHeight(260)).Children(func() {
					ui.Column().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
						for _, link := range links {
							item := link
							ui.Row().Style(
								s.Width(s.Fill), s.Align(s.Center), s.Gap(8), s.Padding(8, 10),
								s.Radius(8), s.Background(s.Palette.Surface),
							).Children(func() {
								ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
									if item.Title != "" {
										ui.Text(item.Title).Style(s.FontSize(13), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text), s.SingleLine(true))
									}
									ui.Text(item.URL).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
								})
								a.iconButtonElement(iconCopy, 28, func() { a.copyFolderLink(item.URL) }).Label(i18n.T("contacts.copyLink"))
								a.iconButtonElement(iconDelete, 28, func() { a.deleteFolderLink(a.folderLinksID, item) }).Label(i18n.T("folder.linkDelete"))
							})
						}
					})
				})
			})
		})
		ui.Row().Style(s.Width(s.Fill), s.Justify(s.End)).Children(func() {
			ui.Button(i18n.T("common.close")).OnClick(a.closeFolderLinks)
		})
	})
}
