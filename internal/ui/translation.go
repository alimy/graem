package appui

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/i18n"
	"github.com/alimy/graem/internal/model"
	"github.com/alimy/graem/internal/theme"
)

func (a *App) translationLanguage() string {
	if configured := a.translateLang.Peek(); configured != "" {
		return configured
	}
	return string(i18n.Resolve(a.cfg.Language))
}

func (a *App) translateInline(m *model.Message) {
	if m == nil || m.ID <= 0 || m.Text == "" {
		return
	}
	if m.Translation != "" && (m.TranslationLang == "" || m.TranslationLang == a.translationLanguage()) {
		m.ShowTranslation = !m.ShowTranslation
		m.Touch()
		if h := a.reg.Histories[m.Peer]; h != nil {
			h.Rebuild()
		}
		a.saveTranslation(m)
		return
	}
	if m.Translation != "" && m.TranslationLang != "" && m.TranslationLang != a.translationLanguage() {
		m.Translation = ""
		m.ShowTranslation = false
		m.Touch()
	}
	if m.TranslationLoading {
		return
	}
	peer := a.reg.Peer(m.Peer)
	if peer == nil {
		return
	}
	m.TranslationLoading = true
	m.TranslationErr = ""
	m.Touch()
	if h := a.reg.Histories[m.Peer]; h != nil {
		h.Rebuild()
	}
	go func() {
		text, err := a.service.TranslateMessage(peer, m.ID, a.translationLanguage())
		post := func(fn func()) {
			if a.ctx != nil {
				a.ctx.Post(fn)
				return
			}
			fn()
		}
		post(func() {
			m.TranslationLoading = false
			if err != nil {
				m.TranslationErr = err.Error()
				m.Touch()
				if h := a.reg.Histories[m.Peer]; h != nil {
					h.Rebuild()
				}
				a.toast(i18n.T("chat.translationFailed"))
				return
			}
			m.Translation = text
			m.TranslationLang = a.translationLanguage()
			m.ShowTranslation = true
			m.Touch()
			if h := a.reg.Histories[m.Peer]; h != nil {
				h.Rebuild()
			}
			a.saveTranslation(m)
		})
	}()
}

func (a *App) translationBlock(m *model.Message, out bool) {
	if m == nil || (!m.ShowTranslation && !m.TranslationLoading) {
		return
	}
	if m.TranslationLang != "" && m.TranslationLang != a.translationLanguage() {
		return
	}
	align := s.Start
	if out {
		align = s.End
	}
	ui.Column().Style(s.Width(s.Fill), s.Align(align), s.PaddingTop(3)).Children(func() {
		ui.Column().Style(
			s.MaxWidth(theme.BubbleMaxWidth),
			s.Padding(7, 10), s.Radius(8), s.Gap(3),
			s.Background(s.Palette.Surface),
			s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(4)).Children(func() {
				ui.Text(i18n.T("chat.translated")).Style(
					s.FontSize(10), s.FontWeight(s.Semibold), s.TextColor(s.Palette.TextMuted), s.Grow(1),
				)
				ui.Icon(iconClose).Style(
					s.Width(12), s.Height(12), s.TextColor(s.Palette.TextMuted), s.Cursor(s.CursorPointer),
				).OnClick(func() {
					m.ShowTranslation = false
					m.Touch()
					if h := a.reg.Histories[m.Peer]; h != nil {
						h.Rebuild()
					}
					a.saveTranslation(m)
				})
			})
			if m.TranslationLoading {
				ui.Row().Style(s.Align(s.Center), s.Gap(6)).Children(func() {
					ui.Spinner().Style(s.Width(14), s.Height(14))
					ui.Text(i18n.T("chat.translating")).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
				})
				return
			}
			ui.Text(m.Translation).Selectable().Style(
				s.FontSize(13), s.LineHeight(1.35), s.TextColor(s.Palette.Text),
			)
		})
	})
}

func (a *App) openTranslation(m *model.Message) {
	if m == nil || m.ID <= 0 || m.Text == "" {
		return
	}
	peer := a.reg.Peer(m.Peer)
	if peer == nil {
		return
	}
	a.translationMsg = m
	a.translationText.Set("")
	a.translationErr.Set("")
	lang := a.translationLanguage()
	a.translationOpen.Set(true)
	if m.Translation != "" && m.TranslationLang == lang {
		a.translationLoading.Set(false)
		a.translationText.Set(m.Translation)
		return
	}
	a.translationLoading.Set(true)
	go func() {
		text, err := a.service.TranslateMessage(peer, m.ID, lang)
		post := func(fn func()) {
			if a.ctx != nil {
				a.ctx.Post(fn)
				return
			}
			fn()
		}
		post(func() {
			if !a.translationOpen.Peek() || a.translationMsg != m {
				return
			}
			a.translationLoading.Set(false)
			if err != nil {
				a.translationErr.Set(err.Error())
				return
			}
			a.translationText.Set(text)
			m.Translation = text
			m.TranslationLang = a.translationLanguage()
			m.Touch()
			if h := a.reg.Histories[m.Peer]; h != nil {
				h.Rebuild()
			}
			a.saveTranslation(m)
		})
	}()
}

