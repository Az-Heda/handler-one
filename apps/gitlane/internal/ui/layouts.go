package ui

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"

	"handler-one/apps/gitlane/internal/config"
)

// layoutRow is one saved layout in the layouts screen.
type layoutRow struct {
	name    string
	layout  config.Layout
	current bool
}

// tail is the text after the name: the values of the layout.
func (r layoutRow) tail() string {
	l := r.layout
	refs := "auto"
	if l.RefsWidth > 0 {
		refs = fmt.Sprint(l.RefsWidth)
	}
	diff := "unified"
	if l.SideBySide {
		diff = "side by side"
	}
	graph := "graph"
	if l.ASCIIGraph {
		graph = "ASCII graph"
	}
	t := fmt.Sprintf("  list %d%%, branches %s (hidden below %d), %s, %s", l.TopHeightPercent, refs, l.HideRefsBelow, diff, graph)
	if r.current {
		t += "  (current)"
	}
	return t
}

func (r layoutRow) text() string { return r.name + r.tail() }

// layoutRows lists the saved layouts by name.
func (a *App) layoutRows() []layoutRow {
	names := slices.Sorted(maps.Keys(a.cfg.Layouts))
	rows := make([]layoutRow, 0, len(names))
	for _, n := range names {
		l := a.cfg.Layouts[n]
		rows = append(rows, layoutRow{name: n, layout: l, current: l == a.cfg.Layout})
	}
	return rows
}

func (a *App) refreshLayouts() {
	s := a.screen
	if s == nil || s.kind != screenLayouts {
		return
	}
	s.layouts = a.layoutRows()
	s.list.set(s.list.cursor, len(s.layouts), a.scrLay().listH-2)
}

func (a *App) openLayouts() tea.Cmd {
	cmd := a.openScreen(&screen{kind: screenLayouts, title: "Layouts"}, func(context.Context) screenDataMsg { return screenDataMsg{} })
	a.refreshLayouts()
	return cmd
}

// saveLayout stores the current layout under a name. It replaces a layout with the same name.
func (a *App) saveLayout(name string) {
	name = strings.TrimSpace(name)
	if name == "" {
		return
	}
	cur := a.cfg.Layout
	a.changeConfig(func(c *config.Config) {
		if c.Layouts == nil {
			c.Layouts = map[string]config.Layout{}
		}
		c.Layouts[name] = cur
	})
	a.refreshLayouts()
}

func (a *App) onLayoutsKey(k string) (tea.Cmd, bool) {
	s := a.screen
	switch {
	case a.keys.AddItem.Matches(k):
		a.modal = newInput("Save layout", "Name of the layout (an existing name is replaced):", "", func(name string) tea.Cmd {
			a.saveLayout(name)
			return nil
		})
		return nil, true
	case a.keys.Remove.Matches(k):
		if len(s.layouts) == 0 {
			return nil, true
		}
		name := s.layouts[min(s.list.cursor, len(s.layouts)-1)].name
		a.modal = newConfirm("Remove layout", "Remove the layout "+name+"?", func() tea.Cmd {
			a.changeConfig(func(c *config.Config) { delete(c.Layouts, name) })
			a.refreshLayouts()
			return nil
		})
		return nil, true
	case a.keys.Enter.Matches(k):
		if len(s.layouts) == 0 {
			a.status = "No layouts yet. Press a to save the current one."
			return nil, true
		}
		r := s.layouts[min(s.list.cursor, len(s.layouts)-1)]
		a.changeConfig(func(c *config.Config) { c.Layout = r.layout })
		a.refreshLayouts()
		a.status = "Layout " + r.name + " loaded"
		return nil, true
	}
	return nil, false
}
