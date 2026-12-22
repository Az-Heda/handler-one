// Package components holds reusable widgets. They do not depend on the app model.
package components

import (
	"fmt"
	"strconv"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"handler-one/apps/postcli/internal/core"
	"handler-one/apps/postcli/internal/ui/mouse"
	"handler-one/apps/postcli/internal/ui/theme"
)

const maxUndo = 200

type snapshot struct {
	lines    [][]rune
	row, col int
}

// Editor is a text editor. With multiline false it has one line.
// It supports undo and redo, the mouse (click and wheel) and highlighting of {{variables}}.
// Wide characters (for example CJK) are drawn as one cell: the cursor can look shifted for them.
type Editor struct {
	Placeholder string
	Mask        bool // draw each character as a bullet
	ReadOnly    bool
	// Has tells if a variable name can be resolved. When it is nil, variables are not highlighted.
	Has func(name string) bool

	Version int // grows with each change of the text

	multiline bool
	lines     [][]rune
	row, col  int
	top, left int
	rect      mouse.Rect
	undo      []snapshot
	redo      []snapshot
	lastOp    string
}

// NewEditor creates an editor.
func NewEditor(multiline bool) *Editor {
	return &Editor{multiline: multiline, lines: [][]rune{{}}}
}

// SetText replaces the text and clears the undo history.
func (e *Editor) SetText(s string) {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	if !e.multiline {
		s = strings.ReplaceAll(s, "\n", " ")
	}
	e.lines = e.lines[:0]
	for _, l := range strings.Split(s, "\n") {
		e.lines = append(e.lines, []rune(l))
	}
	e.row, e.col, e.top, e.left = 0, 0, 0, 0
	if !e.multiline {
		e.col = len(e.lines[0])
	}
	e.undo, e.redo, e.lastOp = nil, nil, ""
	e.Version++
}

// Text returns the text.
func (e *Editor) Text() string {
	parts := make([]string, len(e.lines))
	for i, l := range e.lines {
		parts[i] = string(l)
	}
	return strings.Join(parts, "\n")
}

// Empty reports whether the editor has no text.
func (e *Editor) Empty() bool { return len(e.lines) == 1 && len(e.lines[0]) == 0 }

// Cursor returns the position of the cursor (row and column, zero-based).
func (e *Editor) Cursor() (row, col int) { return e.row, e.col }

// AtStart reports whether the cursor is at the start of the text.
func (e *Editor) AtStart() bool { return e.row == 0 && e.col == 0 }

// AtEnd reports whether the cursor is at the end of the text.
func (e *Editor) AtEnd() bool { return e.row == len(e.lines)-1 && e.col == len(e.lines[e.row]) }

// MoveEnd puts the cursor at the end of the text.
func (e *Editor) MoveEnd() {
	e.row = len(e.lines) - 1
	e.col = len(e.lines[e.row])
}

// MoveStart puts the cursor at the start of the text.
func (e *Editor) MoveStart() { e.row, e.col = 0, 0 }

func (e *Editor) snap() snapshot {
	cp := make([][]rune, len(e.lines))
	for i, l := range e.lines {
		cp[i] = append([]rune(nil), l...)
	}
	return snapshot{cp, e.row, e.col}
}

// record saves the state before a change. Many typed characters in a row make one undo step.
func (e *Editor) record(op string) {
	if op == e.lastOp && op == "type" {
		return
	}
	e.undo = append(e.undo, e.snap())
	if len(e.undo) > maxUndo {
		e.undo = e.undo[1:]
	}
	e.redo = nil
	e.lastOp = op
}

func (e *Editor) changed() { e.Version++ }

// Insert inserts text at the cursor.
func (e *Editor) Insert(s string) {
	if e.ReadOnly || s == "" {
		return
	}
	s = strings.ReplaceAll(strings.ReplaceAll(s, "\r\n", "\n"), "\r", "\n")
	if !e.multiline {
		s = strings.ReplaceAll(s, "\n", " ")
	}
	e.record("paste")
	e.insert(s)
}

