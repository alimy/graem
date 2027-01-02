package appui

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/i18n"
	"github.com/alimy/graem/internal/model"
	"github.com/alimy/graem/internal/theme"
)

func (a *App) albumBubble(row model.ChatRow) {
	if len(row.Album) == 0 || row.Msg == nil {
		return
	}
	m := row.Msg
	out := m.Out
	bg, ink, link, date, tick := a.bubbleColors(out)
	justify := s.Start
	if out {
		justify = s.End
	}
	outer := s.Of(
		s.Width(s.Fill),
		s.PaddingTop(func() float32 { return bubbleTop(row.Group) * a.messageDensityScale() }),
		s.PaddingRight(16),
		s.PaddingBottom(func() float32 { return 6 * a.messageDensityScale() }),
		s.PaddingLeft(16),
	)
	ui.Row().Style(outer, s.Justify(justify), s.Align(s.End), s.Gap(7)).Children(func() {
		if !out {
			if row.ShowAvatar {
				ui.Dynamic(func() {
					from := a.reg.Peer(m.From)
					if from == nil {
						from = a.reg.Peer(m.Peer)
					}
					if from != nil {
						el := a.avatarView(from, theme.AvatarMsg)
						if !from.IsSelf {
							from.Sig.Get()
							label := from.DisplayName()
							el.Label(label).Tooltip(label).Focusable().Role(ui.RoleButton)
							el.Style(s.Cursor(s.CursorPointer))
							el.OnClick(func() { a.openServicePeer(from.Key) })
						}
					} else {
						ui.Box().Style(s.Width(theme.AvatarMsg), s.Height(theme.AvatarMsg))
					}
				})
			} else {
				ui.Box().Style(s.Width(theme.AvatarMsg), s.Height(theme.AvatarMsg))
			}
		}
		if row.Selecting {
			a.selectionCheck(row)
		}
		columnAlign := s.Start
		if out {
			columnAlign = s.End
		}
		content := ui.Column().Style(s.MaxWidth(theme.BubbleMaxWidth), s.MinWidth(0), s.Align(columnAlign))
		content.Children(func() {
			bubble := ui.Column().Style(
				s.MaxWidth(theme.BubbleMaxWidth),
				s.MinWidth(theme.BubbleMinWidth),
				s.PaddingY(func() float32 { return theme.BubblePadY * a.messageDensityScale() }),
				s.PaddingX(theme.BubblePadX),
				s.Radius(bubbleCorners(row.Group, out)),
				a.bubbleFill(out, bg),
				s.Shadow(s.BoxShadow{Y: 1, Blur: 2, Color: theme.BubbleShadow}),
			).Focusable().Role(ui.RoleGroup).Label(a.messageRowLabel(row))
			if row.Group == model.GroupSingle || row.Group == model.GroupLast {
				bubble.Children(func() {
					a.bubbleTail(out, a.bubbleTailColor(out, bg))
				})
			}
			bubble.Children(func() {
				if row.ShowSender && !out {
					a.senderNameView(m, link)
				}
				if m.FwdFrom != "" {
					a.forwardedHeaderView(m, date)
				}
				if m.ViaBot != "" {
					a.viaBotHeaderView(m, link)
				}
				if m.ReplyToID > 0 {
					a.replyHeader(m, ink, link, date)
				}
				a.albumGrid(row.Album)
				if caption := albumCaption(row.Album); caption != nil {
					ui.Dynamic(func() {
						a.messageText(caption, ink, link)
					})
				}
				a.messageFooter(row.Album[len(row.Album)-1], date, tick)
				if row.Selecting {
					ui.Box().Style(
						s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(0), s.Bottom(0),
						s.Cursor(s.CursorPointer),
					).OnClick(func() { a.toggleAlbumSelection(row.Peer.Key, row.Album) })
				}
			})
			bubble.ContextMenu(func(menu *ui.Menu) {
				styleMenu(menu)
				caption := albumCaption(row.Album)
				if m.Media.Kind == model.MediaPhoto && m.Media.Location.Kind != model.LocationNone {
					a.menuItem(menu, i18n.T("chat.viewPhoto"), iconPhoto).OnClick(func() { a.openPhoto(m) })
				}
				if m.Media.Kind == model.MediaVideo && m.Media.Location.Kind != model.LocationNone {
					a.menuItem(menu, i18n.T("chat.viewVideo"), iconPlay).OnClick(func() { a.openVideo(m) })
				}
				if m.Media.Location.Kind != model.LocationNone {
					a.menuItem(menu, i18n.T("chat.saveAs"), iconDownload).OnClick(func() { a.downloadMedia(m) })
				}
				a.menuItem(menu, i18n.T("chat.saveAlbum"), iconDownload).OnClick(func() { a.saveAlbumMedia(row.Album) })
				a.menuItem(menu, i18n.T("chat.copy"), iconCopy).Disabled(caption == nil).
					OnClick(func() { a.copyMessage(caption) })
				a.menuItem(menu, i18n.T("chat.copyLink"), iconLink).OnClick(func() { a.copyMessageLink(m) })
				if caption != nil && caption.Text != "" {
					label := i18n.T("chat.translate")
					if caption.Translation != "" && caption.ShowTranslation {
						label = i18n.T("chat.hideTranslation")
					}
					a.menuItem(menu, label, iconNetwork).OnClick(func() { a.translateInline(caption) })
					if caption.Translation != "" || caption.TranslationLoading {
						a.menuItem(menu, i18n.T("chat.translationWindow"), iconNetwork).
							OnClick(func() { a.openTranslation(caption) })
					}
					if caption.Translation != "" {
						a.menuItem(menu, i18n.T("chat.copyTranslation"), iconCopy).
							OnClick(func() { a.copyTranslation(caption) })
					}
				}
				a.menuItem(menu, i18n.T("chat.reply"), iconReply).OnClick(func() { a.replyToMessage(m) })
				if m.ReplyToID > 0 {
					a.menuItem(menu, i18n.T("chat.goToReply"), iconNext).OnClick(func() { a.goToReply(m) })
				}
				if caption != nil && caption.Out && caption.ID > 0 {
					a.menuItem(menu, i18n.T("chat.edit"), iconEdit).OnClick(func() { a.editMessage(caption) })
				}
				a.menuItem(menu, i18n.T("chat.forward"), iconForward).OnClick(func() { a.openForwardMessages(row.Album) })
				ids := make([]int, 0, len(row.Album))
				for _, message := range row.Album {
					if message != nil && message.ID > 0 {
						ids = append(ids, message.ID)
					}
				}
				a.menuItem(menu, i18n.T("chat.saveToSaved"), iconBookmark).
					OnClick(func() { a.saveMessagesToSaved(row.Peer.Key, ids) })
				if !a.selecting(row.Peer.Key) {
					a.menuItem(menu, i18n.T("chat.select"), iconSelect).
						OnClick(func() { a.startAlbumSelection(row.Peer.Key, row.Album) })
				}
				reactionMsg := row.Album[len(row.Album)-1]
				if caption := albumCaption(row.Album); caption != nil {
					reactionMsg = caption
				}
				if reactionMsg != nil && reactionMsg.ID > 0 {
					a.menuSubmenu(menu, i18n.T("chat.react"), iconEmoji, func(sub *ui.Menu) {
						a.fillReactionMenu(sub, reactionMsg)
					})
				}
				if m.Pinned {
					a.menuItem(menu, i18n.T("chat.unpin"), iconPin).OnClick(func() { a.pinMessage(m) })
				} else {
					a.menuItem(menu, i18n.T("chat.pin"), iconPin).OnClick(func() { a.pinMessage(m) })
				}
				menu.Separator()
				a.menuItem(menu, i18n.T("chat.delete"), iconDelete).Danger().
					IconColor(s.Palette.Danger).
					OnClick(func() { a.deleteAlbum(row.Album) })
			})
			reactionMsg := row.Album[len(row.Album)-1]
			if caption := albumCaption(row.Album); caption != nil {
				reactionMsg = caption
			}
			ui.Dynamic(func() {
				if reactionMsg != nil {
					reactionMsg.Rev.Get()
					a.translationBlock(reactionMsg, out)
				}
			})
			ui.Dynamic(func() {
				if reactionMsg != nil {
					reactionMsg.Rev.Get()
					a.reactionChips(reactionMsg, out, row.Selecting)
				}
			})
		})
	})
}

