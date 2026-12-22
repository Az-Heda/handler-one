package ui

import (
	"context"
	"errors"
	"fmt"
	"time"

	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"

	"handler-one/apps/gitlane/internal/git"
)

const defaultPollInterval = 2 * time.Second

type viewMode int

const (
	modeHistory viewMode = iota
	modeChanges
)

type workPane int

const (
	wUnstaged workPane = iota
	wStaged
	wStash
	wDiff
)

type workStatusMsg struct {
	status  git.Status
	stashes []git.Stash
	err     error
}

type workDiffMsg struct {
	key  string
	text string
	err  error
}

type opMsg struct {
	label         string
	err           error
	reloadHistory bool
	// onErr may return a dialog for a known error. If it returns nil, the default error dialog opens.
	onErr func(error) *modal
}

type workTickMsg struct{}

type workSelectMsg struct{ seq int }

// workState is the state of the changes view.
type workState struct {
	status   git.Status
	unstaged []git.StatusEntry
	staged   []git.StatusEntry
	stashes  []git.Stash
	unList   listState
	stList   listState
	shList   listState
	focus    workPane
	src      workPane // list that drives the diff
	err      error

	diff       viewport.Model
	diffKey    string
	diffSrc    workPane
	diffEntry  git.StatusEntry
	diffLoad   bool
	diffWS     bool // the shown diff ignores white space: it cannot make patches
	diffErr    error
	rawPatch   string
	patch      git.FilePatch
	hunk       int
	cancelDiff context.CancelFunc

	// line staging
	lineMode bool
	changed  []int        // indexes of the added and removed lines of the patch
	lineCur  int          // position in changed
	lineSel  map[int]bool // selected lines (patch indexes)

	seq      int
	ticking  bool
	pollEach time.Duration
}

func (w *workState) init() {
	w.diff = viewport.New()
	w.pollEach = defaultPollInterval
}

// SetPollInterval sets how often the changes view reads the status. Zero disables polling.
func (a *App) SetPollInterval(d time.Duration) { a.work.pollEach = d }

// runOp runs a write operation and sends an opMsg.
func (a *App) runOp(label string, reloadHistory bool, fn func(ctx context.Context) error) tea.Cmd {
	return a.runOpErr(label, reloadHistory, fn, nil)
}

// runOpErr is like runOp. onErr can turn a known error into a special dialog.
func (a *App) runOpErr(label string, reloadHistory bool, fn func(ctx context.Context) error, onErr func(error) *modal) tea.Cmd {
	return func() tea.Msg {
		return opMsg{label: label, err: fn(context.Background()), reloadHistory: reloadHistory, onErr: onErr}
	}
}

// errorModal builds the dialog for a failed operation.
func errorModal(label string, err error) *modal {
	var ce *git.ConflictError
	if errors.As(err, &ce) {
		return newMessage("Conflicts: "+ce.Op, ce.Output+"\n\nResolve the conflicts in the changes view (w): press enter on a file marked U. Then press X to continue, or x to abort.")
	}
	return newMessage("Error: "+label, err.Error())
}

func (a *App) enterChanges() tea.Cmd {
	a.mode = modeChanges
	a.resize()
	cmds := []tea.Cmd{a.refreshWork()}
	if !a.work.ticking && a.work.pollEach > 0 {
		a.work.ticking = true
		cmds = append(cmds, a.workTick())
	}
	return tea.Batch(cmds...)
}

func (a *App) workTick() tea.Cmd {
	return tea.Tick(a.work.pollEach, func(time.Time) tea.Msg { return workTickMsg{} })
}

func (a *App) refreshWork() tea.Cmd {
	repo := a.repo
	return func() tea.Msg {
		ctx := context.Background()
		st, err := repo.Status(ctx)
		if err != nil {
			return workStatusMsg{err: err}
		}
		sh, err := repo.Stashes(ctx)
		return workStatusMsg{status: st, stashes: sh, err: err}
	}
}

func (a *App) onWorkTick() tea.Cmd {
	w := &a.work
	if a.mode != modeChanges || w.pollEach <= 0 {
		w.ticking = false
		return nil
	}
	if a.modal != nil {
		return a.workTick()
	}
	return tea.Batch(a.refreshWork(), a.workTick())
}

