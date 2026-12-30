package appui

import (
	"fmt"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/i18n"
	"github.com/alimy/graem/internal/model"
)

func (a *App) openStoryViews(m *model.Message) {
	if m == nil || m.StoryID <= 0 || a.reg.Self == nil || a.service == nil {
		return
	}
	a.storyViewsPeer = a.reg.Self.Key
	a.storyViewsID = m.StoryID
	a.storyViewsData.Set(nil)
	a.storyViewsErr.Set("")
	a.storyViewsOpen.Set(true)
	a.loadStoryViews()
}

func (a *App) closeStoryViews() {
	a.storyViewsOpen.Set(false)
	a.storyViewsGen++
	a.storyViewsLoading.Set(false)
}

func (a *App) loadStoryViews() {
	peer := a.reg.Peer(a.storyViewsPeer)
	if peer == nil || a.storyViewsID <= 0 || a.service == nil {
		return
	}
	a.storyViewsGen++
	gen := a.storyViewsGen
	storyID := a.storyViewsID
	a.storyViewsLoading.Set(true)
	a.storyViewsErr.Set("")
	go func() {
		data, peers, err := a.service.LoadStoryViews(peer, storyID)
		a.postUI(func() {
			if gen != a.storyViewsGen || a.storyViewsID != storyID {
				return
			}
			a.storyViewsLoading.Set(false)
			if err != nil {
				a.storyViewsErr.Set(err.Error())
				return
			}
			a.applyPeers(peers, true)
			a.storyViewsData.Set(data)
		})
	}()
}

func (a *App) storyViewsDialog() {
	ui.Dialog(a.storyViewsOpen, func(panel ui.Element) {
		panel.Label(i18n.T("story.viewers"))
		panel.Style(
			s.Width(s.Percent(92)), s.MaxWidth(460), s.Height(s.Percent(74)), s.MaxHeight(620),
			s.Padding(18), s.Gap(10),
		)
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Text(i18n.T("story.viewers")).Style(
				s.FontSize(19), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text), s.Grow(1),
			)
			a.iconButton(iconClose, 32, a.closeStoryViews)
		})
		ui.Dynamic(func() {
			a.storyViewsLoading.Get()
			a.storyViewsErr.Get()
			a.storyViewsData.Get()
			switch {
			case a.storyViewsLoading.Get():
				ui.Row().Style(s.Width(s.Fill), s.Height(150), s.Align(s.Center), s.Justify(s.Center), s.Gap(8)).Children(func() {
					ui.Spinner()
					ui.Text(i18n.T("chats.loading")).Style(searchHintText)
				})
			case a.storyViewsErr.Get() != "":
				ui.Column().Style(s.Width(s.Fill), s.Height(150), s.Align(s.Center), s.Justify(s.Center), s.Gap(8)).Children(func() {
					ui.Text(i18n.T("story.viewsFailed")).Style(s.FontSize(12), s.TextColor(s.Palette.Danger))
					ui.Text(a.storyViewsErr.Get()).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.MaxLines(2))
				})
			default:
				data := a.storyViewsData.Get()
				if data == nil {
					ui.Text(i18n.T("story.viewsEmpty")).Style(searchHintText)
					return
				}
				ui.Row().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
					a.storyViewsMetric(i18n.T("story.viewsLabel"), fmt.Sprint(data.ViewsCount))
					a.storyViewsMetric(i18n.T("story.forwardsLabel"), fmt.Sprint(data.ForwardsCount))
					a.storyViewsMetric(i18n.T("story.reactionsLabel"), fmt.Sprint(data.ReactionsCount))
				})
				if len(data.Viewers) == 0 {
					ui.Text(i18n.T("story.viewsEmpty")).Style(searchHintText)
					return
				}
				ui.ScrollView().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(func() {
					ui.Column().Style(s.Width(s.Fill), s.Gap(2)).Children(func() {
						for _, viewer := range data.Viewers {
							a.storyViewerRow(viewer)
						}
					})
				})
			}
		})
	})
}

func (a *App) storyViewsMetric(label, value string) {
	ui.Column().Style(
		s.Grow(1), s.MinWidth(0), s.Gap(2), s.Padding(10), s.Radius(8), s.Background(s.Palette.Surface),
	).Children(func() {
		ui.Text(label).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
		ui.Text(value).Style(s.FontSize(17), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text))
	})
}

func (a *App) storyViewerRow(viewer model.StoryViewer) {
	peer := a.reg.Peer(viewer.Peer)
	name := fmt.Sprintf("#%d", viewer.Peer.ID())
	if peer != nil {
		peer.Sig.Get()
		name = peer.DisplayName()
	}
	ui.Row().Style(
		s.Width(s.Fill), s.Align(s.Center), s.Gap(10), s.Padding(6, 8), s.Radius(8),
		s.Hover(s.Background(s.Palette.SurfaceHover)), s.Cursor(s.CursorPointer),
	).Children(func() {
		if peer != nil {
			a.avatarView(peer, 34)
		}
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(1)).Children(func() {
			ui.Text(name).Style(s.FontSize(13), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text), s.SingleLine(true))
			if !viewer.Date.IsZero() {
				ui.Text(i18n.DateLabel(viewer.Date, time.Now())).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
			}
		})
		if viewer.Emoji != "" {
			ui.Text(viewer.Emoji).Style(s.FontSize(17))
		}
	}).OnClick(func() {
		a.closeStoryViews()
		a.openServicePeer(viewer.Peer)
	})
}