func (a *App) albumSender(m *model.Message) string {
	name := ""
	if from := a.reg.Peer(m.From); from != nil {
		from.Sig.Get()
		name = from.DisplayName()
	}
	if m.PostAuthor != "" {
		name = m.PostAuthor
	}
	return name
}

type albumCellLayout struct {
	x, y, w, h float32
}

func (a *App) albumGrid(messages []*model.Message) {
	if len(messages) == 0 {
		return
	}
	layouts, height := albumLayouts(messages, theme.BubbleContentMaxWidth)
	if len(layouts) == 0 {
		return
	}
	shown := layouts
	extra := 0
	if len(messages) > len(shown) {
		extra = len(messages) - len(shown)
	}
	ui.Box().Style(s.Width(theme.BubbleContentMaxWidth), s.Height(height)).Children(func() {
		for i, layout := range shown {
			count := 0
			if i == len(shown)-1 {
				count = extra
			}
			a.albumCellAt(messages[i], layout, count, theme.BubbleContentMaxWidth, height)
		}
	})
}

func albumLayouts(messages []*model.Message, maxW float32) ([]albumCellLayout, float32) {
	const (
		spacing = float32(2)
		maxH    = float32(430)
		minW    = float32(100)
	)
	count := len(messages)
	if count == 1 {
		w, h := photoDisplaySize(messages[0].Media, maxW, maxH, 0, 0)
		return []albumCellLayout{{0, 0, w, h}}, h
	}
	ratios := make([]float32, count)
	for i, message := range messages {
		w, h := message.Media.Width, message.Media.Height
		if w <= 0 || h <= 0 {
			w, h = 4, 3
		}
		ratios[i] = float32(w) / float32(h)
	}
	wide := func(ratio float32) bool { return ratio > 1.2 }
	narrow := func(ratio float32) bool { return ratio < 0.8 }
	average := float32(0)
	for _, ratio := range ratios {
		average += ratio
	}
	average /= float32(count)
	if count == 2 {
		if wide(ratios[0]) && wide(ratios[1]) && average > 1.4 && absf(ratios[1]-ratios[0]) < 0.2 {
			h := minf(minf(maxW/ratios[0], maxW/ratios[1]), (maxH-spacing)/2)
			return []albumCellLayout{{0, 0, maxW, h}, {0, h + spacing, maxW, h}}, h*2 + spacing
		}
		if (wide(ratios[0]) && wide(ratios[1])) || (!wide(ratios[0]) && !narrow(ratios[0]) && !wide(ratios[1]) && !narrow(ratios[1])) {
			w := (maxW - spacing) / 2
			h := minf(maxH, minf(w/ratios[0], w/ratios[1]))
			return []albumCellLayout{{0, 0, w, h}, {w + spacing, 0, w, h}}, h
		}
		second := minf(maxf(0.4*(maxW-spacing), (maxW-spacing)/ratios[0]/(1/ratios[0]+1/ratios[1])), maxW-spacing-minW*1.5)
		first := maxW - second - spacing
		h := minf(maxH, minf(first/ratios[0], second/ratios[1]))
		return []albumCellLayout{{0, 0, first, h}, {first + spacing, 0, second, h}}, h
	}
	if count == 3 {
		if narrow(ratios[0]) {
			firstHeight := maxH
			thirdHeight := minf((maxH-spacing)/2, ratios[1]*(maxW-spacing)/(ratios[2]+ratios[1]))
			secondHeight := firstHeight - thirdHeight - spacing
			rightWidth := maxf(minW, minf((maxW-spacing)/2, minf(thirdHeight*ratios[2], secondHeight*ratios[1])))
			leftWidth := minf(firstHeight*ratios[0], maxW-spacing-rightWidth)
			return []albumCellLayout{
				{0, 0, leftWidth, firstHeight},
				{leftWidth + spacing, 0, rightWidth, secondHeight},
				{leftWidth + spacing, secondHeight + spacing, rightWidth, thirdHeight},
			}, maxH
		}
		firstWidth := maxW
		firstHeight := minf(firstWidth/ratios[0], (maxH-spacing)*0.66)
		secondWidth := (maxW - spacing) / 2
		secondHeight := minf(maxH-firstHeight-spacing, minf(secondWidth/ratios[1], secondWidth/ratios[2]))
		thirdWidth := firstWidth - secondWidth - spacing
		return []albumCellLayout{
			{0, 0, firstWidth, firstHeight},
			{0, firstHeight + spacing, secondWidth, secondHeight},
			{secondWidth + spacing, firstHeight + spacing, thirdWidth, secondHeight},
		}, firstHeight + spacing + secondHeight
	}
	if count == 4 {
		if wide(ratios[0]) {
			h0 := minf(maxW/ratios[0], (maxH-spacing)*0.66)
			h := (maxW - 2*spacing) / (ratios[1] + ratios[2] + ratios[3])
			w0 := maxf(minW, minf((maxW-2*spacing)*0.4, h*ratios[1]))
			w2 := maxf(maxf(minW, (maxW-2*spacing)*0.33), h*ratios[3])
			w1 := maxW - w0 - w2 - 2*spacing
			h1 := minf(maxH-h0-spacing, h)
			return []albumCellLayout{
				{0, 0, maxW, h0},
				{0, h0 + spacing, w0, h1},
				{w0 + spacing, h0 + spacing, w1, h1},
				{w0 + w1 + 2*spacing, h0 + spacing, w2, h1},
			}, h0 + spacing + h1
		}
		h := maxH
		w0 := minf(h*ratios[0], (maxW-spacing)*0.6)
		w := (maxH - 2*spacing) / (1/ratios[1] + 1/ratios[2] + 1/ratios[3])
		h0 := w / ratios[1]
		h1 := w / ratios[2]
		h2 := h - h0 - h1 - 2*spacing
		w1 := maxf(minW, minf(maxW-w0-spacing, w))
		return []albumCellLayout{
			{0, 0, w0, h},
			{w0 + spacing, 0, w1, h0},
			{w0 + spacing, h0 + spacing, w1, h1},
			{w0 + spacing, h0 + h1 + 2*spacing, w1, h2},
		}, maxH
	}
	return complexAlbumLayouts(ratios, maxW, minW, spacing)
}

