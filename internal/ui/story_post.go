package appui

import (
	"path/filepath"
	"strings"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/i18n"
	"github.com/alimy/graem/internal/model"
)

func (a *App) openStoryPostDialog() {
	if a.service == nil || !a.service.IsReady() {
		a.toast(i18n.T("auth.connecting"))
		return
	}
	if self := a.reg.Self; self == nil {
		return
	}
	if a.cfg != nil && strings.TrimSpace(a.cfg.StoryDraftPath) != "" {
		a.storyPostPath.Set(a.cfg.StoryDraftPath)
		a.storyPostCaption.Set(a.cfg.StoryDraftCaption)
	} else {
		a.storyPostPath.Set("")
		a.storyPostCaption.Set("")
	}
	a.storyPostPinned.Set(false)
	a.storyPostPrivacy.Set("all")
	a.storyPostSelected.Set(map[model.PeerKey]bool{})
	a.storyPostBusy.Set(false)
	a.storyPostErr.Set("")
	a.storyPostOpen.Set(true)
}

func (a *App) closeStoryPostDialog() {
	a.saveStoryDraft()
	a.storyPostOpen.Set(false)
	a.storyPostBusy.Set(false)
	a.storyPostErr.Set("")
}

func (a *App) saveStoryDraft() {
	if a.cfg == nil {
		return
	}
	path := strings.TrimSpace(a.storyPostPath.Peek())
	caption := a.storyPostCaption.Peek()
	if a.cfg.StoryDraftPath == path && a.cfg.StoryDraftCaption == caption {
		return
	}
	a.cfg.StoryDraftPath = path
	a.cfg.StoryDraftCaption = caption
	if a.hooks.SaveConfig != nil {
		_ = a.hooks.SaveConfig()
	}
}

func (a *App) clearStoryDraft() {
	if a.cfg == nil {
		return
	}
	if a.cfg.StoryDraftPath == "" && a.cfg.StoryDraftCaption == "" {
		return
	}
	a.cfg.StoryDraftPath = ""
	a.cfg.StoryDraftCaption = ""
	if a.hooks.SaveConfig != nil {
		_ = a.hooks.SaveConfig()
	}
}

func (a *App) chooseStoryPhoto() {
	if a.storyPostBusy.Peek() {
		return
	}
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Title: i18n.T("story.choosePhoto"),
			Filters: []mygo.FileFilter{{
				Name:       "Images",
				Extensions: []string{"jpg", "jpeg", "png", "webp"},
				MIMETypes:  []string{"image/*"},
			}},
		})
		if err != nil || len(paths) == 0 {
			return
		}
		path := paths[0]
		a.postUI(func() {
			if !a.storyPostOpen.Peek() {
				return
			}
			a.openStoryCropEditor(path)
			a.storyPostErr.Set("")
		})
	}()
}

func (a *App) saveStoryPost() {
	if a.storyPostBusy.Peek() {
		return
	}
	path := strings.TrimSpace(a.storyPostPath.Peek())
	if path == "" {
		a.storyPostErr.Set(i18n.T("story.choosePhoto"))
		return
	}
	self := a.reg.Self
	if self == nil || a.service == nil {
		return
	}
	caption := strings.TrimSpace(a.storyPostCaption.Peek())
	pinned := a.storyPostPinned.Peek()
	privacy := a.storyPostPrivacy.Peek()
	selectedMap := a.storyPostSelected.Peek()
	selected := make([]*model.Peer, 0, len(selectedMap))
	for key, on := range selectedMap {
		if !on {
			continue
		}
		if peer := a.reg.Peer(key); peer != nil {
			selected = append(selected, peer)
		}
	}
	if privacy == "selected" && len(selected) == 0 {
		a.storyPostErr.Set(i18n.T("story.privacySelectRequired"))
		return
	}
	a.storyPostBusy.Set(true)
	a.storyPostErr.Set("")
	go func() {
		err := a.service.SendStory(self, path, caption, pinned, privacy, selected)
		a.postUI(func() {
			a.storyPostBusy.Set(false)
			if err != nil {
				a.storyPostErr.Set(i18n.T("story.failed") + ": " + err.Error())
				return
			}
			a.storyPostPath.Set("")
			a.storyPostCaption.Set("")
			a.clearStoryDraft()
			a.closeStoryPostDialog()
			a.toast(i18n.T("story.posted"))
		})
	}()
}

