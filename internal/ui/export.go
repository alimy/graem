package appui

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"html"
	"os"
	"path/filepath"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/i18n"
	"github.com/alimy/graem/internal/model"
	graemtg "github.com/alimy/graem/internal/tg"
)

var exportRanges = []string{"all", "7d", "30d", "90d", "custom"}

type exportDocument struct {
	Peer         exportPeer      `json:"peer"`
	ExportedAt   time.Time       `json:"exported_at"`
	Messages     []exportMessage `json:"messages"`
	Participants []exportPerson  `json:"participants"`
}

type exportPeer struct {
	Key   string `json:"key"`
	Title string `json:"title"`
}

type exportPerson struct {
	Name     string `json:"name"`
	Username string `json:"username,omitempty"`
	Phone    string `json:"phone,omitempty"`
}

type exportMessage struct {
	ID      int         `json:"id"`
	Date    time.Time   `json:"date"`
	From    string      `json:"from,omitempty"`
	Out     bool        `json:"out"`
	Service bool        `json:"service,omitempty"`
	Text    string      `json:"text"`
	Media   *exportFile `json:"media,omitempty"`
}

type exportFile struct {
	Kind string `json:"kind"`
	Name string `json:"name,omitempty"`
	File string `json:"file"`
	Mime string `json:"mime,omitempty"`
	Size int64  `json:"size,omitempty"`
}

func (a *App) openExportChat() {
	peer := a.selectedPeer()
	if peer == nil || !a.ready.Get() {
		return
	}
	if !a.service.IsReady() {
		a.toast(i18n.T("auth.connecting"))
		return
	}
	a.exportPeer = peer.Key
	a.exportFormat.Set("html")
	a.exportRange.Set("all")
	a.exportFrom.Set("")
	a.exportTo.Set("")
	a.exportMedia.Set(true)
	a.exportBusy.Set(false)
	a.exportProgress.Set(0)
	a.exportStatus.Set("")
	a.exportErr.Set("")
	a.exportOpen.Set(true)
}

func (a *App) closeExportChat() {
	if a.exportBusy.Peek() {
		return
	}
	a.exportOpen.Set(false)
}

func exportRangeLabel(key string) string {
	return i18n.T("export.range." + key)
}

func exportSince(key string) time.Time {
	switch key {
	case "7d":
		return time.Now().AddDate(0, 0, -7)
	case "30d":
		return time.Now().AddDate(0, 0, -30)
	case "90d":
		return time.Now().AddDate(0, 0, -90)
	default:
		return time.Time{}
	}
}

func parseExportDate(value string) (time.Time, bool) {
	value = strings.TrimSpace(value)
	if value == "" {
		return time.Time{}, true
	}
	t, err := time.ParseInLocation("2006-01-02", value, time.Local)
	return t, err == nil
}

func exportCustomRange(fromText, toText string) (time.Time, time.Time, bool) {
	from, ok := parseExportDate(fromText)
	if !ok {
		return time.Time{}, time.Time{}, false
	}
	to, ok := parseExportDate(toText)
	if !ok {
		return time.Time{}, time.Time{}, false
	}
	if !to.IsZero() {
		to = to.Add(24 * time.Hour)
	}
	if !from.IsZero() && !to.IsZero() && to.Before(from) {
		return time.Time{}, time.Time{}, false
	}
	return from, to, true
}

func (a *App) exportChat() {
	if a.exportBusy.Peek() {
		return
	}
	peer := a.reg.Peer(a.exportPeer)
	if peer == nil {
		return
	}
	format := a.exportFormat.Peek()
	rng := a.exportRange.Peek()
	includeMedia := a.exportMedia.Peek()
	since := exportSince(rng)
	var until time.Time
	if rng == "custom" {
		var ok bool
		since, until, ok = exportCustomRange(a.exportFrom.Peek(), a.exportTo.Peek())
		if !ok {
			a.exportErr.Set(i18n.T("export.dateInvalid"))
			return
		}
	}
	a.exportBusy.Set(true)
	a.exportProgress.Set(0)
	a.exportStatus.Set(i18n.T("export.preparing"))
	a.exportErr.Set("")
	go a.runExport(peer, format, since, until, includeMedia)
}