func complexAlbumLayouts(ratios []float32, maxW, minW, spacing float32) ([]albumCellLayout, float32) {
	if len(ratios) == 0 {
		return nil, 0
	}
	maxH := maxW * 4 / 3
	average := float32(0)
	for _, ratio := range ratios {
		average += ratio
	}
	average /= float32(len(ratios))
	cropped := make([]float32, len(ratios))
	for i, ratio := range ratios {
		if average > 1.1 {
			cropped[i] = minf(maxf(ratio, 1), 2.75)
		} else {
			cropped[i] = minf(maxf(ratio, 0.6667), 1)
		}
	}
	type attempt struct {
		counts  []int
		heights []float32
	}
	multiHeight := func(offset, count int) float32 {
		sum := float32(0)
		for _, ratio := range cropped[offset : offset+count] {
			sum += ratio
		}
		if sum <= 0 {
			return 0
		}
		return (maxW - float32(count-1)*spacing) / sum
	}
	attempts := make([]attempt, 0)
	push := func(counts []int) {
		heights := make([]float32, 0, len(counts))
		offset := 0
		for _, count := range counts {
			heights = append(heights, multiHeight(offset, count))
			offset += count
		}
		attempts = append(attempts, attempt{counts, heights})
	}
	n := len(ratios)
	for first := 1; first < n; first++ {
		second := n - first
		if first > 3 || second > 3 {
			continue
		}
		push([]int{first, second})
	}
	for first := 1; first < n-1; first++ {
		for second := 1; second < n-first; second++ {
			third := n - first - second
			limit := 3
			if average < 0.85 {
				limit = 4
			}
			if first > 3 || second > limit || third > 3 {
				continue
			}
			push([]int{first, second, third})
		}
	}
	for first := 1; first < n-1; first++ {
		for second := 1; second < n-first; second++ {
			for third := 1; third < n-first-second; third++ {
				fourth := n - first - second - third
				if first > 3 || second > 3 || third > 3 || fourth > 3 {
					continue
				}
				push([]int{first, second, third, fourth})
			}
		}
	}
	if len(attempts) == 0 {
		return nil, 0
	}
	best := 0
	bestDiff := float32(0)
	for i, attempt := range attempts {
		total := spacing * float32(len(attempt.heights)-1)
		minHeight := attempt.heights[0]
		for _, height := range attempt.heights {
			total += height
			minHeight = minf(minHeight, height)
		}
		bad := float32(1)
		if minHeight < minW {
			bad *= 1.5
		}
		for line := 1; line < len(attempt.counts); line++ {
			if attempt.counts[line-1] > attempt.counts[line] {
				bad *= 1.5
				break
			}
		}
		diff := absf(total-maxH) * bad
		if i == 0 || diff < bestDiff {
			best = i
			bestDiff = diff
		}
	}
	counts := attempts[best].counts
	heights := attempts[best].heights
	layouts := make([]albumCellLayout, 0, n)
	index := 0
	y := float32(0)
	for row, count := range counts {
		lineHeight := heights[row]
		x := float32(0)
		for col := 0; col < count; col++ {
			width := cropped[index] * lineHeight
			if col == count-1 {
				width = maxW - x
			}
			layouts = append(layouts, albumCellLayout{x: x, y: y, w: width, h: lineHeight})
			x += width + spacing
			index++
		}
		y += lineHeight + spacing
	}
	return layouts, y - spacing
}

