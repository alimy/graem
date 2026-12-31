package appui

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/config"
	"github.com/alimy/graem/internal/i18n"
	"github.com/alimy/graem/internal/model"
	graemtg "github.com/alimy/graem/internal/tg"
	"github.com/alimy/graem/internal/theme"
)

type DownloadState uint8

const (
	DownloadRunning DownloadState = iota
	DownloadDone
	DownloadFailed
	DownloadCanceled
)

type DownloadTask struct {
	ID        string
	Name      string
	Peer      model.PeerKey
	MessageID int
	MIME      string
	Location  model.MediaLocation
	Path      string
	Total     int64
	Done      int64
	State     DownloadState
	Err       string
	Sig       *ui.Signal[int]
	cancel    context.CancelFunc
}

func (t *DownloadTask) Touch() {
	if t != nil && t.Sig != nil {
		t.Sig.Update(func(v int) int { return v + 1 })
	}
}

func (a *App) openDownloads() {
	if a.hooks.OpenWindow == nil {
		a.downloadsOpen.Set(true)
		return
	}
	if a.downloadsWin == nil {
		a.downloadsWin = a.hooks.OpenWindow(WindowSpec{
			Title:    config.AppDisplay + " · " + i18n.T("downloads.title"),
			Width:    760,
			Height:   620,
			OnClosed: a.downloadsWindowClosed,
		}, a.downloadsWindowView)
	} else {
		a.downloadsWin.Focus()
	}
}

func (a *App) closeDownloads() {
	a.downloadsOpen.Set(false)
	win := a.downloadsWin
	a.downloadsWin = nil
	if win != nil {
		win.Close()
	}
}

func (a *App) downloadsWindowClosed() {
	a.downloadsWin = nil
	a.downloadsOpen.Set(false)
}

func (a *App) downloadsWindowView() {
	c := ui.Current()
	theme.ApplyAccent(c, a.cfg.Theme, a.cloudAccent())
	a.applyMotion(c)
	c.SetZoom(float32(a.cfg.UIScale))
	ui.Shortcut(0, ui.KeyEscape, a.closeDownloads)
	ui.Column().Style(
		s.Width(s.Fill), s.Height(s.Fill),
		s.Background(s.Palette.Background),
	).Children(func() {
		a.downloadsHeader(true)
		a.downloadsList()
	})
}

func (a *App) downloadsDialog() {
	if a.hooks.OpenWindow != nil {
		return
	}
	ui.Dialog(a.downloadsOpen, func(panel ui.Element) {
		panel.Label(i18n.T("downloads.title"))
		panel.Style(
			s.Width(s.Percent(92)), s.MaxWidth(760),
			s.Height(s.Percent(78)), s.MaxHeight(680),
			s.Padding(0),
		)
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Background)).Children(func() {
			a.downloadsHeader(false)
			a.downloadsList()
		})
	})
}

func (a *App) downloadsHeader(windowed bool) {
	row := ui.Row().Style(
		s.Width(s.Fill), s.Height(theme.HeaderHeight), s.PaddingX(12), s.Gap(8),
		s.Direction(s.Horizontal), s.Align(s.Center),
		s.Background(s.Transparent),
	)
	if windowed {
		row.DragWindow()
	}
	row.Children(func() {
		ui.Text(i18n.T("downloads.title")).Style(
			s.FontSize(16), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text), s.Grow(1),
		)
		ui.Show(func() bool {
			for _, task := range a.downloads.Get() {
				if task != nil && task.State != DownloadRunning {
					return true
				}
			}
			return false
		}, func() {
			ui.Button(i18n.T("downloads.clear")).Style(s.Height(30)).OnClick(a.clearDownloads)
		})
		a.iconButton(iconClose, 32, a.closeDownloads)
	})
}

func (a *App) downloadsList() {
	ui.Show(func() bool { return len(a.downloads.Get()) == 0 }, func() {
		ui.Column().Style(
			s.Width(s.Fill), s.Grow(1), s.MinHeight(0),
			s.Align(s.Center), s.Justify(s.Center),
		).Children(func() {
			ui.Icon(iconDownload).Style(s.Width(34), s.Height(34), s.TextColor(s.Palette.TextMuted))
			ui.Text(i18n.T("downloads.empty")).Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted), s.PaddingTop(8))
		})
	}, func() {
		ui.List(func() []*DownloadTask { return a.downloads.Get() },
			func(task *DownloadTask) string {
				if task == nil {
					return ""
				}
				return task.ID
			},
			func(task *DownloadTask, _ ui.ListRow) {
				a.downloadRow(task)
			}).
			EstimatedRowHeight(108).
			RowStyle(s.Of(s.Width(s.Fill))).
			Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).
			Label(i18n.T("downloads.title"))
	})
}