func (e *Editor) insert(s string) {
	if strings.Contains(s, "\t") {
		s = strings.ReplaceAll(s, "\t", strings.Repeat(" ", max(editorOpts.TabWidth, 1)))
	}
	for _, r := range s {
		if r == '\n' {
			cur := e.lines[e.row]
			rest := append([]rune(nil), cur[e.col:]...)
			e.lines[e.row] = cur[:e.col:e.col]
			e.lines = append(e.lines, nil)
			copy(e.lines[e.row+2:], e.lines[e.row+1:])
			e.lines[e.row+1] = rest
			e.row++
			e.col = 0
			continue
		}
		cur := e.lines[e.row]
		cur = append(cur, 0)
		copy(cur[e.col+1:], cur[e.col:])
		cur[e.col] = r
		e.lines[e.row] = cur
		e.col++
	}
	e.changed()
}

func (e *Editor) backspace() {
	switch {
	case e.col > 0:
		cur := e.lines[e.row]
		e.lines[e.row] = append(cur[:e.col-1], cur[e.col:]...)
		e.col--
	case e.row > 0:
		prev := e.lines[e.row-1]
		e.col = len(prev)
		e.lines[e.row-1] = append(prev, e.lines[e.row]...)
		e.lines = append(e.lines[:e.row], e.lines[e.row+1:]...)
		e.row--
	default:
		return
	}
	e.changed()
}

func (e *Editor) del() {
	cur := e.lines[e.row]
	switch {
	case e.col < len(cur):
		e.lines[e.row] = append(cur[:e.col], cur[e.col+1:]...)
	case e.row < len(e.lines)-1:
		e.lines[e.row] = append(cur, e.lines[e.row+1]...)
		e.lines = append(e.lines[:e.row+1], e.lines[e.row+2:]...)
	default:
		return
	}
	e.changed()
}

// Undo reverts the last change.
func (e *Editor) Undo() {
	if len(e.undo) == 0 {
		return
	}
	e.redo = append(e.redo, e.snap())
	s := e.undo[len(e.undo)-1]
	e.undo = e.undo[:len(e.undo)-1]
	e.lines, e.row, e.col = s.lines, s.row, s.col
	e.lastOp = ""
	e.changed()
}

// Redo repeats a reverted change.
func (e *Editor) Redo() {
	if len(e.redo) == 0 {
		return
	}
	e.undo = append(e.undo, e.snap())
	s := e.redo[len(e.redo)-1]
	e.redo = e.redo[:len(e.redo)-1]
	e.lines, e.row, e.col = s.lines, s.row, s.col
	e.lastOp = ""
	e.changed()
}

func (e *Editor) clampCol() { e.col = min(e.col, len(e.lines[e.row])) }

// HandleKey handles an editing key. It returns false when the editor does not use the key.
// A single-line editor does not use enter, up, down, page up and page down.
func (e *Editor) HandleKey(msg tea.KeyPressMsg) bool {
	key := msg.String()
	switch key {
	case "left":
		if e.col > 0 {
			e.col--
		} else if e.row > 0 {
			e.row--
			e.col = len(e.lines[e.row])
		} else {
			return false
		}
		e.lastOp = ""
		return true
	case "right":
		if e.col < len(e.lines[e.row]) {
			e.col++
		} else if e.row < len(e.lines)-1 {
			e.row++
			e.col = 0
		} else {
			return false
		}
		e.lastOp = ""
		return true
	case "up", "down", "pgup", "pgdown":
		if !e.multiline {
			return false
		}
		step := map[string]int{"up": -1, "down": 1, "pgup": -max(e.rect.H-1, 1), "pgdown": max(e.rect.H-1, 1)}[key]
		to := e.row + step
		if to < 0 || to >= len(e.lines) {
			if key == "up" || key == "down" {
				return false // at the edge: the parent can use the key
			}
			to = min(max(to, 0), len(e.lines)-1)
		}
		e.row = to
		e.clampCol()
		e.lastOp = ""
		return true
	case "home":
		e.col = 0
		e.lastOp = ""
		return true
	case "end":
		e.col = len(e.lines[e.row])
		e.lastOp = ""
		return true
	case "ctrl+home":
		e.row, e.col = 0, 0
		return true
	case "ctrl+end":
		e.MoveEnd()
		return true
	case "ctrl+z":
		if !e.ReadOnly {
			e.Undo()
		}
		return true
	case "ctrl+y":
		if !e.ReadOnly {
			e.Redo()
		}
		return true
	}
	if e.ReadOnly {
		return false
	}
	switch key {
	case "backspace":
		if e.AtStart() {
			return true
		}
		e.record("delete")
		e.backspace()
		return true
	case "delete":
		if e.AtEnd() {
			return true
		}
		e.record("delete")
		e.del()
		return true
	case "enter":
		if !e.multiline {
			return false
		}
		e.record("enter")
		e.insert("\n")
		return true
	}
	if msg.Text != "" && msg.Mod&(tea.ModCtrl|tea.ModAlt) == 0 {
		e.record("type")
		e.insert(msg.Text)
		return true
	}
	return false
}

