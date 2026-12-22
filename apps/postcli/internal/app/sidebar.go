package app

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"handler-one/apps/postcli/internal/store"
	"handler-one/apps/postcli/internal/ui/mouse"
)

type sideRow struct {
	node  *store.Node
	depth int
}

// sidebar is the state of the collection tree.
type sidebar struct {
	expanded map[string]bool // by path
	sel      string          // path of the selected node
	top      int
	rows     []sideRow
	rect     mouse.Rect // area of the rows, set when drawn
	follow   bool       // scroll to keep the selected row visible at the next draw
}

// rebuild flattens the visible part of the tree.
func (s *sidebar) rebuild(t *store.Tree) {
	s.follow = true
	s.rows = s.rows[:0]
	var add func(n *store.Node, depth int)
	add = func(n *store.Node, depth int) {
		s.rows = append(s.rows, sideRow{n, depth})
		if n.IsDir() && s.expanded[n.Path] {
			for _, c := range n.Children {
				add(c, depth+1)
			}
		}
	}
	for _, c := range t.Collections {
		add(c, 0)
	}
	if s.selIndex() < 0 && len(s.rows) > 0 {
		s.sel = s.rows[0].node.Path
	}
}

func (s *sidebar) selIndex() int {
	for i, r := range s.rows {
		if r.node.Path == s.sel {
			return i
		}
	}
	return -1
}

func (s *sidebar) selected() *store.Node {
	if i := s.selIndex(); i >= 0 {
		return s.rows[i].node
	}
	return nil
}

func (s *sidebar) move(d int) {
	s.follow = true
	if len(s.rows) == 0 {
		return
	}
	i := min(max(s.selIndex()+d, 0), len(s.rows)-1)
	s.sel = s.rows[i].node.Path
}

func (s *sidebar) selectIndex(i int) {
	s.follow = true
	if i >= 0 && i < len(s.rows) {
		s.sel = s.rows[i].node.Path
	}
}

// reveal expands all ancestors of a node and selects it.
func (m *Model) reveal(path string) {
	if n := m.tree.Find(path); n != nil {
		for p := n.Parent; p != nil; p = p.Parent {
			m.side.expanded[p.Path] = true
		}
		m.side.sel = path
		m.side.follow = true
		m.side.rebuild(m.tree)
	}
}

func methodShort(method string) string {
	switch strings.ToUpper(method) {
	case "DELETE":
		return "DEL"
	case "OPTIONS":
		return "OPT"
	case "PATCH":
		return "PATCH"
	}
	return strings.ToUpper(method)
}

func (m *Model) methodStyle(method string) lipgloss.Style {
	c := m.th.Text
	switch strings.ToUpper(method) {
	case "GET":
		c = m.th.Good
	case "POST":
		c = m.th.Info
	case "PUT", "PATCH":
		c = m.th.JSONNum
	case "DELETE":
		c = m.th.Bad
	}
	return lipgloss.NewStyle().Foreground(c).Bold(true)
}

// renderSidebar draws the content of the sidebar pane (inside the border) and registers its zones.
func (m *Model) renderSidebar(inner mouse.Rect) string {
	s := &m.side
	focused := m.focus == fSidebar
	title := lipgloss.NewStyle().Foreground(m.th.Title).Bold(true)
	muted := lipgloss.NewStyle().Foreground(m.th.Muted)

	btn := "[+]"
	head := title.Render("Collections")
	gap := max(inner.W-ansi.StringWidth("Collections")-len(btn), 1)
	lines := []string{head + strings.Repeat(" ", gap) + lipgloss.NewStyle().Foreground(m.th.Accent).Render(btn)}
	m.zones.Add("side:plus", mouse.Rect{X: inner.X + inner.W - len(btn), Y: inner.Y, W: len(btn), H: 1})

	rowsRect := mouse.Rect{X: inner.X, Y: inner.Y + 1, W: inner.W, H: max(inner.H-1, 0)}
	s.rect = rowsRect
	m.zones.Add("side:rows", rowsRect)

	if len(s.rows) == 0 {
		lines = append(lines, muted.Render(ansi.Truncate("No collections. Press C to create one.", inner.W, "…")))
	}
	if i := s.selIndex(); i >= 0 && s.follow {
		s.follow = false
		if i < s.top {
			s.top = i
		}
		if i >= s.top+rowsRect.H {
			s.top = i - rowsRect.H + 1
		}
	}
	s.top = min(max(s.top, 0), max(len(s.rows)-rowsRect.H, 0))

	open := map[string]bool{}
	for _, d := range m.docs {
		open[d.path] = true
	}
	for i := 0; i < rowsRect.H && s.top+i < len(s.rows); i++ {
		idx := s.top + i
		r := s.rows[idx]
		n := r.node
		prefix := strings.Repeat("  ", r.depth)
		var label string
		switch {
		case n.IsDir() && s.expanded[n.Path]:
			label = prefix + "▾ " + n.Name
		case n.IsDir():
			label = prefix + "▸ " + n.Name
		default:
			label = prefix + m.methodStyle(n.Req.Method).Render(fmt.Sprintf("%-5s", methodShort(n.Req.Method))) + " " + n.Name
		}
		mark := " "
		if open[n.Path] {
			mark = "•"
		}
		label = ansi.Truncate(label, inner.W-1, "…")
		pad := max(inner.W-1-ansi.StringWidth(label), 0)
		line := label + strings.Repeat(" ", pad) + mark
		switch {
		case idx == m.dropRow:
			line = lipgloss.NewStyle().Background(m.th.Accent).Foreground(m.th.SelBG).Render(ansi.Strip(line))
		case n.Path == s.sel:
			st := lipgloss.NewStyle().Background(m.th.SelBG).Foreground(m.th.Muted)
			if focused {
				st = lipgloss.NewStyle().Background(m.th.SelBG).Foreground(m.th.SelFG).Bold(true)
			}
			line = st.Render(ansi.Strip(line))
		case n.IsDir():
			line = lipgloss.NewStyle().Foreground(m.th.Title).Render(line)
		}
		lines = append(lines, line)
	}
	for len(lines) < inner.H {
		lines = append(lines, "")
	}
	for i, l := range lines {
		if pad := inner.W - ansi.StringWidth(l); pad > 0 {
			lines[i] = l + strings.Repeat(" ", pad)
		}
	}
	return strings.Join(lines[:inner.H], "\n")
}

// rowAt returns the row index at a screen position.
func (s *sidebar) rowAt(x, y int) (int, bool) {
	if !s.rect.Contains(x, y) {
		return 0, false
	}
	idx := s.top + y - s.rect.Y
	return idx, idx >= 0 && idx < len(s.rows)
}
