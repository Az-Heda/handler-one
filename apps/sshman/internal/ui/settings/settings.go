// Package settings is the settings screen. It sets the theme.
package settings

import (
	"fmt"
	"strings"

	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"

	"handler-one/apps/sshman/internal/theme"
	"handler-one/apps/sshman/internal/ui/nav"
	"handler-one/apps/sshman/internal/ui/scroll"
)

type keyMap struct {
	Up, Down, Back key.Binding
}

func (k keyMap) ShortHelp() []key.Binding { return []key.Binding{k.Up, k.Down, k.Back} }

func (k keyMap) FullHelp() [][]key.Binding { return [][]key.Binding{k.ShortHelp()} }

var keys = keyMap{
	Up:   key.NewBinding(key.WithKeys("up", "k"), key.WithHelp("↑/k", "previous theme")),
	Down: key.NewBinding(key.WithKeys("down", "j"), key.WithHelp("↓/j", "next theme")),
	Back: key.NewBinding(key.WithKeys("esc", "q"), key.WithHelp("esc", "back")),
}

// reservedRows is the number of screen rows that are not list rows.
const reservedRows = 16

// Model is the settings screen.
type Model struct {
	theme  theme.Theme
	help   help.Model
	names  []string
	cursor int
	offset int
	height int
}

// New creates the screen. th is the current theme.
func New(th theme.Theme) *Model {
	m := &Model{names: theme.Names(), height: 24}
	m.apply(th)
	for i, n := range m.names {
		if n == th.Name {
			m.cursor = i
		}
	}
	m.scroll()
	return m
}

// apply sets the theme of the screen.
func (m *Model) apply(th theme.Theme) {
	m.theme = th
	m.help = help.New()
	m.help.Styles = th.HelpStyles()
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
	case key.Matches(press, keys.Up):
		return m.choose((m.cursor - 1 + len(m.names)) % len(m.names))
	case key.Matches(press, keys.Down):
		return m.choose((m.cursor + 1) % len(m.names))
	}
	return nil
}

// choose selects a theme, shows it at once and asks the root model to save it.
func (m *Model) choose(i int) tea.Cmd {
	m.cursor = i
	m.scroll()
	m.apply(theme.New(m.names[i], m.theme.Dark))
	return nav.Send(nav.SaveThemeMsg{Name: m.names[i]})
}

func (m *Model) visibleRows() int {
	return max(3, m.height-reservedRows)
}

func (m *Model) scroll() {
	m.offset = scroll.Offset(m.offset, m.cursor, len(m.names), m.visibleRows())
}

// View implements nav.Screen.
func (m *Model) View() string {
	var b strings.Builder
	b.WriteString(m.theme.Title.Render("Settings"))
	b.WriteString("\n\n")
	b.WriteString(m.theme.Label.Render("Theme"))
	b.WriteString("\n")
	end := min(len(m.names), m.offset+m.visibleRows())
	for i := m.offset; i < end; i++ {
		b.WriteString(m.row(i))
		b.WriteString("\n")
	}
	if len(m.names) > m.visibleRows() {
		b.WriteString(m.theme.Muted.Render(fmt.Sprintf("  %d of %d", m.cursor+1, len(m.names))))
		b.WriteString("\n")
	}
	b.WriteString("\n")
	b.WriteString(m.preview())
	b.WriteString("\n\n")
	b.WriteString(m.help.View(keys))
	return m.theme.Box.Render(b.String())
}

func (m *Model) row(i int) string {
	th := theme.New(m.names[i], m.theme.Dark)
	swatch := lipglossSwatch(th)
	name := m.names[i]
	if i == m.cursor {
		return m.theme.Selected.Render("> ") + swatch + " " + m.theme.Selected.Render(name)
	}
	return "  " + swatch + " " + m.theme.Item.Render(name)
}

func lipglossSwatch(th theme.Theme) string {
	return th.Selected.Render("●")
}

// preview shows how the selected theme looks.
func (m *Model) preview() string {
	return m.theme.Label.Render("Preview: ") +
		m.theme.Title.Render("Title") + "  " +
		m.theme.Selected.Render("Selected") + "  " +
		m.theme.Item.Render("Item") + "  " +
		m.theme.Muted.Render("Muted")
}
