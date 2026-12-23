// Package confirm is the delete confirmation screen.
package confirm

import (
	"fmt"
	"strings"

	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"

	"handler-one/apps/sshman/internal/model"
	"handler-one/apps/sshman/internal/theme"
	"handler-one/apps/sshman/internal/ui/nav"
)

type keyMap struct {
	Yes, No, Toggle, Accept key.Binding
}

func (k keyMap) ShortHelp() []key.Binding {
	return []key.Binding{k.Toggle, k.Accept, k.Yes, k.No}
}

func (k keyMap) FullHelp() [][]key.Binding { return [][]key.Binding{k.ShortHelp()} }

var keys = keyMap{
	Yes:    key.NewBinding(key.WithKeys("y"), key.WithHelp("y", "yes")),
	No:     key.NewBinding(key.WithKeys("n", "esc"), key.WithHelp("n/esc", "no")),
	Toggle: key.NewBinding(key.WithKeys("left", "right", "tab", "h", "l"), key.WithHelp("←/→", "choose")),
	Accept: key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "accept")),
}

// Model asks the user to confirm the deletion of one connection.
type Model struct {
	theme theme.Theme
	help  help.Model
	conn  model.Connection
	yes   bool // The selected answer. The default is No.
}

// New creates the confirmation for conn.
func New(th theme.Theme, conn model.Connection) *Model {
	h := help.New()
	h.Styles = th.HelpStyles()
	return &Model{theme: th, help: h, conn: conn}
}

// Init implements nav.Screen.
func (m *Model) Init() tea.Cmd { return nil }

// Update implements nav.Screen.
func (m *Model) Update(msg tea.Msg) (nav.Screen, tea.Cmd) {
	press, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return m, nil
	}
	switch {
	case key.Matches(press, keys.Yes):
		return m, nav.Send(nav.DeleteConnectionMsg{Conn: m.conn})
	case key.Matches(press, keys.No):
		return m, nav.Send(nav.OpenMenuMsg{})
	case key.Matches(press, keys.Toggle):
		m.yes = !m.yes
	case key.Matches(press, keys.Accept):
		if m.yes {
			return m, nav.Send(nav.DeleteConnectionMsg{Conn: m.conn})
		}
		return m, nav.Send(nav.OpenMenuMsg{})
	}
	return m, nil
}

// View implements nav.Screen.
func (m *Model) View() string {
	var b strings.Builder
	b.WriteString(m.theme.Title.Render("Delete connection"))
	b.WriteString("\n\n")
	b.WriteString(m.theme.Item.Render(fmt.Sprintf("Delete %q (%s@%s:%d)?",
		m.conn.Name, m.conn.User, m.conn.Host, m.conn.Port)))
	b.WriteString("\n")
	b.WriteString(m.theme.Muted.Render("The saved data cannot be recovered."))
	b.WriteString("\n\n")
	b.WriteString(m.option("Yes", m.yes) + "   " + m.option("No", !m.yes))
	b.WriteString("\n\n")
	b.WriteString(m.help.View(keys))
	return m.theme.Box.Render(b.String())
}

func (m *Model) option(label string, selected bool) string {
	if selected {
		return m.theme.Selected.Render("[ " + label + " ]")
	}
	return m.theme.Muted.Render("  " + label + "  ")
}
