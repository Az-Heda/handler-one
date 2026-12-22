package app

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"handler-one/apps/postcli/internal/ui/components"
	"handler-one/apps/postcli/internal/ui/layout"
	"handler-one/apps/postcli/internal/ui/mouse"
)

// View implements tea.Model.
func (m *Model) View() tea.View {
	v := tea.NewView(m.render())
	v.AltScreen = true
	v.WindowTitle = "postcli"
	if m.mouseOn {
		v.MouseMode = tea.MouseModeCellMotion
	}
	return v
}

// paneOf returns the pane of a focus target: "sidebar", "request" or "response".
func paneOf(f string) string {
	switch f {
	case fSidebar:
		return "sidebar"
	case fRespTabs, fRespBody:
		return "response"
	}
	return "request"
}

// frame draws a border around inner content. The content must already have the inner size.
func (m *Model) frame(inner string, focused bool) string {
	c := m.th.Border
	if focused {
		c = m.th.BorderFocus
	}
	return lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(c).Render(inner)
}

func innerRect(r mouse.Rect) mouse.Rect {
	return mouse.Rect{X: r.X + 1, Y: r.Y + 1, W: max(r.W-2, 0), H: max(r.H-2, 0)}
}

// fit pads or cuts each line to w cells and the list to h lines.
func fit(lines []string, w, h int) string {
	out := make([]string, 0, h)
	for i := 0; i < h; i++ {
		l := ""
		if i < len(lines) {
			l = lines[i]
		}
		if sw := ansi.StringWidth(l); sw > w {
			l = ansi.Truncate(l, w, "")
		} else if sw < w {
			l += strings.Repeat(" ", w-sw)
		}
		out = append(out, l)
	}
	return strings.Join(out, "\n")
}

func (m *Model) render() string {
	if m.w == 0 || m.h == 0 {
		return ""
	}
	m.zones.Reset()
	if !m.lay.OK {
		msg := fmt.Sprintf("Terminal too small: %dx%d. Minimum: %dx%d.", m.w, m.h, layout.MinWidth, layout.MinHeight)
		return lipgloss.NewStyle().Foreground(m.th.Warning).Render(ansi.Truncate(msg, m.w, ""))
	}
	pane := paneOf(m.focus)
	l := m.lay

	m.zones.Add("pane:sidebar", l.Sidebar)
	m.zones.Add("pane:request", l.Request)
	m.zones.Add("pane:response", l.Response)

	reqBox := m.frame(m.renderRequest(), pane == "request")
	panes := reqBox
	if m.responseShown() {
		respBox := m.frame(m.renderResponse(), pane == "response")
		if l.Vertical {
			panes = lipgloss.JoinHorizontal(lipgloss.Top, reqBox, respBox)
		} else {
			panes = lipgloss.JoinVertical(lipgloss.Left, reqBox, respBox)
		}
	}
	main := lipgloss.JoinVertical(lipgloss.Left, m.renderDocTabs(), panes)
	body := main
	if m.sidebarShown() {
		inner := innerRect(l.Sidebar)
		side := m.frame(m.renderSidebar(inner), pane == "sidebar")
		if m.cfg.UI.Sidebar.Position == "right" {
			body = lipgloss.JoinHorizontal(lipgloss.Top, main, side)
		} else {
			body = lipgloss.JoinHorizontal(lipgloss.Top, side, main)
		}
	}
	m.zones.Add("handle:v", l.VHandle)
	m.zones.Add("handle:h", l.HHandle)

	rows := []string{body}
	if m.statusShown() {
		rows = append(rows, m.renderStatus())
	}
	if m.helpShown() {
		rows = append(rows, m.renderHelp())
	}
	out := lipgloss.JoinVertical(lipgloss.Left, rows...)
	if m.overlay != nil {
		out = m.renderOverlay(out)
	}
	if m.modal != nil {
		box, rect := m.modal.Render(m.w, m.h, m.th)
		out = components.Overlay(out, box, rect.X, rect.Y)
	}
	return out
}

func (m *Model) renderStatus() string {
	fg := lipgloss.NewStyle().Foreground(m.th.StatusFG).Background(m.th.StatusBG)
	left := " "
	switch {
	case m.chord != "":
		left += m.chord + " … (waiting for the next key, esc cancels)"
	case m.flash != "" && m.now().Before(m.flashUntil):
		left += m.flash
		if m.flashErr {
			fg2 := lipgloss.NewStyle().Foreground(m.th.Bad).Background(m.th.StatusBG)
			left = fg2.Render(ansi.Truncate(left, m.w/2+m.w/4, "…"))
		}
	default:
		if d := m.curDoc(); d != nil && d.node != nil {
			var trail []string
			for p := d.node.Parent; p != nil; p = p.Parent {
				trail = append([]string{p.Name}, trail...)
			}
			trail = append(trail, d.node.Name)
			left += strings.Join(trail, " › ")
		} else {
			left += "postcli"
		}
	}
	env := m.activeEnvName()
	if env == "" {
		env = "no environment"
	}
	mouseState := "mouse on"
	if !m.mouseOn {
		mouseState = "mouse off"
	}
	const settingsLabel = "settings"
	right := fmt.Sprintf("%s │ env: %s │ %s │ %dx%d ", settingsLabel, env, mouseState, m.w, m.h)
	rw := ansi.StringWidth(right)
	lw := ansi.StringWidth(left)
	if lw+rw+1 > m.w {
		left = ansi.Truncate(left, max(m.w-rw-1, 1), "…")
		lw = ansi.StringWidth(left)
	}
	gap := max(m.w-lw-rw, 1)
	// The environment label is clickable.
	envW := ansi.StringWidth(fmt.Sprintf("env: %s", env))
	m.zones.Add("status:settings", mouse.Rect{X: m.w - rw, Y: m.lay.Status.Y, W: len(settingsLabel), H: 1})
	m.zones.Add("status:env", mouse.Rect{X: m.w - rw + len(settingsLabel) + 3, Y: m.lay.Status.Y, W: envW, H: 1})
	line := left + fg.Render(strings.Repeat(" ", gap)) + fg.Render(right)
	if !strings.Contains(left, "\x1b") {
		line = fg.Render(left) + fg.Render(strings.Repeat(" ", gap)) + fg.Render(right)
	}
	return ansi.Truncate(line, m.w, "")
}

// renderDocTabs draws the tabs of the open requests.
func (m *Model) renderDocTabs() string {
	r := m.lay.DocTabs
	m.doctabs.Items = m.doctabs.Items[:0]
	for _, d := range m.docs {
		name := d.node.Name
		if r := []rune(name); len(r) > 18 {
			name = string(r[:17]) + "…"
		}
		prefix := ""
		if d.pinned {
			prefix += "▪"
		}
		if d.dirty {
			prefix += "●"
		}
		m.doctabs.Items = append(m.doctabs.Items, components.TabItem{Label: name, Prefix: prefix, Closable: !d.pinned})
	}
	m.doctabs.Active = m.cur
	plus := " [+]"
	tabsRect := mouse.Rect{X: r.X, Y: r.Y, W: max(r.W-len(plus), 1), H: 1}
	m.zones.Add("doctab", tabsRect)
	line := m.doctabs.Render(tabsRect, m.focus == fDocTabs, m.th)
	m.zones.Add("doctab:new", mouse.Rect{X: r.X + r.W - len(plus), Y: r.Y, W: len(plus), H: 1})
	return line + lipgloss.NewStyle().Foreground(m.th.Accent).Render(plus)
}
