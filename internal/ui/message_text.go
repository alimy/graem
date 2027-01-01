package appui

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/alimy/graem/internal/i18n"
	"github.com/alimy/graem/internal/model"
	"github.com/alimy/graem/internal/theme"
	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (a *App) messageText(m *model.Message, ink, link s.Color) {
	highlight := ""
	if m.Peer == a.highlightPeer.Get() {
		highlight = a.highlightQuery.Get()
	}
	ui.RichText(func() {
		a.textRuns(m, m.Text, m.Entities, ink, link, highlight)
	}).Selectable().Style(
		s.FontSize(func() float32 { return 13 * float32(a.messageFontScale.Get()) }),
		s.LineHeight(1.32), s.TextColor(ink),
	)
}

func (a *App) textRuns(m *model.Message, text string, entities []model.Entity, ink, link s.Color, highlight string) {
	if text == "" {
		return
	}
	if len(entities) == 0 && highlight == "" {
		ui.Text(text)
		return
	}
	bounds := []int{0, len(text)}
	var matches []int
	if highlight != "" {
		lowerText, lowerQuery := strings.ToLower(text), strings.ToLower(highlight)
		for from := 0; lowerQuery != "" && from < len(lowerText); {
			index := strings.Index(lowerText[from:], lowerQuery)
			if index < 0 {
				break
			}
			index += from
			end := index + len(lowerQuery)
			if end > len(text) {
				break
			}
			matches = append(matches, index, end)
			bounds = append(bounds, index, end)
			from = end
		}
	}
	converted := make([]model.Entity, 0, len(entities))
	for _, e := range entities {
		start := utf16ToByte(text, e.Offset)
		end := utf16ToByte(text, e.Offset+e.Length)
		if start < 0 || end <= start || end > len(text) {
			continue
		}
		e.Offset, e.Length = start, end
		converted = append(converted, e)
		bounds = append(bounds, start, end)
	}
	sort.Ints(bounds)
	uniq := bounds[:0]
	for _, b := range bounds {
		if len(uniq) == 0 || uniq[len(uniq)-1] != b {
			uniq = append(uniq, b)
		}
	}
	sort.SliceStable(converted, func(i, j int) bool {
		if converted[i].Offset != converted[j].Offset {
			return converted[i].Offset < converted[j].Offset
		}
		return converted[i].Length < converted[j].Length
	})
	active := make([]model.Entity, 0, 8)
	nextEntity := 0
	for i := 0; i+1 < len(uniq); i++ {
		start, end := uniq[i], uniq[i+1]
		if start >= end {
			continue
		}
		kept := active[:0]
		for _, e := range active {
			if e.Offset+e.Length > start {
				kept = append(kept, e)
			}
		}
		active = kept
		for nextEntity < len(converted) && converted[nextEntity].Offset <= start {
			e := converted[nextEntity]
			nextEntity++
			if e.Offset+e.Length > start {
				active = append(active, e)
			}
		}
		chunk := text[start:end]
		var (
			bold, italic, underline, strike, code, spoiler bool
			isLink, mention, hashtag, email, phone         bool
			linkURL                                        string
			mentionUserID                                  int64
			customEmojiID                                  int64
		)
		for _, e := range active {
			switch e.Kind {
			case model.EntityBold:
				bold = true
			case model.EntityItalic:
				italic = true
			case model.EntityUnderline:
				underline = true
			case model.EntityStrike:
				strike = true
			case model.EntityCode, model.EntityPre:
				code = true
			case model.EntityBlockquote:
				italic = true
			case model.EntitySpoiler:
				spoiler = true
			case model.EntityLink:
				isLink = true
				linkURL = e.URL
			case model.EntityMention:
				mention = true
				mentionUserID = e.UserID
			case model.EntityHashtag:
				hashtag = true
			case model.EntityEmail:
				email = true
			case model.EntityPhone:
				phone = true
			case model.EntityCustomEmoji:
				customEmojiID = e.UserID
			}
		}
		st := s.Of()
		if bold {
			st = s.Of(st, s.FontWeight(s.Bold))
		}
		if italic {
			st = s.Of(st, s.Italic(true))
		}
		if underline {
			st = s.Of(st, s.Underline(true))
		}
		if strike {
			st = s.Of(st, s.Strikethrough(true))
		}
		if code {
			st = s.Of(st, s.Font("monospace"), s.TextBackground(ink.Alpha(0.07)), s.FontSize(12))
		}
		hiddenSpoiler := spoiler && (m == nil || !m.SpoilersRevealed)
		if hiddenSpoiler {
			st = s.Of(st, s.TextColor(s.Palette.TextMuted), s.TextBackground(ink.Alpha(0.1)), s.Cursor(s.CursorPointer))
		}
		highlighted := false
		for j := 0; j+1 < len(matches); j += 2 {
			if matches[j] <= start && matches[j+1] >= end {
				highlighted = true
				break
			}
		}
		if highlighted {
			st = s.Of(st, s.TextBackground(theme.SearchHighlight))
		}
		revealSpoiler := func(el ui.Element) ui.Element {
			if hiddenSpoiler && m != nil {
				el.Label(i18n.T("chat.spoilerHint")).Tooltip(i18n.T("chat.spoilerHint")).Role(ui.RoleButton).
					OnClick(func() { m.SpoilersRevealed = true; m.Touch() })
			}
			return el
		}
		if customEmojiID != 0 {
			a.inlineCustomEmoji(customEmojiID, chunk, highlighted)
		} else if isLink || linkURL != "" {
			target := linkURL
			if target == "" {
				target = chunk
			}
			el := ui.Link(chunk, target)
			if hiddenSpoiler && m != nil {
				el.Style(st, s.Underline(true))
				revealSpoiler(el)
			} else {
				el.Style(st, s.TextColor(link), s.Underline(true))
				el.OnClick(func() { a.openLink(target) })
			}
		} else if email {
			target := "mailto:" + chunk
			el := ui.Link(chunk, target)
			if hiddenSpoiler && m != nil {
				el.Style(st, s.Underline(true))
				revealSpoiler(el)
			} else {
				el.Style(st, s.TextColor(link), s.Underline(true))
				el.OnClick(func() { a.openLink(target) })
			}
		} else if phone {
			target := "tel:" + chunk
			el := ui.Link(chunk, target)
			if hiddenSpoiler && m != nil {
				el.Style(st, s.Underline(true))
				revealSpoiler(el)
			} else {
				el.Style(st, s.TextColor(link), s.Underline(true))
				el.OnClick(func() { a.openLink(target) })
			}
		} else if mention {
			target := ""
			if mentionUserID != 0 {
				target = "tg://user?id=" + fmt.Sprint(mentionUserID)
			} else if strings.HasPrefix(chunk, "@") {
				target = "https://t.me/" + strings.TrimPrefix(chunk, "@")
			}
			el := ui.Link(chunk, target)
			if hiddenSpoiler && m != nil {
				el.Style(st)
				revealSpoiler(el)
			} else {
				el.Style(st, s.TextColor(link))
				userID := mentionUserID
				el.OnClick(func() { a.openMention(chunk, userID) })
			}
		} else if hashtag {
			el := ui.Link(chunk, "")
			if hiddenSpoiler && m != nil {
				el.Style(st)
				revealSpoiler(el)
			} else {
				el.Style(st, s.TextColor(link))
				text := chunk
				el.OnClick(func() { a.openHashtagSearch(text) })
			}
		} else {
			el := ui.Text(chunk).Style(st)
			revealSpoiler(el)
		}
	}
}

