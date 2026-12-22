package components

import (
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"handler-one/apps/postcli/internal/ui/mouse"
	"handler-one/apps/postcli/internal/ui/theme"
)

// TabItem is one tab.
type TabItem struct {
	Label    string
	Prefix   string // for example "●" for unsaved changes or "▪" for a pinned tab
	Closable bool
}

// Tabs is a row of tabs.
type Tabs struct {
	Items  []TabItem
	Active int

	rect  mouse.Rect
	spans []tabSpan
}

type tabSpan struct{ start, end, closeAt int } // cells relative to the rect, closeAt -1 for none

// Render draws the tabs in a one-line rectangle.
func (t *Tabs) Render(rect mouse.Rect, focused bool, th theme.Theme) string {
	t.rect = rect
	t.spans = t.spans[:0]
	if rect.Empty() {
		return ""
	}
	norm := lipgloss.NewStyle().Foreground(th.Muted)
	act := lipgloss.NewStyle().Foreground(th.SelFG).Background(th.SelBG).Bold(true)
	if !focused {
		act = lipgloss.NewStyle().Foreground(th.Title).Background(th.SelBG)
	}
	var b strings.Builder
	x := 0
	for i, it := range t.Items {
		text := " "
		if it.Prefix != "" {
			text += it.Prefix + " "
		}
		text += it.Label
		closeAt := -1
		if it.Closable {
			text += " ×"
			closeAt = x + ansi.StringWidth(text) - 1
		}
		text += " "
		w := ansi.StringWidth(text)
		if x+w > rect.W {
			if x < rect.W-1 {
				b.WriteString(norm.Render("…"))
				x++
			}
			break
		}
		st := norm
		if i == t.Active {
			st = act
		}
		b.WriteString(st.Render(text))
		t.spans = append(t.spans, tabSpan{x, x + w, closeAt})
		x += w
		if x < rect.W {
			b.WriteString(" ")
			x++
		}
	}
	if pad := rect.W - x; pad > 0 {
		b.WriteString(strings.Repeat(" ", pad))
	}
	return b.String()
}

// Hit returns the tab at a cell of the screen, and whether the cell is on its close mark.
func (t *Tabs) Hit(x, y int) (idx int, onClose bool, ok bool) {
	if y != t.rect.Y {
		return 0, false, false
	}
	rel := x - t.rect.X
	for i, s := range t.spans {
		if rel >= s.start && rel < s.end {
			return i, s.closeAt >= 0 && rel >= s.closeAt-1 && rel <= s.closeAt, true
		}
	}
	return 0, false, false
}

// Next selects the next tab (wraps). Prev selects the previous tab.
func (t *Tabs) Next() { t.move(1) }

// Prev selects the previous tab (wraps).
func (t *Tabs) Prev() { t.move(-1) }

func (t *Tabs) move(d int) {
	if n := len(t.Items); n > 0 {
		t.Active = ((t.Active+d)%n + n) % n
	}
}
