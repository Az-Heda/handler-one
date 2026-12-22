package components

import (
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"handler-one/apps/postcli/internal/core"
	"handler-one/apps/postcli/internal/ui/mouse"
	"handler-one/apps/postcli/internal/ui/theme"
)

// Columns of the table.
const (
	colCheck = 0
	colKey   = 1
	colValue = 2
	colSec   = 3
)

// KVTable edits a list of key-value rows. The last row is always an empty row for new data.
//
// Keys: up/down change the row. left/right change the cell (at the edge of the text).
// enter goes to the next cell. space toggles a check box. ctrl+d deletes the row.
type KVTable struct {
	Rows   []core.KV
	Secret bool // show the "secret" column (for variables)
	Has    func(name string) bool

	Version int

	row, col int
	top      int
	ed       *Editor
	rect     mouse.Rect
}

// NewKVTable creates a table.
func NewKVTable() *KVTable {
	t := &KVTable{col: colKey, ed: NewEditor(false)}
	return t
}

// SetRows replaces the rows.
func (t *KVTable) SetRows(rows []core.KV) {
	t.Rows = append([]core.KV(nil), rows...)
	t.row, t.col, t.top = 0, colKey, 0
	t.load()
	t.Version++
}

// Clean returns the rows that are not empty.
func (t *KVTable) Clean() []core.KV {
	var out []core.KV
	for _, r := range t.Rows {
		if r.Key != "" || r.Value != "" {
			out = append(out, r)
		}
	}
	return out
}

// CountEnabled returns the number of enabled rows with a key.
func (t *KVTable) CountEnabled() int {
	n := 0
	for _, r := range t.Rows {
		if r.Enabled() && r.Key != "" {
			n++
		}
	}
	return n
}

// Selected returns the selected row and column.
func (t *KVTable) Selected() (row, col int) { return t.row, t.col }

func (t *KVTable) maxCol() int {
	if t.Secret {
		return colSec
	}
	return colValue
}

func (t *KVTable) cellText() string {
	if t.row >= len(t.Rows) {
		return ""
	}
	if t.col == colKey {
		return t.Rows[t.row].Key
	}
	return t.Rows[t.row].Value
}

// load copies the selected cell into the editor.
func (t *KVTable) load() {
	if t.col == colKey || t.col == colValue {
		t.ed.SetText(t.cellText())
		t.ed.MoveEnd()
		t.ed.Mask = t.col == colValue && t.row < len(t.Rows) && t.Rows[t.row].Secret
	}
	t.ed.Has = t.Has
}

// commit writes the editor text into the selected cell.
func (t *KVTable) commit() {
	if t.col != colKey && t.col != colValue {
		return
	}
	text := t.ed.Text()
	if t.row >= len(t.Rows) {
		if text == "" {
			return
		}
		t.Rows = append(t.Rows, core.KV{})
	}
	if t.col == colKey {
		t.Rows[t.row].Key = text
	} else {
		t.Rows[t.row].Value = text
	}
	t.Version++
}

func (t *KVTable) selectCell(row, col int) {
	row = min(max(row, 0), len(t.Rows))
	col = min(max(col, colCheck), t.maxCol())
	t.row, t.col = row, col
	t.load()
}

func (t *KVTable) toggle(row, col int) {
	if row >= len(t.Rows) {
		return
	}
	if col == colCheck {
		t.Rows[row].Disabled = !t.Rows[row].Disabled
	} else if col == colSec {
		t.Rows[row].Secret = !t.Rows[row].Secret
		if row == t.row {
			t.load()
		}
	}
	t.Version++
}

func (t *KVTable) deleteRow(row int) {
	if row < 0 || row >= len(t.Rows) {
		return
	}
	t.Rows = append(t.Rows[:row], t.Rows[row+1:]...)
	t.Version++
	t.selectCell(min(t.row, len(t.Rows)), t.col)
}

// HandleKey handles a key. It returns false when the table does not use the key.
func (t *KVTable) HandleKey(msg tea.KeyPressMsg) bool {
	switch msg.String() {
	case "up":
		if t.row == 0 {
			return false
		}
		t.selectCell(t.row-1, t.col)
		return true
	case "down":
		if t.row >= len(t.Rows) {
			return false
		}
		t.selectCell(t.row+1, t.col)
		return true
	case "left":
		if t.col == colCheck {
			return false
		}
		if t.col == colSec || t.ed.AtStart() {
			t.selectCell(t.row, t.col-1)
			if t.col == colValue || t.col == colKey {
				t.ed.MoveEnd()
			}
			return true
		}
	case "right":
		switch {
		case t.col == colCheck:
			t.selectCell(t.row, colKey)
			t.ed.MoveStart()
			return true
		case t.col == colSec:
			return false
		case t.ed.AtEnd():
			if t.col >= t.maxCol() {
				return false
			}
			t.selectCell(t.row, t.col+1)
			if t.col == colValue {
				t.ed.MoveStart()
			}
			return true
		}
	case "enter":
		switch t.col {
		case colCheck, colSec:
			t.toggle(t.row, t.col)
		case colKey:
			t.selectCell(t.row, colValue)
		default:
			if t.row < len(t.Rows) {
				t.selectCell(t.row+1, colKey)
			}
		}
		return true
	case "space":
		if t.col == colCheck || t.col == colSec {
			t.toggle(t.row, t.col)
			return true
		}
	case "ctrl+d":
		t.deleteRow(t.row)
		return true
	}
	if t.col != colKey && t.col != colValue {
		return false
	}
	before := t.ed.Version
	handled := t.ed.HandleKey(msg)
	if t.ed.Version != before {
		t.commit()
	}
	return handled
}

