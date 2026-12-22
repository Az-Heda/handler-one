package components

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"handler-one/apps/postcli/internal/ui/mouse"
	"handler-one/apps/postcli/internal/ui/theme"
)

func key(s string) tea.KeyPressMsg {
	switch s {
	case "enter":
		return tea.KeyPressMsg{Code: tea.KeyEnter}
	case "backspace":
		return tea.KeyPressMsg{Code: tea.KeyBackspace}
	case "delete":
		return tea.KeyPressMsg{Code: tea.KeyDelete}
	case "left":
		return tea.KeyPressMsg{Code: tea.KeyLeft}
	case "right":
		return tea.KeyPressMsg{Code: tea.KeyRight}
	case "up":
		return tea.KeyPressMsg{Code: tea.KeyUp}
	case "down":
		return tea.KeyPressMsg{Code: tea.KeyDown}
	case "home":
		return tea.KeyPressMsg{Code: tea.KeyHome}
	case "end":
		return tea.KeyPressMsg{Code: tea.KeyEnd}
	case "pgdown":
		return tea.KeyPressMsg{Code: tea.KeyPgDown}
	case "ctrl+z":
		return tea.KeyPressMsg{Code: 'z', Mod: tea.ModCtrl}
	case "ctrl+y":
		return tea.KeyPressMsg{Code: 'y', Mod: tea.ModCtrl}
	case "alt+x":
		return tea.KeyPressMsg{Code: 'x', Text: "x", Mod: tea.ModAlt}
	case "space":
		return tea.KeyPressMsg{Code: tea.KeySpace, Text: " "}
	}
	r := []rune(s)
	return tea.KeyPressMsg{Code: r[0], Text: s}
}

func typeText(e *Editor, s string) {
	for _, r := range s {
		if r == '\n' {
			e.HandleKey(key("enter"))
			continue
		}
		e.HandleKey(key(string(r)))
	}
}

func TestTypingAndCursorKeys(t *testing.T) {
	e := NewEditor(false)
	typeText(e, "helo")
	e.HandleKey(key("left"))
	e.HandleKey(key("l"))
	if e.Text() != "hello" {
		t.Errorf("text = %q", e.Text())
	}
	e.HandleKey(key("home"))
	e.HandleKey(key("X"))
	e.HandleKey(key("end"))
	e.HandleKey(key("Y"))
	if e.Text() != "XhelloY" {
		t.Errorf("text = %q", e.Text())
	}
	e.HandleKey(key("backspace"))
	e.HandleKey(key("home"))
	e.HandleKey(key("delete"))
	if e.Text() != "hello" {
		t.Errorf("text = %q", e.Text())
	}
	// backspace at the start and delete at the end do nothing.
	e.HandleKey(key("home"))
	e.HandleKey(key("backspace"))
	e.HandleKey(key("end"))
	e.HandleKey(key("delete"))
	if e.Text() != "hello" {
		t.Errorf("text = %q", e.Text())
	}
}

func TestSingleLineLeavesKeysToTheParent(t *testing.T) {
	e := NewEditor(false)
	typeText(e, "ab")
	for _, k := range []string{"enter", "up", "down", "pgdown"} {
		if e.HandleKey(key(k)) {
			t.Errorf("%s must not be used by a single-line editor", k)
		}
	}
	e.MoveStart()
	if e.HandleKey(key("left")) {
		t.Error("left at the start must go to the parent")
	}
	e.MoveEnd()
	if e.HandleKey(key("right")) {
		t.Error("right at the end must go to the parent")
	}
	if e.HandleKey(key("alt+x")) {
		t.Error("alt+x must not type a character")
	}
	// Paste converts new lines to spaces.
	e.Insert("x\ny")
	if e.Text() != "abx y" {
		t.Errorf("text = %q", e.Text())
	}
}

func TestMultilineEditing(t *testing.T) {
	e := NewEditor(true)
	typeText(e, "one\ntwo\nthree")
	if e.Text() != "one\ntwo\nthree" {
		t.Fatalf("text = %q", e.Text())
	}
	e.HandleKey(key("up"))
	e.HandleKey(key("home"))
	e.HandleKey(key("backspace")) // join with the line above
	if e.Text() != "onetwo\nthree" {
		t.Errorf("join: %q", e.Text())
	}
	e.HandleKey(key("end"))
	e.HandleKey(key("delete")) // join with the line below
	if e.Text() != "onetwothree" {
		t.Errorf("delete join: %q", e.Text())
	}
	r, c := e.Cursor()
	if r != 0 || c != 6 {
		t.Errorf("cursor = %d,%d", r, c)
	}
	// Up and down at the first and last line go to the parent.
	if e.HandleKey(key("up")) || e.HandleKey(key("down")) {
		t.Error("edge up/down must go to the parent")
	}
	e.HandleKey(key("enter"))
	if e.Text() != "onetwo\nthree" {
		t.Errorf("split: %q", e.Text())
	}
	// The column is kept inside a shorter line.
	e.SetText("long line here\nab")
	e.MoveStart()
	e.HandleKey(key("end"))
	e.HandleKey(key("down"))
	if _, c := e.Cursor(); c != 2 {
		t.Errorf("col = %d, want 2", c)
	}
	// Left at the start of a line goes to the end of the line above.
	e.HandleKey(key("home"))
	e.HandleKey(key("left"))
	if r, c := e.Cursor(); r != 0 || c != 14 {
		t.Errorf("cursor = %d,%d", r, c)
	}
}

