package components

import (
	"sort"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"handler-one/apps/postcli/internal/ui/mouse"
	"handler-one/apps/postcli/internal/ui/theme"
)

// ModalKind is the type of a modal dialog.
type ModalKind int

// Modal kinds.
const (
	ModalPrompt  ModalKind = iota // one line of text
	ModalConfirm                  // a few buttons
	ModalPicker                   // a list, with an optional filter
)

// ModalResult tells what a key or a click did to a modal.
type ModalResult int

// Results.
const (
	ModalNone   ModalResult = iota // the modal stays open
	ModalOK                        // the user accepted
	ModalCancel                    // the user cancelled
)

// PickerItem is an entry of a picker list.
type PickerItem struct {
	Label  string
	Detail string
	Value  any
}

// Modal is a dialog above the interface. The app uses Tag to know what the dialog is for,
// and Data for the context.
type Modal struct {
	Kind    ModalKind
	Tag     string
	Data    any
	Title   string
	Message string

	// Prompt
	Ed  *Editor
	Err string

	// Confirm: Buttons are the labels. A button is chosen with its first letter, or with enter.
	Buttons []string

	// Picker
	Items      []PickerItem
	Filterable bool

	sel, top int
	shown    []int // indexes of Items that match the filter
	outer    mouse.Rect
	listRect mouse.Rect
	btnRects []mouse.Rect
	choice   int
}

// NewPrompt creates a one-line text dialog.
func NewPrompt(tag, title, initial string) *Modal {
	ed := NewEditor(false)
	ed.SetText(initial)
	return &Modal{Kind: ModalPrompt, Tag: tag, Title: title, Ed: ed}
}

// NewConfirm creates a dialog with buttons. The first button is the default.
func NewConfirm(tag, title, message string, buttons ...string) *Modal {
	return &Modal{Kind: ModalConfirm, Tag: tag, Title: title, Message: message, Buttons: buttons}
}

// NewPicker creates a list dialog. When filterable is true, typing filters the list.
func NewPicker(tag, title string, items []PickerItem, filterable bool) *Modal {
	m := &Modal{Kind: ModalPicker, Tag: tag, Title: title, Items: items, Filterable: filterable}
	m.Ed = NewEditor(false)
	m.refilter()
	return m
}

// Choice returns the index of the chosen button of a confirm dialog.
func (m *Modal) Choice() int { return m.choice }

// Chosen returns the chosen item of a picker.
func (m *Modal) Chosen() (PickerItem, bool) {
	if m.sel < 0 || m.sel >= len(m.shown) {
		return PickerItem{}, false
	}
	return m.Items[m.shown[m.sel]], true
}

// Count returns the number of items that match the filter.
func (m *Modal) Count() int { return len(m.shown) }

func (m *Modal) refilter() {
	pattern := ""
	if m.Filterable && m.Ed != nil {
		pattern = m.Ed.Text()
	}
	type scored struct{ idx, score int }
	var list []scored
	for i, it := range m.Items {
		sc, ok := FuzzyScore(pattern, it.Label+" "+it.Detail)
		if ok {
			list = append(list, scored{i, sc})
		}
	}
	if pattern != "" {
		sort.SliceStable(list, func(a, b int) bool { return list[a].score > list[b].score })
	}
	m.shown = m.shown[:0]
	for _, s := range list {
		m.shown = append(m.shown, s.idx)
	}
	m.sel, m.top = 0, 0
}

func (m *Modal) move(d int) {
	if len(m.shown) == 0 {
		return
	}
	m.sel = min(max(m.sel+d, 0), len(m.shown)-1)
}

// HandleKey handles a key.
func (m *Modal) HandleKey(msg tea.KeyPressMsg) ModalResult {
	key := msg.String()
	if key == "esc" || key == "ctrl+c" {
		return ModalCancel
	}
	switch m.Kind {
	case ModalPrompt:
		if key == "enter" {
			return ModalOK
		}
		m.Err = ""
		m.Ed.HandleKey(msg)
	case ModalConfirm:
		switch key {
		case "enter":
			m.choice = 0
			return ModalOK
		case "left", "shift+tab":
			m.choice = (m.choice + len(m.Buttons) - 1) % len(m.Buttons)
		case "right", "tab":
			m.choice = (m.choice + 1) % len(m.Buttons)
		case "space":
			return ModalOK
		default:
			for i, b := range m.Buttons {
				if strings.EqualFold(key, string([]rune(b)[:1])) {
					m.choice = i
					return ModalOK
				}
			}
		}
	case ModalPicker:
		switch key {
		case "enter":
			if len(m.shown) > 0 {
				return ModalOK
			}
		case "up":
			m.move(-1)
		case "down":
			m.move(1)
		case "pgup":
			m.move(-8)
		case "pgdown":
			m.move(8)
		case "home":
			m.sel = 0
		case "end":
			m.move(len(m.shown))
		default:
			if m.Filterable {
				before := m.Ed.Version
				m.Ed.HandleKey(msg)
				if m.Ed.Version != before {
					m.refilter()
				}
			}
		}
	}
	return ModalNone
}