func (a *App) runExport(peer *model.Peer, format string, since, until time.Time, includeMedia bool) {
	target, err := a.exportTarget(peer)
	if err != nil {
		a.finishExport(err)
		return
	}
	if target == "" {
		a.postExport(func() {
			a.exportBusy.Set(false)
			a.exportStatus.Set("")
		})
		return
	}
	a.postExport(func() { a.exportStatus.Set(i18n.T("export.fetching")) })
	messages, participants, err := a.service.ExportHistory(peer, since)
	if err != nil {
		a.finishExport(err)
		return
	}
	if !until.IsZero() {
		filtered := make([]*model.Message, 0, len(messages))
		for _, m := range messages {
			if m != nil && m.Date.Before(until) {
				filtered = append(filtered, m)
			}
		}
		messages = filtered
	}
	a.postExport(func() { a.exportProgress.Set(15) })

	file, err := os.Create(target)
	if err != nil {
		a.finishExport(err)
		return
	}
	writer := zip.NewWriter(file)
	fail := func(err error) {
		_ = writer.Close()
		_ = file.Close()
		_ = os.Remove(target)
		a.finishExport(err)
	}

	mediaFiles := map[int]*exportFile{}
	if includeMedia {
		items := exportableMedia(messages)
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
		for i, m := range items {
			if ctx.Err() != nil {
				break
			}
			index := i
			a.postExport(func() {
				a.exportStatus.Set(i18n.Tf("export.mediaProgress", index+1, len(items)))
				a.exportProgress.Set(15 + 70*(index+1)/max(len(items), 1))
			})
			data, err := a.service.DownloadWithProgress(ctx, m.Media.Location, nil)
			if err != nil || len(data) == 0 {
				continue
			}
			name := exportMediaName(m)
			entry, err := writer.Create("media/" + name)
			if err != nil {
				cancel()
				fail(err)
				return
			}
			if _, err := entry.Write(data); err != nil {
				cancel()
				fail(err)
				return
			}
			mediaFiles[m.ID] = &exportFile{
				Kind: m.Media.Label(), Name: m.Media.FileName, File: "media/" + name,
				Mime: m.Media.MimeType, Size: int64(len(data)),
			}
		}
		cancel()
	}

	a.postExport(func() {
		a.exportStatus.Set(i18n.T("export.writing"))
		a.exportProgress.Set(90)
	})
	if format == "json" {
		document := buildExportDocument(peer, messages, participants, mediaFiles)
		data, err := json.MarshalIndent(document, "", "  ")
		if err != nil {
			fail(err)
			return
		}
		if err := writeZipFile(writer, "messages.json", append(data, '\n')); err != nil {
			fail(err)
			return
		}
	} else {
		if err := writeZipFile(writer, "messages.html", []byte(buildExportHTML(peer, messages, participants, mediaFiles))); err != nil {
			fail(err)
			return
		}
	}
	if err := writeZipFile(writer, "contacts.csv", buildExportContacts(participants)); err != nil {
		fail(err)
		return
	}
	if err := writer.Close(); err != nil {
		_ = file.Close()
		_ = os.Remove(target)
		a.finishExport(err)
		return
	}
	if err := file.Close(); err != nil {
		_ = os.Remove(target)
		a.finishExport(err)
		return
	}
	a.postExport(func() {
		a.exportBusy.Set(false)
		a.exportProgress.Set(100)
		a.exportStatus.Set("")
		a.exportOpen.Set(false)
		a.toast(i18n.T("export.done") + ": " + target)
	})
}

func (a *App) exportTarget(peer *model.Peer) (string, error) {
	name := safeExportName(peer.DisplayName()) + "-export.zip"
	if a.hooks.SaveFile != nil {
		return a.hooks.SaveFile(i18n.T("export.title"), name)
	}
	dir := filepath.Join(a.paths.DataDir, "exports")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	return filepath.Join(dir, name), nil
}

func (a *App) finishExport(err error) {
	a.postExport(func() {
		a.exportBusy.Set(false)
		a.exportProgress.Set(0)
		a.exportStatus.Set("")
		a.exportErr.Set(graemtg.FriendlyError(err))
	})
}

func (a *App) postExport(fn func()) {
	if a.ctx != nil {
		a.ctx.Post(fn)
		return
	}
	fn()
}

