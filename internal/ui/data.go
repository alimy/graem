package appui

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/i18n"
	"github.com/alimy/graem/internal/model"
)

func (a *App) settingsData() {
	ui.Text(i18n.T("settings.data")).Style(settingsTitle)
	ui.Text(i18n.T("settings.storage")).Style(settingsSectionTitle)
	ui.Row().Style(settingsRowStyle).Children(func() {
		ui.Icon(iconArchive).Style(s.Width(20), s.Height(20), s.TextColor(s.Palette.TextMuted))
		ui.Column().Style(s.Grow(1), s.Gap(2), s.MinWidth(0)).Children(func() {
			ui.Text(i18n.T("settings.mediaCache")).Style(s.FontSize(14), s.TextColor(s.Palette.Text), s.SingleLine(true))
			ui.Text(func() string {
				if a.cacheScanning.Get() {
					return i18n.T("settings.cacheScanning")
				}
				return fmt.Sprintf("%s · %s",
					model.SizeLabel(a.cacheMediaBytes.Get()),
					i18n.Tf("settings.cacheFiles", a.cacheMediaFiles.Get()),
				)
			}).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
		})
		ui.Button(i18n.T("settings.clearMedia")).Style(s.Height(32)).OnClick(func() {
			a.confirmAction(
				i18n.T("settings.clearMediaConfirm"),
				i18n.T("settings.clearMediaDetail"),
				i18n.T("common.clear"),
				a.clearMediaCache,
			)
		})
	})
	ui.Row().Style(settingsRowStyle).Children(func() {
		ui.Icon(iconChart).Style(s.Width(20), s.Height(20), s.TextColor(s.Palette.TextMuted))
		ui.Column().Style(s.Grow(1), s.Gap(2), s.MinWidth(0)).Children(func() {
			ui.Text(i18n.T("settings.dbCache")).Style(s.FontSize(14), s.TextColor(s.Palette.Text), s.SingleLine(true))
			ui.Text(func() string {
				if a.cacheScanning.Get() {
					return i18n.T("settings.cacheScanning")
				}
				return model.SizeLabel(a.cacheDBBytes.Get())
			}).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
		})
		ui.Button(i18n.T("settings.cacheRefresh")).Style(s.Height(32)).OnClick(a.refreshCacheStats)
		ui.Button(i18n.T("settings.compact")).Style(s.Height(32)).OnClick(a.compactDatabase)
	})
	ui.Text(i18n.T("settings.clearMediaHint")).Style(
		s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.MaxWidth(560), s.Padding(8, 12),
	)
	a.settingsValueRow(i18n.T("settings.mediaPath"), a.paths.MediaDir)
}

func (a *App) refreshCacheStats() {
	if a.cacheScanning.Peek() {
		return
	}
	a.cacheScanning.Set(true)
	if a.media == nil {
		a.cacheScanning.Set(false)
		return
	}
	mediaStore := a.media
	store := a.hooks.Store
	go func() {
		files, bytes, _ := mediaStore.Stats()
		var dbBytes int64
		if store != nil {
			dbBytes = store.DatabaseSize()
		}
		a.postUI(func() {
			a.cacheStatsLoaded = true
			a.cacheScanning.Set(false)
			a.cacheMediaFiles.Set(files)
			a.cacheMediaBytes.Set(bytes)
			a.cacheDBBytes.Set(dbBytes)
		})
	}()
}

func (a *App) compactDatabase() {
	if a.cacheScanning.Peek() {
		return
	}
	a.cacheScanning.Set(true)
	store := a.hooks.Store
	mediaStore := a.media
	go func() {
		var compactErr error
		if store != nil {
			compactErr = store.CompactDatabase()
		}
		var files int
		var bytes, dbBytes int64
		if mediaStore != nil {
			files, bytes, _ = mediaStore.Stats()
		}
		if store != nil {
			dbBytes = store.DatabaseSize()
		}
		a.postUI(func() {
			a.cacheStatsLoaded = true
			a.cacheScanning.Set(false)
			a.cacheMediaFiles.Set(files)
			a.cacheMediaBytes.Set(bytes)
			a.cacheDBBytes.Set(dbBytes)
			if compactErr != nil {
				a.toast(i18n.T("settings.compactFailed"))
				return
			}
			a.toast(i18n.T("settings.compacted"))
		})
	}()
}

func (a *App) clearMediaCache() {
	if a.media == nil {
		return
	}
	a.cacheScanning.Set(true)
	mediaStore := a.media
	store := a.hooks.Store
	go func() {
		err := mediaStore.Clear()
		files, bytes, _ := mediaStore.Stats()
		var dbBytes int64
		if store != nil {
			dbBytes = store.DatabaseSize()
		}
		a.postUI(func() {
			a.cacheStatsLoaded = true
			a.cacheScanning.Set(false)
			a.cacheMediaFiles.Set(files)
			a.cacheMediaBytes.Set(bytes)
			a.cacheDBBytes.Set(dbBytes)
			if err != nil {
				a.toast(i18n.T("settings.clearMediaFailed"))
				return
			}
			a.toast(i18n.T("settings.mediaCleared"))
		})
	}()
}