func pathAt(list []git.StatusEntry, l listState) string {
	if l.cursor < len(list) {
		return list[l.cursor].Path
	}
	return ""
}

func indexOfPath(list []git.StatusEntry, path string) int {
	for i, e := range list {
		if e.Path == path {
			return i
		}
	}
	return -1
}

func (a *App) onWorkStatus(msg workStatusMsg) tea.Cmd {
	w := &a.work
	if msg.err != nil {
		w.err = msg.err
		return nil
	}
	w.err = nil
	prevU, prevS := pathAt(w.unstaged, w.unList), pathAt(w.staged, w.stList)
	w.status, w.stashes = msg.status, msg.stashes
	w.unstaged, w.staged = nil, nil
	for _, e := range msg.status.Entries {
		if e.IsUnstaged() {
			w.unstaged = append(w.unstaged, e)
		}
		if e.IsStaged() {
			w.staged = append(w.staged, e)
		}
	}
	l := a.workLay()
	if i := indexOfPath(w.unstaged, prevU); i >= 0 {
		w.unList.cursor = i
	}
	if i := indexOfPath(w.staged, prevS); i >= 0 {
		w.stList.cursor = i
	}
	w.unList.set(w.unList.cursor, len(w.unstaged), l.unH-2)
	w.stList.set(w.stList.cursor, len(w.staged), l.stH-2)
	w.shList.set(w.shList.cursor, len(w.stashes), l.shH-2)
	return a.syncWorkDiff()
}

// workTarget returns the entry or stash that the diff must show.
func (a *App) workTarget() (src workPane, e git.StatusEntry, st git.Stash, ok bool) {
	w := &a.work
	has := func(p workPane) bool {
		switch p {
		case wUnstaged:
			return len(w.unstaged) > 0
		case wStaged:
			return len(w.staged) > 0
		}
		return len(w.stashes) > 0
	}
	src = w.src
	if !has(src) {
		found := false
		for _, p := range []workPane{wUnstaged, wStaged, wStash} {
			if has(p) {
				src, found = p, true
				break
			}
		}
		if !found {
			return src, e, st, false
		}
	}
	switch src {
	case wUnstaged:
		e = w.unstaged[min(w.unList.cursor, len(w.unstaged)-1)]
	case wStaged:
		e = w.staged[min(w.stList.cursor, len(w.staged)-1)]
	default:
		st = w.stashes[min(w.shList.cursor, len(w.stashes)-1)]
	}
	return src, e, st, true
}

// syncWorkDiff loads the diff of the selected item. It also refreshes a diff that is already shown.
func (a *App) syncWorkDiff() tea.Cmd {
	w := &a.work
	src, e, st, ok := a.workTarget()
	key := ""
	if ok {
		if src == wStash {
			key = "stash|" + st.Ref + "|" + st.Hash
		} else {
			key = fmt.Sprintf("%d|%s|%c%c|%v", src, e.Path, e.X, e.Y, e.Untracked) + a.wsKey()
		}
	}
	if key != w.diffKey {
		if w.cancelDiff != nil {
			w.cancelDiff()
			w.cancelDiff = nil
		}
		w.diffKey, w.diffSrc, w.diffEntry, w.diffWS = key, src, e, a.ignoreWS
		w.exitLineMode()
		w.rawPatch, w.patch, w.hunk, w.diffErr = "", git.FilePatch{}, 0, nil
		w.diff.SetContent("")
		w.diffLoad = key != ""
	}
	if key == "" {
		return nil
	}
	if w.cancelDiff != nil {
		w.cancelDiff()
	}
	ctx, cancel := context.WithCancel(context.Background())
	w.cancelDiff = cancel
	repo, opts := a.repo, a.diffOpts()
	return func() tea.Msg {
		var text string
		var err error
		if src == wStash {
			text, err = repo.StashShow(ctx, st.Ref)
		} else {
			text, err = repo.WorkDiff(ctx, e, src == wStaged, opts)
		}
		return workDiffMsg{key: key, text: text, err: err}
	}
}