func (a *App) exportDialog() {
	ui.Dialog(a.exportOpen, func(panel ui.Element) {
		panel.Label(i18n.T("export.title"))
		panel.Style(
			s.Width(s.Percent(92)), s.MaxWidth(520),
			s.Padding(20), s.Gap(10),
		)
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Text(i18n.T("export.title")).Style(
				s.FontSize(19), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text), s.Grow(1),
			)
			a.iconButton(iconClose, 32, a.closeExportChat)
		})
		ui.Show(func() bool { return a.exportBusy.Get() }, func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(8), s.Padding(8, 0)).Children(func() {
				ui.Text(func() string { return a.exportStatus.Get() }).
					Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
				ui.ProgressBar(func() float64 { return float64(a.exportProgress.Get()) / 100 }).
					Style(s.Width(s.Fill), s.Height(5))
			})
		}, func() {
			ui.Text(i18n.T("export.format")).Style(settingsSectionTitle)
			a.exportChoiceRow("html", i18n.T("export.format.html"))
			a.exportChoiceRow("json", i18n.T("export.format.json"))
			ui.Row().Style(settingsRowStyle).Children(func() {
				ui.Text(i18n.T("export.range")).Style(settingsLabel)
				ui.Dynamic(func() {
					ui.MenuButton(exportRangeLabel(a.exportRange.Get()), func(m *ui.Menu) {
						styleMenu(m)
						for _, key := range exportRanges {
							value := key
							m.Item(exportRangeLabel(value)).
								Radio(a.exportRange.Get() == value).
								OnClick(func() { a.exportRange.Set(value) })
						}
					})
				})
			})
			ui.Show(func() bool { return a.exportRange.Get() == "custom" }, func() {
				ui.Row().Style(settingsRowStyle).Children(func() {
					ui.Text(i18n.T("export.from")).Style(settingsLabel)
					ui.TextInput(a.exportFrom).
						Placeholder("YYYY-MM-DD").
						Style(profileField).
						Label(i18n.T("export.from"))
				})
				ui.Row().Style(settingsRowStyle).Children(func() {
					ui.Text(i18n.T("export.to")).Style(settingsLabel)
					ui.TextInput(a.exportTo).
						Placeholder("YYYY-MM-DD").
						Style(profileField).
						Label(i18n.T("export.to"))
				})
			})
			ui.Row().Style(settingsRowStyle).Children(func() {
				ui.Text(i18n.T("export.media")).Style(settingsLabel)
				ui.Switch(a.exportMedia, "")
			})
			ui.Show(func() bool { return a.exportErr.Get() != "" }, func() {
				ui.Text(func() string { return a.exportErr.Get() }).Style(profileError)
			})
		})
		ui.Row().Style(s.Width(s.Fill), s.Justify(s.End), s.Gap(8), s.PaddingTop(4)).Children(func() {
			ui.Show(func() bool { return !a.exportBusy.Get() }, func() {
				ui.Button(i18n.T("common.cancel")).OnClick(a.closeExportChat)
				ui.PrimaryButton(i18n.T("export.start")).OnClick(a.exportChat)
			})
		})
	})
}

func (a *App) exportChoiceRow(key, label string) {
	ui.Row().Style(settingsRowStyle, s.Cursor(s.CursorPointer), s.Hover(s.Background(s.Palette.SurfaceHover))).Children(func() {
		ui.Text(label).Style(settingsLabel)
		ui.Show(func() bool { return a.exportFormat.Get() == key }, func() {
			ui.Icon(iconCheck).Style(s.Width(17), s.Height(17), s.TextColor(s.Palette.Accent))
		})
	}).OnClick(func() { a.exportFormat.Set(key) })
}

func exportableMedia(messages []*model.Message) []*model.Message {
	out := make([]*model.Message, 0, len(messages))
	for _, m := range messages {
		if m == nil || m.Media.Location.Kind == model.LocationNone {
			continue
		}
		switch m.Media.Kind {
		case model.MediaPhoto, model.MediaVideo, model.MediaVoice, model.MediaAudio, model.MediaSticker, model.MediaGif, model.MediaFile:
			out = append(out, m)
		}
	}
	return out
}

func exportMediaName(m *model.Message) string {
	name := m.Media.FileName
	if name == "" {
		switch m.Media.Kind {
		case model.MediaPhoto:
			name = fmt.Sprintf("photo-%d.jpg", m.ID)
		case model.MediaVideo:
			name = fmt.Sprintf("video-%d.mp4", m.ID)
		case model.MediaVoice:
			name = fmt.Sprintf("voice-%d.ogg", m.ID)
		case model.MediaAudio:
			name = fmt.Sprintf("audio-%d.mp3", m.ID)
		case model.MediaSticker:
			name = fmt.Sprintf("sticker-%d.tgs", m.ID)
		case model.MediaGif:
			name = fmt.Sprintf("animation-%d.mp4", m.ID)
		default:
			name = fmt.Sprintf("file-%d", m.ID)
		}
	}
	name = filepath.Base(name)
	if name == "" || name == "." || name == string(filepath.Separator) {
		name = fmt.Sprintf("file-%d", m.ID)
	}
	return fmt.Sprintf("%d-%s", m.ID, name)
}

