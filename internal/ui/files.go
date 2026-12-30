package appui

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/config"
	"github.com/alimy/graem/internal/i18n"
	"github.com/alimy/graem/internal/model"
	"github.com/alimy/graem/internal/theme"
)

const fileArchiveSuffix = ".graem.json"

type FileArchiveEntry struct {
	Path      string        `json:"-"`
	Name      string        `json:"name"`
	Peer      model.PeerKey `json:"peer,omitempty"`
	PeerName  string        `json:"peer_name,omitempty"`
	MessageID int           `json:"message_id,omitempty"`
	MIME      string        `json:"mime,omitempty"`
	Size      int64         `json:"size"`
	SavedAt   time.Time     `json:"saved_at"`
}

func (a *App) saveFileArchiveEntry(task *DownloadTask) {
	if task == nil || task.Path == "" {
		return
	}
	entry := FileArchiveEntry{
		Name: task.Name, Peer: task.Peer, MessageID: task.MessageID,
		MIME: task.MIME, Size: task.Done, SavedAt: time.Now(),
	}
	if peer := a.reg.Peer(task.Peer); peer != nil {
		entry.PeerName = peer.DisplayName()
	}
	if entry.Size == 0 {
		if info, err := os.Stat(task.Path); err == nil {
			entry.Size = info.Size()
		}
	}
	data, err := json.MarshalIndent(entry, "", "  ")
	if err != nil {
		return
	}
	_ = os.WriteFile(task.Path+fileArchiveSuffix, append(data, '\n'), 0o600)
	a.postUI(func() {
		if a.filesOpen.Peek() || a.filesWin != nil {
			a.loadFileArchive()
		}
	})
}

func (a *App) openFileArchive() {
	a.loadFileArchive()
	if a.hooks.OpenWindow == nil {
		a.filesOpen.Set(true)
		return
	}
	if a.filesWin == nil {
		a.filesWin = a.hooks.OpenWindow(WindowSpec{
			Title:    config.AppDisplay + " · " + i18n.T("files.title"),
			Width:    820,
			Height:   640,
			OnClosed: a.filesWindowClosed,
		}, a.filesWindowView)
	} else {
		a.filesWin.Focus()
	}
}

func (a *App) closeFileArchive() {
	a.filesOpen.Set(false)
	win := a.filesWin
	a.filesWin = nil
	if win != nil {
		win.Close()
	}
}

func (a *App) filesWindowClosed() {
	a.filesWin = nil
	a.filesOpen.Set(false)
}

func (a *App) filesWindowView() {
	c := ui.Current()
	theme.ApplyAccent(c, a.cfg.Theme, a.cloudAccent())
	a.applyMotion(c)
	c.SetZoom(float32(a.cfg.UIScale))
	ui.Shortcut(0, ui.KeyEscape, a.closeFileArchive)
	ui.Column().Style(
		s.Width(s.Fill), s.Height(s.Fill),
		s.Background(s.Palette.Background),
	).Children(func() {
		a.auxWindowTitleBar(i18n.T("files.title"), a.closeFileArchive)
		a.filesSummary()
		a.filesList()
	})
}

func (a *App) filesDialog() {
	if a.hooks.OpenWindow != nil {
		return
	}
	ui.Dialog(a.filesOpen, func(panel ui.Element) {
		panel.Label(i18n.T("files.title"))
		panel.Style(
			s.Width(s.Percent(92)), s.MaxWidth(820),
			s.Height(s.Percent(80)), s.MaxHeight(680),
			s.Padding(0),
		)
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Background)).Children(func() {
			ui.Row().Style(
				s.Width(s.Fill), s.Height(theme.HeaderHeight), s.PaddingX(12), s.Gap(8),
				s.Align(s.Center),
			).Children(func() {
				ui.Text(i18n.T("files.title")).Style(
					s.FontSize(16), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text), s.Grow(1),
				)
				a.iconButton(iconClose, 32, a.closeFileArchive)
			})
			a.filesSummary()
			a.filesList()
		})
	})
}

func (a *App) filesSummary() {
	entries := a.fileArchive.Get()
	var total int64
	for _, entry := range entries {
		total += entry.Size
	}
	ui.Row().Style(
		s.Width(s.Fill), s.Padding(10, 16), s.Align(s.Center), s.Gap(10),
	).Children(func() {
		ui.Text(func() string {
			return i18n.Tf("files.summary", len(a.fileArchive.Get()), model.SizeLabel(total))
		}).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.Grow(1))
		ui.Button(i18n.T("files.openFolder")).Style(s.Height(30)).OnClick(a.openDownloadsFolder)
	})
}

func (a *App) filesList() {
	ui.Dynamic(func() {
		entries := a.fileArchive.Get()
		if len(entries) == 0 {
			ui.Column().Style(
				s.Width(s.Fill), s.Grow(1), s.MinHeight(0),
				s.Align(s.Center), s.Justify(s.Center), s.Gap(8),
			).Children(func() {
				ui.Icon(iconDownload).Style(s.Width(34), s.Height(34), s.TextColor(s.Palette.TextMuted))
				ui.Text(i18n.T("files.empty")).Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
			})
			return
		}
		groups := groupFileArchive(entries)
		ui.ScrollView().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(0, 16, 16, 16), s.Gap(6)).Children(func() {
				for _, group := range groups {
					ui.Text(group.name).Style(settingsSectionTitle)
					for _, entry := range group.entries {
						a.fileArchiveRow(entry)
					}
				}
			})
		})
	})
}

