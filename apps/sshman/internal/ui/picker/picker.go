// Package picker is the connection list. Connect, Update and Delete share it.
package picker

import (
	"fmt"
	"strings"

	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"

	"handler-one/apps/sshman/internal/model"
	"handler-one/apps/sshman/internal/theme"
	"handler-one/apps/sshman/internal/ui/nav"
	"handler-one/apps/sshman/internal/ui/scroll"
)

type keyMap struct {
	Up, Down, Select, Back key.Binding
}

func (k keyMap) ShortHelp() []key.Binding {
	return []key.Binding{k.Up, k.Down, k.Select, k.Back}
}

func (k keyMap) FullHelp() [][]key.Binding { return [][]key.Binding{k.ShortHelp()} }

var keys = keyMap{
	Up:     key.NewBinding(key.WithKeys("up", "k"), key.WithHelp("↑/k", "up")),
	Down:   key.NewBinding(key.WithKeys("down", "j"), key.WithHelp("↓/j", "down")),
	Select: key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "select")),
	Back:   key.NewBinding(key.WithKeys("esc", "q"), key.WithHelp("esc", "back")),
}

// reservedRows is the number of screen rows that are not list rows.
const reservedRows = 14

// Model is the connection list.
type Model struct {
	theme  theme.Theme
	help   help.Model
	mode   nav.Mode
	conns  []model.Connection
	cursor int
	offset int
	height int
}

// New creates a list for a mode. conns is already sorted.
func New(th theme.Theme, mode nav.Mode, conns []model.Connection) *Model {
	h := help.New()
	h.Styles = th.HelpStyles()
	return &Model{theme: th, help: h, mode: mode, conns: conns, height: 24}
}

// Init implements nav.Screen.
func (m *Model) Init() tea.Cmd { return nil }

// Update implements nav.Screen.
func (m *Model) Update(msg tea.Msg) (nav.Screen, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.height = msg.Height
		m.scroll()
	case tea.KeyPressMsg:
		return m, m.handleKey(msg)
	}
	return m, nil
}

func (m *Model) handleKey(press tea.KeyPressMsg) tea.Cmd {
	switch {
	case key.Matches(press, keys.Back):
		return nav.Send(nav.OpenMenuMsg{})
	case len(m.conns) == 0:
		return nil
	case key.Matches(press, keys.Up):
		m.cursor = (m.cursor - 1 + len(m.conns)) % len(m.conns)
		m.scroll()
	case key.Matches(press, keys.Down):
		m.cursor = (m.cursor + 1) % len(m.conns)
		m.scroll()
	case key.Matches(press, keys.Select):
		return nav.Send(m.selected())
	}
	return nil
}

// selected returns the message for the chosen connection and the mode.
func (m *Model) selected() tea.Msg {
	c := m.conns[m.cursor]
	switch m.mode {
	case nav.ModeUpdate:
		return nav.OpenFormMsg{Conn: &c}
	case nav.ModeDelete:
		return nav.OpenConfirmMsg{Conn: c}
	default:
		return nav.ConnectMsg{Conn: c}
	}
}

func (m *Model) visibleRows() int {
	return max(3, m.height-reservedRows)
}

func (m *Model) scroll() {
	m.offset = scroll.Offset(m.offset, m.cursor, len(m.conns), m.visibleRows())
}

// View implements nav.Screen.
func (m *Model) View() string {
	var b strings.Builder
	b.WriteString(m.theme.Title.Render(m.mode.Title()))
	b.WriteString("\n\n")
	if len(m.conns) == 0 {
		b.WriteString(m.theme.Muted.Render("No saved connections."))
		b.WriteString("\n")
	} else {
		m.writeRows(&b)
		b.WriteString("\n")
		b.WriteString(m.details(m.conns[m.cursor]))
	}
	b.WriteString("\n")
	b.WriteString(m.help.View(keys))
	return m.theme.Box.Render(b.String())
}

func (m *Model) writeRows(b *strings.Builder) {
	end := min(len(m.conns), m.offset+m.visibleRows())
	for i := m.offset; i < end; i++ {
		c := m.conns[i]
		line := fmt.Sprintf("%s  %s", c.Name, m.theme.Muted.Render(address(c)))
		if i == m.cursor {
			b.WriteString(m.theme.Selected.Render("> ") + m.theme.Selected.Render(c.Name) +
				"  " + m.theme.Muted.Render(address(c)))
		} else {
			b.WriteString("  " + m.theme.Item.Render(line))
		}
		b.WriteString("\n")
	}
	if len(m.conns) > m.visibleRows() {
		b.WriteString(m.theme.Muted.Render(fmt.Sprintf("  %d of %d", m.cursor+1, len(m.conns))))
		b.WriteString("\n")
	}
}

// details shows the secondary fields of the selected connection.
func (m *Model) details(c model.Connection) string {
	var parts []string
	for _, f := range [][2]string{
		{"Description", c.Description},
		{"OS", c.OS},
		{"Tags", c.Tags},
		{"Auth", c.AuthMethod},
		{"Notes", c.Notes},
	} {
		if f[1] != "" {
			parts = append(parts, m.theme.Label.Render(f[0]+": ")+m.theme.Item.Render(f[1]))
		}
	}
	return strings.Join(parts, "\n") + "\n"
}

func address(c model.Connection) string {
	return fmt.Sprintf("%s@%s:%d", c.User, c.Host, c.Port)
}
