package appui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/i18n"
	"github.com/alimy/graem/internal/model"
)

func (a *App) todoView(m *model.Message) {
	if m == nil {
		return
	}
	if m.Media.Todo == nil {
		ui.Text(i18n.T("chat.todo")).Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
		return
	}
	todo := m.Media.Todo
	done := 0
	for _, item := range todo.Items {
		if item.Done {
			done++
		}
	}
	canToggle := m.Out || todo.OthersCanComplete
	ui.Column().Style(s.Width(s.Fill), s.MaxWidth(340), s.Gap(6)).Children(func() {
		ui.Text(todo.Title).Style(s.FontSize(15), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text))
		if len(todo.Items) > 0 {
			ui.Text(i18n.Tf("chat.todo.progress", done, len(todo.Items))).
				Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
		}
		for _, item := range todo.Items {
			item := item
			row := ui.Row().Style(
				s.Width(s.Fill), s.MinHeight(32), s.Padding(4, 8), s.Gap(8),
				s.Direction(s.Horizontal), s.Align(s.Center), s.Radius(7),
			)
			if canToggle {
				row.Style(s.Cursor(s.CursorPointer), s.Hover(s.Background(s.Palette.SurfaceHover)))
				row.OnClick(func() { a.toggleTodoItem(m, item) })
			}
			row.Children(func() {
				ui.Box().Style(
					s.Width(18), s.Height(18), s.Radius(4),
					s.Align(s.Center), s.Justify(s.Center),
					s.BorderWidth(1.5),
					s.BorderColor(func() s.Color {
						if item.Done {
							return s.Palette.Accent
						}
						return s.Palette.TextMuted
					}),
					s.Background(func() s.Color {
						if item.Done {
							return s.Palette.Accent
						}
						return s.Transparent
					}),
				).Children(func() {
					if item.Done {
						ui.Icon(iconCheck).Style(s.Width(12), s.Height(12), s.TextColor(s.Palette.Background))
					}
				})
				style := s.Of(s.FontSize(13), s.TextColor(s.Palette.Text), s.Grow(1), s.MaxLines(3))
				if item.Done {
					style = s.Of(style, s.Strikethrough(true), s.TextColor(s.Palette.TextMuted))
				}
				ui.Text(item.Text).Style(style)
			})
		}
	})
}

func (a *App) toggleTodoItem(m *model.Message, item model.TodoItem) {
	if m == nil || m.Media.Todo == nil || item.ID <= 0 {
		return
	}
	peer := a.reg.Peer(m.Peer)
	if peer == nil {
		return
	}
	done := !item.Done
	a.service.ToggleTodo(peer, m.ID, []int{item.ID}, done)
	for i := range m.Media.Todo.Items {
		if m.Media.Todo.Items[i].ID == item.ID {
			m.Media.Todo.Items[i].Done = done
			break
		}
	}
	m.Touch()
}
