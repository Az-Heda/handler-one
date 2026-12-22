package ui

import (
	"fmt"
	"handler-one/apps/gitlane/internal/config"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"handler-one/apps/gitlane/internal/git"
)

// shortenLeft cuts the start of s so that it fits in w cells.
func shortenLeft(s string, w int) string {
	if ansi.StringWidth(s) <= w {
		return s
	}
	if w <= 1 {
		return ansi.Truncate(s, w, "")
	}
	return "…" + ansi.TruncateLeft(s, ansi.StringWidth(s)-(w-1), "")
}

func (a *App) titleBar() string {
	t, rest := a.titleParts()
	room := max(a.width-ansi.StringWidth(t)-ansi.StringWidth(rest)-1, 8)
	return ansi.Truncate(t+" "+a.theme.Muted.Render(shortenLeft(a.rootLabel(), room))+rest, max(a.width, 1), "…")
}

func (a *App) rootLabel() string {
	if a.noRepo {
		return "no repository open"
	}
	return a.repo.Root()
}

// titleParts returns the fixed start of the title bar and the text after the repository path.
func (a *App) titleParts() (string, string) {
	t := a.theme.Title.Render("gitlane")
	name, ahead, behind := "", 0, 0
	if a.mode == modeChanges {
		st := a.work.status
		name, ahead, behind = st.Branch, st.Ahead, st.Behind
		if st.Detached {
			name = "(detached HEAD)"
		}
	} else if h, ok := a.headRef(); ok {
		name, ahead, behind = h.Name, h.Ahead, h.Behind
	}
	rest := ""
	if name != "" {
		rest += "  " + a.theme.Branch.Render(name)
		if a.cfg.StatusBar.AheadBehind && (ahead > 0 || behind > 0) {
			rest += a.theme.Muted.Render(fmt.Sprintf(" ↑%d ↓%d", ahead, behind))
		}
	}
	if n := len(a.work.stashes); a.cfg.StatusBar.Stash && n > 0 {
		rest += "  " + a.theme.Muted.Render(fmt.Sprintf("stash %d", n))
	}
	if a.cmpBase != nil {
		rest += "  " + a.theme.Muted.Render("compare base: "+a.cmpBase.label+" (= to pick the second, esc cancels)")
	}
	if op := a.work.status.InProgress; op != "" && a.cfg.StatusBar.Operation {
		rest += "  " + a.theme.Error.Render(strings.ToUpper(op)+" IN PROGRESS (X: continue, x: abort)")
	}
	return t, rest
}

func (a *App) statusBar() string {
	if a.status != "" {
		return a.theme.Status.Render(ansi.Truncate(a.status, max(a.width, 1), "…"))
	}
	var parts []string
	bindings := a.keys.ShortHelp()
	if a.mode == modeChanges {
		bindings = a.keys.WorkHelp()
	}
	if a.cfg.CommandOnly {
		bindings = []config.Binding{a.keys.CommandLine, a.keys.Down, a.keys.Up, a.keys.NextPane}
	}
	for _, b := range bindings {
		parts = append(parts, b.Key+" "+b.Label())
	}
	return a.theme.Status.Render(ansi.Truncate(strings.Join(parts, "  "), max(a.width, 1), "…"))
}

func (a *App) helpLines() []string {
	var lines []string
	for _, g := range a.keys.HelpGroups() {
		lines = append(lines, "", " "+a.theme.Title.Render(g.Title))
		for _, b := range g.Bindings {
			lines = append(lines, fmt.Sprintf("  %-12s %s", b.Key, b.Help))
		}
	}
	return lines
}

// row renders one list row. The selected row uses plain text so the highlight covers the full line.
func (a *App) row(plain, styled string, selected bool, w int) string {
	if selected {
		return a.theme.Selected.Render(fit(plain, w))
	}
	return styled
}

