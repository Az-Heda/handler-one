package ui

import (
	"strings"

	"github.com/charmbracelet/x/ansi"
)

// listState keeps the cursor and the scroll offset of a list.
type listState struct {
	cursor int
	offset int
}

// move changes the cursor by delta in a list of n items shown in h rows.
func (l *listState) move(delta, n, h int) {
	if n <= 0 {
		l.cursor, l.offset = 0, 0
		return
	}
	l.cursor = min(max(l.cursor+delta, 0), n-1)
	l.set(l.cursor, n, h)
}

// set puts the cursor on index i and keeps it visible.
func (l *listState) set(i, n, h int) {
	l.cursor = min(max(i, 0), max(n-1, 0))
	if h < 1 {
		h = 1
	}
	if l.cursor < l.offset {
		l.offset = l.cursor
	}
	if l.cursor >= l.offset+h {
		l.offset = l.cursor - h + 1
	}
	l.offset = max(l.offset, 0)
}

// window returns the range of visible items.
func (l *listState) window(n, h int) (int, int) {
	start := min(max(l.offset, 0), n)
	return start, min(start+h, n)
}

// fit truncates or pads s to exactly w cells.
func fit(s string, w int) string {
	if w <= 0 {
		return ""
	}
	s = ansi.Truncate(s, w, "…")
	if pad := w - ansi.StringWidth(s); pad > 0 {
		s += strings.Repeat(" ", pad)
	}
	return s
}

// box draws a frame of w x h cells around lines.
func box(th Theme, title string, lines []string, w, h int, focused bool) string {
	if w < 4 || h < 3 {
		return ""
	}
	bs := th.Border
	if focused {
		bs = th.BorderOn
	}
	iw, ih := w-2, h-2
	head := ""
	if title != "" {
		head = " " + ansi.Truncate(title, max(iw-3, 1), "…") + " "
	}
	top := bs.Render("╭─") + bs.Bold(true).Render(head) +
		bs.Render(strings.Repeat("─", max(iw-1-ansi.StringWidth(head), 0))+"╮")
	var b strings.Builder
	b.WriteString(top)
	side := bs.Render("│")
	for i := 0; i < ih; i++ {
		line := ""
		if i < len(lines) {
			line = lines[i]
		}
		b.WriteString("\n" + side + fit(line, iw) + side)
	}
	b.WriteString("\n" + bs.Render("╰"+strings.Repeat("─", iw)+"╯"))
	return b.String()
}
