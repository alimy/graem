package appui

import (
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/i18n"
	"github.com/alimy/graem/internal/model"
)

const maxTodoItems = 30

func (a *App) openCreateTodo() {
	peer := a.selectedPeer()
	if peer == nil || !a.ready.Get() {
		return
	}
	if !a.service.IsReady() {
		a.toast(i18n.T("auth.connecting"))
		return
	}
	a.todoPeer = peer.Key
	a.todoTitle.Set("")
	a.todoOthersAppend.Set(false)
	a.todoOthersComplete.Set(false)
	a.todoErr.Set("")
	a.todoCount.Set(1)
	for i := range a.todoItems {
		a.todoItems[i].Set("")
	}
	a.todoOpen.Set(true)
	if a.ctx != nil {
		a.ctx.After(50*time.Millisecond, func() {
			if a.todoEl.Valid() {
				a.todoEl.Focus()
			}
		})
	}
}

func (a *App) closeCreateTodo() {
	a.todoOpen.Set(false)
}

func (a *App) addTodoItem() {
	if count := a.todoCount.Peek(); count < maxTodoItems {
		a.todoCount.Set(count + 1)
	}
}

func (a *App) removeTodoItem(index int) {
	count := a.todoCount.Peek()
	if index < 1 || index >= count {
		return
	}
	for i := index; i < count-1; i++ {
		a.todoItems[i].Set(a.todoItems[i+1].Peek())
	}
	a.todoItems[count-1].Set("")
	a.todoCount.Set(count - 1)
}

func (a *App) sendTodo() {
	peer := a.reg.Peer(a.todoPeer)
	if peer == nil {
		return
	}
	title := strings.TrimSpace(a.todoTitle.Peek())
	items := make([]string, 0, maxTodoItems)
	for i := 0; i < a.todoCount.Peek(); i++ {
		if text := strings.TrimSpace(a.todoItems[i].Peek()); text != "" {
			items = append(items, text)
		}
	}
	if title == "" || len(items) == 0 {
		a.todoErr.Set(i18n.T("todo.required"))
		return
	}
	reply := 0
	if m := a.replyTo.Peek(); m != nil {
		reply = m.ID
	}
	a.service.CreateTodo(peer, model.TodoDraft{
		Title:             title,
		Items:             items,
		OthersCanAppend:   a.todoOthersAppend.Peek(),
		OthersCanComplete: a.todoOthersComplete.Peek(),
	}, reply, a.topicIDFor(peer))
	a.todoOpen.Set(false)
	a.replyTo.Set(nil)
	a.editing.Set(nil)
}

func (a *App) createTodoDialog() {
	ui.Dialog(a.todoOpen, func(panel ui.Element) {
		panel.Label(i18n.T("todo.title"))
		panel.Style(
			s.Width(s.Percent(92)), s.MaxWidth(560),
			s.Height(s.Percent(82)), s.MaxHeight(760),
			s.Padding(20), s.Gap(10),
		)
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Text(i18n.T("todo.title")).Style(
				s.FontSize(19), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text), s.Grow(1),
			)
			a.iconButton(iconClose, 32, a.closeCreateTodo)
		})
		ui.ScrollView().Style(s.Grow(1), s.MinHeight(0)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(10)).Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.Gap(3)).Children(func() {
					ui.Text(i18n.T("todo.name")).Style(profileLabel)
					ui.TextInput(a.todoTitle).
						Placeholder(i18n.T("todo.name")).
						MaxLength(255).
						Style(profileField).
						Label(i18n.T("todo.name")).
						Ref(&a.todoEl)
				})
				ui.Text(i18n.T("todo.items")).Style(profileLabel)
				ui.Dynamic(func() {
					for i := 0; i < a.todoCount.Get(); i++ {
						a.todoItemRow(i)
					}
				})
				ui.Show(func() bool { return a.todoCount.Get() < maxTodoItems }, func() {
					ui.Button(i18n.T("todo.addItem")).OnClick(a.addTodoItem)
				})
				ui.Row().Style(settingsRowStyle).Children(func() {
					ui.Text(i18n.T("todo.othersAppend")).Style(settingsLabel)
					ui.Switch(a.todoOthersAppend, "")
				})
				ui.Row().Style(settingsRowStyle).Children(func() {
					ui.Text(i18n.T("todo.othersComplete")).Style(settingsLabel)
					ui.Switch(a.todoOthersComplete, "")
				})
				ui.Show(func() bool { return a.todoErr.Get() != "" }, func() {
					ui.Text(func() string { return a.todoErr.Get() }).Style(profileError)
				})
			})
		})
		ui.Row().Style(s.Width(s.Fill), s.Justify(s.End), s.Gap(8), s.PaddingTop(4)).Children(func() {
			ui.Button(i18n.T("common.cancel")).OnClick(a.closeCreateTodo)
			ui.PrimaryButton(i18n.T("todo.create")).OnClick(a.sendTodo)
		})
	})
}

func (a *App) todoItemRow(index int) {
	ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
		ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
			ui.TextInput(a.todoItems[index]).
				Placeholder(i18n.Tf("todo.item", index+1)).
				MaxLength(100).
				Style(profileField).
				Label(i18n.Tf("todo.item", index+1))
		})
		if index >= 1 {
			a.iconButton(iconClose, 26, func() { a.removeTodoItem(index) })
		}
	})
}
