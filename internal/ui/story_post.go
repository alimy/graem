package appui

import (
	"bytes"
	"errors"
	"image"
	"math"
	"os"
	"path/filepath"
	"strconv"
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
	a.storyPostAreas.Set(nil)
	a.storyAreaKind.Set("url")
	a.storyAreaURL.Set("")
	a.storyAreaEmoji.Set("☀️")
	a.storyAreaTemp.Set("")
	a.storyAreaLat.Set("")
	a.storyAreaLon.Set("")
	a.storyAreaErr.Set("")
	a.storyAreaReaction.Set("❤️")
	a.storyAreaAnchor.Set("bottom")
	a.storyAreaAnchorX.Set("center")
	a.storyAreaDragActive = false
	a.storyAreaDragIdx = -1
	a.storyPostBusy.Set(false)
	a.storyPostErr.Set("")
	a.storyPostOpen.Set(true)
	a.loadStoryPostPreview(a.storyPostPath.Peek())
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
	areas := append([]model.StoryArea(nil), a.storyPostAreas.Peek()...)
	a.storyPostBusy.Set(true)
	a.storyPostErr.Set("")
	go func() {
		err := a.service.SendStory(self, path, caption, pinned, privacy, selected, areas)
		a.postUI(func() {
			a.storyPostBusy.Set(false)
			if err != nil {
				a.storyPostErr.Set(i18n.T("story.failed") + ": " + err.Error())
				return
			}
			a.storyPostPath.Set("")
			a.storyPostCaption.Set("")
			a.storyPostAreas.Set(nil)
			a.loadStoryPostPreview("")
			a.clearStoryDraft()
			a.closeStoryPostDialog()
			a.toast(i18n.T("story.posted"))
		})
	}()
}

func (a *App) loadStoryPostPreview(path string) {
	path = strings.TrimSpace(path)
	if path == a.storyPostPreviewPath && (path == "" || a.storyPostBitmap.Peek() != nil) {
		return
	}
	a.storyPostPreviewPath = path
	a.storyPostPreviewGen++
	gen := a.storyPostPreviewGen
	if path == "" {
		a.storyPostBitmap.Set(nil)
		return
	}
	go func() {
		data, err := os.ReadFile(path)
		var img image.Image
		if err == nil {
			if cfg, _, cfgErr := image.DecodeConfig(bytes.NewReader(data)); cfgErr != nil ||
				cfg.Width <= 0 || cfg.Height <= 0 || int64(cfg.Width)*int64(cfg.Height) > 80_000_000 {
				err = errors.New("invalid story preview")
			}
		}
		if err == nil {
			img, _, err = image.Decode(bytes.NewReader(data))
		}
		var bitmap *ui.Bitmap
		if err == nil && img != nil {
			bitmap = ui.NewBitmap(img)
		}
		a.postUI(func() {
			if gen != a.storyPostPreviewGen {
				return
			}
			a.storyPostBitmap.Set(bitmap)
		})
	}()
}

