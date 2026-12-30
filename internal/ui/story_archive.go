package appui

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/i18n"
	"github.com/alimy/graem/internal/model"
)

func (a *App) openStoryArchive() {
	if a.service == nil || !a.service.IsReady() {
		a.toast(i18n.T("auth.connecting"))
		return
	}
	self := a.reg.Self
	if self == nil {
		return
	}
	a.storyArchiveItems.Set(nil)
	a.storyArchiveErr.Set("")
	a.storyArchiveOpen.Set(true)
	a.storyArchiveLoad.Set(true)
	go func() {
		items, _, err := a.service.LoadStoriesArchive(self, 0, 50)
		a.postUI(func() {
			a.storyArchiveLoad.Set(false)
			if err != nil {
				a.storyArchiveErr.Set(err.Error())
				return
			}
			a.storyArchiveItems.Set(items)
		})
	}()
}

func (a *App) closeStoryArchive() {
	a.storyArchiveOpen.Set(false)
	a.storyArchiveLoad.Set(false)
	a.storyArchiveErr.Set("")
}

func (a *App) viewStoryArchiveItem(m *model.Message) {
	if m == nil {
		return
	}
	switch m.Media.Kind {
	case model.MediaVideo:
		a.openVideo(m)
	case model.MediaPhoto:
		a.showPhotoViewer([]*model.Message{m}, 0)
	}
}

func (a *App) toggleStoryPin(m *model.Message) {
	if m == nil || m.StoryID <= 0 || a.reg.Self == nil || a.service == nil {
		return
	}
	self := a.reg.Self
	storyID := m.StoryID
	pinned := !m.Pinned
	go func() {
		err := a.service.ToggleStoryPinned(self, storyID, pinned)
		a.postUI(func() {
			if err != nil {
				a.toast(err.Error())
				return
			}
			m.Pinned = pinned
			m.Touch()
			if pinned {
				a.toast(i18n.T("story.pinnedToast"))
			} else {
				a.toast(i18n.T("story.unpinnedToast"))
			}
		})
	}()
}

func (a *App) deleteStoryArchiveItem(m *model.Message) {
	if m == nil || m.StoryID <= 0 || a.reg.Self == nil {
		return
	}
	a.confirmAction(i18n.T("story.delete"), i18n.T("story.deleteConfirm"), i18n.T("story.delete"),
		func() { a.deleteStoryNow(m) })
}

func (a *App) deleteStoryNow(m *model.Message) {
	if m == nil || m.StoryID <= 0 || a.reg.Self == nil || a.service == nil {
		return
	}
	self := a.reg.Self
	storyID := m.StoryID
	go func() {
		err := a.service.DeleteStories(self, []int{storyID})
		a.postUI(func() {
			if err != nil {
				a.toast(i18n.T("story.deleteFailed") + ": " + err.Error())
				return
			}
			current := a.storyArchiveItems.Peek()
			out := make([]*model.Message, 0, len(current))
			for _, item := range current {
				if item != nil && item.StoryID != storyID {
					out = append(out, item)
				}
			}
			a.storyArchiveItems.Set(out)
			a.toast(i18n.T("story.deleted"))
		})
	}()
}

func (a *App) storyArchiveDialog() {
	ui.Dialog(a.storyArchiveOpen, func(panel ui.Element) {
		panel.Label(i18n.T("story.archive"))
		panel.Style(
			s.Width(s.Percent(92)), s.MaxWidth(500), s.Height(s.Percent(76)), s.MaxHeight(620),
			s.Padding(18), s.Gap(10),
		)
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Text(i18n.T("story.archive")).Style(
				s.FontSize(19), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text), s.Grow(1),
			)
			a.iconButton(iconClose, 32, a.closeStoryArchive)
		})
		ui.Dynamic(func() {
			a.storyArchiveLoad.Get()
			a.storyArchiveErr.Get()
			a.storyArchiveItems.Get()
			if a.storyArchiveLoad.Get() {
				ui.Row().Style(s.Width(s.Fill), s.Height(160), s.Align(s.Center), s.Justify(s.Center), s.Gap(8)).Children(func() {
					ui.Spinner()
					ui.Text(i18n.T("chats.loading")).Style(searchHintText)
				})
				return
			}
			if errText := a.storyArchiveErr.Get(); errText != "" {
				ui.Column().Style(s.Width(s.Fill), s.Height(160), s.Align(s.Center), s.Justify(s.Center), s.Gap(8)).Children(func() {
					ui.Text(i18n.T("story.unavailable")).Style(s.FontSize(12), s.TextColor(s.Palette.Danger))
					ui.Text(errText).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.MaxLines(2))
					ui.Button(i18n.T("common.retry")).Style(s.Height(28)).OnClick(a.openStoryArchive)
				})
				return
			}
			items := a.storyArchiveItems.Get()
			if len(items) == 0 {
				ui.Column().Style(s.Width(s.Fill), s.Height(160), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
					ui.Text(i18n.T("story.archiveEmpty")).Style(searchHintText)
				})
				return
			}
			ui.ScrollView().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
					for _, item := range items {
						item := item
						a.storyArchiveRow(item)
					}
				})
			})
		})
	})
}

func (a *App) storyArchiveRow(m *model.Message) {
	ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8), s.Padding(8), s.Radius(8), s.Background(s.Palette.Surface)).Children(func() {
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
			ui.Text(i18n.DateLabel(m.Date, time.Now())).Style(s.FontSize(13), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text))
			text := m.Text
			if text == "" {
				text = m.Media.Label()
			}
			ui.Text(text).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
		})
		pinLabel := i18n.T("chat.pin")
		if m.Pinned {
			pinLabel = i18n.T("chat.unpin")
		}
		ui.Button(pinLabel).Style(s.Height(28)).OnClick(func() { a.toggleStoryPin(m) })
		ui.Button(i18n.T("story.viewers")).Style(s.Height(28)).OnClick(func() { a.openStoryViews(m) })
		ui.Button(i18n.T("story.view")).Style(s.Height(28)).OnClick(func() { a.viewStoryArchiveItem(m) })
		ui.Button(i18n.T("story.delete")).Style(s.Height(28)).OnClick(func() { a.deleteStoryArchiveItem(m) })
	})
}