func (a *App) inlineCustomEmoji(documentID int64, fallback string, highlighted bool) {
	box := ui.Box().Style(
		s.Width(18), s.Height(18), s.Radius(3),
		s.Align(s.Center), s.Justify(s.Center),
	).Label(fallback)
	if highlighted {
		box.Style(s.Background(theme.SearchHighlight))
	}
	box.Children(func() {
		a.reactionEmojiView(model.MessageReaction{DocumentID: documentID, Emoji: fallback}, 18)
	})
}

func utf16ToByte(s string, u16 int) int {
	if u16 <= 0 {
		return 0
	}
	units := 0
	for i, r := range s {
		if units >= u16 {
			return i
		}
		if r > 0xFFFF {
			units += 2
		} else {
			units++
		}
	}
	return len(s)
}

func (a *App) messageButtons(m *model.Message, ink, link s.Color) {
	ui.Column().Style(s.Width(s.Fill), s.Gap(4), s.PaddingTop(4)).Children(func() {
		for _, row := range m.Buttons {
			row := row
			ui.Row().Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
				for _, button := range row {
					button := button
					el := ui.Button(button.Text).Style(
						s.Grow(1), s.Height(28), s.MinWidth(0), s.Radius(6),
						s.FontSize(12),
					)
					el.OnClick(func() { a.pressMessageButton(m, button) })
				}
			})
		}
	})
}

