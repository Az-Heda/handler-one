// Package menu is the main menu screen.
package menu

import (
	"strings"

	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"

	"handler-one/apps/sshman/internal/theme"
	"handler-one/apps/sshman/internal/ui/nav"
)

type item struct {
	label string
	msg   tea.Msg
}

var items = []item{
	{"Connect", nav.OpenPickerMsg{Mode: nav.ModeConnect}},
	{"New", nav.OpenFormMsg{}},
	{"Delete", nav.OpenPickerMsg{Mode: nav.ModeDelete}},
	{"Update", nav.OpenPickerMsg{Mode: nav.ModeUpdate}},
	{"Settings", nav.OpenSettingsMsg{}},
	{"Quit", nav.QuitMsg{}},
}

type keyMap struct {
	Up, Down, Select, Quit key.Binding
}

func (k keyMap) ShortHelp() []key.Binding {
	return []key.Binding{k.Up, k.Down, k.Select, k.Quit}
}

func (k keyMap) FullHelp() [][]key.Binding { return [][]key.Binding{k.ShortHelp()} }

var keys = keyMap{
	Up:     key.NewBinding(key.WithKeys("up", "k"), key.WithHelp("↑/k", "up")),
	Down:   key.NewBinding(key.WithKeys("down", "j"), key.WithHelp("↓/j", "down")),
	Select: key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "select")),
	Quit:   key.NewBinding(key.WithKeys("q", "esc"), key.WithHelp("q", "quit")),
}

// Model is the main menu.
type Model struct {
	theme  theme.Theme
	help   help.Model
	cursor int
}

// New creates the menu.
func New(th theme.Theme) *Model {
	h := help.New()
	h.Styles = th.HelpStyles()
	return &Model{theme: th, help: h}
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
	case key.Matches(press, keys.Up):
		m.cursor = (m.cursor - 1 + len(items)) % len(items)
	case key.Matches(press, keys.Down):
		m.cursor = (m.cursor + 1) % len(items)
	case key.Matches(press, keys.Select):
		return m, nav.Send(items[m.cursor].msg)
	case key.Matches(press, keys.Quit):
		return m, nav.Send(nav.QuitMsg{})
	}
	return m, nil
}

// View implements nav.Screen.
func (m *Model) View() string {
	var b strings.Builder
	b.WriteString(m.theme.Title.Render("sshman"))
	b.WriteString("\n\n")
	for i, it := range items {
		if i == m.cursor {
			b.WriteString(m.theme.Selected.Render("> " + it.label))
		} else {
			b.WriteString(m.theme.Item.Render("  " + it.label))
		}
		b.WriteString("\n")
	}
	b.WriteString("\n")
	b.WriteString(m.help.View(keys))
	return m.theme.Box.Render(b.String())
}