// HandlePaste inserts pasted text into the selected cell.
func (t *KVTable) HandlePaste(s string) {
	if t.col != colKey && t.col != colValue {
		return
	}
	t.ed.Insert(s)
	t.commit()
}

type geometry struct{ checkW, keyX, keyW, valX, valW, secX, delX int }

func (t *KVTable) geometry(w int) geometry {
	g := geometry{checkW: 4}
	secW := 0
	if t.Secret {
		secW = 4
	}
	rest := max(w-g.checkW-2-secW, 4)
	g.keyX = g.checkW
	g.keyW = max(rest*2/5, 3)
	g.valX = g.keyX + g.keyW + 1
	g.valW = max(rest-g.keyW-1, 1)
	g.secX = g.valX + g.valW + 1
	g.delX = w - 2
	return g
}

// Click handles a click on a cell of the screen.
func (t *KVTable) Click(x, y int) {
	if t.rect.Empty() {
		return
	}
	relY := y - t.rect.Y - 1
	if relY < 0 {
		return
	}
	row := t.top + relY
	if row > len(t.Rows) {
		return
	}
	g := t.geometry(t.rect.W)
	relX := x - t.rect.X
	switch {
	case relX >= g.delX && row < len(t.Rows):
		t.deleteRow(row)
	case relX < g.checkW:
		t.selectCell(row, colCheck)
		t.toggle(row, colCheck)
	case t.Secret && relX >= g.secX && relX < g.secX+4:
		t.selectCell(row, colSec)
		t.toggle(row, colSec)
	case relX >= g.valX:
		t.selectCell(row, colValue)
		t.ed.Click(x, t.rect.Y+1+(row-t.top))
	default:
		t.selectCell(row, colKey)
		t.ed.Click(x, t.rect.Y+1+(row-t.top))
	}
}

// Wheel scrolls the rows.
func (t *KVTable) Wheel(delta int) {
	t.top = min(max(t.top+delta, 0), len(t.Rows))
}

// Render draws the table in a rectangle.
func (t *KVTable) Render(rect mouse.Rect, focused bool, th theme.Theme) string {
	t.rect = rect
	if rect.Empty() {
		return ""
	}
	g := t.geometry(rect.W)
	visible := rect.H - 1
	if visible > 0 {
		if t.row < t.top {
			t.top = t.row
		}
		if t.row >= t.top+visible {
			t.top = t.row - visible + 1
		}
	}
	muted := lipgloss.NewStyle().Foreground(th.Muted)
	head := make([]rune, rect.W)
	for i := range head {
		head[i] = ' '
	}
	put := func(x int, s string) {
		for i, r := range []rune(s) {
			if x+i < len(head) {
				head[x+i] = r
			}
		}
	}
	put(g.keyX, "Key")
	put(g.valX, "Value")
	if t.Secret {
		put(g.secX, "Sec")
	}
	lines := []string{muted.Render(string(head))}

	for i := 0; i < visible; i++ {
		idx := t.top + i
		if idx > len(t.Rows) {
			lines = append(lines, strings.Repeat(" ", rect.W))
			continue
		}
		lines = append(lines, t.renderRow(idx, g, rect, i, focused, th))
	}
	return strings.Join(lines, "\n")
}

func (t *KVTable) renderRow(idx int, g geometry, rect mouse.Rect, line int, focused bool, th theme.Theme) string {
	var row core.KV
	exists := idx < len(t.Rows)
	if exists {
		row = t.Rows[idx]
	}
	rowTheme := th
	if row.Disabled {
		rowTheme.Text = th.Muted
	}
	box := func(on bool, sel bool) string {
		s := "[ ]"
		if on {
			s = "[x]"
		}
		if !exists {
			s = "   "
		}
		st := lipgloss.NewStyle().Foreground(th.Text)
		if sel && focused {
			st = st.Reverse(true)
		}
		return st.Render(s)
	}
	var b strings.Builder
	b.WriteString(box(!row.Disabled, idx == t.row && t.col == colCheck))
	b.WriteString(" ")

	y := rect.Y + 1 + line
	cell := func(text string, x, w, col int) string {
		if idx == t.row && t.col == col && focused {
			return t.ed.Render(mouse.Rect{X: rect.X + x, Y: y, W: w, H: 1}, true, rowTheme)
		}
		mask := col == colValue && row.Secret
		var has func(string) bool
		if !row.Disabled {
			has = t.Has
		}
		return RenderLine([]rune(text), 0, w, -1, mask, has, rowTheme)
	}
	b.WriteString(cell(row.Key, g.keyX, g.keyW, colKey))
	b.WriteString(" ")
	b.WriteString(cell(row.Value, g.valX, g.valW, colValue))
	used := g.valX + g.valW
	if t.Secret {
		b.WriteString(" ")
		b.WriteString(box(row.Secret, idx == t.row && t.col == colSec))
		used = g.secX + 3
	}
	if pad := g.delX - used; pad > 0 {
		b.WriteString(strings.Repeat(" ", pad))
	}
	if exists {
		b.WriteString(lipgloss.NewStyle().Foreground(th.Muted).Render(" ×"))
	} else {
		b.WriteString("  ")
	}
	return b.String()
}