func safeExportName(name string) string {
	name = strings.TrimSpace(name)
	name = strings.Map(func(r rune) rune {
		switch r {
		case '/', '\\', ':', '*', '?', '"', '<', '>', '|':
			return '_'
		}
		return r
	}, name)
	if name == "" {
		return "chat"
	}
	return name
}

func writeZipFile(writer *zip.Writer, name string, data []byte) error {
	entry, err := writer.Create(name)
	if err != nil {
		return err
	}
	_, err = entry.Write(data)
	return err
}

func buildExportDocument(peer *model.Peer, messages []*model.Message, participants []*model.Peer, files map[int]*exportFile) exportDocument {
	document := exportDocument{
		Peer:       exportPeer{Key: string(peer.Key), Title: peer.DisplayName()},
		ExportedAt: time.Now(),
		Messages:   make([]exportMessage, 0, len(messages)),
	}
	names := exportNames(peer, participants)
	for _, person := range participants {
		document.Participants = append(document.Participants, exportPerson{
			Name: person.DisplayName(), Username: person.Username, Phone: person.Phone,
		})
	}
	for _, m := range messages {
		if m == nil {
			continue
		}
		text := m.Text
		if m.Service && m.ServiceText != "" {
			text = m.ServiceText
		}
		document.Messages = append(document.Messages, exportMessage{
			ID: m.ID, Date: m.Date, From: names[m.From], Out: m.Out,
			Service: m.Service, Text: text, Media: files[m.ID],
		})
	}
	return document
}

func buildExportHTML(peer *model.Peer, messages []*model.Message, participants []*model.Peer, files map[int]*exportFile) string {
	var out strings.Builder
	names := exportNames(peer, participants)
	out.WriteString("<!DOCTYPE html><html><head><meta charset=\"utf-8\"><title>")
	out.WriteString(html.EscapeString(peer.DisplayName()))
	out.WriteString("</title><style>body{font-family:sans-serif;max-width:820px;margin:2em auto;padding:0 1em;background:#f4f4f5;color:#111}.msg{margin:.5em 0;padding:.6em .8em;border-radius:10px;background:#fff}.out{background:#dcf8c6}.meta{font-size:.8em;color:#666}.text{white-space:pre-wrap;margin-top:.2em}.media{margin-top:.3em;font-size:.9em}code{background:#eee;padding:.1em .3em;border-radius:4px}</style></head><body>")
	out.WriteString("<h1>")
	out.WriteString(html.EscapeString(peer.DisplayName()))
	out.WriteString("</h1><p class=\"meta\">Exported ")
	out.WriteString(time.Now().Format("2006-01-02 15:04:05"))
	out.WriteString(" · ")
	out.WriteString(fmt.Sprintf("%d messages", len(messages)))
	out.WriteString("</p>")
	for _, m := range messages {
		if m == nil {
			continue
		}
		out.WriteString("<div class=\"msg")
		if m.Out {
			out.WriteString(" out")
		}
		out.WriteString("\"><div class=\"meta\">")
		if name := names[m.From]; name != "" {
			out.WriteString(html.EscapeString(name))
			out.WriteString(" · ")
		}
		out.WriteString(m.Date.Format("2006-01-02 15:04:05"))
		out.WriteString("</div><div class=\"text\">")
		text := m.Text
		if m.Service {
			text = "[" + m.ServiceText + "]"
		}
		text = strings.ReplaceAll(html.EscapeString(text), "\n", "<br>")
		out.WriteString(text)
		out.WriteString("</div>")
		if file := files[m.ID]; file != nil {
			out.WriteString("<div class=\"media\"><a href=\"")
			out.WriteString(html.EscapeString(file.File))
			out.WriteString("\">")
			out.WriteString(html.EscapeString(file.Name))
			if file.Name == "" {
				out.WriteString(file.Kind)
			}
			out.WriteString("</a></div>")
		}
		out.WriteString("</div>")
	}
	out.WriteString("</body></html>")
	return out.String()
}

func buildExportContacts(participants []*model.Peer) []byte {
	var buf bytes.Buffer
	writer := csv.NewWriter(&buf)
	_ = writer.Write([]string{"name", "username", "phone"})
	for _, person := range participants {
		_ = writer.Write([]string{person.DisplayName(), person.Username, person.Phone})
	}
	writer.Flush()
	return buf.Bytes()
}

func exportNames(peer *model.Peer, participants []*model.Peer) map[model.PeerKey]string {
	names := make(map[model.PeerKey]string, len(participants)+1)
	if peer != nil {
		names[peer.Key] = peer.DisplayName()
	}
	for _, person := range participants {
		if person != nil {
			names[person.Key] = person.DisplayName()
		}
	}
	return names
}