func (a *App) onWorkDiff(msg workDiffMsg) {
	w := &a.work
	if msg.key != w.diffKey {
		return
	}
	w.diffLoad = false
	if msg.err != nil {
		w.diffErr = msg.err
		return
	}
	w.diffErr = nil
	if msg.text == w.rawPatch && w.rawPatch != "" {
		return
	}
	first := w.rawPatch == ""
	w.rawPatch = msg.text
	w.patch = git.ParsePatch(msg.text)
	w.hunk = min(max(w.hunk, 0), max(len(w.patch.Hunks)-1, 0))
	w.changed = nil
	for _, i := range w.patch.ChangedLines() {
		if i < maxDiffLines { // lines beyond the cut cannot be shown
			w.changed = append(w.changed, i)
		}
	}
	w.exitLineMode()
	y := w.diff.YOffset()
	a.renderWorkDiff()
	if first {
		w.diff.GotoTop()
	} else {
		w.diff.SetYOffset(y)
	}
}

// hunkOps reports whether the shown diff supports hunk staging.
func (w *workState) hunkOps() bool {
	return (w.diffSrc == wUnstaged || w.diffSrc == wStaged) && !w.diffWS &&
		!w.diffEntry.Untracked && !w.diffEntry.Conflict && len(w.patch.Hunks) > 0
}

func (a *App) renderWorkDiff() {
	w := &a.work
	v := diffView{hl: -1}
	if w.hunkOps() {
		v.hl = w.patch.Hunks[w.hunk].Start
		if w.lineMode && len(w.changed) > 0 {
			v.hl, v.marks = w.curLine(), w.lineSel
		}
	}
	w.diff.SetContent(renderDiff(a.theme, w.rawPatch, v))
}

func (a *App) moveHunk(d int) {
	w := &a.work
	if len(w.patch.Hunks) == 0 {
		return
	}
	w.hunk = min(max(w.hunk+d, 0), len(w.patch.Hunks)-1)
	a.renderWorkDiff()
	w.diff.SetYOffset(w.patch.Hunks[w.hunk].Start)
}

func (a *App) stageHunk() tea.Cmd {
	w := &a.work
	if w.diffSrc == wStash {
		return nil
	}
	if w.diffEntry.Untracked {
		a.status = "New file: stage the whole file with space."
		return nil
	}
	if w.diffWS {
		a.status = "Turn off ignore white space (i) to stage hunks."
		return nil
	}
	if !w.hunkOps() {
		a.status = "No hunk to stage."
		return nil
	}
	patch := w.patch.HunkPatch(w.hunk)
	reverse := w.diffSrc == wStaged
	label := "stage hunk"
	if reverse {
		label = "unstage hunk"
	}
	return a.runOp(label, false, func(ctx context.Context) error {
		return a.repo.ApplyPatch(ctx, patch, reverse)
	})
}

func (a *App) onOp(msg opMsg) tea.Cmd {
	if msg.err != nil {
		var m *modal
		if msg.onErr != nil {
			m = msg.onErr(msg.err)
		}
		if m == nil {
			m = errorModal(msg.label, msg.err)
		}
		a.modal = m
	} else {
		a.status = msg.label + ": done"
	}
	cmds := []tea.Cmd{a.refreshWork()}
	if msg.reloadHistory && msg.err == nil {
		cmds = append(cmds, a.reload())
	}
	return tea.Batch(cmds...)
}

func (a *App) scheduleWorkSelect() tea.Cmd {
	a.work.seq++
	seq := a.work.seq
	return tea.Tick(selectDebounce, func(time.Time) tea.Msg { return workSelectMsg{seq: seq} })
}

func (a *App) workCycle(dir int) {
	order := []workPane{wUnstaged, wStaged, wStash, wDiff}
	idx := 0
	for i, p := range order {
		if p == a.work.focus {
			idx = i
		}
	}
	a.setWorkFocus(order[(idx+dir+len(order))%len(order)])
}

func (a *App) setWorkFocus(p workPane) {
	if p != wDiff && a.work.lineMode {
		a.work.exitLineMode()
		a.renderWorkDiff()
	}
	a.work.focus = p
	if p != wDiff {
		a.work.src = p
	}
}

