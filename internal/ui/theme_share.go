package appui

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/i18n"
)

type themeShareFile struct {
	Version          int     `json:"version"`
	Mode             string  `json:"mode,omitempty"`
	Accent           string  `json:"accent,omitempty"`
	ChatBackground   string  `json:"chat_background,omitempty"`
	UIScale          float64 `json:"ui_scale,omitempty"`
	MessageFontScale float64 `json:"message_font_scale,omitempty"`
	MessageDensity   string  `json:"message_density,omitempty"`
	ReduceAnimations bool    `json:"reduce_animations,omitempty"`
	HighContrast     bool    `json:"high_contrast,omitempty"`
}

func currentThemeShare() themeShareFile {
	return themeShareFile{Version: 1}
}

func parseThemeShare(data []byte) (themeShareFile, error) {
	var share themeShareFile
	if err := json.Unmarshal(data, &share); err != nil {
		return share, err
	}
	if share.Version <= 0 || share.Version > 1 {
		return share, errStringTheme("unsupported theme version")
	}
	if share.Mode != "" && share.Mode != "system" && share.Mode != "light" && share.Mode != "dark" {
		return share, errStringTheme("invalid theme mode")
	}
	if share.Accent != "" {
		hex, ok := normalizeAccentHex(share.Accent)
		if !ok {
			return share, errStringTheme("invalid accent color")
		}
		share.Accent = hex
	}
	switch share.ChatBackground {
	case "", "default", "blue", "warm", "gray":
	default:
		return share, errStringTheme("invalid chat background")
	}
	switch share.MessageDensity {
	case "", "compact", "normal", "relaxed":
	default:
		return share, errStringTheme("invalid message density")
	}
	if share.UIScale != 0 && (share.UIScale < 0.8 || share.UIScale > 1.5) {
		return share, errStringTheme("invalid interface scale")
	}
	if share.MessageFontScale != 0 && (share.MessageFontScale < 0.85 || share.MessageFontScale > 1.3) {
		return share, errStringTheme("invalid message font scale")
	}
	return share, nil
}

func errStringTheme(msg string) error {
	return &themeShareError{msg: msg}
}

type themeShareError struct{ msg string }

func (e *themeShareError) Error() string { return e.msg }

func (a *App) exportThemeShare() {
	if a.cfg == nil {
		return
	}
	ctx := a.ctx
	go func() {
		share := themeShareFile{
			Version:          1,
			Mode:             a.cfg.Theme,
			Accent:           a.cfg.Accent,
			ChatBackground:   a.cfg.ChatBackground,
			UIScale:          a.cfg.UIScale,
			MessageFontScale: a.cfg.MessageFontScale,
			MessageDensity:   a.cfg.MessageDensity,
			ReduceAnimations: a.cfg.ReduceAnimations,
			HighContrast:     a.cfg.HighContrast,
		}
		data, err := json.MarshalIndent(share, "", "  ")
		if err != nil {
			ctx.Post(func() { a.toast(i18n.T("settings.themeExportFailed")) })
			return
		}
		path, err := mygo.Dialog.Save(mygo.SaveDialogOptions{
			Title:       i18n.T("settings.exportTheme"),
			DefaultPath: filepath.Join(a.paths.ConfigDir, "theme.graemtheme"),
			Filters: []mygo.FileFilter{{
				Name:       "Graem theme",
				Extensions: []string{"graemtheme", "json"},
				MIMETypes:  []string{"application/json"},
			}},
		})
		if err != nil || path == "" {
			return
		}
		if err := os.WriteFile(path, data, 0o600); err != nil {
			ctx.Post(func() { a.toast(i18n.T("settings.themeExportFailed")) })
			return
		}
		ctx.Post(func() { a.toast(i18n.T("settings.themeExported")) })
	}()
}

func (a *App) importThemeShare() {
	ctx := a.ctx
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Title: i18n.T("settings.importTheme"),
			Filters: []mygo.FileFilter{{
				Name:       "Graem theme",
				Extensions: []string{"graemtheme", "json"},
				MIMETypes:  []string{"application/json"},
			}},
		})
		if err != nil || len(paths) == 0 {
			return
		}
		data, err := os.ReadFile(paths[0])
		if err != nil {
			ctx.Post(func() { a.toast(i18n.T("settings.themeImportFailed")) })
			return
		}
		share, err := parseThemeShare(data)
		if err != nil {
			ctx.Post(func() { a.toast(i18n.T("settings.themeImportFailed")) })
			return
		}
		ctx.Post(func() {
			a.applyThemeShare(share)
			a.toast(i18n.T("settings.themeImported"))
		})
	}()
}

func (a *App) applyThemeShare(share themeShareFile) {
	if a.cfg == nil {
		return
	}
	if share.Mode != "" {
		a.setTheme(share.Mode)
	}
	if share.Accent != "" {
		a.setThemeAccent(share.Accent)
	}
	if share.ChatBackground != "" {
		a.setChatBackground(share.ChatBackground)
	}
	if share.UIScale != 0 {
		a.setUIScale(share.UIScale)
	}
	if share.MessageFontScale != 0 {
		a.setMessageFontScale(share.MessageFontScale)
	}
	if share.MessageDensity != "" {
		a.setMessageDensity(share.MessageDensity)
	}
	a.setReduceAnimations(share.ReduceAnimations)
	a.setHighContrast(share.HighContrast)
}

func (a *App) settingsThemeSharing() {
	ui.Text(i18n.T("settings.themeSharing")).Style(settingsSectionTitle)
	a.settingsOptionRow(i18n.T("settings.exportTheme"), i18n.T("settings.exportThemeHint"), func() {
		ui.Button(i18n.T("settings.themeExport")).Style(s.Height(30)).OnClick(a.exportThemeShare)
	})
	a.settingsOptionRow(i18n.T("settings.importTheme"), i18n.T("settings.importThemeHint"), func() {
		ui.Button(i18n.T("settings.themeImport")).Style(s.Height(30)).OnClick(a.importThemeShare)
	})
}