func (a *App) pressMessageButton(m *model.Message, button model.MessageButton) {
	if button.CopyText != "" {
		a.ctx.WriteClipboard(button.CopyText)
		a.toast(i18n.T("contacts.copied"))
		return
	}
	if button.SendText != "" {
		peer := a.reg.Peer(m.Peer)
		if peer == nil || a.service == nil {
			return
		}
		a.service.SendText(peer, button.SendText, m.ID, a.topicIDFor(peer))
		return
	}
	if button.WebApp && button.URL != "" {
		a.openWebApp(button.URL)
		return
	}
	if button.URL != "" {
		a.openLink(button.URL)
		return
	}
	if len(button.Callback) == 0 || m.ID <= 0 || a.service == nil {
		return
	}
	peer := a.reg.Peer(m.Peer)
	if peer == nil {
		return
	}
	msgID := m.ID
	data := append([]byte(nil), button.Callback...)
	go func() {
		message, url, err := a.service.PressBotButton(peer, msgID, data)
		a.postUI(func() {
			if err != nil {
				a.toast(i18n.T("contacts.reportFailed"))
				return
			}
			if url != "" {
				a.openWebApp(url)
				return
			}
			if message != "" {
				a.toast(message)
			}
		})
	}()
}

func (a *App) openWebApp(raw string) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return
	}
	if !ui.SafeToOpen(raw) {
		a.toast(i18n.T("chat.linkUnsupported"))
		return
	}
	if a.webWin != nil {
		a.webWin.Focus()
		return
	}
	if a.hooks.OpenWebWindow != nil {
		a.webWin = a.hooks.OpenWebWindow(WebWindowSpec{
			Title:    i18n.T("webapp.title"),
			URL:      raw,
			Width:    900,
			Height:   650,
			OnClosed: func() { a.webWin = nil },
		})
		return
	}
	_ = mygo.Shell.OpenExternal(raw)
}

func compactCount(n int) string {
	if n < 0 {
		n = 0
	}
	switch {
	case n >= 1_000_000:
		return fmt.Sprintf("%.1fM", float64(n)/1_000_000)
	case n >= 1_000:
		return fmt.Sprintf("%.1fK", float64(n)/1_000)
	default:
		return fmt.Sprint(n)
	}
}

func messageTTLDeadline(m *model.Message) (time.Time, bool) {
	if m == nil || m.TTLPeriod <= 0 || m.Date.IsZero() {
		return time.Time{}, false
	}
	return m.Date.Add(time.Duration(m.TTLPeriod) * time.Second), true
}

func messageTTLExpired(m *model.Message) bool {
	deadline, ok := messageTTLDeadline(m)
	return ok && !time.Now().Before(deadline)
}

func (a *App) scheduleTTLStop(m *model.Message, check func() bool, stop func()) {
	deadline, ok := messageTTLDeadline(m)
	if !ok || a.ctx == nil {
		return
	}
	remaining := time.Until(deadline)
	if remaining <= 0 {
		stop()
		return
	}
	a.ctx.After(remaining+10*time.Millisecond, func() {
		if check() {
			stop()
		}
	})
}

func ttlCountdownLabel(m *model.Message, now time.Time) string {
	if m == nil || m.TTLPeriod <= 0 {
		return ""
	}
	remaining := m.Date.Add(time.Duration(m.TTLPeriod) * time.Second).Sub(now)
	if remaining <= 0 {
		return model.DurationLabel(0)
	}
	return model.DurationLabel(int(remaining.Seconds()))
}
