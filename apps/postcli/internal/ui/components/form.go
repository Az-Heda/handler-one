package components

import (
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"handler-one/apps/postcli/internal/ui/mouse"
	"handler-one/apps/postcli/internal/ui/theme"
)

// Field is one row of a Form. It is a text field, or a choice when Choices is set.
type Field struct {
	Label       string
	Placeholder string
	Mask        bool
	Choices     []string
	Ed          *Editor
	idx         int
}

// Form is a vertical list of labeled fields.
// up/down change the field. enter goes to the next field. space, left and right change a choice.
type Form struct {
	Fields  []*Field
	Has     func(name string) bool
	Note    string // text under the fields
	Version int

	sel    int
	top    int // first visible field
	rect   mouse.Rect
	labelW int
}

// NewForm creates a form.
func NewForm() *Form { return &Form{} }

// AddText adds a text field.
func (f *Form) AddText(label, value, placeholder string, mask bool) *Field {
	ed := NewEditor(false)
	ed.Mask = mask
	ed.Placeholder = placeholder
	ed.SetText(value)
	fl := &Field{Label: label, Placeholder: placeholder, Mask: mask, Ed: ed}
	f.Fields = append(f.Fields, fl)
	return fl
}

// AddChoice adds a field with a fixed list of values. The value must be one of the choices.
func (f *Form) AddChoice(label string, choices []string, value string) *Field {
	fl := &Field{Label: label, Choices: choices}
	for i, c := range choices {
		if c == value {
			fl.idx = i
		}
	}
	f.Fields = append(f.Fields, fl)
	return fl
}

// Value returns the text or the choice of a field.
func (f *Form) Value(i int) string {
	fl := f.Fields[i]
	if fl.Choices != nil {
		return fl.Choices[fl.idx]
	}
	return fl.Ed.Text()
}

// Selected returns the index of the selected field.
func (f *Form) Selected() int { return f.sel }

func (fl *Field) cycle(d int) {
	n := len(fl.Choices)
	fl.idx = ((fl.idx+d)%n + n) % n
}

func (f *Form) sync() {
	for _, fl := range f.Fields {
		if fl.Ed != nil {
			fl.Ed.Has = f.Has
		}
	}
}

// HandleKey handles a key. It returns false when the form does not use the key.
func (f *Form) HandleKey(msg tea.KeyPressMsg) bool {
	if len(f.Fields) == 0 {
		return false
	}
	fl := f.Fields[f.sel]
	switch msg.String() {
	case "up":
		if f.sel == 0 {
			return false
		}
		f.sel--
		return true
	case "down":
		if f.sel == len(f.Fields)-1 {
			return false
		}
		f.sel++
		return true
	case "enter":
		if fl.Choices != nil {
			fl.cycle(1)
			f.Version++
			return true
		}
		if f.sel < len(f.Fields)-1 {
			f.sel++
		}
		return true
	}
	if fl.Choices != nil {
		switch msg.String() {
		case "space", "right":
			fl.cycle(1)
		case "left":
			fl.cycle(-1)
		default:
			return false
		}
		f.Version++
		return true
	}
	before := fl.Ed.Version
	handled := fl.Ed.HandleKey(msg)
	if fl.Ed.Version != before {
		f.Version++
	}
	return handled
}

// HandlePaste inserts pasted text into the selected text field.
func (f *Form) HandlePaste(s string) {
	if len(f.Fields) == 0 {
		return
	}
	if fl := f.Fields[f.sel]; fl.Ed != nil {
		fl.Ed.Insert(s)
		f.Version++
	}
}

// Click handles a click on a cell of the screen.
func (f *Form) Click(x, y int) {
	row := y - f.rect.Y + f.top
	if y < f.rect.Y || row < 0 || row >= len(f.Fields) {
		return
	}
	f.sel = row
	fl := f.Fields[row]
	if fl.Choices != nil {
		fl.cycle(1)
		f.Version++
		return
	}
	fl.Ed.Click(x, y)
}

// Render draws the form in a rectangle.
func (f *Form) Render(rect mouse.Rect, focused bool, th theme.Theme) string {
	f.rect = rect
	f.sync()
	if rect.Empty() {
		return ""
	}
	f.labelW = 0
	for _, fl := range f.Fields {
		f.labelW = max(f.labelW, len([]rune(fl.Label)))
	}
	f.labelW = min(f.labelW+2, rect.W/2)
	label := lipgloss.NewStyle().Foreground(th.Muted)
	// Scroll so that the selected field is visible.
	if f.sel < f.top {
		f.top = f.sel
	}
	if f.sel >= f.top+rect.H {
		f.top = f.sel - rect.H + 1
	}
	f.top = min(max(f.top, 0), max(len(f.Fields)-1, 0))
	var lines []string
	for i, fl := range f.Fields {
		if i < f.top {
			continue
		}
		if i-f.top >= rect.H {
			break
		}
		l := fl.Label + ":"
		l = l + strings.Repeat(" ", max(f.labelW-len([]rune(l)), 0))
		vw := max(rect.W-f.labelW, 1)
		var val string
		if fl.Choices != nil {
			txt := "‹ " + fl.Choices[fl.idx] + " ›"
			st := lipgloss.NewStyle().Foreground(th.Accent)
			if focused && i == f.sel {
				st = st.Reverse(true)
			}
			val = st.Render(txt) + strings.Repeat(" ", max(vw-len([]rune(txt)), 0))
		} else {
			val = fl.Ed.Render(mouse.Rect{X: rect.X + f.labelW, Y: rect.Y + i - f.top, W: vw, H: 1}, focused && i == f.sel, th)
		}
		lines = append(lines, label.Render(l)+val)
	}
	if f.Note != "" {
		for _, n := range strings.Split(f.Note, "\n") {
			if len(lines) >= rect.H {
				break
			}
			lines = append(lines, label.Render(pad(truncate(n, rect.W), rect.W)))
		}
	}
	for len(lines) < rect.H {
		lines = append(lines, "")
	}
	return strings.Join(lines, "\n")
}

func pad(s string, w int) string {
	if n := len([]rune(s)); n < w {
		return s + strings.Repeat(" ", w-n)
	}
	return s
}

func truncate(s string, w int) string {
	r := []rune(s)
	if len(r) > w {
		return string(r[:max(w-1, 0)]) + "…"
	}
	return s
}

// Wheel does nothing: a form has no scroll. It exists so that all content widgets have the same methods.
func (f *Form) Wheel(int) {}