func (a *App) storyAreasEditor() {
	ui.Column().Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
		ui.Text(i18n.T("story.areas")).Style(profileLabel)
		ui.Dynamic(func() {
			areas := a.storyPostAreas.Get()
			for i, area := range areas {
				index, item := i, area
				ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8), s.Padding(4, 8), s.Radius(7), s.Background(s.Palette.Surface)).Children(func() {
					ui.Text(storyAreaSummary(item)).Style(s.FontSize(12), s.TextColor(s.Palette.Text), s.Grow(1), s.SingleLine(true))
					ui.Button(i18n.T("story.areaRemove")).Style(s.Height(24), s.FontSize(11)).OnClick(func() {
						a.removeStoryArea(index)
					})
				})
			}
		})
		ui.Row().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
			for _, choice := range []settingsChoice{
				{"url", i18n.T("story.areaUrl")},
				{"weather", i18n.T("story.areaWeather")},
				{"location", i18n.T("story.areaLocation")},
				{"reaction", i18n.T("story.areaReaction")},
			} {
				choice := choice
				ui.Button(choice.label).Style(
					s.Height(28), s.PaddingX(10), s.FontSize(11),
					s.Background(func() s.Color {
						if a.storyAreaKind.Get() == choice.value {
							return s.Palette.Accent.Alpha(0.2)
						}
						return s.Palette.Surface
					}),
				).OnClick(func() {
					a.storyAreaKind.Set(choice.value)
					a.storyAreaErr.Set("")
				})
			}
		})
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(6)).Children(func() {
			ui.Text(i18n.T("story.areaAnchor")).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
			for _, choice := range []settingsChoice{
				{"top", i18n.T("story.areaAnchorTop")},
				{"middle", i18n.T("story.areaAnchorMiddle")},
				{"bottom", i18n.T("story.areaAnchorBottom")},
			} {
				choice := choice
				ui.Button(choice.label).Style(
					s.Height(26), s.PaddingX(9), s.FontSize(11),
					s.Background(func() s.Color {
						if a.storyAreaAnchor.Get() == choice.value {
							return s.Palette.Accent.Alpha(0.2)
						}
						return s.Palette.Surface
					}),
				).OnClick(func() { a.storyAreaAnchor.Set(choice.value) })
			}
		})
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(6)).Children(func() {
			ui.Text(i18n.T("story.areaAnchorX")).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
			for _, choice := range []settingsChoice{
				{"left", i18n.T("story.areaAnchorLeft")},
				{"center", i18n.T("story.areaAnchorCenter")},
				{"right", i18n.T("story.areaAnchorRight")},
			} {
				choice := choice
				ui.Button(choice.label).Style(
					s.Height(26), s.PaddingX(9), s.FontSize(11),
					s.Background(func() s.Color {
						if a.storyAreaAnchorX.Get() == choice.value {
							return s.Palette.Accent.Alpha(0.2)
						}
						return s.Palette.Surface
					}),
				).OnClick(func() { a.storyAreaAnchorX.Set(choice.value) })
			}
		})
		ui.Dynamic(func() {
			switch a.storyAreaKind.Get() {
			case "weather":
				ui.Row().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
					ui.TextInput(a.storyAreaEmoji).Placeholder("☀️").Style(s.Width(70), s.Height(32)).Label(i18n.T("story.areaWeather"))
					ui.TextInput(a.storyAreaTemp).Placeholder(i18n.T("story.areaTempPlaceholder")).Style(s.Grow(1), s.Height(32)).Label(i18n.T("story.areaTempPlaceholder"))
				})
			case "location":
				ui.Row().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
					ui.TextInput(a.storyAreaLat).Placeholder(i18n.T("story.areaLatPlaceholder")).Style(s.Grow(1), s.Height(32)).Label(i18n.T("story.areaLatPlaceholder"))
					ui.TextInput(a.storyAreaLon).Placeholder(i18n.T("story.areaLonPlaceholder")).Style(s.Grow(1), s.Height(32)).Label(i18n.T("story.areaLonPlaceholder"))
				})
			case "reaction":
				ui.TextInput(a.storyAreaReaction).Placeholder(i18n.T("story.areaReactionPlaceholder")).Style(s.Width(120), s.Height(32)).Label(i18n.T("story.areaReactionPlaceholder"))
			default:
				ui.TextInput(a.storyAreaURL).Placeholder(i18n.T("story.areaUrlPlaceholder")).Style(s.Width(s.Fill), s.Height(32)).Label(i18n.T("story.areaUrlPlaceholder"))
			}
		})
		ui.Show(func() bool { return a.storyAreaErr.Get() != "" }, func() {
			ui.Text(func() string { return a.storyAreaErr.Get() }).Style(profileError)
		})
		ui.Row().Style(s.Width(s.Fill), s.Justify(s.End)).Children(func() {
			ui.Button(i18n.T("story.areaAdd")).Style(s.Height(28), s.FontSize(12)).OnClick(a.addStoryArea)
		})
	})
}