func (a *App) downloadRow(task *DownloadTask) {
	if task == nil {
		return
	}
	ui.Dynamic(func() {
		task.Sig.Get()
		ui.Column().Style(
			s.Width(s.Fill), s.Padding(12, 14), s.Gap(6),
			s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border),
		).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
				ui.Icon(iconDownload).Style(s.Width(18), s.Height(18), s.TextColor(s.Palette.Accent))
				ui.Text(task.Name).Style(
					s.FontSize(14), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text),
					s.Grow(1), s.SingleLine(true),
				)
				ui.Text(downloadStateLabel(task)).
					Style(s.FontSize(12), s.TextColor(downloadStateColor(task)))
			})
			ui.Text(downloadMetaLabel(a, task)).
				Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
			if task.State == DownloadRunning {
				ui.ProgressBar(downloadProgress(task)).
					Style(s.Width(s.Fill), s.Height(4))
			}
			ui.Show(func() bool { return task.State == DownloadFailed && task.Err != "" }, func() {
				ui.Text(task.Err).Style(
					s.FontSize(11), s.TextColor(s.Palette.Danger), s.MaxLines(2),
				)
			})
			ui.Row().Style(s.Width(s.Fill), s.Justify(s.End), s.Gap(6)).Children(func() {
				switch task.State {
				case DownloadRunning:
					ui.Button(i18n.T("common.cancel")).Style(s.Height(30)).OnClick(func() { a.cancelDownload(task) })
				case DownloadFailed, DownloadCanceled:
					ui.Button(i18n.T("common.retry")).Style(s.Height(30)).OnClick(func() { a.retryDownload(task) })
				case DownloadDone:
					ui.Button(i18n.T("downloads.showInFolder")).Style(s.Height(30)).OnClick(func() { a.revealDownload(task) })
					ui.PrimaryButton(i18n.T("downloads.open")).Style(s.Height(30)).OnClick(func() { a.openDownload(task) })
				}
			})
		})
	})
}

func downloadStateLabel(task *DownloadTask) string {
	switch task.State {
	case DownloadDone:
		return i18n.T("downloads.done")
	case DownloadFailed:
		return i18n.T("downloads.failed")
	case DownloadCanceled:
		return i18n.T("downloads.canceled")
	default:
		if task.Total > 0 {
			return fmt.Sprintf("%d%%", min(100, int(task.Done*100/task.Total)))
		}
		return i18n.T("downloads.downloading")
	}
}

func downloadStateColor(task *DownloadTask) s.Color {
	switch task.State {
	case DownloadFailed:
		return s.Palette.Danger
	case DownloadDone:
		return s.Palette.Success
	default:
		return s.Palette.TextMuted
	}
}

func downloadProgress(task *DownloadTask) float64 {
	if task == nil {
		return 0
	}
	if task.Total > 0 {
		return min(1, float64(task.Done)/float64(task.Total))
	}
	if task.State == DownloadDone {
		return 1
	}
	return 0
}

func downloadMetaLabel(a *App, task *DownloadTask) string {
	parts := make([]string, 0, 2)
	if peer := a.reg.Peer(task.Peer); peer != nil {
		parts = append(parts, peer.DisplayName())
	}
	size := task.Total
	if size == 0 {
		size = task.Done
	}
	if size > 0 {
		parts = append(parts, model.SizeLabel(size))
	}
	return strings.Join(parts, " · ")
}

