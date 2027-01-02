package appui

import (
	"fmt"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/i18n"
	"github.com/alimy/graem/internal/model"
)

func (a *App) openStats(peer *model.Peer) {
	if peer == nil || peer.Kind != model.PeerChannel || a.service == nil {
		return
	}
	a.statsPeer = peer.Key
	a.statsData.Set(nil)
	a.statsErr.Set("")
	a.statsOpen.Set(true)
	a.loadStats()
}

func (a *App) closeStats() {
	a.statsOpen.Set(false)
	a.statsGen++
	a.statsLoading.Set(false)
}

func (a *App) loadStats() {
	peer := a.reg.Peer(a.statsPeer)
	if peer == nil || a.service == nil {
		return
	}
	a.statsGen++
	gen := a.statsGen
	a.statsLoading.Set(true)
	a.statsErr.Set("")
	go func() {
		stats, peers, err := a.service.LoadChannelStats(peer)
		a.postUI(func() {
			if gen != a.statsGen || a.statsPeer != peer.Key {
				return
			}
			a.statsLoading.Set(false)
			if err != nil {
				a.statsErr.Set(err.Error())
				return
			}
			a.applyPeers(peers, true)
			a.statsData.Set(stats)
		})
	}()
}

func (a *App) statsDialog() {
	ui.Dialog(a.statsOpen, func(panel ui.Element) {
		panel.Label(i18n.T("chat.stats"))
		panel.Style(
			s.Width(s.Percent(92)), s.MaxWidth(560), s.Height(s.Percent(80)), s.MaxHeight(660),
			s.Padding(16), s.Gap(10),
		)
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Text(i18n.T("chat.stats")).Style(
				s.FontSize(19), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text), s.Grow(1),
			)
			a.iconButton(iconClose, 32, a.closeStats)
		})
		ui.Dynamic(func() {
			a.statsLoading.Get()
			a.statsErr.Get()
			a.statsData.Get()
			if a.statsLoading.Get() {
				ui.Row().Style(s.Width(s.Fill), s.Height(160), s.Align(s.Center), s.Justify(s.Center), s.Gap(8)).Children(func() {
					ui.Spinner()
					ui.Text(i18n.T("stats.loading")).Style(searchHintText)
				})
				return
			}
			if errText := a.statsErr.Get(); errText != "" {
				ui.Column().Style(s.Width(s.Fill), s.Height(160), s.Align(s.Center), s.Justify(s.Center), s.Gap(8)).Children(func() {
					ui.Text(i18n.T("stats.failed")).Style(s.FontSize(12), s.TextColor(s.Palette.Danger))
					ui.Text(errText).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.MaxLines(2))
					ui.Button(i18n.T("stats.refresh")).Style(s.Height(28)).OnClick(a.loadStats)
				})
				return
			}
			data := a.statsData.Get()
			if data == nil {
				ui.Text(i18n.T("stats.empty")).Style(searchHintText)
				return
			}
			ui.ScrollView().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
					if !data.PeriodFrom.IsZero() || !data.PeriodTo.IsZero() {
						ui.Text(i18n.Tf("stats.period", statsDate(data.PeriodFrom)+" – "+statsDate(data.PeriodTo))).Style(
							s.FontSize(12), s.TextColor(s.Palette.TextMuted),
						)
					}
					if len(data.Graph) > 1 {
						a.statGraphCard(data.Graph)
					}
					for i := 0; i < len(data.Metrics); i += 2 {
						ui.Row().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
							end := i + 2
							if end > len(data.Metrics) {
								end = len(data.Metrics)
							}
							for _, metric := range data.Metrics[i:end] {
								a.statMetricCard(metric)
							}
						})
					}
					if len(data.TopMembers) > 0 {
						ui.Text(i18n.T("stats.topPosters")).Style(
							s.FontSize(13), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text), s.MarginTop(6),
						)
						for _, item := range data.TopMembers {
							a.statTopMemberRow(item)
						}
					}
				})
			})
		})
	})
}

func statsDate(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.Format("2006-01-02")
}

func statValue(metric model.ChannelStatMetric) string {
	if metric.Percent {
		return fmt.Sprintf("%.1f%%", metric.Current)
	}
	return compactStatCount(metric.Current)
}