func (a *App) workPaneHeight(p workPane) int {
	l := a.workLay()
	switch p {
	case wUnstaged:
		return l.unH - 2
	case wStaged:
		return l.stH - 2
	case wStash:
		return l.shH - 2
	}
	return l.bodyH - 2
}

// workLayout holds the size of the panes of the changes view.
type workLayout struct {
	w, h          int
	lw, rw        int
	unH, stH, shH int
	bodyH         int
	tooSmall      bool
}

func (a *App) workLay() workLayout {
	l := workLayout{w: a.width, h: a.height}
	if a.width < minWidth || a.height < minHeight {
		l.tooSmall = true
		return l
	}
	l.bodyH = a.height - 2
	l.lw = min(max(a.width*2/5, 30), 56)
	l.rw = a.width - l.lw
	l.unH = max(l.bodyH*35/100, 3)
	l.stH = l.unH
	l.shH = l.bodyH - l.unH - l.stH
	if l.shH < 3 {
		l.shH = 3
		l.unH = (l.bodyH - 3) / 2
		l.stH = l.bodyH - 3 - l.unH
	}
	return l
}

// onWorkKey handles a key in the changes view.
func (a *App) onWorkKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	k := msg.String()
	w := &a.work
	if w.lineMode && w.focus == wDiff {
		if cmd, ok := a.onLineKey(k); ok {
			return a, cmd
		}
	}
	switch {
	case a.keys.StageLines.Matches(k):
		a.enterLineMode()
	case a.keys.Esc.Matches(k):
		a.mode = modeHistory
		a.resize()
	case a.keys.NextPane.Matches(k):
		a.workCycle(1)
		return a, a.syncWorkDiff()
	case a.keys.PrevPane.Matches(k):
		a.workCycle(-1)
		return a, a.syncWorkDiff()
	case a.keys.Refresh.Matches(k):
		return a, a.refreshWork()
	case a.keys.Enter.Matches(k):
		if src, e, _, ok := a.workTarget(); ok && src == wUnstaged && e.Conflict {
			return a, a.openConflict(e.Path)
		}
		a.status = "Press enter on a conflicted file (U) to resolve it."
	case a.keys.NextHunk.Matches(k):
		a.moveHunk(1)
	case a.keys.PrevHunk.Matches(k):
		a.moveHunk(-1)
	case a.keys.StageHunk.Matches(k):
		return a, a.stageHunk()
	case a.keys.Stage.Matches(k):
		return a, a.toggleStage()
	case a.keys.StageAll.Matches(k):
		return a, a.runOp("stage all", false, func(ctx context.Context) error { return a.repo.StageAll(ctx) })
	case a.keys.UnstageAll.Matches(k):
		return a, a.runOp("unstage all", false, func(ctx context.Context) error { return a.repo.UnstageAll(ctx) })
	case a.keys.Discard.Matches(k):
		return a, a.discard()
	case a.keys.Commit.Matches(k):
		return a, a.openCommit(false)
	case a.keys.Amend.Matches(k):
		return a, a.openCommit(true)
	case a.keys.Stash.Matches(k):
		a.modal = newInput("Stash changes", "Message (optional). Untracked files are included.", "", func(s string) tea.Cmd {
			return a.runOp("stash", true, func(ctx context.Context) error { return a.repo.StashPush(ctx, s) })
		})
	case a.keys.Apply.Matches(k):
		return a, a.stashOp("apply", func(ctx context.Context, ref string) error { return a.repo.StashApply(ctx, ref) })
	case a.keys.Pop.Matches(k):
		return a, a.stashOp("pop", func(ctx context.Context, ref string) error { return a.repo.StashPop(ctx, ref) })
	case a.keys.Left.Matches(k):
		if w.focus == wDiff {
			w.diff.ScrollLeft(4)
		}
	case a.keys.Right.Matches(k):
		if w.focus == wDiff {
			w.diff.ScrollRight(4)
		}
	default:
		if delta, ok := a.workNavDelta(k); ok {
			return a, a.workNavigate(delta)
		}
	}
	return a, nil
}