func (a *App) storyPostDialog() {
	ui.Dialog(a.storyPostOpen, func(panel ui.Element) {
		panel.Label(i18n.T("story.addAction"))
		panel.Style(s.Width(s.Percent(92)), s.MaxWidth(480), s.Padding(20), s.Gap(10))
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Text(i18n.T("story.addAction")).Style(
				s.FontSize(19), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text), s.Grow(1),
			)
			a.iconButton(iconClose, 32, a.closeStoryPostDialog)
		})
		ui.Dynamic(func() {
			path := a.storyPostPath.Get()
			label := i18n.T("story.choosePhoto")
			if path != "" {
				label = i18n.T("story.changePhoto")
			}
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(10)).Children(func() {
				if path != "" {
					ui.Text(filepath.Base(path)).Style(
						s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.Grow(1), s.SingleLine(true),
					)
				} else {
					ui.Box().Style(s.Grow(1))
				}
				ui.Button(label).Style(s.Height(32)).OnClick(a.chooseStoryPhoto)
			})
		})
		ui.Column().Style(s.Width(s.Fill), s.Gap(3)).Children(func() {
			ui.Text(i18n.T("story.caption")).Style(profileLabel)
			ui.TextArea(a.storyPostCaption).
				Placeholder(i18n.T("story.captionPlaceholder")).
				MaxLength(2048).
				Lines(3, 6).
				Style(contactNoteField).
				Label(i18n.T("story.caption"))
		})
		ui.Checkbox(a.storyPostPinned, i18n.T("story.pin"))
		ui.Column().Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
			ui.Text(i18n.T("story.privacy")).Style(profileLabel)
			ui.Row().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
				for _, option := range []struct{ value, label string }{
					{"all", i18n.T("story.privacyAll")},
					{"contacts", i18n.T("story.privacyContacts")},
					{"close_friends", i18n.T("story.privacyCloseFriends")},
					{"selected", i18n.T("story.privacySelected")},
				} {
					opt := option
					ui.Button(opt.label).Style(
						s.Height(30), s.PaddingX(10), s.FontSize(12),
						s.Background(func() s.Color {
							if a.storyPostPrivacy.Get() == opt.value {
								return s.Palette.Accent.Alpha(0.2)
							}
							return s.Palette.Surface
						}),
					).OnClick(func() { a.storyPostPrivacy.Set(opt.value) })
				}
			})
			ui.Show(func() bool { return a.storyPostPrivacy.Get() == "selected" }, func() {
				ui.Row().Style(s.Width(s.Fill), s.Justify(s.End)).Children(func() {
					ui.Button(i18n.Tf("story.privacyChoose", len(a.storyPostSelected.Get()))).
						Style(s.Height(30), s.FontSize(12)).
						OnClick(a.openStoryPrivacyPicker)
				})
			})
		})
		ui.Show(func() bool { return a.storyPostErr.Get() != "" }, func() {
			ui.Text(func() string { return a.storyPostErr.Get() }).Style(profileError)
		})
		ui.Row().Style(s.Width(s.Fill), s.Justify(s.End), s.Gap(8), s.PaddingTop(4)).Children(func() {
			ui.Button(i18n.T("common.cancel")).OnClick(a.closeStoryPostDialog)
			label := i18n.T("story.publish")
			if a.storyPostBusy.Peek() {
				label = i18n.T("story.publishing")
			}
			ui.PrimaryButton(label).
				Disabled(func() bool {
					return a.storyPostPath.Get() == "" || a.storyPostBusy.Get()
				}).
				OnClick(a.saveStoryPost)
		})
	})
}