func absf(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}

func minf(a, b float32) float32 {
	if a < b {
		return a
	}
	return b
}

func maxf(a, b float32) float32 {
	if a > b {
		return a
	}
	return b
}

func (a *App) albumCellAt(m *model.Message, layout albumCellLayout, extra int, containerW, containerH float32) {
	if m == nil {
		return
	}
	const corner = float32(10)
	tl, tr, br, bl := float32(0), float32(0), float32(0), float32(0)
	if layout.x <= 0.5 && layout.y <= 0.5 {
		tl = corner
	}
	if layout.x+layout.w >= containerW-0.5 && layout.y <= 0.5 {
		tr = corner
	}
	if layout.x+layout.w >= containerW-0.5 && layout.y+layout.h >= containerH-0.5 {
		br = corner
	}
	if layout.x <= 0.5 && layout.y+layout.h >= containerH-0.5 {
		bl = corner
	}
	display := m.Media
	video := m.Media.Kind == model.MediaVideo
	if video && m.Media.Thumb.Kind != model.LocationNone {
		display.Location = m.Media.Thumb
	}
	open := func() { a.openPhoto(m) }
	label := i18n.T("chat.photo")
	if video {
		open = func() { a.openVideo(m) }
		label = i18n.T("chat.video")
		a.maybeAutoDownload(m)
	}
	auto := true
	if !video {
		auto = a.autoDownloadAllowed(a.reg.Peer(m.Peer), m.Media)
	}
	cell := ui.Box().Style(
		s.Position(s.Absolute), s.Left(layout.x), s.Top(layout.y),
		s.Width(layout.w), s.Height(layout.h), s.Radius(tl, tr, br, bl), s.Overflow(s.Clip),
	).Label(label)
	cell.Children(func() {
		a.spoilerPhotoViewCorners(m, display, layout.w, layout.h, auto, open, [4]float32{tl, tr, br, bl})
		ui.Dynamic(func() {
			m.Rev.Get()
			if m.Media.Spoiler && !m.MediaRevealed {
				return
			}
			if video {
				ui.Box().Style(
					s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(0), s.Bottom(0),
					s.Align(s.Center), s.Justify(s.Center),
				).Children(func() {
					ui.Box().Style(
						s.Width(40), s.Height(40), s.Radius(20),
						s.Background(s.RGBA(0, 0, 0, 0.45)),
						s.Align(s.Center), s.Justify(s.Center),
					).Children(func() {
						ui.Icon(iconPlay).Style(s.Width(22), s.Height(22), s.TextColor(s.RGB(255, 255, 255)))
					})
				})
				if m.Media.Duration > 0 {
					ui.Text(model.DurationLabel(m.Media.Duration)).Style(
						s.Position(s.Absolute), s.Right(6), s.Bottom(6),
						s.FontSize(11), s.TextColor(s.RGB(255, 255, 255)),
						s.Background(s.RGBA(0, 0, 0, 0.45)), s.Padding(2, 6), s.Radius(5),
					)
				}
			}
			if extra > 0 {
				ui.Box().Style(
					s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(0), s.Bottom(0),
					s.Background(s.RGBA(0, 0, 0, 0.45)), s.Align(s.Center), s.Justify(s.Center),
				).Children(func() {
					ui.Text(fmt.Sprintf("+%d", extra)).Style(s.FontSize(20), s.FontWeight(s.Semibold), s.TextColor(s.RGB(255, 255, 255)))
				})
			}
		})
	})
}

