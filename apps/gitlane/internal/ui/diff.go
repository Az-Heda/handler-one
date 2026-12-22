package ui

import (
	"strconv"
	"strings"

	"charm.land/lipgloss/v2"
)

const maxDiffLines = 5000

// diffView holds the marks that the changes view puts on a patch.
type diffView struct {
	hl    int          // index of the line to mark as selected, or -1
	marks map[int]bool // lines that line staging has selected
}

// styleDiff colors a patch. It expands tabs and cuts very long patches.
func styleDiff(th Theme, text string) string { return renderDiff(th, text, diffView{hl: -1}) }

// styleDiffHL is like styleDiff. It also marks the line with index hl.
func styleDiffHL(th Theme, text string, hl int) string {
	return renderDiff(th, text, diffView{hl: hl})
}

// pathOfDiffGit returns the new path of a "diff --git a/x b/x" line.
func pathOfDiffGit(l string) string {
	if i := strings.LastIndex(l, " b/"); i >= 0 {
		return l[i+3:]
	}
	return ""
}

// changeLine is a removed or added line that waits for its partner.
type changeLine struct {
	idx  int
	text string // without the sign, tabs expanded
}

func renderDiff(th Theme, text string, v diffView) string {
	text = strings.TrimRight(text, "\n")
	if text == "" {
		return th.Muted.Render("(no textual changes)")
	}
	lines := strings.Split(text, "\n")
	cut := 0
	if len(lines) > maxDiffLines {
		cut = len(lines) - maxDiffLines
		lines = lines[:maxDiffLines]
	}
	var lang *language
	inHeader := false
	out := make([]string, 0, len(lines)+1)
	var dels, adds []changeLine

	change := func(c changeLine, sign string, base lipgloss.Style, sp []span) string {
		switch {
		case c.idx == v.hl:
			return th.Selected.Render(sign + c.text)
		case v.marks[c.idx]:
			return base.Reverse(true).Render(sign + c.text)
		}
		return base.Render(sign) + th.styledCode(c.text, lang, base, sp)
	}
	flush := func() {
		oldSp := make([][]span, len(dels))
		newSp := make([][]span, len(adds))
		if th.WordDiff {
			for k := 0; k < min(len(dels), len(adds)); k++ {
				oldSp[k], newSp[k] = wordSpans(dels[k].text, adds[k].text)
			}
		}
		for k, d := range dels {
			out = append(out, change(d, "-", th.Removed, oldSp[k]))
		}
		for k, a := range adds {
			out = append(out, change(a, "+", th.Added, newSp[k]))
		}
		dels, adds = nil, nil
	}

	for i, l := range lines {
		l = strings.ReplaceAll(l, "\t", th.Tab)
		l = strings.TrimRight(l, "\r")
		isChange := !inHeader && len(l) > 0 && (l[0] == '+' || l[0] == '-') && !strings.HasPrefix(l, "diff --git")
		if isChange {
			c := changeLine{idx: i, text: l[1:]}
			if l[0] == '-' {
				if len(adds) > 0 {
					flush()
				}
				dels = append(dels, c)
			} else {
				adds = append(adds, c)
			}
			continue
		}
		flush()
		if i == v.hl {
			out = append(out, th.Selected.Render(l))
			continue
		}
		switch {
		case strings.HasPrefix(l, "diff --git"):
			inHeader = true
			lang = languageFor(pathOfDiffGit(l))
			out = append(out, th.Hash.Bold(true).Render(l))
		case strings.HasPrefix(l, "@@"):
			inHeader = false
			out = append(out, th.Hunk.Render(l))
		case inHeader:
			if p, ok := strings.CutPrefix(l, "+++ b/"); ok {
				lang = languageFor(p)
			}
			out = append(out, th.Muted.Render(l))
		case lang != nil && th.Syntax && strings.HasPrefix(l, " "):
			out = append(out, " "+th.styledCode(l[1:], lang, lipgloss.NewStyle(), nil))
		default:
			out = append(out, l)
		}
	}
	flush()
	if cut > 0 {
		out = append(out, th.Muted.Render("… "+strconv.Itoa(cut)+" more lines not shown"))
	}
	return strings.Join(out, "\n")
}
