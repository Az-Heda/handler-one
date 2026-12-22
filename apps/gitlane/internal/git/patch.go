package git

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// Hunk is one hunk of a file patch.
type Hunk struct {
	Start int      // index of the "@@" line in the patch
	Lines []string // the "@@" line and the lines that follow
}

// FilePatch is the patch of one file split in header and hunks.
type FilePatch struct {
	Header []string
	Hunks  []Hunk
}

// ParsePatch splits the patch of one file. Lines keep any trailing "\r".
func ParsePatch(patch string) FilePatch {
	patch = strings.TrimSuffix(patch, "\n")
	if patch == "" {
		return FilePatch{}
	}
	var p FilePatch
	for i, l := range strings.Split(patch, "\n") {
		switch {
		case strings.HasPrefix(l, "@@"):
			p.Hunks = append(p.Hunks, Hunk{Start: i, Lines: []string{l}})
		case len(p.Hunks) == 0:
			p.Header = append(p.Header, l)
		default:
			h := &p.Hunks[len(p.Hunks)-1]
			h.Lines = append(h.Lines, l)
		}
	}
	return p
}

// HunkPatch returns a patch with the header and hunk i. Use it with git apply.
func (p FilePatch) HunkPatch(i int) string {
	if i < 0 || i >= len(p.Hunks) {
		return ""
	}
	lines := append(append([]string{}, p.Header...), p.Hunks[i].Lines...)
	return strings.Join(lines, "\n") + "\n"
}

// ChangedLines returns the indexes (in the patch text) of all added and removed lines.
// These indexes are the keys of the selection that LinePatch takes.
func (p FilePatch) ChangedLines() []int {
	var out []int
	for _, h := range p.Hunks {
		for j := 1; j < len(h.Lines); j++ {
			if l := h.Lines[j]; strings.HasPrefix(l, "+") || strings.HasPrefix(l, "-") {
				out = append(out, h.Start+j)
			}
		}
	}
	return out
}

// parseHunkHeader reads "@@ -a[,b] +c[,d] @@ text". It returns the two start lines and the text after the second "@@".
func parseHunkHeader(h string) (oldStart, newStart int, suffix string, err error) {
	rest, ok := strings.CutPrefix(h, "@@ -")
	if !ok {
		return 0, 0, "", fmt.Errorf("unsupported hunk header %q", h)
	}
	oldPart, rest, ok := strings.Cut(rest, " +")
	if !ok {
		return 0, 0, "", fmt.Errorf("unsupported hunk header %q", h)
	}
	newPart, suffix, ok := strings.Cut(rest, " @@")
	if !ok {
		return 0, 0, "", fmt.Errorf("unsupported hunk header %q", h)
	}
	start := func(s string) (int, error) {
		s, _, _ = strings.Cut(s, ",")
		return strconv.Atoi(s)
	}
	if oldStart, err = start(oldPart); err != nil {
		return 0, 0, "", fmt.Errorf("unsupported hunk header %q", h)
	}
	if newStart, err = start(newPart); err != nil {
		return 0, 0, "", fmt.Errorf("unsupported hunk header %q", h)
	}
	return oldStart, newStart, suffix, nil
}

// LinePatch builds a patch for git apply that contains only the selected lines.
// selected holds indexes from ChangedLines. Lines that are not selected stay as they are.
//
// For staging, p is the diff of the working tree against the index. Apply the result with
// "git apply --cached". A removed line that is not selected becomes context. An added line
// that is not selected is left out.
//
// For unstaging (reverse is true), p is the diff of the index against HEAD. Apply the result
// with "git apply --cached --reverse". An added line that is not selected becomes context.
// A removed line that is not selected is left out.
func (p FilePatch) LinePatch(selected map[int]bool, reverse bool) (string, error) {
	out := append([]string{}, p.Header...)
	delta := 0
	emitted := 0
	for _, h := range p.Hunks {
		oldStart, newStart, suffix, err := parseHunkHeader(h.Lines[0])
		if err != nil {
			return "", err
		}
		var body []string
		oldN, newN := 0, 0
		changed, prevKept := false, true
		for j := 1; j < len(h.Lines); j++ {
			l := h.Lines[j]
			sel := selected[h.Start+j]
			switch {
			case strings.HasPrefix(l, `\`): // "\ No newline at end of file" belongs to the line before
				if prevKept {
					body = append(body, l)
				}
			case strings.HasPrefix(l, "+"):
				switch {
				case sel:
					body, newN, changed, prevKept = append(body, l), newN+1, true, true
				case reverse:
					body, oldN, newN, prevKept = append(body, " "+l[1:]), oldN+1, newN+1, true
				default:
					prevKept = false
				}
			case strings.HasPrefix(l, "-"):
				switch {
				case sel:
					body, oldN, changed, prevKept = append(body, l), oldN+1, true, true
				case !reverse:
					body, oldN, newN, prevKept = append(body, " "+l[1:]), oldN+1, newN+1, true
				default:
					prevKept = false
				}
			default:
				body, oldN, newN, prevKept = append(body, l), oldN+1, newN+1, true
			}
		}
		if !changed {
			continue
		}
		if reverse {
			oldStart = newStart - delta
		} else {
			newStart = oldStart + delta
		}
		out = append(out, fmt.Sprintf("@@ -%d,%d +%d,%d @@%s", oldStart, oldN, newStart, newN, suffix))
		out = append(out, body...)
		delta += newN - oldN
		emitted++
	}
	if emitted == 0 {
		return "", errors.New("no changed line is selected")
	}
	return strings.Join(out, "\n") + "\n", nil
}