func albumCaption(messages []*model.Message) *model.Message {
	for _, m := range messages {
		if m != nil && m.Text != "" {
			return m
		}
	}
	return nil
}

func (a *App) startAlbumSelection(peer model.PeerKey, album []*model.Message) {
	h := a.reg.Histories[peer]
	if h == nil || len(album) == 0 {
		return
	}
	ids := make([]int, 0, len(album))
	for _, m := range album {
		if m != nil && m.ID > 0 {
			ids = append(ids, m.ID)
		}
	}
	h.StartSelectionIDs(ids)
}

func (a *App) toggleAlbumSelection(peer model.PeerKey, album []*model.Message) {
	h := a.reg.Histories[peer]
	if h == nil || !h.Selecting {
		return
	}
	ids := make([]int, 0, len(album))
	for _, m := range album {
		if m != nil && m.ID > 0 {
			ids = append(ids, m.ID)
		}
	}
	h.ToggleSelectionIDs(ids)
	if len(h.Selected) == 0 {
		h.ClearSelection()
	}
}

func (a *App) deleteAlbum(album []*model.Message) {
	if len(album) == 0 || album[0] == nil {
		return
	}
	peer := album[0].Peer
	ids := make([]int, 0, len(album))
	for _, m := range album {
		if m != nil && m.ID > 0 {
			ids = append(ids, m.ID)
		}
	}
	if len(ids) == 0 {
		return
	}
	a.confirm(i18n.T("chat.confirmDelete"), i18n.T("chat.confirmDeleteDetail"), func() {
		a.deleteSelectedNow(peer, ids)
	})
}
