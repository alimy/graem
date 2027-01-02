package appui

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/i18n"
)

func (a *App) settingsCalls() {
	ui.Text(i18n.T("settings.calls")).Style(settingsTitle)
	ui.Text(i18n.T("settings.callsHint")).Style(settingsPageNote)
	ui.Text(i18n.T("settings.calls.audio")).Style(settingsSectionTitle)
	ui.Row().Style(settingsRowStyle).Children(func() {
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
			ui.Text(i18n.T("settings.calls.volume")).Style(settingsLabel)
		})
		ui.Dynamic(func() {
			ui.MenuButton(fmt.Sprintf("%d%%", int(a.callVolume.Get()*100+0.5)), func(m *ui.Menu) {
				styleMenu(m)
				for _, value := range []float64{0, 0.25, 0.5, 0.75, 1} {
					value := value
					m.Item(fmt.Sprintf("%d%%", int(value*100+0.5))).
						Radio(a.callVolume.Peek() == value).
						OnClick(func() { a.setCallVolume(value) })
				}
			}).Label(i18n.T("settings.calls.volume"))
		})
	})
	ui.Watch(func() bool { return a.callRingtone.Get() }, func(v, prev bool) {
		if v != prev {
			a.setCallRingtone(v)
		}
	})
	a.settingsOptionRow(i18n.T("settings.calls.ringtone"), i18n.T("settings.calls.ringtoneHint"), func() {
		ui.Switch(a.callRingtone, "")
	})
	a.settingsOptionRow(i18n.T("settings.calls.ringtoneFile"), "", func() {
		ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
			ui.Button(i18n.T("settings.calls.ringtoneChoose")).Style(s.Height(28), s.FontSize(11)).
				OnClick(a.chooseCallRingtoneFile)
			if a.callRingtoneFile.Get() != "" {
				ui.Button(i18n.T("settings.calls.ringtoneDefault")).Style(s.Height(28), s.FontSize(11)).
					OnClick(func() { a.setCallRingtoneFile("") })
			}
		})
	})
	ui.Watch(func() bool { return a.callNoiseSuppression.Get() }, func(v, prev bool) {
		if v != prev {
			a.setCallNoiseSuppression(v)
		}
	})
	a.settingsOptionRow(i18n.T("settings.calls.noise"), i18n.T("settings.calls.noiseHint"), func() {
		ui.Switch(a.callNoiseSuppression, "")
	})
	ui.Text(i18n.T("settings.calls.devices")).Style(settingsSectionTitle)
	a.settingsValueRow(i18n.T("settings.calls.output"), i18n.T("settings.calls.systemDefault"))
	a.settingsValueRow(i18n.T("settings.calls.input"), i18n.T("settings.calls.systemDefault"))
	a.settingsValueRow(i18n.T("settings.calls.camera"), i18n.T("settings.calls.systemDefault"))
}

func (a *App) chooseCallRingtoneFile() {
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Title: i18n.T("settings.calls.ringtoneChoose"),
			Filters: []mygo.FileFilter{{
				Name:       i18n.T("settings.calls.ringtoneFile"),
				Extensions: []string{"wav", "mp3", "ogg", "flac", "m4a", "aac", "aiff"},
				MIMETypes:  []string{"audio/*"},
			}},
		})
		if err != nil || len(paths) == 0 {
			return
		}
		a.postUI(func() { a.setCallRingtoneFile(strings.TrimSpace(paths[0])) })
	}()
}

func (a *App) setCallRingtoneFile(path string) {
	path = strings.TrimSpace(path)
	a.callRingtoneFile.Set(path)
	if a.cfg != nil {
		a.cfg.CallRingtoneFile = path
	}
	if a.hooks.SaveConfig != nil {
		_ = a.hooks.SaveConfig()
	}
	a.updateCallRing()
}