func (a *App) viewRefs(l layout) string {
	h := l.refsH - 2
	w := l.refsW - 2
	var lines []string
	switch {
	case a.refsErr != nil:
		lines = []string{a.theme.Error.Render(a.refsErr.Error())}
	case len(a.refs) == 0:
		lines = []string{a.theme.Muted.Render("No branches")}
	default:
		start, end := a.refsList.window(len(a.refs), h)
		for i := start; i < end; i++ {
			r := a.refs[i]
			mark := "  "
			if r.IsHead {
				mark = "* "
			}
			pin := ""
			if a.isPinned(r) {
				pin = " ★"
				if a.graph.ascii {
					pin = " ^"
				}
			}
			plain := mark + r.Name + pin
			st := a.refStyle(r)
			if a.filter.IsHidden(r) && !r.IsHead {
				st = a.theme.Muted
			}
			lines = append(lines, a.row(plain, mark+st.Render(r.Name)+a.theme.Muted.Render(pin), i == a.refsList.cursor && a.focus == paneRefs, w))
		}
	}
	title := "Branches & tags"
	if a.filter.Active() {
		title = "Branches (filtered)"
	}
	return box(a.theme, title, lines, l.refsW, l.refsH, a.focus == paneRefs)
}

func (a *App) refStyle(r git.Ref) lipgloss.Style {
	switch {
	case r.IsHead:
		return a.theme.Head
	case r.Kind == git.RefRemote:
		return a.theme.Remote
	case r.Kind == git.RefTag:
		return a.theme.Tag
	}
	return a.theme.Branch
}

func (a *App) viewCommits(l layout) string {
	h := l.topH - 2
	w := l.commitsW - 2
	var lines []string
	title := "Commits"
	switch {
	case a.commitsErr != nil:
		lines = []string{a.theme.Error.Render(a.commitsErr.Error())}
	case len(a.commits) == 0 && a.commitsLoading:
		lines = []string{a.theme.Muted.Render("Loading…")}
	case len(a.commits) == 0:
		lines = []string{a.theme.Muted.Render("No commits yet")}
	default:
		suffix := ""
		if !a.commitsDone {
			suffix = "+"
		}
		title = fmt.Sprintf("Commits (%d%s)", len(a.commits), suffix)
		if a.filter.Active() {
			title += " filtered"
		}
		if a.commitsLoading {
			title += " loading…"
		}
		start, end := a.commitsList.window(len(a.commits), h)
		for i := start; i < end; i++ {
			plain, styled := a.commitRow(i, w)
			lines = append(lines, a.row(plain, styled, i == a.commitsList.cursor && a.focus == paneCommits, w))
		}
	}
	return box(a.theme, title, lines, l.commitsW, l.topH, a.focus == paneCommits)
}

const (
	hashW   = 7
	authorW = 14
	dateW   = 10
)

// commitRow builds the plain and the styled text of a commit row.
func (a *App) commitRow(i, w int) (string, string) {
	c := a.commits[i]
	var gPlain, gStyled string
	gw := 0
	if w >= minGraphPane && a.cfg.View.ShowGraph {
		gPlain, gStyled = a.graphCells(i)
		if gPlain != "" {
			gw = a.graph.width + 1
			gPlain += " "
			gStyled += " "
		}
	}
	showAuthor := w >= 55 && a.cfg.View.ShowAuthor
	subjW := w - hashW - 1 - dateW - 1 - gw
	if showAuthor {
		subjW -= authorW + 1
	}
	subjW = max(subjW, 1)

	var labelsPlain, labelsStyled string
	for _, r := range c.Refs {
		name, style := a.decoration(r)
		labelsPlain += "[" + name + "] "
		labelsStyled += style.Render("["+name+"]") + " "
	}
	date := c.Date.Local().Format(a.cfg.View.DateFormat)
	plain := fit(c.ShortHash(), hashW) + " " + gPlain + fit(labelsPlain+c.Subject, subjW) + " "
	styled := a.theme.Hash.Render(c.ShortHash()) + " " + gStyled + fit(labelsStyled+c.Subject, subjW) + " "
	if showAuthor {
		plain += fit(c.Author, authorW) + " "
		styled += a.theme.Author.Render(fit(c.Author, authorW)) + " "
	}
	plain += date
	styled += a.theme.Date.Render(date)
	return plain, styled
}

