package ui

import (
	"fmt"
	"strings"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"

	"handler-one/apps/gitlane/internal/config"
)

// keyMsg builds the key press for a key name such as "ctrl+f", "shift+tab" or "G".
func keyMsg(s string) (tea.KeyPressMsg, bool) {
	var mod tea.KeyMod
	base := s
	for {
		switch {
		case strings.HasPrefix(base, "ctrl+") && len(base) > 5:
			mod |= tea.ModCtrl
			base = base[5:]
			continue
		case strings.HasPrefix(base, "alt+") && len(base) > 4:
			mod |= tea.ModAlt
			base = base[4:]
			continue
		case strings.HasPrefix(base, "shift+") && len(base) > 6:
			mod |= tea.ModShift
			base = base[6:]
			continue
		}
		break
	}
	named := map[string]rune{
		"tab": tea.KeyTab, "enter": tea.KeyEnter, "esc": tea.KeyEscape, "up": tea.KeyUp, "down": tea.KeyDown,
		"left": tea.KeyLeft, "right": tea.KeyRight, "pgup": tea.KeyPgUp, "pgdown": tea.KeyPgDown,
		"home": tea.KeyHome, "end": tea.KeyEnd, "backspace": tea.KeyBackspace, "delete": tea.KeyDelete,
	}
	if code, ok := named[base]; ok {
		return tea.KeyPressMsg{Code: code, Mod: mod}, true
	}
	if base == "space" {
		return tea.KeyPressMsg{Code: tea.KeySpace, Text: " ", Mod: mod}, true
	}
	r := []rune(base)
	if len(r) != 1 {
		return tea.KeyPressMsg{}, false
	}
	if mod&(tea.ModCtrl|tea.ModAlt) != 0 {
		return tea.KeyPressMsg{Code: r[0], Mod: mod}, true
	}
	return tea.KeyPressMsg{Code: r[0], Text: base, Mod: mod}, true
}

func (a *App) openPalette() {
	ti := textinput.New()
	ti.Prompt = "> "
	st := ti.Styles()
	st.Cursor.Blink = false
	ti.SetStyles(st)
	ti.Placeholder = "type to filter"
	ti.Focus()
	m := &modal{kind: modalPalette, input: ti, items: a.paletteItems()}
	m.filter(a.paletteRows())
	a.modal = m
}

// filter selects the items that contain every word of the input.
func (m *modal) filter(rows int) {
	words := strings.Fields(strings.ToLower(m.input.Value()))
	m.shown = m.shown[:0:0]
	for _, b := range m.items {
		text := strings.ToLower(b.Help + " " + b.Key)
		ok := true
		for _, w := range words {
			if !strings.Contains(text, w) {
				ok = false
			}
		}
		if ok {
			m.shown = append(m.shown, b)
		}
	}
	m.cursor.set(0, len(m.shown), rows)
}

// paletteRows returns how many commands the palette shows. The dialog must fit in the terminal.
func (a *App) paletteRows() int { return min(max(a.height-8, 3), 12) }

func (a *App) onPaletteKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	m := a.modal
	rows := a.paletteRows()
	switch msg.String() {
	case "esc":
		a.modal = nil
	case "up", "ctrl+k":
		m.cursor.move(-1, len(m.shown), rows)
	case "down", "ctrl+j":
		m.cursor.move(1, len(m.shown), rows)
	case "pgup":
		m.cursor.move(-rows, len(m.shown), rows)
	case "pgdown":
		m.cursor.move(rows, len(m.shown), rows)
	case "enter":
		if len(m.shown) == 0 {
			a.modal = nil
			return a, nil
		}
		return a.runItem(m.shown[min(m.cursor.cursor, len(m.shown)-1)])
	default:
		var cmd tea.Cmd
		m.input, cmd = m.input.Update(msg)
		m.filter(rows)
		return a, cmd
	}
	return a, nil
}

// runItem closes the dialog and runs a command of the palette or of the command line.
func (a *App) runItem(b config.Binding) (tea.Model, tea.Cmd) {
	a.modal = nil
	if i, ok := customIndex(b); ok {
		return a, a.runCustom(i)
	}
	km, ok := keyMsg(b.Keys[0])
	if !ok {
		a.status = "Cannot send the key " + b.Keys[0]
		return a, nil
	}
	return a.handleKey(km) // also in command mode, where onKey blocks the key
}

func (a *App) paletteLines(w, h int) []string {
	m := a.modal
	m.input.SetWidth(max(w-4, 10))
	lines := []string{m.input.View(), ""}
	if len(m.shown) == 0 {
		lines = append(lines, a.theme.Muted.Render("No command matches."))
	}
	start, end := m.cursor.window(len(m.shown), a.paletteRows())
	for i := start; i < end; i++ {
		b := m.shown[i]
		plain := fmt.Sprintf(" %-12s %s", b.Key, b.Help)
		styled := " " + a.theme.Hash.Render(fmt.Sprintf("%-12s", b.Key)) + " " + b.Help
		lines = append(lines, a.row(plain, styled, i == m.cursor.cursor, w))
	}
	return append(lines, "", a.theme.Muted.Render("↑↓ choose    enter: run    esc: close"))
}