func (a *App) saveTranslation(m *model.Message) {
	if m == nil || a.hooks.Store == nil || !a.cacheableMessage(m) {
		return
	}
	a.hooks.Store.PersistMessages(m.Peer, []*model.Message{m})
}

func (a *App) copyTranslation(m *model.Message) {
	if m == nil || m.Translation == "" {
		return
	}
	a.ctx.WriteClipboard(m.Translation)
	a.toast(i18n.T("chat.copied"))
}

func (a *App) closeTranslation() {
	a.translationOpen.Set(false)
	a.translationLoading.Set(false)
	a.translationText.Set("")
	a.translationErr.Set("")
	a.translationMsg = nil
}

func (a *App) translationDialog() {
	ui.Dialog(a.translationOpen, func(panel ui.Element) {
		panel.Label(i18n.T("chat.translation"))
		panel.Style(
			s.Width(s.Percent(92)), s.MaxWidth(520),
			s.MaxHeight(s.Percent(72)), s.Padding(18), s.Gap(10),
		)
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Text(i18n.T("chat.translation")).Style(
				s.FontSize(18), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text), s.Grow(1),
			)
			a.iconButton(iconClose, 32, a.closeTranslation)
		})
		ui.Text(func() string {
			if a.translationMsg == nil {
				return ""
			}
			return model.FirstLine(a.translationMsg.Text, 160)
		}).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.MaxLines(2))
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Text(i18n.T("settings.translateTo")).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
			ui.Dynamic(func() {
				ui.MenuButton(a.translateLanguageLabel(), a.translateLanguageMenu)
			})
		})
		ui.Show(func() bool { return a.translationLoading.Get() }, func() {
			ui.Row().Style(s.Width(s.Fill), s.Padding(12), s.Align(s.Center), s.Gap(8)).Children(func() {
				ui.Spinner()
				ui.Text(i18n.T("chat.translating")).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
			})
		}, func() {
			ui.Show(func() bool { return a.translationErr.Get() != "" }, func() {
				ui.Column().Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
					ui.Text(i18n.T("chat.translationFailed")).Style(s.FontSize(12), s.TextColor(s.Palette.Danger))
					ui.Text(func() string { return a.translationErr.Get() }).Style(
						s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.MaxLines(3),
					)
				})
			}, func() {
				ui.ScrollView().Style(s.Width(s.Fill), s.MaxHeight(360)).Children(func() {
					ui.Text(func() string { return a.translationText.Get() }).Selectable().Style(
						s.FontSize(14), s.LineHeight(1.45), s.TextColor(s.Palette.Text),
					)
				})
			})
		})
	})
}

var translateLanguages = []struct {
	code  string
	label string
}{
	{"en", "English"},
	{"zh", "中文"},
	{"ru", "Русский"},
	{"es", "Español"},
	{"de", "Deutsch"},
	{"fr", "Français"},
	{"ja", "日本語"},
	{"ko", "한국어"},
	{"it", "Italiano"},
	{"pt", "Português"},
	{"tr", "Türkçe"},
	{"uk", "Українська"},
	{"ar", "العربية"},
}

func (a *App) translateLanguageLabel() string {
	code := a.translateLang.Get()
	if code == "" {
		return i18n.T("settings.translateFollow")
	}
	for _, language := range translateLanguages {
		if language.code == code {
			return language.label
		}
	}
	return code
}

func (a *App) translateLanguageMenu(menu *ui.Menu) {
	styleMenu(menu)
	menu.Item(i18n.T("settings.translateFollow")).
		Radio(a.translateLang.Peek() == "").
		OnClick(func() { a.setTranslateLanguage("") })
	for _, language := range translateLanguages {
		language := language
		menu.Item(language.label).
			Radio(a.translateLang.Peek() == language.code).
			OnClick(func() { a.setTranslateLanguage(language.code) })
	}
}

func (a *App) setTranslateLanguage(code string) {
	code = strings.ToLower(strings.TrimSpace(code))
	if a.translateLang.Peek() == code && a.cfg.TranslateLanguage == code {
		return
	}
	a.cfg.TranslateLanguage = code
	a.translateLang.Set(code)
	for _, h := range a.reg.Histories {
		changed := false
		for _, m := range h.Messages {
			if m != nil && m.Translation != "" {
				m.Translation = ""
				m.TranslationLang = ""
				m.TranslationErr = ""
				m.ShowTranslation = false
				m.Touch()
				a.saveTranslation(m)
				changed = true
			}
		}
		if changed {
			h.Rebuild()
		}
	}
	if a.hooks.SaveConfig != nil {
		_ = a.hooks.SaveConfig()
	}
	if a.translationOpen.Peek() && a.translationMsg != nil {
		a.openTranslation(a.translationMsg)
	}
}