func compactStatCount(v float64) string {
	if v == float64(int64(v)) {
		return compactCount(int(v))
	}
	return fmt.Sprintf("%.1f", v)
}

func statDelta(metric model.ChannelStatMetric) string {
	if metric.Percent || metric.Previous == 0 {
		return ""
	}
	delta := metric.Current - metric.Previous
	if delta == 0 {
		return ""
	}
	sign := "+"
	if delta < 0 {
		sign = ""
	}
	return sign + compactStatCount(delta)
}

func (a *App) statGraphCard(points []model.ChannelStatPoint) {
	if len(points) < 2 {
		return
	}
	minY, maxY := points[0].Y, points[0].Y
	for _, point := range points[1:] {
		if point.Y < minY {
			minY = point.Y
		}
		if point.Y > maxY {
			maxY = point.Y
		}
	}
	if maxY == minY {
		maxY = minY + 1
	}
	ui.Column().Style(
		s.Width(s.Fill), s.Gap(4), s.Padding(12), s.Radius(10), s.Background(s.Palette.Surface),
	).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
			ui.Text(i18n.T("stats.growth")).Style(
				s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.Grow(1),
			)
			ui.Text(compactStatCount(maxY)).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
			ui.Text(" / "+compactStatCount(minY)).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
		})
		ui.Box().Style(s.Width(s.Fill), s.Height(96)).Draw(func(p *ui.Painter, r ui.Rect) {
			base := s.Palette.Accent
			grid := s.Palette.Border
			for i := 0; i <= 2; i++ {
				y := r.Y + r.H*float32(i)/2
				p.Fill(ui.Rect{X: r.X, Y: y, W: r.W, H: 1}, grid, 0)
			}
			step := r.W / float32(len(points)-1)
			for i, point := range points {
				norm := float32((point.Y - minY) / (maxY - minY))
				x := r.X + float32(i)*step
				y := r.Y + r.H*(1-norm)
				p.Fill(ui.Rect{X: r.X, Y: y, W: max(x-r.X, 1), H: r.Y + r.H - y}, base.Alpha(0.16), 0)
				if i > 0 {
					prev := points[i-1]
					prevNorm := float32((prev.Y - minY) / (maxY - minY))
					py := r.Y + r.H*(1-prevNorm)
					px := r.X + float32(i-1)*step
					p.Fill(ui.Rect{X: px, Y: min(py, y) - 1, W: max(step, 1), H: absf32(py-y) + 2}, base.Alpha(0.55), 0)
				}
				p.Fill(ui.Rect{X: x - 1.5, Y: y - 1.5, W: 3, H: 3}, base, 1.5)
			}
		})
	})
}

func (a *App) statMetricCard(metric model.ChannelStatMetric) {
	ui.Column().Style(
		s.Grow(1), s.MinWidth(0), s.Gap(4), s.Padding(12), s.Radius(10), s.Background(s.Palette.Surface),
	).Children(func() {
		ui.Text(i18n.T("stats."+metric.Key)).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(6)).Children(func() {
			ui.Text(statValue(metric)).Style(
				s.FontSize(20), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text), s.SingleLine(true),
			)
			if delta := statDelta(metric); delta != "" {
				ui.Text(delta).Style(s.FontSize(11), s.TextColor(s.Palette.Accent), s.SingleLine(true))
			}
		})
	})
}

func (a *App) statTopMemberRow(item model.ChannelTopMember) {
	ui.Row().Style(
		s.Width(s.Fill), s.Align(s.Center), s.Gap(8), s.Padding(8, 10), s.Radius(8), s.Background(s.Palette.Surface),
	).Children(func() {
		name := fmt.Sprintf("#%d", item.Peer.ID())
		if peer := a.reg.Peer(item.Peer); peer != nil {
			peer.Sig.Get()
			name = peer.DisplayName()
		}
		ui.Text(name).Style(s.FontSize(13), s.TextColor(s.Palette.Text), s.SingleLine(true), s.Grow(1), s.MinWidth(0))
		ui.Text(compactCount(int(item.Value))).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
	})
}

func absf32(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}