// Click puts the cursor at a cell of the screen. The editor must have been drawn once.
func (e *Editor) Click(x, y int) {
	if e.rect.Empty() {
		return
	}
	if e.wrapping() {
		rows := e.visualRows(e.rect.W)
		v := rows[min(max(e.top+y-e.rect.Y, 0), len(rows)-1)]
		e.row = v.line
		e.col = min(max(v.start+x-e.rect.X, v.start), v.end)
		e.lastOp = ""
		return
	}
	e.row = min(max(e.top+y-e.rect.Y, 0), len(e.lines)-1)
	e.col = min(max(e.left+x-e.rect.X, 0), len(e.lines[e.row]))
	e.lastOp = ""
}

// Wheel scrolls the view by a number of lines (negative is up).
func (e *Editor) Wheel(delta int) {
	if !e.multiline {
		return
	}
	last := len(e.lines) - 1
	if e.wrapping() {
		last = len(e.visualRows(e.rect.W)) - 1
	}
	e.top = min(max(e.top+delta, 0), max(last, 0))
}

func (e *Editor) ensureVisible(w, h int) {
	if w <= 0 || h <= 0 {
		return
	}
	if e.row < e.top {
		e.top = e.row
	}
	if e.row >= e.top+h {
		e.top = e.row - h + 1
	}
	if e.col < e.left {
		e.left = e.col
	}
	if e.col >= e.left+w {
		e.left = e.col - w + 1
	}
}

// styles of a character
const (
	stBase = iota
	stVar
	stMissing
)

// RuneStyles marks the characters of s that are inside a {{variable}} reference.
func RuneStyles(s string, has func(string) bool) []int8 {
	runes := []rune(s)
	out := make([]int8, len(runes))
	if has == nil || !strings.Contains(s, "{{") {
		return out
	}
	for _, v := range core.FindVars(s) {
		st := int8(stMissing)
		if has(v.Name) {
			st = stVar
		}
		a := len([]rune(s[:v.Start]))
		b := a + len([]rune(s[v.Start:v.End]))
		for i := a; i < b && i < len(out); i++ {
			out[i] = st
		}
	}
	return out
}

// EditorOptions are shared by all multi-line editors.
type EditorOptions struct {
	TabWidth    int  // spaces for a tab
	LineNumbers bool // draw a column with line numbers
	WordWrap    bool // wrap long lines instead of scrolling sideways
}

var editorOpts = EditorOptions{TabWidth: 4}

// SetEditorOptions changes the options of all editors.
func SetEditorOptions(o EditorOptions) {
	if o.TabWidth < 1 {
		o.TabWidth = 4
	}
	editorOpts = o
}

// InsertTab inserts the spaces of one tab at the cursor.
func (e *Editor) InsertTab() {
	if e.ReadOnly {
		return
	}
	e.record("tab")
	e.insert(strings.Repeat(" ", max(editorOpts.TabWidth, 1)))
}

func (e *Editor) wrapping() bool { return e.multiline && editorOpts.WordWrap }

// vrow is one row of the screen. A long line uses several rows when the editor wraps lines.
type vrow struct{ line, start, end int }

func (e *Editor) visualRows(w int) []vrow {
	var out []vrow
	for i, l := range e.lines {
		if len(l) == 0 || w <= 0 {
			out = append(out, vrow{i, 0, len(l)})
			continue
		}
		for s := 0; s < len(l); s += w {
			out = append(out, vrow{i, s, min(s+w, len(l))})
		}
		if len(l)%w == 0 && i == e.row && e.col == len(l) {
			out = append(out, vrow{i, len(l), len(l)}) // a row for the cursor after the last character
		}
	}
	return out
}