// HandlePaste inserts pasted text.
func (m *Modal) HandlePaste(s string) {
	switch {
	case m.Kind == ModalPrompt:
		m.Ed.Insert(s)
		m.Err = ""
	case m.Kind == ModalPicker && m.Filterable:
		m.Ed.Insert(s)
		m.refilter()
	}
}

// Click handles a click on a cell of the screen. A click outside of the dialog cancels it.
func (m *Modal) Click(x, y int) ModalResult {
	if !m.outer.Contains(x, y) {
		return ModalCancel
	}
	switch m.Kind {
	case ModalConfirm:
		for i, r := range m.btnRects {
			if r.Contains(x, y) {
				m.choice = i
				return ModalOK
			}
		}
	case ModalPicker:
		if m.listRect.Contains(x, y) {
			idx := m.top + y - m.listRect.Y
			if idx < len(m.shown) {
				m.sel = idx
				return ModalOK
			}
		}
	case ModalPrompt:
		if len(m.btnRects) == 2 {
			if m.btnRects[0].Contains(x, y) {
				return ModalOK
			}
			if m.btnRects[1].Contains(x, y) {
				return ModalCancel
			}
		}
		m.Ed.Click(x, y)
	}
	return ModalNone
}

// Wheel scrolls the list of a picker.
func (m *Modal) Wheel(delta int) {
	if m.Kind == ModalPicker {
		m.move(delta)
	}
}

// Render draws the dialog for a screen of w x h cells. It returns the box and its position.
func (m *Modal) Render(w, h int, th theme.Theme) (string, mouse.Rect) {
	bw := min(max(w-4, 10), 64)
	var inner []string
	title := lipgloss.NewStyle().Foreground(th.Title).Bold(true)
	muted := lipgloss.NewStyle().Foreground(th.Muted)
	iw := bw - 4 // border and one space of padding on each side

	switch m.Kind {
	case ModalPrompt:
		hint := muted.Render("enter: ok   esc: cancel")
		if m.Err != "" {
			hint = lipgloss.NewStyle().Foreground(th.Bad).Render(truncate(m.Err, iw))
		}
		inner = []string{"", hint}
	case ModalConfirm:
		for _, line := range wrap(m.Message, iw) {
			inner = append(inner, lipgloss.NewStyle().Foreground(th.Text).Render(line))
		}
		inner = append(inner, "")
		inner = append(inner, "") // buttons
	case ModalPicker:
		maxRows := min(max(h-8, 3), 14)
		rows := min(max(len(m.shown), 1), maxRows)
		if m.sel < m.top {
			m.top = m.sel
		}
		if m.sel >= m.top+rows {
			m.top = m.sel - rows + 1
		}
		if m.Filterable {
			inner = append(inner, "")
		}
		for i := 0; i < rows; i++ {
			idx := m.top + i
			if idx >= len(m.shown) {
				if i == 0 {
					inner = append(inner, muted.Render("no match"))
				} else {
					inner = append(inner, "")
				}
				continue
			}
			it := m.Items[m.shown[idx]]
			text := it.Label
			if it.Detail != "" {
				room := iw - ansi.StringWidth(it.Label) - 2
				if room > 3 {
					text += "  " + muted.Render(truncate(it.Detail, room))
				}
			}
			text = ansi.Truncate(text, iw, "…")
			pad := max(iw-ansi.StringWidth(text), 0)
			st := lipgloss.NewStyle().Foreground(th.Text)
			if idx == m.sel {
				st = lipgloss.NewStyle().Foreground(th.SelFG).Background(th.SelBG)
				text = ansi.Strip(text)
			}
			inner = append(inner, st.Render(text+strings.Repeat(" ", pad)))
		}
		if len(m.shown) > rows {
			inner = append(inner, muted.Render(truncate("↑↓ "+itoa(m.sel+1)+"/"+itoa(len(m.shown)), iw)))
		}
	}

	bh := len(inner) + 3 // top border, title, bottom border
	if m.Kind == ModalPrompt {
		bh = 6
	}
	bh = min(bh, max(h-2, 3))
	x, y := max((w-bw)/2, 0), max((h-bh)/3, 0)
	m.outer = mouse.Rect{X: x, Y: y, W: bw, H: bh}

	// Content area rows start at y+2 (border + title).
	rows := make([]string, 0, bh-2)
	rows = append(rows, title.Render(truncate(m.Title, iw)))
	switch m.Kind {
	case ModalPrompt:
		rows = append(rows, m.Ed.Render(mouse.Rect{X: x + 2, Y: y + 2, W: iw, H: 1}, true, th))
		rows = append(rows, inner[1])
		rows = append(rows, m.buttonRow(x, y+1+len(rows), []string{"OK", "Cancel"}, 0, th))
	case ModalConfirm:
		rows = append(rows, inner[:len(inner)-1]...)
		rows = append(rows, m.buttonRow(x, y+1+len(rows), m.Buttons, m.choice, th))
	case ModalPicker:
		start := 0
		if m.Filterable {
			rows = append(rows, m.Ed.Render(mouse.Rect{X: x + 2, Y: y + 2, W: iw, H: 1}, true, th))
			start = 1
		}
		m.listRect = mouse.Rect{X: x + 2, Y: y + 2 + start, W: iw, H: len(inner) - start}
		if len(m.shown) > 0 {
			m.listRect.H = min(m.listRect.H, len(m.shown)-m.top)
		} else {
			m.listRect.H = 0
		}
		rows = append(rows, inner[start:]...)
	}
	for len(rows) < bh-2 {
		rows = append(rows, "")
	}
	rows = rows[:bh-2]
	for i, r := range rows {
		if pad := iw - ansi.StringWidth(r); pad > 0 {
			rows[i] = r + strings.Repeat(" ", pad)
		}
	}
	box := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(th.BorderFocus).
		Padding(0, 1).
		Render(strings.Join(rows, "\n"))
	return box, m.outer
}