func (a *App) downloadMedia(m *model.Message) {
	if m == nil || m.Media.Location.Kind == model.LocationNone {
		return
	}
	if messageTTLExpired(m) {
		a.toast(i18n.T("chat.ttlExpired"))
		return
	}
	name := m.Media.FileName
	if name == "" {
		if m.Media.Kind == model.MediaPhoto {
			name = "photo-" + strconv.Itoa(m.ID) + ".jpg"
		} else {
			name = "telegram-file"
		}
	}
	name = filepath.Base(name)
	if name == "" || name == "." || name == string(filepath.Separator) {
		name = "telegram-file"
	}
	dir := filepath.Join(a.paths.DataDir, "downloads")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		a.toast(err.Error())
		return
	}
	a.downloadSeq++
	task := &DownloadTask{
		ID:        strconv.Itoa(a.downloadSeq),
		Name:      name,
		Peer:      m.Peer,
		MessageID: m.ID,
		MIME:      m.Media.MimeType,
		Location:  m.Media.Location,
		Path:      uniqueDownloadPath(dir, name),
		Sig:       ui.NewSignal(0),
	}
	tasks := append([]*DownloadTask(nil), a.downloads.Peek()...)
	a.downloads.Set(append(tasks, task))
	a.startDownload(task)
}

func uniqueDownloadPath(dir, name string) string {
	candidate := filepath.Join(dir, name)
	if _, err := os.Stat(candidate); err != nil {
		return candidate
	}
	ext := filepath.Ext(name)
	base := strings.TrimSuffix(name, ext)
	for i := 1; ; i++ {
		candidate = filepath.Join(dir, fmt.Sprintf("%s (%d)%s", base, i, ext))
		if _, err := os.Stat(candidate); err != nil {
			return candidate
		}
	}
}

func (a *App) startDownload(task *DownloadTask) {
	if task == nil {
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	task.cancel = cancel
	task.State = DownloadRunning
	task.Done = 0
	task.Total = 0
	task.Err = ""
	task.Touch()
	go a.runDownload(ctx, task)
}

func (a *App) runDownload(ctx context.Context, task *DownloadTask) {
	last := time.Now()
	data, err := a.service.DownloadWithProgress(ctx, task.Location, func(done, total int64) {
		now := time.Now()
		if done != total && now.Sub(last) < 200*time.Millisecond {
			return
		}
		last = now
		a.postDownload(func() {
			if task.State != DownloadRunning {
				return
			}
			task.Done, task.Total = done, total
			task.Touch()
		})
	})
	if err != nil {
		a.postDownload(func() {
			task.cancel = nil
			if ctx.Err() != nil {
				task.State = DownloadCanceled
			} else {
				task.State = DownloadFailed
				task.Err = graemtg.FriendlyError(err)
			}
			task.Touch()
		})
		return
	}
	if err := os.WriteFile(task.Path, data, 0o600); err != nil {
		a.postDownload(func() {
			task.cancel = nil
			task.State = DownloadFailed
			task.Err = err.Error()
			task.Touch()
		})
		return
	}
	a.saveFileArchiveEntry(task)
	a.postDownload(func() {
		task.cancel = nil
		task.State = DownloadDone
		task.Done = int64(len(data))
		task.Total = task.Done
		task.Touch()
		a.toast(i18n.T("chat.downloaded") + ": " + task.Path)
	})
}

func (a *App) postDownload(fn func()) {
	if a.ctx != nil {
		a.ctx.Post(fn)
		return
	}
	fn()
}

func (a *App) cancelDownload(task *DownloadTask) {
	if task == nil || task.State != DownloadRunning || task.cancel == nil {
		return
	}
	task.cancel()
}

func (a *App) retryDownload(task *DownloadTask) {
	if task == nil || task.State == DownloadRunning {
		return
	}
	a.startDownload(task)
}

func (a *App) clearDownloads() {
	tasks := a.downloads.Peek()
	out := make([]*DownloadTask, 0, len(tasks))
	for _, task := range tasks {
		if task != nil && task.State == DownloadRunning {
			out = append(out, task)
		}
	}
	a.downloads.Set(out)
}

func (a *App) openDownload(task *DownloadTask) {
	if task != nil {
		_ = mygo.Shell.OpenPath(task.Path)
	}
}

func (a *App) revealDownload(task *DownloadTask) {
	if task != nil {
		mygo.Shell.ShowItemInFolder(task.Path)
	}
}

func (a *App) cancelDownloads() {
	for _, task := range a.downloads.Peek() {
		if task != nil && task.cancel != nil {
			task.cancel()
		}
	}
	a.downloads.Set(nil)
}
