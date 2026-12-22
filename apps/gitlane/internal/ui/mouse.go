package ui

import (
	tea "charm.land/bubbletea/v2"
)

const wheelStep = 3

// onMouse handles a click or a wheel turn. Mouse support is off unless the configuration turns it on.
func (a *App) onMouse(msg tea.MouseMsg) tea.Cmd {
	if !a.cfg.Mouse || a.modal != nil || a.showHelp {
		return nil
	}
	m := msg.Mouse()
	var wheel int
	switch msg.(type) {
	case tea.MouseWheelMsg:
		switch m.Button {
		case tea.MouseWheelUp:
			wheel = -wheelStep
		case tea.MouseWheelDown:
			wheel = wheelStep
		default:
			return nil
		}
	case tea.MouseClickMsg:
		if m.Button != tea.MouseLeft {
			return nil
		}
	default:
		return nil
	}
	switch {
	case a.screen != nil:
		return a.screenMouse(m, wheel)
	case a.mode == modeChanges:
		return a.workMouse(m, wheel)
	}
	return a.historyMouse(m, wheel)
}

// rowAt returns the list row under y for a box that starts at top (the first row is top+1).
func rowAt(l listState, y, top, n, h int) (int, bool) {
	row := y - top - 1
	if row < 0 || row >= h {
		return 0, false
	}
	i := l.offset + row
	return i, i < n
}

func (a *App) historyMouse(m tea.Mouse, wheel int) tea.Cmd {
	l := a.lay()
	if l.tooSmall {
		return nil
	}
	top := 1
	var p pane
	var paneTop int
	switch {
	case m.Y < top:
		return nil
	case m.Y >= top+l.topH:
		p, paneTop = paneDiff, top+l.topH
	case m.X < l.refsW:
		p, paneTop = paneRefs, top
	case m.X < l.refsW+l.commitsW:
		p, paneTop = paneCommits, top
	case m.Y < top+l.detailH:
		return nil
	default:
		p, paneTop = paneFiles, top+l.detailH
	}
	a.focus = p
	if wheel != 0 {
		return a.navigate(wheel)
	}
	switch p {
	case paneRefs:
		if i, ok := rowAt(a.refsList, m.Y, paneTop, len(a.refs), a.paneHeight(p)); ok {
			a.refsList.set(i, len(a.refs), a.paneHeight(p))
		}
	case paneCommits:
		if i, ok := rowAt(a.commitsList, m.Y, paneTop, len(a.commits), a.paneHeight(p)); ok {
			a.commitsList.set(i, len(a.commits), a.paneHeight(p))
			return a.scheduleSelect()
		}
	case paneFiles:
		if i, ok := rowAt(a.filesList, m.Y, paneTop, len(a.files), a.paneHeight(p)); ok {
			a.filesList.set(i, len(a.files), a.paneHeight(p))
			return a.loadDiff()
		}
	}
	return nil
}

func (a *App) workMouse(m tea.Mouse, wheel int) tea.Cmd {
	l := a.workLay()
	if l.tooSmall || m.Y < 1 {
		return nil
	}
	w := &a.work
	var p workPane
	var paneTop int
	switch {
	case m.X >= l.lw:
		p, paneTop = wDiff, 1
	case m.Y < 1+l.unH:
		p, paneTop = wUnstaged, 1
	case m.Y < 1+l.unH+l.stH:
		p, paneTop = wStaged, 1+l.unH
	default:
		p, paneTop = wStash, 1+l.unH+l.stH
	}
	a.setWorkFocus(p)
	if wheel != 0 {
		return a.workNavigate(wheel)
	}
	h := a.workPaneHeight(p)
	var ok bool
	var i int
	switch p {
	case wUnstaged:
		if i, ok = rowAt(w.unList, m.Y, paneTop, len(w.unstaged), h); ok {
			w.unList.set(i, len(w.unstaged), h)
		}
	case wStaged:
		if i, ok = rowAt(w.stList, m.Y, paneTop, len(w.staged), h); ok {
			w.stList.set(i, len(w.staged), h)
		}
	case wStash:
		if i, ok = rowAt(w.shList, m.Y, paneTop, len(w.stashes), h); ok {
			w.shList.set(i, len(w.stashes), h)
		}
	}
	return a.syncWorkDiff()
}

func (a *App) screenMouse(m tea.Mouse, wheel int) tea.Cmd {
	s := a.screen
	if s.loading || s.err != nil || m.Y < 1 {
		return nil
	}
	l := a.scrLay()
	if s.hasPreview() && m.Y >= 1+l.listH {
		s.focusDiff = true
		switch {
		case wheel < 0:
			s.diff.ScrollUp(-wheel)
		case wheel > 0:
			s.diff.ScrollDown(wheel)
		}
		return nil
	}
	s.focusDiff = false
	if wheel != 0 {
		s.list.move(wheel, s.count(), l.listH-2)
		return a.schedulePreview()
	}
	if i, ok := rowAt(s.list, m.Y, 1, s.count(), l.listH-2); ok {
		s.list.set(i, s.count(), l.listH-2)
		return a.schedulePreview()
	}
	return nil
}
