package components

import (
	"strings"

	"github.com/charmbracelet/x/ansi"

	"handler-one/apps/postcli/internal/ui/mouse"
	"handler-one/apps/postcli/internal/ui/theme"
)

// Viewer shows lines of text with vertical and horizontal scrolling.
type Viewer struct {
	Lines []string
	Color ColorFunc

	top, left int
	rect      mouse.Rect
}

// SetLines replaces the content and goes to the top.
func (v *Viewer) SetLines(lines []string, color ColorFunc) {
	v.Lines, v.Color = lines, color
	v.top, v.left = 0, 0
}

// Top returns the first visible line.
func (v *Viewer) Top() int { return v.top }

// PageSize is the number of visible lines.
func (v *Viewer) PageSize() int { return max(v.rect.H, 1) }

// Scroll moves the view by lines (dy) and columns (dx).
func (v *Viewer) Scroll(dy, dx int) {
	v.top = min(max(v.top+dy, 0), max(len(v.Lines)-v.PageSize(), 0))
	v.left = max(v.left+dx, 0)
}

// ScrollTo puts the view at a line.
func (v *Viewer) ScrollTo(line int) { v.top = 0; v.Scroll(line, 0) }

// Bottom goes to the last page.
func (v *Viewer) Bottom() { v.ScrollTo(len(v.Lines)) }

// Render draws the viewer in a rectangle.
func (v *Viewer) Render(rect mouse.Rect, th theme.Theme) string {
	v.rect = rect
	if rect.Empty() {
		return ""
	}
	v.Scroll(0, 0) // clamp after a size change
	color := v.Color
	if color == nil {
		color = ColorPlain
	}
	rows := make([]string, 0, rect.H)
	for i := 0; i < rect.H; i++ {
		idx := v.top + i
		if idx >= len(v.Lines) {
			rows = append(rows, strings.Repeat(" ", rect.W))
			continue
		}
		line := cut(v.Lines[idx], v.left, rect.W)
		out := color(line, th)
		if pad := rect.W - len([]rune(line)); pad > 0 {
			out += strings.Repeat(" ", pad)
		}
		rows = append(rows, ansi.Truncate(out, rect.W, ""))
	}
	return strings.Join(rows, "\n")
}

func cut(s string, left, w int) string {
	r := []rune(s)
	if left >= len(r) {
		return ""
	}
	r = r[left:]
	if len(r) > w {
		r = r[:w]
	}
	return string(r)
}
