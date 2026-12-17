package appui

import (
	"sync"

	mygo "github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/theme"
)

var (
	menuIconsMu sync.Mutex
	menuIcons   = map[*ui.SVG]ui.MenuIcon{}
)

func menuIcon(icon *ui.SVG) ui.MenuIcon {
	menuIconsMu.Lock()
	defer menuIconsMu.Unlock()
	if cached, ok := menuIcons[icon]; ok {
		return cached
	}
	cached, err := mygo.NewMenuIconSVG(icon, true)
	if err != nil {
		return nil
	}
	menuIcons[icon] = cached
	return cached
}

func styleMenu(m *ui.Menu) {
	if m == nil {
		return
	}
	m.MaxWidth(360)
	m.Style(theme.MenuPanelStyle())
	m.ItemStyle(theme.MenuRowStyle())
	m.SeparatorStyle(theme.MenuSeparatorStyle())
}

func (a *App) menuItem(m *ui.Menu, label string, icon *ui.SVG) *ui.MenuItem {
	item := m.Item(label)
	menuItemIcon(item, icon)
	return item
}

func (a *App) menuSubmenu(m *ui.Menu, label string, icon *ui.SVG, build func(*ui.Menu)) *ui.MenuItem {
	item := m.Submenu(label, build)
	menuItemIcon(item, icon)
	return item
}

func menuItemIcon(item *ui.MenuItem, icon *ui.SVG) {
	if item == nil || icon == nil {
		return
	}
	if mi := menuIcon(icon); mi != nil {
		item.Icon(mi).IconColor(theme.MenuMuted)
	}
}