// decoration converts a git decoration into a label and a style.
func (a *App) decoration(r string) (string, lipgloss.Style) {
	switch {
	case strings.HasPrefix(r, "HEAD -> "):
		return strings.TrimPrefix(r, "HEAD -> "), a.theme.Head
	case r == "HEAD":
		return "HEAD", a.theme.Head
	case strings.HasPrefix(r, "tag: "):
		return strings.TrimPrefix(r, "tag: "), a.theme.Tag
	case strings.Contains(r, "/"):
		return r, a.theme.Remote
	}
	return r, a.theme.Branch
}

func (a *App) viewDetail(l layout) string {
	w := l.rightW - 2
	var lines []string
	switch {
	case a.detailErr != nil:
		lines = []string{a.theme.Error.Render(a.detailErr.Error())}
	case a.detailLoading:
		lines = []string{a.theme.Muted.Render("Loading…")}
	case a.detailHash == "":
		lines = []string{a.theme.Muted.Render("No commit selected")}
	default:
		c := a.detail
		lines = append(lines,
			a.theme.Hash.Render(c.Hash),
			a.theme.Author.Render(c.Author)+a.theme.Muted.Render(" <"+c.Email+">"),
			a.theme.Date.Render(c.Date.Local().Format("2006-01-02 15:04:05")),
		)
		if len(c.Parents) > 0 {
			short := make([]string, len(c.Parents))
			for i, p := range c.Parents {
				short[i] = p[:min(7, len(p))]
			}
			lines = append(lines, a.theme.Muted.Render("parents: "+strings.Join(short, " ")))
		}
		lines = append(lines, "")
		msg := c.Body
		if msg == "" {
			msg = c.Subject
		}
		for _, ln := range strings.Split(ansi.Wrap(strings.ReplaceAll(msg, "\t", "    "), w, ""), "\n") {
			lines = append(lines, ln)
		}
	}
	return box(a.theme, "Commit", lines, l.rightW, l.detailH, false)
}

func (a *App) viewFiles(l layout) string {
	h := l.filesH - 2
	w := l.rightW - 2
	var lines []string
	title := "Files"
	if len(a.files) > 0 {
		title = fmt.Sprintf("Files (%d)", len(a.files))
		start, end := a.filesList.window(len(a.files), h)
		for i := start; i < end; i++ {
			f := a.files[i]
			path := f.Path
			if f.OldPath != "" {
				path = f.OldPath + " → " + f.Path
			}
			plain := fmt.Sprintf("%-2s%s", f.Status, path)
			styled := a.statusStyle(f.Status).Render(fmt.Sprintf("%-2s", f.Status)) + path
			lines = append(lines, a.row(plain, styled, i == a.filesList.cursor && a.focus == paneFiles, w))
		}
	}
	return box(a.theme, title, lines, l.rightW, l.filesH, a.focus == paneFiles)
}

func (a *App) statusStyle(s string) lipgloss.Style {
	switch s {
	case "A":
		return a.theme.Added
	case "D":
		return a.theme.Removed
	case "R", "C":
		return a.theme.Hunk
	}
	return a.theme.Muted
}

func (a *App) viewDiff(l layout) string {
	title := "Diff"
	var lines []string
	switch {
	case a.diffErr != nil:
		lines = []string{a.theme.Error.Render(a.diffErr.Error())}
	case a.diffLoading:
		lines = []string{a.theme.Muted.Render("Loading…")}
	default:
		if len(a.files) > 0 && a.filesList.cursor < len(a.files) {
			title += " · " + a.files[a.filesList.cursor].Path
		}
		if a.diff.TotalLineCount() > a.diff.Height() {
			title += fmt.Sprintf(" · %.0f%%", a.diff.ScrollPercent()*100)
		}
		lines = strings.Split(a.diff.View(), "\n")
	}
	return box(a.theme, title, lines, l.w, l.diffH, a.focus == paneDiff)
}