func (a *App) addStoryArea() {
	kind := a.storyAreaKind.Get()
	area := model.StoryArea{Kind: kind, X: 50, Y: 74, W: 45, H: 10}
	switch kind {
	case "weather":
		emoji := strings.TrimSpace(a.storyAreaEmoji.Get())
		if emoji == "" {
			emoji = "☀️"
		}
		temp, err := strconv.ParseFloat(strings.TrimSpace(a.storyAreaTemp.Get()), 64)
		if err != nil || math.IsNaN(temp) || math.IsInf(temp, 0) {
			a.storyAreaErr.Set(i18n.T("story.areaInvalidWeather"))
			return
		}
		area.Emoji = emoji
		area.Temperature = temp
		area.Y, area.W, area.H = 66, 28, 8
	case "location":
		lat, latErr := strconv.ParseFloat(strings.TrimSpace(a.storyAreaLat.Get()), 64)
		lon, lonErr := strconv.ParseFloat(strings.TrimSpace(a.storyAreaLon.Get()), 64)
		if latErr != nil || lonErr != nil || lat < -90 || lat > 90 || lon < -180 || lon > 180 ||
			math.IsNaN(lat) || math.IsNaN(lon) {
			a.storyAreaErr.Set(i18n.T("story.areaInvalidLocation"))
			return
		}
		area.Lat, area.Lon = lat, lon
		area.Y, area.W, area.H = 78, 42, 10
	case "reaction":
		emoji := strings.TrimSpace(a.storyAreaReaction.Get())
		if emoji == "" {
			emoji = "❤️"
		}
		area.Emoji = emoji
		area.X, area.Y, area.W, area.H = 82, 86, 16, 8
	default:
		url := strings.TrimSpace(a.storyAreaURL.Get())
		if url == "" || (!strings.HasPrefix(url, "http://") && !strings.HasPrefix(url, "https://") && !strings.HasPrefix(url, "t.me/")) {
			a.storyAreaErr.Set(i18n.T("story.areaInvalidUrl"))
			return
		}
		if strings.HasPrefix(url, "t.me/") {
			url = "https://" + url
		}
		area.URL = url
	}
	switch a.storyAreaAnchorX.Get() {
	case "left":
		area.X = area.W/2 + 4
	case "right":
		area.X = 100 - area.W/2 - 4
	default:
		area.X = 50
	}
	switch a.storyAreaAnchor.Get() {
	case "top":
		area.Y = 20
	case "middle":
		area.Y = 50
	}
	areas := append([]model.StoryArea(nil), a.storyPostAreas.Peek()...)
	areas = append(areas, area)
	a.storyPostAreas.Set(areas)
	a.storyAreaErr.Set("")
	a.storyAreaURL.Set("")
	if kind == "weather" {
		a.storyAreaTemp.Set("")
	}
	if kind == "location" {
		a.storyAreaLat.Set("")
		a.storyAreaLon.Set("")
	}
}

func (a *App) removeStoryArea(index int) {
	areas := append([]model.StoryArea(nil), a.storyPostAreas.Peek()...)
	if index < 0 || index >= len(areas) {
		return
	}
	areas = append(areas[:index], areas[index+1:]...)
	a.storyPostAreas.Set(areas)
}

func storyAreaSummary(area model.StoryArea) string {
	switch area.Kind {
	case "url":
		return i18n.T("story.areaUrl") + ": " + area.URL
	case "weather":
		return i18n.T("story.areaWeather") + ": " + area.Emoji + " " + strconv.FormatFloat(area.Temperature, 'f', 0, 64) + "°C"
	case "location":
		return i18n.T("story.areaLocation") + ": " + strconv.FormatFloat(area.Lat, 'f', 3, 64) + ", " + strconv.FormatFloat(area.Lon, 'f', 3, 64)
	case "reaction":
		if area.Emoji != "" {
			return area.Emoji
		}
		return i18n.T("story.react")
	default:
		return area.Title
	}
}