type fileArchiveGroup struct {
	name    string
	entries []*FileArchiveEntry
}

func groupFileArchive(entries []*FileArchiveEntry) []fileArchiveGroup {
	byName := map[string][]*FileArchiveEntry{}
	for _, entry := range entries {
		if entry == nil {
			continue
		}
		name := entry.PeerName
		if name == "" {
			name = i18n.T("files.other")
		}
		byName[name] = append(byName[name], entry)
	}
	names := make([]string, 0, len(byName))
	for name := range byName {
		names = append(names, name)
	}
	sort.Strings(names)
	groups := make([]fileArchiveGroup, 0, len(names))
	for _, name := range names {
		groups = append(groups, fileArchiveGroup{name: name, entries: byName[name]})
	}
	return groups
}

func (a *App) fileArchiveRow(entry *FileArchiveEntry) {
	if entry == nil {
		return
	}
	ui.Row().Style(
		s.Width(s.Fill), s.MinHeight(52), s.Padding(6, 10), s.Gap(10),
		s.Align(s.Center), s.Radius(8),
		s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border),
	).Children(func() {
		ui.Icon(iconDownload).Style(s.Width(18), s.Height(18), s.TextColor(s.Palette.Accent))
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
			ui.Text(entry.Name).Style(
				s.FontSize(13), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text), s.SingleLine(true),
			)
			meta := model.SizeLabel(entry.Size)
			if !entry.SavedAt.IsZero() {
				meta += " · " + i18n.DateLabel(entry.SavedAt, time.Now())
			}
			ui.Text(meta).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
		})
		ui.Button(i18n.T("files.show")).Style(s.Height(28)).OnClick(func() { a.revealArchiveEntry(entry) })
		ui.Button(i18n.T("files.open")).Style(s.Height(28)).OnClick(func() { a.openArchiveEntry(entry) })
		a.iconButton(iconClose, 28, func() { a.deleteArchiveEntry(entry) })
	})
}

func (a *App) openArchiveEntry(entry *FileArchiveEntry) {
	if entry != nil {
		_ = mygo.Shell.OpenPath(entry.Path)
	}
}

func (a *App) revealArchiveEntry(entry *FileArchiveEntry) {
	if entry != nil {
		mygo.Shell.ShowItemInFolder(entry.Path)
	}
}

func (a *App) deleteArchiveEntry(entry *FileArchiveEntry) {
	if entry == nil {
		return
	}
	entries := a.fileArchive.Peek()
	out := make([]*FileArchiveEntry, 0, len(entries))
	for _, candidate := range entries {
		if candidate != nil && candidate.Path != entry.Path {
			out = append(out, candidate)
		}
	}
	a.fileArchive.Set(out)
	a.toast(i18n.T("files.deleted"))
	path := entry.Path
	go func() {
		_ = os.Remove(path)
		_ = os.Remove(path + fileArchiveSuffix)
	}()
}

func (a *App) openDownloadsFolder() {
	dir := filepath.Join(a.paths.DataDir, "downloads")
	go func() {
		err := os.MkdirAll(dir, 0o700)
		a.postUI(func() {
			if err != nil {
				a.toast(err.Error())
				return
			}
			_ = mygo.Shell.OpenPath(dir)
		})
	}()
}

func (a *App) loadFileArchive() {
	dir := filepath.Join(a.paths.DataDir, "downloads")
	go func() {
		entries := scanFileArchive(dir)
		post := func(fn func()) {
			if a.ctx != nil {
				a.ctx.Post(fn)
				return
			}
			fn()
		}
		post(func() { a.fileArchive.Set(entries) })
	}()
}

func scanFileArchive(dir string) []*FileArchiveEntry {
	items, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	entries := make([]*FileArchiveEntry, 0, len(items))
	for _, item := range items {
		if item.IsDir() {
			continue
		}
		name := item.Name()
		if strings.HasSuffix(name, fileArchiveSuffix) || strings.HasSuffix(name, ".tmp") {
			continue
		}
		path := filepath.Join(dir, name)
		info, err := item.Info()
		if err != nil {
			continue
		}
		entry := &FileArchiveEntry{
			Path: path, Name: name, Size: info.Size(), SavedAt: info.ModTime(),
		}
		if data, err := os.ReadFile(path + fileArchiveSuffix); err == nil {
			var meta FileArchiveEntry
			if json.Unmarshal(data, &meta) == nil {
				meta.Path = path
				meta.Name = name
				if meta.Size == 0 {
					meta.Size = info.Size()
				}
				entry = &meta
			}
		}
		entries = append(entries, entry)
	}
	sort.SliceStable(entries, func(i, j int) bool {
		return entries[i].SavedAt.After(entries[j].SavedAt)
	})
	return entries
}