func TestUndoRedo(t *testing.T) {
	e := NewEditor(true)
	typeText(e, "abc")
	e.HandleKey(key("enter"))
	typeText(e, "def")
	e.HandleKey(key("ctrl+z")) // removes "def"
	if e.Text() != "abc\n" {
		t.Errorf("undo 1: %q", e.Text())
	}
	e.HandleKey(key("ctrl+z")) // removes the new line
	if e.Text() != "abc" {
		t.Errorf("undo 2: %q", e.Text())
	}
	e.HandleKey(key("ctrl+z")) // removes "abc"
	if e.Text() != "" {
		t.Errorf("undo 3: %q", e.Text())
	}
	e.HandleKey(key("ctrl+z")) // nothing left
	e.HandleKey(key("ctrl+y"))
	e.HandleKey(key("ctrl+y"))
	if e.Text() != "abc\n" {
		t.Errorf("redo: %q", e.Text())
	}
	typeText(e, "x") // a new change clears the redo history
	e.HandleKey(key("ctrl+y"))
	if e.Text() != "abc\nx" {
		t.Errorf("after new change: %q", e.Text())
	}
}

func TestReadOnly(t *testing.T) {
	e := NewEditor(true)
	e.SetText("abc")
	e.ReadOnly = true
	v := e.Version
	e.HandleKey(key("x"))
	e.HandleKey(key("backspace"))
	e.Insert("zz")
	if e.Text() != "abc" || e.Version != v {
		t.Errorf("read-only editor changed: %q", e.Text())
	}
	e.MoveEnd()
	if !e.HandleKey(key("left")) {
		t.Error("navigation must work in a read-only editor")
	}
}

func TestVersionChangesOnlyOnEdit(t *testing.T) {
	e := NewEditor(false)
	v := e.Version
	e.HandleKey(key("left"))
	e.HandleKey(key("home"))
	if e.Version != v {
		t.Error("cursor keys must not change the version")
	}
	e.HandleKey(key("a"))
	if e.Version == v {
		t.Error("typing must change the version")
	}
}

func TestSetText(t *testing.T) {
	e := NewEditor(false)
	e.SetText("a\r\nb")
	if e.Text() != "a b" || !e.AtEnd() {
		t.Errorf("single-line: %q", e.Text())
	}
	m := NewEditor(true)
	m.SetText("a\r\nb\n")
	if m.Text() != "a\nb\n" || !m.AtStart() {
		t.Errorf("multi-line: %q", m.Text())
	}
	if !NewEditor(true).Empty() {
		t.Error("new editor must be empty")
	}
}

func rect(w, h int) mouse.Rect { return mouse.Rect{X: 5, Y: 2, W: w, H: h} }

func TestRenderSizeAndScroll(t *testing.T) {
	e := NewEditor(true)
	var lines []string
	for i := 0; i < 30; i++ {
		lines = append(lines, strings.Repeat("x", i))
	}
	e.SetText(strings.Join(lines, "\n"))
	e.MoveEnd()
	out := e.Render(rect(10, 5), true, theme.Dark())
	rows := strings.Split(out, "\n")
	if len(rows) != 5 {
		t.Fatalf("rows = %d", len(rows))
	}
	for i, r := range rows {
		if w := ansi.StringWidth(r); w != 10 {
			t.Errorf("row %d width = %d", i, w)
		}
	}
	// The cursor is on the last line, so the last line must be visible and scrolled horizontally.
	plain := ansi.Strip(out)
	if !strings.Contains(plain, "xxxxxxxxx") || e.top != 25 {
		t.Errorf("top = %d\n%s", e.top, plain)
	}
	// Wheel up shows older lines.
	e.Wheel(-10)
	if e.top != 15 {
		t.Errorf("top after wheel = %d", e.top)
	}
	e.Wheel(-100)
	if e.top != 0 {
		t.Errorf("top = %d", e.top)
	}
}

func TestClickMovesCursor(t *testing.T) {
	e := NewEditor(true)
	e.SetText("hello\nworld\nx")
	e.Click(6, 3) // before the first render: ignored
	if !e.AtStart() {
		t.Error("click before render must be ignored")
	}
	e.Render(rect(20, 5), true, theme.Dark()) // rect X=5, Y=2
	e.Click(5+3, 2+1)
	if r, c := e.Cursor(); r != 1 || c != 3 {
		t.Errorf("cursor = %d,%d", r, c)
	}
	e.Click(5+15, 2+2) // after the end of the line
	if r, c := e.Cursor(); r != 2 || c != 1 {
		t.Errorf("cursor = %d,%d", r, c)
	}
	e.Click(0, 0) // above and left: clamped
	if r, c := e.Cursor(); r != 0 || c != 0 {
		t.Errorf("cursor = %d,%d", r, c)
	}
	e.Click(5, 2+4) // below the text
	if r, _ := e.Cursor(); r != 2 {
		t.Errorf("row = %d", r)
	}
}

