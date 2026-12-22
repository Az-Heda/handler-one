package ui

import (
	"slices"
	"strings"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"handler-one/apps/gitlane/internal/config"
)

// The command line is the ":" line at the bottom. It finds a command by its name, its
// description or its key, and runs it. The list of matches opens above the line, with the
// best match next to the line.

// commandRowsMax is the largest number of matches on the screen.
const commandRowsMax = 8

const commandOnlyHint = "Command mode: press : and type a command."

// commandOnlyKey handles a key while only movement keys and the command line work. handled
// is false when the key has its normal function.
func (a *App) commandOnlyKey(k string) (tea.Cmd, bool) {
	if !a.cfg.CommandOnly || a.screen != nil || k == "ctrl+c" {
		return nil, false // full-screen views keep their keys: they are not commands
	}
	if a.showHelp {
		if a.keys.Quit.Matches(k) { // close the help instead of the program
			a.showHelp = false
			return nil, true
		}
		return nil, false
	}
	for _, b := range []config.Binding{a.keys.Up, a.keys.Down, a.keys.Left, a.keys.Right, a.keys.PageUp, a.keys.PageDown,
		a.keys.Top, a.keys.Bottom, a.keys.NextPane, a.keys.PrevPane, a.keys.Enter, a.keys.Esc,
		a.keys.CommandLine} {
		if b.Matches(k) {
			return nil, false
		}
	}
	a.status = commandOnlyHint
	return nil, true
}

func (a *App) openCommandLine() {
	ti := textinput.New()
	ti.Prompt = ":"
	st := ti.Styles()
	st.Cursor.Blink = false
	ti.SetStyles(st)
	ti.Focus()
	m := &modal{kind: modalCommand, input: ti, items: a.paletteItems()}
	a.modal = m
	a.matchCommands()
}

// commandName returns the name that a user can type, for example new_branch.
func (a *App) commandName(b config.Binding) string {
	if i, ok := customIndex(b); ok {
		return a.cfg.Commands[i].Name
	}
	return a.keys.Name(b)
}

// commandRank orders the matches: the exact key first, then the exact name, the start of a
// name, and at last all words in the name or the description. A negative rank is no match.
// Keys are case-sensitive, because p and P are different commands.
func (a *App) commandRank(b config.Binding, query string) int {
	if query == "" {
		return 0
	}
	name, q := strings.ToLower(a.commandName(b)), strings.ToLower(query)
	switch {
	case slices.Contains(b.Keys, query):
		return 0
	case name == q:
		return 1
	case strings.HasPrefix(name, q):
		return 2
	}
	text := name + " " + strings.ToLower(b.Help)
	for _, w := range strings.Fields(q) {
		if !strings.Contains(text, w) {
			return -1
		}
	}
	return 3
}

// matchCommands selects and orders the items for the text of the line.
func (a *App) matchCommands() {
	m := a.modal
	query := strings.TrimSpace(m.input.Value())
	m.shown = m.shown[:0:0]
	for rank := 0; rank <= 3; rank++ {
		for _, b := range m.items {
			if a.commandRank(b, query) == rank {
				m.shown = append(m.shown, b)
			}
		}
	}
	m.cursor = listState{}
	m.cursor.set(0, len(m.shown), a.commandRows())
}

func (a *App) commandRows() int { return min(max(a.height-8, 3), commandRowsMax) }

func (a *App) onCommandKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	m := a.modal
	rows := a.commandRows()
	switch msg.String() {
	case "esc":
		a.modal = nil
	case "up", "tab", "ctrl+k": // the list grows upwards
		m.cursor.move(1, len(m.shown), rows)
	case "down", "shift+tab", "ctrl+j":
		m.cursor.move(-1, len(m.shown), rows)
	case "enter":
		if len(m.shown) == 0 {
			a.modal = nil
			a.status = "No command matches " + m.input.Value()
			return a, nil
		}
		return a.runItem(m.shown[min(m.cursor.cursor, len(m.shown)-1)])
	case "backspace":
		if m.input.Value() == "" {
			a.modal = nil
			return a, nil
		}
		fallthrough
	default:
		var cmd tea.Cmd
		m.input, cmd = m.input.Update(msg)
		a.matchCommands()
		return a, cmd
	}
	return a, nil
}

// viewCommandLine draws the matches and the line over the bottom of the view.
func (a *App) viewCommandLine(base string) string {
	m := a.modal
	w := max(a.width, 1)
	var lines []string
	start, end := m.cursor.window(len(m.shown), a.commandRows())
	for i := end - 1; i >= start; i-- {
		b := m.shown[i]
		key := b.Key
		if _, ok := customIndex(b); ok {
			key = "run"
		}
		plain := fit(" "+fit(key, 12)+" "+fit(a.commandName(b), 18)+" "+b.Help, w)
		styled := " " + a.theme.Hash.Render(fit(key, 12)) + " " + fit(a.commandName(b), 18) + " " + a.theme.Muted.Render(b.Help)
		lines = append(lines, a.row(plain, fit(styled, w), i == m.cursor.cursor, w))
	}
	if len(m.shown) == 0 {
		lines = append(lines, fit(a.theme.Muted.Render(" No command matches."), w))
	}
	m.input.SetWidth(max(w-2, 10))
	lines = append(lines, ansi.Truncate(m.input.View(), w, ""))

	out := strings.Split(base, "\n")
	out = out[:max(len(out)-len(lines), 0)]
	return strings.Join(append(out, lines...), "\n")
}
