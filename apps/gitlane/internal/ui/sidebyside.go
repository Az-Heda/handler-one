package ui

import (
	"strconv"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

const sbsSep = " │ "

// sbsRow is one row of the side-by-side view. Header rows use only left.
type sbsRow struct {
	kind        byte // 'h' header, '@' hunk, ' ' context, '-', '+', '~' changed (both sides)
	left, right string
	lnum, rnum  int
	lspans      []span // changed words of the left text
	rspans      []span // changed words of the right text
}

// sideBySideRows converts a unified patch into rows. It pairs removed and added lines.
func sideBySideRows(text, tab string, wordDiff bool) []sbsRow {
	text = strings.TrimRight(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	if text == "" {
		return nil
	}
	var rows []sbsRow
	var dels, adds []sbsRow
	flush := func() {
		n := max(len(dels), len(adds))
		for i := 0; i < n; i++ {
			r := sbsRow{kind: '~'}
			switch {
			case i < len(dels) && i < len(adds):
				r.left, r.lnum, r.right, r.rnum = dels[i].left, dels[i].lnum, adds[i].right, adds[i].rnum
				if wordDiff {
					r.lspans, r.rspans = wordSpans(r.left, r.right)
				}
			case i < len(dels):
				r = dels[i]
			default:
				r = adds[i]
			}
			rows = append(rows, r)
		}
		dels, adds = nil, nil
	}
	inHeader := false
	l, r := 0, 0
	for _, ln := range strings.Split(text, "\n") {
		ln = strings.ReplaceAll(ln, "\t", tab)
		switch {
		case strings.HasPrefix(ln, "diff --git"):
			flush()
			inHeader = true
			rows = append(rows, sbsRow{kind: 'h', left: ln})
		case strings.HasPrefix(ln, "@@"):
			flush()
			inHeader = false
			l, r = parseHunkStart(ln)
			rows = append(rows, sbsRow{kind: '@', left: ln})
		case inHeader:
			rows = append(rows, sbsRow{kind: 'h', left: ln})
		case strings.HasPrefix(ln, "-"):
			dels = append(dels, sbsRow{kind: '-', left: ln[1:], lnum: l})
			l++
		case strings.HasPrefix(ln, "+"):
			adds = append(adds, sbsRow{kind: '+', right: ln[1:], rnum: r})
			r++
		case strings.HasPrefix(ln, `\`):
			flush()
			rows = append(rows, sbsRow{kind: 'h', left: ln})
		default:
			flush()
			ln = strings.TrimPrefix(ln, " ")
			rows = append(rows, sbsRow{kind: ' ', left: ln, right: ln, lnum: l, rnum: r})
			l++
			r++
		}
	}
	flush()
	return rows
}

// parseHunkStart reads the start lines of "@@ -a,b +c,d @@".
func parseHunkStart(h string) (int, int) {
	f := strings.Fields(h)
	if len(f) < 3 {
		return 1, 1
	}
	num := func(s string) int {
		s = strings.TrimLeft(s, "-+")
		s, _, _ = strings.Cut(s, ",")
		n, err := strconv.Atoi(s)
		if err != nil {
			return 1
		}
		return n
	}
	return num(f[1]), num(f[2])
}

// styleSideBySide renders a patch in two columns that fit in width cells.
func styleSideBySide(th Theme, text string, width int) string {
	rows := sideBySideRows(text, th.Tab, th.WordDiff)
	if len(rows) == 0 {
		return th.Muted.Render("(no textual changes)")
	}
	total := len(rows)
	numW := 4
	cw := (width - len(sbsSep) - 2*(numW+1)) / 2
	if cw < 8 {
		return styleDiff(th, text) // too narrow for two columns
	}
	num := func(n int) string {
		if n == 0 {
			return strings.Repeat(" ", numW+1)
		}
		return fit(strconv.Itoa(n), numW) + " "
	}
	sep := th.Muted.Render(sbsSep)
	out := make([]string, 0, min(total, maxDiffLines)+1)
	truncated := 0
	var lang *language
	for i, r := range rows {
		if i >= maxDiffLines {
			truncated = total - i
			break
		}
		switch r.kind {
		case 'h':
			out = append(out, th.Muted.Render(ansi.Truncate(r.left, width, "…")))
			if strings.HasPrefix(r.left, "diff --git") {
				lang = languageFor(pathOfDiffGit(r.left))
				out[len(out)-1] = th.Hash.Bold(true).Render(ansi.Truncate(r.left, width, "…"))
			} else if p, ok := strings.CutPrefix(r.left, "+++ b/"); ok {
				lang = languageFor(p)
			}
		case '@':
			out = append(out, th.Hunk.Render(ansi.Truncate(r.left, width, "…")))
		default:
			left := th.Muted.Render(num(r.lnum)) + sideCell(th, r.left, cw, lang, r.lspans, r.kind == '-' || r.kind == '~' && r.left != "", false)
			right := th.Muted.Render(num(r.rnum)) + sideCell(th, r.right, cw, lang, r.rspans, false, r.kind == '+' || r.kind == '~' && r.right != "")
			out = append(out, left+sep+right)
		}
	}
	if truncated > 0 {
		out = append(out, th.Muted.Render("… "+strconv.Itoa(truncated)+" more rows not shown"))
	}
	return strings.Join(out, "\n")
}

func sideCell(th Theme, s string, w int, lang *language, spans []span, removed, added bool) string {
	cell := fit(strings.TrimRight(s, "\r"), w)
	base := lipgloss.NewStyle()
	switch {
	case removed:
		base = th.Removed
	case added:
		base = th.Added
	}
	if !th.Syntax || lang == nil {
		if len(spans) == 0 {
			return base.Render(cell)
		}
	}
	return th.styledCode(cell, lang, base, spans)
}