func TestPlaceholderAndMask(t *testing.T) {
	e := NewEditor(false)
	e.Placeholder = "Enter URL"
	out := ansi.Strip(e.Render(rect(20, 1), false, theme.Dark()))
	if !strings.HasPrefix(out, "Enter URL") || ansi.StringWidth(out) != 20 {
		t.Errorf("placeholder: %q", out)
	}
	e.Mask = true
	e.SetText("secret")
	out = ansi.Strip(e.Render(rect(20, 1), false, theme.Dark()))
	if strings.Contains(out, "secret") || !strings.HasPrefix(out, "••••••") {
		t.Errorf("mask: %q", out)
	}
	if e.Text() != "secret" {
		t.Error("mask must not change the text")
	}
}

func TestRuneStyles(t *testing.T) {
	has := func(n string) bool { return n == "ok" }
	got := RuneStyles("a{{ok}}b{{no}}é{{ok}}", has)
	want := []int8{0, 1, 1, 1, 1, 1, 1, 0, 2, 2, 2, 2, 2, 2, 0, 1, 1, 1, 1, 1, 1}
	if len(got) != len(want) {
		t.Fatalf("len = %d, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("style[%d] = %d, want %d", i, got[i], want[i])
		}
	}
	for _, s := range RuneStyles("{{x}}", nil) {
		if s != 0 {
			t.Error("without a resolver nothing is highlighted")
		}
	}
}

func TestHorizontalScrollKeepsCursorVisible(t *testing.T) {
	e := NewEditor(false)
	e.SetText(strings.Repeat("abcdefghij", 5))
	out := ansi.Strip(e.Render(rect(12, 1), true, theme.Dark()))
	if ansi.StringWidth(out) != 12 || e.left == 0 {
		t.Errorf("left = %d out = %q", e.left, out)
	}
	e.MoveStart()
	e.Render(rect(12, 1), true, theme.Dark())
	if e.left != 0 {
		t.Errorf("left = %d", e.left)
	}
}

func TestEditorOptions(t *testing.T) {
	defer SetEditorOptions(EditorOptions{TabWidth: 4})
	th := theme.Dark()
	e := NewEditor(true)
	SetEditorOptions(EditorOptions{TabWidth: 2})
	e.Insert("a\tb")
	if e.Text() != "a  b" {
		t.Errorf("tab = %q", e.Text())
	}
	e.InsertTab()
	if e.Text() != "a  b  " {
		t.Errorf("insert tab = %q", e.Text())
	}

	// Line numbers: the text starts after the gutter and a click maps to the right column.
	e.SetText("one\ntwo\nthree")
	SetEditorOptions(EditorOptions{TabWidth: 4, LineNumbers: true})
	out := ansi.Strip(e.Render(mouse.Rect{X: 5, Y: 2, W: 20, H: 4}, true, th))
	lines := strings.Split(out, "\n")
	if !strings.HasPrefix(lines[0], "1 one") || !strings.HasPrefix(lines[2], "3 three") || ansi.StringWidth(lines[0]) != 20 {
		t.Errorf("render = %q", lines)
	}
	e.Click(5+2+1, 2+1) // gutter is 2 cells wide: column 1 of "two"
	if r, c := e.Cursor(); r != 1 || c != 1 {
		t.Errorf("click = %d,%d", r, c)
	}

	// Word wrap: a long line uses more rows. Only the first row has a number.
	e.SetText(strings.Repeat("abcdefghij", 3))
	SetEditorOptions(EditorOptions{TabWidth: 4, LineNumbers: true, WordWrap: true})
	out = ansi.Strip(e.Render(mouse.Rect{X: 0, Y: 0, W: 14, H: 5}, false, th))
	lines = strings.Split(out, "\n")
	if !strings.HasPrefix(lines[0], "1 abcdefghij") || !strings.HasPrefix(lines[1], "  cdefghijabcd") || !strings.HasPrefix(lines[2], "  efghij") {
		t.Errorf("wrapped = %q", lines)
	}
	e.Click(2+3, 1) // second row, column 3 -> text column 12
	if r, c := e.Cursor(); r != 0 || c != 15 {
		t.Errorf("wrapped click = %d,%d", r, c)
	}
	// The cursor row stays visible.
	e.SetText(strings.Repeat("x", 200))
	e.MoveEnd()
	e.Render(mouse.Rect{X: 0, Y: 0, W: 12, H: 3}, true, th)
	if e.top == 0 {
		t.Error("the view did not follow the cursor")
	}
}
