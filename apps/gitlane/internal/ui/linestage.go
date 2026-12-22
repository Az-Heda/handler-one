package ui

import (
	"context"
	"fmt"
	"slices"

	tea "charm.land/bubbletea/v2"
)

// Line staging: in the diff pane of the changes view, the user selects single added or removed
// lines and stages them (or unstages them, for a staged diff). git.FilePatch.LinePatch builds the patch.

func (w *workState) exitLineMode() {
	w.lineMode, w.lineSel, w.lineCur = false, nil, 0
}

// curLine returns the patch index of the line under the line cursor.
func (w *workState) curLine() int { return w.changed[min(w.lineCur, len(w.changed)-1)] }

// hunkOfLine returns the hunk that holds the patch line idx.
func (w *workState) hunkOfLine(idx int) int {
	h := 0
	for i, hk := range w.patch.Hunks {
		if hk.Start <= idx {
			h = i
		}
	}
	return h
}

func (a *App) enterLineMode() {
	w := &a.work
	switch {
	case w.diffSrc == wStash:
		a.status = "Line staging works for unstaged and staged changes, not for stashes."
	case w.diffWS:
		a.status = "Turn off ignore white space (i) to stage lines."
	case w.diffEntry.Untracked:
		a.status = "New file: stage the whole file with space."
	case !w.hunkOps() || len(w.changed) == 0:
		a.status = "No changed lines to stage."
	default:
		a.setWorkFocus(wDiff)
		w.lineMode, w.lineSel = true, map[int]bool{}
		start := w.patch.Hunks[w.hunk].Start
		w.lineCur = max(slices.IndexFunc(w.changed, func(i int) bool { return i >= start }), 0)
		a.renderWorkDiff()
		a.showLine()
		a.status = "Line mode: ↑↓ move, space select, S select hunk, enter stage, esc leave"
		if w.diffSrc == wStaged {
			a.status = "Line mode: ↑↓ move, space select, S select hunk, enter unstage, esc leave"
		}
	}
}

// showLine scrolls the diff so that the line cursor is visible.
func (a *App) showLine() {
	w := &a.work
	idx, h := w.curLine(), max(w.diff.Height(), 1)
	switch {
	case idx < w.diff.YOffset():
		w.diff.SetYOffset(idx)
	case idx >= w.diff.YOffset()+h:
		w.diff.SetYOffset(idx - h + 1)
	}
}

// onLineKey handles a key in line mode. It returns false for keys that the normal handler must see.
func (a *App) onLineKey(k string) (tea.Cmd, bool) {
	w := &a.work
	move := func(to int) {
		w.lineCur = min(max(to, 0), len(w.changed)-1)
		a.renderWorkDiff()
		a.showLine()
	}
	page := max(w.diff.Height()-1, 1)
	switch {
	case a.keys.Esc.Matches(k), a.keys.StageLines.Matches(k):
		w.exitLineMode()
		a.renderWorkDiff()
		a.status = "Line mode off."
	case a.keys.Up.Matches(k):
		move(w.lineCur - 1)
	case a.keys.Down.Matches(k):
		move(w.lineCur + 1)
	case a.keys.PageUp.Matches(k):
		move(w.lineCur - page)
	case a.keys.PageDown.Matches(k):
		move(w.lineCur + page)
	case a.keys.Top.Matches(k):
		move(0)
	case a.keys.Bottom.Matches(k):
		move(len(w.changed) - 1)
	case a.keys.NextHunk.Matches(k), a.keys.PrevHunk.Matches(k):
		h := w.hunkOfLine(w.curLine()) + 1
		if a.keys.PrevHunk.Matches(k) {
			h -= 2
		}
		if h >= 0 && h < len(w.patch.Hunks) {
			start := w.patch.Hunks[h].Start
			move(max(slices.IndexFunc(w.changed, func(i int) bool { return i >= start }), 0))
		}
	case a.keys.Stage.Matches(k):
		idx := w.curLine()
		if w.lineSel[idx] {
			delete(w.lineSel, idx)
		} else {
			w.lineSel[idx] = true
		}
		move(w.lineCur + 1)
	case a.keys.StageHunk.Matches(k):
		a.toggleHunkLines()
	case a.keys.Enter.Matches(k):
		return a.stageLines(), true
	default:
		return nil, false
	}
	return nil, true
}

// toggleHunkLines selects all lines of the current hunk, or clears them if all are selected.
func (a *App) toggleHunkLines() {
	w := &a.work
	h := w.hunkOfLine(w.curLine())
	var idxs []int
	for _, i := range w.changed {
		if w.hunkOfLine(i) == h {
			idxs = append(idxs, i)
		}
	}
	all := true
	for _, i := range idxs {
		all = all && w.lineSel[i]
	}
	for _, i := range idxs {
		if all {
			delete(w.lineSel, i)
		} else {
			w.lineSel[i] = true
		}
	}
	a.renderWorkDiff()
}

// stageLines applies the selected lines (or the line under the cursor) to the index.
func (a *App) stageLines() tea.Cmd {
	w := &a.work
	sel := w.lineSel
	if len(sel) == 0 {
		sel = map[int]bool{w.curLine(): true}
	}
	reverse := w.diffSrc == wStaged
	patch, err := w.patch.LinePatch(sel, reverse)
	if err != nil {
		a.status = err.Error()
		return nil
	}
	verb := "stage"
	if reverse {
		verb = "unstage"
	}
	label := fmt.Sprintf("%s %d line(s)", verb, len(sel))
	w.exitLineMode()
	a.renderWorkDiff()
	return a.runOp(label, false, func(ctx context.Context) error {
		return a.repo.ApplyPatch(ctx, patch, reverse)
	})
}
