package ui

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"

	"handler-one/apps/gitlane/internal/git"
)

func (a *App) viewWork(l workLayout) string {
	left := lipgloss.JoinVertical(lipgloss.Left,
		a.viewFileList("Unstaged", a.work.unstaged, a.work.unList, false, wUnstaged, l.lw, l.unH),
		a.viewFileList("Staged", a.work.staged, a.work.stList, true, wStaged, l.lw, l.stH),
		a.viewStashes(l),
	)
	body := lipgloss.JoinHorizontal(lipgloss.Top, left, a.viewWorkDiff(l))
	return lipgloss.JoinVertical(lipgloss.Left, a.titleBar(), body, a.statusBar())
}

func (a *App) viewFileList(name string, list []git.StatusEntry, ls listState, staged bool, p workPane, w, h int) string {
	iw, ih := w-2, h-2
	var lines []string
	title := fmt.Sprintf("%s (%d)", name, len(list))
	switch {
	case a.work.err != nil && p == wUnstaged:
		lines = []string{a.theme.Error.Render(a.work.err.Error())}
	case len(list) == 0 && p == wUnstaged:
		lines = []string{a.theme.Muted.Render("Nothing to commit")}
	default:
		start, end := ls.window(len(list), ih)
		for i := start; i < end; i++ {
			e := list[i]
			code := e.Code(staged)
			path := e.Path
			if e.OrigPath != "" && staged {
				path = e.OrigPath + " → " + e.Path
			}
			plain := fmt.Sprintf("%-2s%s", code, path)
			styled := a.statusStyle(code).Render(fmt.Sprintf("%-2s", code)) + path
			if code == "?" {
				styled = a.theme.Muted.Render(fmt.Sprintf("%-2s", code)) + path
			}
			lines = append(lines, a.row(plain, styled, i == ls.cursor && a.work.focus == p, iw))
		}
	}
	return box(a.theme, title, lines, w, h, a.work.focus == p)
}

func (a *App) viewStashes(l workLayout) string {
	w := &a.work
	iw, ih := l.lw-2, l.shH-2
	var lines []string
	if len(w.stashes) == 0 {
		lines = []string{a.theme.Muted.Render("No stashes")}
	} else {
		start, end := w.shList.window(len(w.stashes), ih)
		for i := start; i < end; i++ {
			s := w.stashes[i]
			plain := s.Ref + " " + s.Message
			styled := a.theme.Hash.Render(s.Ref) + " " + s.Message
			lines = append(lines, a.row(plain, styled, i == w.shList.cursor && w.focus == wStash, iw))
		}
	}
	return box(a.theme, fmt.Sprintf("Stashes (%d)", len(w.stashes)), lines, l.lw, l.shH, w.focus == wStash)
}

func (a *App) viewWorkDiff(l workLayout) string {
	w := &a.work
	title := "Diff"
	var lines []string
	switch {
	case w.diffErr != nil:
		lines = []string{a.theme.Error.Render(w.diffErr.Error())}
	case w.diffKey == "":
		lines = []string{a.theme.Muted.Render("No changes selected")}
	case w.diffLoad:
		lines = []string{a.theme.Muted.Render("Loading…")}
	default:
		switch w.diffSrc {
		case wStash:
			title += " · stash"
		case wStaged:
			title += " · staged · " + w.diffEntry.Path
		default:
			title += " · unstaged · " + w.diffEntry.Path
		}
		if w.hunkOps() {
			title += fmt.Sprintf(" · hunk %d/%d", w.hunk+1, len(w.patch.Hunks))
		}
		if w.lineMode {
			title += fmt.Sprintf(" · LINE MODE · %d selected", len(w.lineSel))
		}
		if a.ignoreWS {
			title += " · ignore space"
		}
		if w.diff.TotalLineCount() > w.diff.Height() {
			title += fmt.Sprintf(" · %.0f%%", w.diff.ScrollPercent()*100)
		}
		lines = strings.Split(w.diff.View(), "\n")
	}
	return box(a.theme, title, lines, l.rw, l.bodyH, w.focus == wDiff)
}