func (a *App) workNavDelta(k string) (int, bool) {
	page := max(a.workPaneHeight(a.work.focus)-1, 1)
	switch {
	case a.keys.Up.Matches(k):
		return -1, true
	case a.keys.Down.Matches(k):
		return 1, true
	case a.keys.PageUp.Matches(k):
		return -page, true
	case a.keys.PageDown.Matches(k):
		return page, true
	case a.keys.Top.Matches(k):
		return -farAway, true
	case a.keys.Bottom.Matches(k):
		return farAway, true
	}
	return 0, false
}

func (a *App) workNavigate(delta int) tea.Cmd {
	w := &a.work
	h := a.workPaneHeight(w.focus)
	switch w.focus {
	case wUnstaged:
		w.unList.move(delta, len(w.unstaged), h)
	case wStaged:
		w.stList.move(delta, len(w.staged), h)
	case wStash:
		w.shList.move(delta, len(w.stashes), h)
	case wDiff:
		switch {
		case delta == -farAway:
			w.diff.GotoTop()
		case delta == farAway:
			w.diff.GotoBottom()
		case delta < 0:
			w.diff.ScrollUp(-delta)
		default:
			w.diff.ScrollDown(delta)
		}
		return nil
	}
	return a.scheduleWorkSelect()
}

// toggleStage stages or unstages the selected file, or the current hunk in the diff pane.
func (a *App) toggleStage() tea.Cmd {
	w := &a.work
	switch w.focus {
	case wUnstaged:
		if len(w.unstaged) == 0 {
			return nil
		}
		e := w.unstaged[w.unList.cursor]
		return a.runOp("stage "+e.Path, false, func(ctx context.Context) error { return a.repo.Stage(ctx, e.Path) })
	case wStaged:
		if len(w.staged) == 0 {
			return nil
		}
		e := w.staged[w.stList.cursor]
		paths := []string{e.Path}
		if e.OrigPath != "" {
			paths = append(paths, e.OrigPath)
		}
		return a.runOp("unstage "+e.Path, false, func(ctx context.Context) error { return a.repo.Unstage(ctx, paths...) })
	case wDiff:
		return a.stageHunk()
	}
	return nil
}

func (a *App) discard() tea.Cmd {
	w := &a.work
	switch w.focus {
	case wUnstaged:
		if len(w.unstaged) == 0 {
			return nil
		}
		e := w.unstaged[w.unList.cursor]
		text := "Discard all unstaged changes in " + e.Path + "?\nThis cannot be undone."
		if e.Untracked {
			text = "Delete the untracked file " + e.Path + "?\nThis cannot be undone."
		}
		a.modal = newConfirm("Discard changes", text, func() tea.Cmd {
			return a.runOp("discard "+e.Path, false, func(ctx context.Context) error { return a.repo.Discard(ctx, e) })
		})
	case wStash:
		if len(w.stashes) == 0 {
			return nil
		}
		s := w.stashes[w.shList.cursor]
		a.modal = newConfirm("Drop stash", "Drop "+s.Ref+"?\n"+s.Message+"\nThis cannot be undone easily.", func() tea.Cmd {
			return a.runOp("drop "+s.Ref, true, func(ctx context.Context) error { return a.repo.StashDrop(ctx, s.Ref) })
		})
	case wStaged:
		a.status = "Unstage the file first (space), then discard it."
	}
	return nil
}

func (a *App) stashOp(label string, fn func(ctx context.Context, ref string) error) tea.Cmd {
	w := &a.work
	if w.focus != wStash || len(w.stashes) == 0 {
		a.status = "Select a stash first."
		return nil
	}
	ref := w.stashes[w.shList.cursor].Ref
	return a.runOp(label+" "+ref, true, func(ctx context.Context) error { return fn(ctx, ref) })
}

func (a *App) openCommit(amend bool) tea.Cmd {
	initial := ""
	if !amend {
		if a.work.status.InProgress != "" {
			initial = a.repo.MergeMessage()
		} else if len(a.work.staged) == 0 {
			a.status = "Nothing is staged. Stage files first (space)."
			return nil
		}
	}
	m, cmd := newCommitModal(amend, initial)
	a.modal = m
	if amend {
		repo := a.repo
		return tea.Batch(cmd, func() tea.Msg {
			s, err := repo.HeadMessage(context.Background())
			return headMessageMsg{msg: s, err: err}
		})
	}
	return cmd
}