// Render draws the editor into a rectangle. It returns Height lines of exactly Width cells.
func (e *Editor) Render(rect mouse.Rect, focused bool, th theme.Theme) string {
	if rect.Empty() {
		e.rect = rect
		return ""
	}
	gutter := 0
	if e.multiline && editorOpts.LineNumbers && rect.W > 6 {
		gutter = len(strconv.Itoa(len(e.lines))) + 1
	}
	text := mouse.Rect{X: rect.X + gutter, Y: rect.Y, W: rect.W - gutter, H: rect.H}
	e.rect = text
	muted := lipgloss.NewStyle().Foreground(th.Muted)
	number := func(n int) string {
		if gutter == 0 {
			return ""
		}
		if n < 0 {
			return strings.Repeat(" ", gutter)
		}
		return muted.Render(fmt.Sprintf("%*d ", gutter-1, n))
	}

	rows := make([]string, 0, rect.H)
	if e.wrapping() {
		vrows := e.visualRows(text.W)
		cur := 0
		for i, v := range vrows {
			if v.line == e.row && v.start <= e.col {
				cur = i
			}
		}
		e.left = 0
		e.top = min(max(e.top, 0), max(len(vrows)-1, 0))
		if cur < e.top {
			e.top = cur
		}
		if cur >= e.top+text.H {
			e.top = cur - text.H + 1
		}
		for i := 0; i < text.H; i++ {
			idx := e.top + i
			if idx >= len(vrows) {
				rows = append(rows, number(-1)+strings.Repeat(" ", text.W))
				continue
			}
			v := vrows[idx]
			cursorCol := -1
			if focused && !e.ReadOnly && idx == cur {
				cursorCol = e.col - v.start
			}
			n := -1
			if v.start == 0 {
				n = v.line + 1
			}
			rows = append(rows, number(n)+RenderLine(e.lines[v.line][v.start:v.end], 0, text.W, cursorCol, e.Mask, e.Has, th))
		}
		return strings.Join(rows, "\n")
	}

	e.ensureVisible(text.W, text.H)
	for i := 0; i < text.H; i++ {
		idx := e.top + i
		if idx >= len(e.lines) {
			rows = append(rows, number(-1)+strings.Repeat(" ", text.W))
			continue
		}
		showCursor := focused && idx == e.row && !e.ReadOnly
		cursorCol := -1
		if showCursor {
			cursorCol = e.col
		}
		if e.Empty() && e.Placeholder != "" && idx == 0 {
			rows = append(rows, number(1)+placeholderLine(e.Placeholder, text.W, cursorCol >= 0, th))
			continue
		}
		rows = append(rows, number(idx+1)+RenderLine(e.lines[idx], e.left, text.W, cursorCol, e.Mask, e.Has, th))
	}
	return strings.Join(rows, "\n")
}

func placeholderLine(text string, w int, cursor bool, th theme.Theme) string {
	r := []rune(text)
	if len(r) > w {
		r = r[:w]
	}
	muted := lipgloss.NewStyle().Foreground(th.Muted)
	var b strings.Builder
	pad := w - len(r)
	if cursor {
		b.WriteString(lipgloss.NewStyle().Reverse(true).Render(" "))
		pad--
		if len(r) >= w {
			r = r[:w-1]
		}
	}
	b.WriteString(muted.Render(string(r)))
	if pad > 0 {
		b.WriteString(strings.Repeat(" ", pad))
	}
	return b.String()
}

// RenderLine draws one line of text, from the column left, in w cells.
// cursorCol is the column of the cursor, or -1 for no cursor.
func RenderLine(line []rune, left, w, cursorCol int, mask bool, has func(string) bool, th theme.Theme) string {
	styles := RuneStyles(string(line), has)
	base := lipgloss.NewStyle().Foreground(th.Text)
	variants := [3]lipgloss.Style{base, lipgloss.NewStyle().Foreground(th.Accent).Bold(true), lipgloss.NewStyle().Foreground(th.Warning).Bold(true)}
	cursor := lipgloss.NewStyle().Reverse(true)

	var b strings.Builder
	var run strings.Builder
	runStyle := -1
	flush := func() {
		if run.Len() > 0 {
			b.WriteString(variants[runStyle].Render(run.String()))
			run.Reset()
		}
	}
	for c := 0; c < w; c++ {
		i := left + c
		var ch rune = ' '
		st := stBase
		if i < len(line) {
			ch = line[i]
			if mask {
				ch = '•'
			}
			st = int(styles[i])
		}
		if i == cursorCol {
			flush()
			runStyle = -1
			b.WriteString(cursor.Render(string(ch)))
			continue
		}
		if st != runStyle {
			flush()
			runStyle = st
		}
		run.WriteRune(ch)
	}
	flush()
	return b.String()
}

// HandlePaste inserts pasted text.
func (e *Editor) HandlePaste(s string) { e.Insert(s) }
