package appui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/i18n"
	"github.com/alimy/graem/internal/model"
)

func (a *App) loadBusinessLinks() {
	if a.service == nil || a.businessLoading.Peek() {
		return
	}
	a.businessLoading.Set(true)
	a.businessErr.Set("")
	go func() {
		links, err := a.service.LoadBusinessLinks()
		a.postUI(func() {
			a.businessLoading.Set(false)
			if err != nil {
				a.businessErr.Set(err.Error())
				return
			}
			a.businessLinks.Set(links)
		})
	}()
}

func (a *App) createBusinessLink() {
	if a.businessBusy.Peek() || a.service == nil {
		return
	}
	message := a.businessMessage.Peek()
	if message == "" {
		return
	}
	title := a.businessTitle.Peek()
	a.businessBusy.Set(true)
	a.businessErr.Set("")
	go func() {
		link, err := a.service.CreateBusinessLink(message, title)
		a.postUI(func() {
			a.businessBusy.Set(false)
			if err != nil {
				a.businessErr.Set(err.Error())
				return
			}
			current := a.businessLinks.Peek()
			a.businessLinks.Set(append(current, link))
			a.businessMessage.Set("")
			a.businessTitle.Set("")
			a.toast(i18n.T("business.created"))
		})
	}()
}

func (a *App) deleteBusinessLink(link model.BusinessLink) {
	if link.Link == "" || a.service == nil || a.businessBusy.Peek() {
		return
	}
	a.businessBusy.Set(true)
	a.businessErr.Set("")
	go func() {
		err := a.service.DeleteBusinessLink(link.Link)
		a.postUI(func() {
			a.businessBusy.Set(false)
			if err != nil {
				a.toast(i18n.T("business.failed") + ": " + err.Error())
				return
			}
			current := a.businessLinks.Peek()
			out := make([]model.BusinessLink, 0, len(current))
			for _, item := range current {
				if item.Link != link.Link {
					out = append(out, item)
				}
			}
			a.businessLinks.Set(out)
			a.toast(i18n.T("business.deleted"))
		})
	}()
}

func (a *App) copyBusinessLink(link string) {
	if link == "" || a.ctx == nil {
		return
	}
	a.ctx.WriteClipboard(link)
	a.toast(i18n.T("chat.linkCopied"))
}

func (a *App) settingsBusiness() {
	ui.Text(i18n.T("settings.business")).Style(settingsTitle)
	ui.Text(i18n.T("business.links")).Style(settingsSectionTitle)
	ui.Text(i18n.T("business.hint")).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
	ui.Column().Style(s.Width(s.Fill), s.Gap(8), s.Padding(10), s.Radius(8), s.Background(s.Palette.Surface)).Children(func() {
		ui.TextInput(a.businessTitle).
			Placeholder(i18n.T("business.title")).
			MaxLength(64).
			Style(profileField).
			Label(i18n.T("business.title"))
		ui.TextArea(a.businessMessage).
			Placeholder(i18n.T("business.message")).
			MaxLength(4000).
			Lines(3, 6).
			Style(contactNoteField).
			Label(i18n.T("business.message"))
		ui.Row().Style(s.Width(s.Fill), s.Justify(s.End)).Children(func() {
			label := i18n.T("business.create")
			if a.businessBusy.Peek() {
				label = i18n.T("chats.loading")
			}
			ui.PrimaryButton(label).
				Disabled(func() bool { return a.businessMessage.Get() == "" || a.businessBusy.Get() }).
				OnClick(a.createBusinessLink)
		})
	})
	ui.Text(i18n.T("business.links")).Style(settingsSectionTitle)
	ui.Dynamic(func() {
		a.businessLoading.Get()
		a.businessErr.Get()
		a.businessLinks.Get()
		if a.businessLoading.Get() {
			ui.Row().Style(s.Width(s.Fill), s.Height(120), s.Align(s.Center), s.Justify(s.Center), s.Gap(8)).Children(func() {
				ui.Spinner()
				ui.Text(i18n.T("chats.loading")).Style(searchHintText)
			})
			return
		}
		if errText := a.businessErr.Get(); errText != "" {
			ui.Column().Style(s.Width(s.Fill), s.Gap(6), s.Padding(10)).Children(func() {
				ui.Text(i18n.T("business.failed")).Style(s.FontSize(12), s.TextColor(s.Palette.Danger))
				ui.Text(errText).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.MaxLines(2))
				ui.Button(i18n.T("common.retry")).Style(s.Height(28)).OnClick(a.loadBusinessLinks)
			})
			return
		}
		links := a.businessLinks.Get()
		if len(links) == 0 {
			ui.Text(i18n.T("business.empty")).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
			return
		}
		for _, link := range links {
			link := link
			a.businessLinkRow(link)
		}
	})
}

func (a *App) businessLinkRow(link model.BusinessLink) {
	title := link.Title
	if title == "" {
		title = link.Link
	}
	ui.Row().Style(settingsRowStyle).Children(func() {
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
			ui.Text(title).Style(s.FontSize(13), s.FontWeight(s.Semibold), s.SingleLine(true))
			if link.Message != "" {
				ui.Text(link.Message).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
			}
			ui.Text(i18n.Tf("business.views", link.Views)).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
		})
		ui.Button(i18n.T("business.copy")).Style(s.Height(28)).OnClick(func() { a.copyBusinessLink(link.Link) })
		ui.Button(i18n.T("business.delete")).Style(s.Height(28)).OnClick(func() { a.deleteBusinessLink(link) })
	})
}