func wrap(s string, w int) []string {
	var out []string
	for _, para := range strings.Split(s, "\n") {
		line := ""
		for _, word := range strings.Fields(para) {
			if line != "" && len([]rune(line))+1+len([]rune(word)) > w {
				out = append(out, line)
				line = word
				continue
			}
			if line != "" {
				line += " "
			}
			line += word
		}
		out = append(out, line)
	}
	return out
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var b []byte
	for n > 0 {
		b = append([]byte{byte('0' + n%10)}, b...)
		n /= 10
	}
	if neg {
		b = append([]byte{'-'}, b...)
	}
	return string(b)
}

// Overlay draws box on top of base, with its top-left cell at (x, y).
func Overlay(base, box string, x, y int) string {
	lines := strings.Split(base, "\n")
	for i, bl := range strings.Split(box, "\n") {
		row := y + i
		if row < 0 || row >= len(lines) {
			continue
		}
		w := ansi.StringWidth(bl)
		left := ansi.Truncate(lines[row], x, "")
		if pad := x - ansi.StringWidth(left); pad > 0 {
			left += strings.Repeat(" ", pad)
		}
		right := ansi.TruncateLeft(lines[row], x+w, "")
		lines[row] = left + "\x1b[0m" + bl + "\x1b[0m" + right
	}
	return strings.Join(lines, "\n")
}

// buttonRow draws a row of buttons and stores their areas for the mouse.
// x is the left edge of the box and y the screen row of the buttons.
func (m *Modal) buttonRow(x, y int, labels []string, selected int, th theme.Theme) string {
	m.btnRects = m.btnRects[:0]
	var line strings.Builder
	cx := x + 2
	for i, b := range labels {
		label := "[ " + b + " ]"
		st := lipgloss.NewStyle().Foreground(th.Text)
		if i == selected {
			st = lipgloss.NewStyle().Foreground(th.SelFG).Background(th.SelBG)
		}
		line.WriteString(st.Render(label) + "  ")
		m.btnRects = append(m.btnRects, mouse.Rect{X: cx, Y: y, W: ansi.StringWidth(label), H: 1})
		cx += ansi.StringWidth(label) + 2
	}
	return line.String()
}