func (a *App) openStoryArea(area model.StoryArea) {
	switch area.Kind {
	case "url":
		if area.URL != "" {
			a.openLink(area.URL)
		}
	case "location":
		a.openMapLocation(area.Lat, area.Lon)
	}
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
			bitmap := a.storyPostBitmap.Get()
			label := i18n.T("story.choosePhoto")
			if path != "" {
				label = i18n.T("story.changePhoto")
			}
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(10)).Children(func() {
				if path != "" {
					a.storyPostPreview(bitmap)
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
			area := ui.TextArea(a.storyPostCaption).
				Placeholder(i18n.T("story.captionPlaceholder")).
				MaxLength(2048).
				Lines(3, 6)
			a.storyCaptionArea = area
			area.Style(contactNoteField).Label(i18n.T("story.caption"))
			ui.DynamicOn(func() bool {
				return strings.TrimSpace(a.storyPostCaption.Get()) != ""
			}, func(show bool) {
				if show {
					a.storyCaptionFormatBar()
				}
			})
		})
		a.storyAreasEditor()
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

func (a *App) activateStoryArea(m *model.Message, area model.StoryArea) {
	if area.Kind == "reaction" && area.Emoji != "" {
		a.reactToStory(m, area.Emoji)
		return
	}
	a.openStoryArea(area)
}

func (a *App) wrapStoryCaptionSelection(prefix, suffix string) {
	text := a.storyPostCaption.Peek()
	runes := []rune(text)
	start, end := 0, len(runes)
	if a.storyCaptionArea != nil && a.storyCaptionArea.Valid() {
		start, end = a.storyCaptionArea.TextSelection()
	}
	if start < 0 {
		start = 0
	}
	if end < start {
		end = start
	}
	if start > len(runes) {
		start = len(runes)
	}
	if end > len(runes) {
		end = len(runes)
	}
	selected := string(runes[start:end])
	replacement := prefix + selected + suffix
	if a.storyCaptionArea != nil && a.storyCaptionArea.Valid() {
		a.storyCaptionArea.ReplaceText(start, end, replacement)
		before := start + len([]rune(prefix))
		a.storyCaptionArea.SetTextSelection(before, before+len([]rune(selected)))
	} else {
		a.storyPostCaption.Set(string(runes[:start]) + replacement + string(runes[end:]))
	}
}

func (a *App) storyCaptionFormatBar() {
	ui.Row().Style(composerFormatBar, s.Height(32), s.BorderWidth(0)).Children(func() {
		formats := []struct {
			label   string
			tooltip string
			prefix  string
			suffix  string
		}{
			{"B", i18n.T("chat.formatBold"), "**", "**"},
			{"I", i18n.T("chat.formatItalic"), "_", "_"},
			{"U", i18n.T("chat.formatUnderline"), "__", "__"},
			{"S", i18n.T("chat.formatStrike"), "~~", "~~"},
			{"||", i18n.T("chat.formatSpoiler"), "||", "||"},
			{"</>", i18n.T("chat.formatCode"), "`", "`"},
			{"Link", i18n.T("chat.formatLink"), "[", "](https://)"},
		}
		for _, format := range formats {
			format := format
			ui.Box().Style(composerFormatButton).
				Label(format.tooltip).Tooltip(format.tooltip).
				Focusable().Role(ui.RoleButton).Children(func() {
				ui.Text(format.label).Style(
					s.FontSize(12), s.FontWeight(s.Semibold), s.TextColor(s.Palette.TextMuted),
				)
			}).OnClick(func() { a.wrapStoryCaptionSelection(format.prefix, format.suffix) })
		}
	})
}

func (a *App) storyPostPreview(bitmap *ui.Bitmap) {
	const previewW, previewH = float32(72), float32(128)
	pw, ph := float64(previewW), float64(previewH)
	ui.Box().Style(
		s.Width(previewW), s.Height(previewH), s.Radius(8), s.Overflow(s.Clip),
		s.Background(s.RGBA(0, 0, 0, 0.85)), s.Position(s.Relative),
	).Label(i18n.T("story.preview")).Children(func() {
		if bitmap != nil {
			ui.Image(bitmap).Fit(ui.Cover).Style(s.Width(s.Fill), s.Height(s.Fill))
		} else {
			ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
				ui.Spinner()
			})
		}
		for i, area := range a.storyPostAreas.Get() {
			index, item := i, area
			w := max(item.W*pw/100, 10)
			h := max(item.H*ph/100, 8)
			left := item.X*pw/100 - w/2
			top := item.Y*ph/100 - h/2
			left = max(0, min(left, pw-w))
			top = max(0, min(top, ph-h))
			chip := ui.Box().Style(
				s.Position(s.Absolute), s.Left(float32(left)), s.Top(float32(top)), s.Width(float32(w)), s.Height(float32(h)),
				s.Radius(3), s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorGrab),
				s.Background(s.RGBA(0, 0, 0, 0.55)),
				s.BorderWidth(1), s.BorderColor(s.RGBA(255, 255, 255, 0.35)),
			).Label(storyAreaSummary(item)).Tooltip(storyAreaSummary(item)).Focusable().Role(ui.RoleButton)
			chip.Children(func() {
				ui.Text(storyAreaPreviewLabel(item)).Style(
					s.FontSize(9), s.FontWeight(s.Semibold), s.TextColor(s.RGBA(255, 255, 255, 0.95)), s.SingleLine(true),
				)
			})
			chip.OnPointer(func(ev ui.PointerEvent) {
				switch ev.Kind {
				case ui.PointerPress:
					if ev.Button != 0 {
						return
					}
					a.storyAreaDragIdx = index
					a.storyAreaDragActive = true
					a.storyAreaDragStart = ev.Window
					a.storyAreaDragArea = item
				case ui.PointerMove:
					if !a.storyAreaDragActive || a.storyAreaDragIdx != index {
						return
					}
					dx := float64(ev.Window.X-a.storyAreaDragStart.X) / pw * 100
					dy := float64(ev.Window.Y-a.storyAreaDragStart.Y) / ph * 100
					nx := clampStoryAreaCoord(a.storyAreaDragArea.X+dx, a.storyAreaDragArea.W, 100)
					ny := clampStoryAreaCoord(a.storyAreaDragArea.Y+dy, a.storyAreaDragArea.H, 100)
					a.updateStoryAreaPosition(index, nx, ny)
				case ui.PointerRelease, ui.PointerCancel:
					if a.storyAreaDragIdx == index {
						a.storyAreaDragActive = false
						a.storyAreaDragIdx = -1
					}
				}
			})
		}
	})
}

func clampStoryAreaCoord(value, size, maxValue float64) float64 {
	half := size / 2
	if half > maxValue/2 {
		return maxValue / 2
	}
	return max(half+2, min(value, maxValue-half-2))
}

func (a *App) updateStoryAreaPosition(index int, x, y float64) {
	areas := append([]model.StoryArea(nil), a.storyPostAreas.Peek()...)
	if index < 0 || index >= len(areas) {
		return
	}
	if areas[index].X == x && areas[index].Y == y {
		return
	}
	areas[index].X = x
	areas[index].Y = y
	a.storyPostAreas.Set(areas)
}

func storyAreaPreviewLabel(area model.StoryArea) string {
	switch area.Kind {
	case "url":
		return "🔗"
	case "weather":
		if area.Emoji != "" {
			return area.Emoji
		}
		return "☀️"
	case "location":
		return "📍"
	case "reaction":
		if area.Emoji != "" {
			return area.Emoji
		}
		return i18n.T("story.react")
	default:
		return area.Title
	}
}
