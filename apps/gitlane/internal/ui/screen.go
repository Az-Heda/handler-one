package ui

import (
	"context"
	"fmt"
	"strings"
	"time"

	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"handler-one/apps/gitlane/internal/git"
)

type screenKind int

const (
	screenReflog screenKind = iota
	screenSearch
	screenFileLog
	screenBlame
	screenSubmodules
	screenRebase
	screenConflict
	screenSettings
	screenProjects
	screenCompare
	screenLayouts
)

const (
	searchLimit = 500
	reflogLimit = 500
	fileLogMax  = 1000
)

// screen is a full-screen view above the history and changes views.
type screen struct {
	kind    screenKind
	title   string
	loading bool
	err     error
	list    listState
	seq     int
	cancel  context.CancelFunc
	back    *screen // screen to show again when this one closes

	commits []git.Commit
	reflog  []git.ReflogEntry
	blame   []git.BlameLine
	subs    []git.Submodule

	// compare view
	cmp     *git.Comparison
	cmpFrom cmpTarget
	cmpTo   cmpTarget

	// rebase editor
	todo []git.TodoItem
	base string

	// conflict view
	path    string
	segs    []git.Segment
	blocks  []*git.ConflictBlock
	choices []git.Choice
	custom  map[int]string // text that the user wrote for a conflict (choice ChooseCustom)

	// preview of the selected commit
	diff       viewport.Model
	prevKey    string
	prevErr    error
	prevLoad   bool
	prevCancel context.CancelFunc
	sel        int
	focusDiff  bool

	// settings and projects
	variant  int // color variant that the settings view edits: 0 light, 1 dark
	picker   *picker
	projects []projectRow
	layouts  []layoutRow
}

func (s *screen) hasPreview() bool {
	return s.kind == screenReflog || s.kind == screenSearch || s.kind == screenFileLog || s.kind == screenCompare
}

func (s *screen) count() int {
	switch s.kind {
	case screenReflog:
		return len(s.reflog)
	case screenSearch, screenFileLog:
		return len(s.commits)
	case screenBlame:
		return len(s.blame)
	case screenSubmodules:
		return len(s.subs)
	case screenRebase:
		return len(s.todo)
	case screenConflict:
		return len(s.blocks)
	case screenSettings:
		return len(settingItems())
	case screenProjects:
		return len(s.projects)
	case screenLayouts:
		return len(s.layouts)
	case screenCompare:
		return s.cmpRows()
	}
	return 0
}

// selHash returns the commit of the selected row.
func (s *screen) selHash() (string, bool) {
	if s.count() == 0 {
		return "", false
	}
	i := min(s.list.cursor, s.count()-1)
	switch s.kind {
	case screenReflog:
		return s.reflog[i].Hash, true
	case screenSearch, screenFileLog:
		return s.commits[i].Hash, true
	case screenBlame:
		return s.blame[i].Hash, true
	case screenRebase:
		return s.todo[i].Hash, true
	case screenCompare:
		if c, _, ok := s.cmpCommit(i); ok {
			return c.Hash, true
		}
	}
	return "", false
}

type screenDataMsg struct {
	seq     int
	commits []git.Commit
	reflog  []git.ReflogEntry
	blame   []git.BlameLine
	subs    []git.Submodule
	todo    []git.TodoItem
	segs    []git.Segment
	cmp     *git.Comparison
	err     error
}

type screenDiffMsg struct {
	seq  int
	key  string
	text string
	err  error
}

type screenTimerMsg struct{ seq, sel int }

// openScreen shows a screen and starts the loader.
func (a *App) openScreen(s *screen, load func(ctx context.Context) screenDataMsg) tea.Cmd {
	a.closeScreen()
	a.screenSeq++
	s.seq = a.screenSeq
	s.loading = true
	s.diff = viewport.New()
	ctx, cancel := context.WithCancel(context.Background())
	s.cancel = cancel
	a.screen = s
	a.resizeScreen()
	seq := s.seq
	return func() tea.Msg {
		m := load(ctx)
		m.seq = seq
		return m
	}
}

func (a *App) closeScreen() {
	s := a.screen
	if s == nil {
		return
	}
	if s.cancel != nil {
		s.cancel()
	}
	if s.prevCancel != nil {
		s.prevCancel()
	}
	a.screen = nil
}

type screenLayout struct{ listH, prevH int }

func (a *App) scrLay() screenLayout {
	body := max(a.height-2, 3)
	if a.screen != nil && a.screen.hasPreview() {
		listH := max(body*45/100, 4)
		return screenLayout{listH: listH, prevH: body - listH}
	}
	return screenLayout{listH: body}
}

func (a *App) resizeScreen() {
	s := a.screen
	if s == nil {
		return
	}
	l := a.scrLay()
	s.diff.SetWidth(max(a.width-2, 1))
	s.diff.SetHeight(max(l.prevH-2, 1))
	s.list.set(s.list.cursor, s.count(), l.listH-2)
}

func (a *App) onScreenData(msg screenDataMsg) tea.Cmd {
	s := a.screen
	if s == nil || msg.seq != s.seq {
		return nil
	}
	s.loading = false
	if msg.err != nil {
		s.err = msg.err
		return nil
	}
	s.commits, s.reflog, s.blame, s.subs, s.todo, s.cmp = msg.commits, msg.reflog, msg.blame, msg.subs, msg.todo, msg.cmp
	if s.kind == screenConflict {
		s.segs = msg.segs
		s.blocks = nil
		for _, sg := range s.segs {
			if sg.Conflict != nil {
				s.blocks = append(s.blocks, sg.Conflict)
			}
		}
		s.choices = make([]git.Choice, len(s.blocks))
		s.custom = map[int]string{}
	}
	a.resizeScreen()
	return a.schedulePreview()
}

func (a *App) schedulePreview() tea.Cmd {
	s := a.screen
	if s == nil || !s.hasPreview() {
		return nil
	}
	s.sel++
	seq, sel := s.seq, s.sel
	return tea.Tick(selectDebounce, func(time.Time) tea.Msg { return screenTimerMsg{seq: seq, sel: sel} })
}

func (a *App) onScreenTimer(msg screenTimerMsg) tea.Cmd {
	s := a.screen
	if s == nil || msg.seq != s.seq || msg.sel != s.sel {
		return nil
	}
	repo := a.repo
	var key string
	var load func(ctx context.Context) (string, error)
	if s.kind == screenCompare && s.cmp != nil && min(s.list.cursor, s.cmpRows()-1) == 0 {
		from, to := s.cmpFrom.rev, s.cmpTo.rev
		opts := a.diffOpts()
		key = "range\x00" + from + "\x00" + to + a.wsKey()
		load = func(ctx context.Context) (string, error) { return repo.DiffRange(ctx, from, to, opts) }
	} else {
		hash, ok := s.selHash()
		if !ok {
			return nil
		}
		var paths []string
		if s.kind == screenFileLog {
			paths = []string{s.path}
		}
		opts := a.diffOpts()
		key = hash + "\x00" + strings.Join(paths, "\x00") + a.wsKey()
		load = func(ctx context.Context) (string, error) { return repo.Diff(ctx, hash, opts, paths...) }
	}
	if key == s.prevKey {
		return nil
	}
	if s.prevCancel != nil {
		s.prevCancel()
	}
	ctx, cancel := context.WithCancel(context.Background())
	s.prevCancel, s.prevKey, s.prevLoad, s.prevErr = cancel, key, true, nil
	s.diff.SetContent("")
	seq := s.seq
	return func() tea.Msg {
		text, err := load(ctx)
		return screenDiffMsg{seq: seq, key: key, text: text, err: err}
	}
}

func (a *App) onScreenDiff(msg screenDiffMsg) {
	s := a.screen
	if s == nil || msg.seq != s.seq || msg.key != s.prevKey {
		return
	}
	s.prevLoad = false
	if msg.err != nil {
		s.prevErr = msg.err
		return
	}
	s.diff.SetContent(styleDiff(a.theme, msg.text))
	s.diff.GotoTop()
}

// ---- openers ----

func (a *App) openReflog() tea.Cmd {
	repo := a.repo
	return a.openScreen(&screen{kind: screenReflog, title: "Reflog"}, func(ctx context.Context) screenDataMsg {
		e, err := repo.Reflog(ctx, reflogLimit)
		return screenDataMsg{reflog: e, err: err}
	})
}

func (a *App) openSubmodules() tea.Cmd {
	repo := a.repo
	return a.openScreen(&screen{kind: screenSubmodules, title: "Submodules"}, func(ctx context.Context) screenDataMsg {
		s, err := repo.Submodules(ctx)
		return screenDataMsg{subs: s, err: err}
	})
}

func (a *App) openFileLog(path string) tea.Cmd {
	repo := a.repo
	return a.openScreen(&screen{kind: screenFileLog, title: "History of " + path, path: path}, func(ctx context.Context) screenDataMsg {
		c, err := repo.FileLog(ctx, path, fileLogMax)
		return screenDataMsg{commits: c, err: err}
	})
}

func (a *App) openBlame(rev, path string) tea.Cmd {
	repo := a.repo
	short := rev
	if len(short) > 7 {
		short = short[:7]
	}
	title := "Blame " + path
	if short != "" {
		title += " @ " + short
	}
	return a.openScreen(&screen{kind: screenBlame, title: title, path: path}, func(ctx context.Context) screenDataMsg {
		b, err := repo.Blame(ctx, rev, path)
		return screenDataMsg{blame: b, err: err}
	})
}

// parseSearch splits "author:zed" or "content:text". Text without a prefix searches the message.
func parseSearch(q string) (git.SearchKind, string) {
	q = strings.TrimSpace(q)
	for _, p := range []struct {
		prefix string
		kind   git.SearchKind
	}{{"author:", git.SearchAuthor}, {"content:", git.SearchContent}, {"msg:", git.SearchMessage}} {
		if rest, ok := strings.CutPrefix(q, p.prefix); ok {
			return p.kind, strings.TrimSpace(rest)
		}
	}
	return git.SearchMessage, q
}

func (a *App) openSearchDialog() {
	a.modal = newInput("Search commits",
		"Text in the message. Prefix author: for the author, content: for added or removed text (slow in big repositories).",
		"", func(q string) tea.Cmd {
			kind, text := parseSearch(q)
			if text == "" {
				return nil
			}
			repo := a.repo
			return a.openScreen(&screen{kind: screenSearch, title: "Search: " + q}, func(ctx context.Context) screenDataMsg {
				c, err := repo.Search(ctx, kind, text, searchLimit)
				return screenDataMsg{commits: c, err: err}
			})
		})
}

func (a *App) openRebaseEditor(base git.Commit) tea.Cmd {
	repo := a.repo
	s := &screen{kind: screenRebase, title: fmt.Sprintf("Interactive rebase after %s %s", base.ShortHash(), base.Subject), base: base.Hash}
	return a.openScreen(s, func(ctx context.Context) screenDataMsg {
		t, err := repo.RebaseTodo(ctx, base.Hash)
		return screenDataMsg{todo: t, err: err}
	})
}

func (a *App) openConflict(path string) tea.Cmd {
	repo := a.repo
	return a.openScreen(&screen{kind: screenConflict, title: "Resolve " + path, path: path}, func(ctx context.Context) screenDataMsg {
		segs, err := repo.ReadConflicts(path)
		if err == nil && git.CountConflicts(segs) == 0 {
			err = fmt.Errorf("%s has no conflict markers. Stage the file if it is resolved", path)
		}
		return screenDataMsg{segs: segs, err: err}
	})
}

// ---- keys ----

func (a *App) onScreenKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	s := a.screen
	k := msg.String()
	if k == "ctrl+c" {
		return a, tea.Quit
	}
	if s.kind == screenSettings && s.picker != nil {
		return a.onPickerKey(msg)
	}
	if s.back != nil && (k == "esc" || a.keys.Quit.Matches(k)) {
		a.closeScreen()
		a.screen = s.back
		a.resizeScreen()
		a.refreshProjects() // the settings can change the order and the date format
		return a, nil
	}
	if a.noRepo {
		// There is no view behind the projects view: esc does nothing and quit ends the program.
		if a.keys.Quit.Matches(k) {
			return a, tea.Quit
		}
		if k == "esc" {
			return a, nil
		}
	}
	if k == "esc" || a.keys.Quit.Matches(k) {
		a.closeScreen()
		return a, nil
	}
	a.status = ""
	if s.loading || s.err != nil {
		return a, nil
	}
	var cmd tea.Cmd
	handled := false
	switch s.kind {
	case screenRebase:
		cmd, handled = a.onRebaseKey(k)
	case screenConflict:
		cmd, handled = a.onConflictKey(k)
	case screenSettings:
		cmd, handled = a.onSettingsKey(k)
	case screenProjects:
		cmd, handled = a.onProjectsKey(k)
	case screenLayouts:
		cmd, handled = a.onLayoutsKey(k)
	case screenReflog:
		cmd, handled = a.onReflogKey(k)
	case screenSearch, screenFileLog, screenBlame, screenCompare:
		if k == "enter" {
			if h, ok := s.selHash(); ok {
				return a, a.jumpToHash(h)
			}
			return a, nil
		}
		if a.keys.Search.Matches(k) && s.kind != screenCompare {
			a.openSearchDialog()
			return a, nil
		}
	}
	if handled {
		return a, cmd
	}
	if a.keys.IgnoreSpace.Matches(k) && s.hasPreview() {
		return a, a.toggleIgnoreSpace()
	}
	if a.keys.NextPane.Matches(k) && s.hasPreview() {
		s.focusDiff = !s.focusDiff
		return a, nil
	}
	if delta, ok := a.navDelta(k); ok {
		l := a.scrLay()
		if s.focusDiff && s.hasPreview() {
			switch {
			case delta == -farAway:
				s.diff.GotoTop()
			case delta == farAway:
				s.diff.GotoBottom()
			case delta < 0:
				s.diff.ScrollUp(-delta)
			default:
				s.diff.ScrollDown(delta)
			}
			return a, nil
		}
		page := max(l.listH-3, 1)
		switch {
		case delta == farAway || delta == -farAway:
		case delta > 1:
			delta = page
		case delta < -1:
			delta = -page
		}
		s.list.move(delta, s.count(), l.listH-2)
		return a, a.schedulePreview()
	}
	return a, nil
}

// jumpToHash selects a commit in the history view.
func (a *App) jumpToHash(hash string) tea.Cmd { return a.startJump(hash) }

func (a *App) onReflogKey(k string) (tea.Cmd, bool) {
	s := a.screen
	if len(s.reflog) == 0 {
		return nil, false
	}
	e := s.reflog[min(s.list.cursor, len(s.reflog)-1)]
	switch {
	case k == "enter" || a.keys.NewBranch.Matches(k):
		a.modal = newInput("Recover as branch", "Create a branch at "+e.Hash[:7]+" ("+e.Message+"). HEAD moves to it.", "recovered", func(name string) tea.Cmd {
			if name == "" {
				return nil
			}
			a.closeScreen()
			return a.runOp("create branch "+name, true, func(ctx context.Context) error {
				return a.repo.CreateBranch(ctx, name, e.Hash, true)
			})
		})
		return nil, true
	case a.keys.Reset.Matches(k):
		a.closeScreen()
		return a.resetDialog(e.Hash, e.Message), true
	case a.keys.Checkout.Matches(k):
		a.closeScreen()
		return a.runOp("checkout "+e.Hash[:7], true, func(ctx context.Context) error { return a.repo.CheckoutCommit(ctx, e.Hash) }), true
	}
	return nil, false
}

func (a *App) onRebaseKey(k string) (tea.Cmd, bool) {
	s := a.screen
	if len(s.todo) == 0 {
		return nil, false
	}
	i := min(s.list.cursor, len(s.todo)-1)
	set := func(action string) (tea.Cmd, bool) {
		s.todo[i].Action = action
		return nil, true
	}
	h := a.scrLay().listH - 2
	switch {
	case a.keys.TodoPick.Matches(k):
		return set(git.ActionPick)
	case a.keys.TodoSquash.Matches(k):
		return set(git.ActionSquash)
	case a.keys.TodoFixup.Matches(k):
		return set(git.ActionFixup)
	case a.keys.TodoEdit.Matches(k):
		return set(git.ActionEdit)
	case a.keys.TodoDrop.Matches(k):
		return set(git.ActionDrop)
	case a.keys.MoveUp.Matches(k):
		if i > 0 {
			s.todo[i], s.todo[i-1] = s.todo[i-1], s.todo[i]
			s.list.move(-1, len(s.todo), h)
		}
		return nil, true
	case a.keys.MoveDown.Matches(k):
		if i < len(s.todo)-1 {
			s.todo[i], s.todo[i+1] = s.todo[i+1], s.todo[i]
			s.list.move(1, len(s.todo), h)
		}
		return nil, true
	case a.keys.Confirm.Matches(k), k == "enter":
		return a.startInteractiveRebase(), true
	}
	return nil, false
}

// todoSummary counts the actions of a todo list.
func todoSummary(items []git.TodoItem) string {
	n := map[string]int{}
	for _, it := range items {
		n[it.Action]++
	}
	var parts []string
	for _, act := range []string{git.ActionPick, git.ActionSquash, git.ActionFixup, git.ActionEdit, git.ActionDrop} {
		if n[act] > 0 {
			parts = append(parts, fmt.Sprintf("%d %s", n[act], act))
		}
	}
	return strings.Join(parts, ", ")
}

func (a *App) startInteractiveRebase() tea.Cmd {
	s := a.screen
	if err := git.ValidateTodo(s.todo); err != nil {
		a.status = err.Error()
		return nil
	}
	items := append([]git.TodoItem(nil), s.todo...)
	base := s.base
	a.modal = newConfirm("Interactive rebase",
		fmt.Sprintf("Rebase %s: %s.\nThis rewrites the history of the branch. Commits that you push later need a force push.", a.currentName(), todoSummary(items)),
		func() tea.Cmd {
			a.closeScreen()
			return a.runOp("interactive rebase", true, func(ctx context.Context) error {
				return a.repo.InteractiveRebase(ctx, base, items)
			})
		})
	return nil
}

func (a *App) onConflictKey(k string) (tea.Cmd, bool) {
	s := a.screen
	if len(s.blocks) == 0 {
		return nil, false
	}
	i := min(s.list.cursor, len(s.blocks)-1)
	choose := func(c git.Choice) (tea.Cmd, bool) {
		s.choices[i] = c
		if i < len(s.blocks)-1 {
			s.list.move(1, len(s.blocks), 1)
		}
		return nil, true
	}
	switch {
	case a.keys.UseOurs.Matches(k):
		return choose(git.ChooseOurs)
	case a.keys.UseTheirs.Matches(k):
		return choose(git.ChooseTheirs)
	case a.keys.UseBoth.Matches(k):
		return choose(git.ChooseBoth)
	case a.keys.EditResult.Matches(k):
		return a.editResult(i), true
	case a.keys.Confirm.Matches(k), k == "enter":
		text, err := git.ResolveConflictsCustom(s.segs, s.choices, s.custom)
		if err != nil {
			a.status = err.Error() + ". Choose o, t or b for every conflict."
			return nil, true
		}
		path := s.path
		a.closeScreen()
		return a.runOp("resolve "+path, false, func(ctx context.Context) error {
			return a.repo.ResolveFile(ctx, path, text)
		}), true
	case a.keys.Down.Matches(k), a.keys.Right.Matches(k):
		s.list.move(1, len(s.blocks), 1)
		return nil, true
	case a.keys.Up.Matches(k), a.keys.Left.Matches(k):
		s.list.move(-1, len(s.blocks), 1)
		return nil, true
	}
	return nil, false
}

// resetDialog asks for the reset mode.
func (a *App) resetDialog(hash, what string) tea.Cmd {
	short := hash[:min(7, len(hash))]
	run := func(mode string) tea.Cmd {
		args, _ := git.ResetArgs(hash, mode)
		cmdText := "git " + strings.Join(args, " ")
		start := func() tea.Cmd {
			return a.runOp("reset --"+mode, true, func(ctx context.Context) error { return a.repo.Reset(ctx, hash, mode) })
		}
		if mode != "hard" {
			return start()
		}
		a.modal = newConfirm("Hard reset", "Run: "+cmdText+"\n\nAll uncommitted changes in tracked files are lost. Commits after "+short+" leave the branch (the reflog keeps them for some time).", start)
		return nil
	}
	a.modal = newChoice("Reset "+a.currentName()+" to "+short, what, []choice{
		{"s", "soft   keep the index and the files", func() tea.Cmd { return run("soft") }},
		{"m", "mixed  keep the files, reset the index", func() tea.Cmd { return run("mixed") }},
		{"h", "hard   reset the index and the files (asks again)", func() tea.Cmd { return run("hard") }},
	})
	return nil
}

// ---- views ----

func (a *App) viewScreen() string {
	s := a.screen
	l := a.scrLay()
	var body string
	switch {
	case s.loading:
		body = box(a.theme, s.title, []string{a.theme.Muted.Render("Loading…  (esc: cancel)")}, a.width, l.listH, true)
	case s.err != nil:
		body = box(a.theme, s.title, wrapLines(a.theme.Error.Render(s.err.Error()), a.width-2), a.width, l.listH, true)
	case s.kind == screenConflict:
		body = a.viewConflict(l)
	case s.kind == screenSettings:
		body = a.viewSettings(l)
	default:
		body = a.viewScreenList(l)
		if s.hasPreview() {
			body = lipgloss.JoinVertical(lipgloss.Left, body, a.viewScreenPreview(l))
		}
	}
	return lipgloss.JoinVertical(lipgloss.Left, a.titleBar(), body, a.screenStatus())
}

func (a *App) screenStatus() string {
	if a.status != "" {
		return a.theme.Status.Render(ansi.Truncate(a.status, max(a.width, 1), "…"))
	}
	hint := "↑↓ move  esc close"
	switch a.screen.kind {
	case screenReflog:
		hint = "↑↓ move  enter: branch here  e: reset here  o: checkout  tab: diff  esc close"
	case screenCompare:
		hint = "↑↓ move  enter: show the commit in history  tab: diff  esc close"
	case screenSearch, screenFileLog, screenBlame:
		hint = "↑↓ move  enter: show in history  /: search  esc close"
		if a.screen.hasPreview() {
			hint += "  tab: diff"
		}
	case screenRebase:
		hint = "p pick  s squash  f fixup  e edit  d drop  shift+↑↓ move  enter: start  esc cancel"
	case screenSettings:
		hint = "↑↓ move  enter/→ change  ← back  colors: enter pick, tab light/dark, x reset  esc close"
	case screenProjects:
		hint = "↑↓ move  enter: open project  a: add  n: name  g: group  x: remove  ,: settings  esc close"
		if a.noRepo {
			hint = "↑↓ move  enter: open project  a: add  n: name  g: group  x: remove  ,: settings  q: quit"
		}
	case screenLayouts:
		hint = "↑↓ move  enter: load  a: save the current layout  x: remove  esc close"
	case screenConflict:
		hint = "o ours  t theirs  b both  m edit by hand  ↑↓ conflict  enter: save and stage  esc cancel"
	}
	return a.theme.Status.Render(ansi.Truncate(hint, max(a.width, 1), "…"))
}

func (a *App) viewScreenList(l screenLayout) string {
	s := a.screen
	w := a.width - 2
	n := s.count()
	title := fmt.Sprintf("%s (%d)", s.title, n)
	if s.kind == screenCompare {
		title = a.compareTitle()
	}
	var lines []string
	if n == 0 {
		lines = []string{a.theme.Muted.Render("Nothing found")}
	}
	start, end := s.list.window(n, l.listH-2)
	for i := start; i < end; i++ {
		plain, styled := a.screenRow(i, w)
		lines = append(lines, a.row(plain, styled, i == s.list.cursor && !s.focusDiff, w))
	}
	return box(a.theme, title, lines, a.width, l.listH, !s.focusDiff)
}

func (a *App) screenRow(i, w int) (string, string) {
	s := a.screen
	th := a.theme
	switch s.kind {
	case screenReflog:
		e := s.reflog[i]
		d := e.Date.Local().Format("2006-01-02 15:04")
		sel := fit(e.Selector, 10)
		return sel + " " + e.Hash[:7] + " " + d + " " + e.Message,
			th.Muted.Render(sel) + " " + th.Hash.Render(e.Hash[:7]) + " " + th.Date.Render(d) + " " + e.Message
	case screenSearch, screenFileLog:
		c := s.commits[i]
		d := c.Date.Local().Format("2006-01-02")
		au := fit(c.Author, authorW)
		return c.ShortHash() + " " + d + " " + au + " " + c.Subject,
			th.Hash.Render(c.ShortHash()) + " " + th.Date.Render(d) + " " + th.Author.Render(au) + " " + c.Subject
	case screenBlame:
		b := s.blame[i]
		d := b.Date.Local().Format("2006-01-02")
		au := fit(b.Author, 12)
		num := fmt.Sprintf("%4d", b.Line)
		h := b.Hash[:7]
		return h + " " + au + " " + d + " " + num + " │ " + b.Text,
			th.Hash.Render(h) + " " + th.Author.Render(au) + " " + th.Date.Render(d) + " " + th.Muted.Render(num+" │ ") + strings.ReplaceAll(b.Text, "\t", "    ")
	case screenCompare:
		if i == 0 {
			t := s.compareSummary()
			return t, th.Head.Render(t)
		}
		c, onlyTo, _ := s.cmpCommit(i)
		d := c.Date.Local().Format("2006-01-02")
		au := fit(c.Author, authorW)
		sign, st := "- ", th.Removed
		if onlyTo {
			sign, st = "+ ", th.Added
		}
		return sign + c.ShortHash() + " " + d + " " + au + " " + c.Subject,
			st.Render(sign) + th.Hash.Render(c.ShortHash()) + " " + th.Date.Render(d) + " " + th.Author.Render(au) + " " + c.Subject
	case screenLayouts:
		r := s.layouts[i]
		return r.text(), r.name + th.Muted.Render(r.tail())
	case screenProjects:
		p := s.projects[i]
		return p.prefix + p.name + "  " + p.path + p.suffix, th.Muted.Render(p.prefix) + p.name + "  " + th.Muted.Render(p.path+p.suffix)
	case screenSubmodules:
		m := s.subs[i]
		desc := m.Describe
		return fit(m.State, 16) + " " + m.Hash[:7] + " " + m.Path + " " + desc,
			stateStyle(th, m.State).Render(fit(m.State, 16)) + " " + th.Hash.Render(m.Hash[:7]) + " " + m.Path + " " + th.Muted.Render(desc)
	case screenRebase:
		it := s.todo[i]
		act := fit(it.Action, 6)
		return act + " " + it.Hash[:7] + " " + it.Subject,
			actionStyle(th, it.Action).Render(act) + " " + th.Hash.Render(it.Hash[:7]) + " " + it.Subject
	}
	return "", ""
}

func stateStyle(th Theme, state string) lipgloss.Style {
	switch state {
	case "ok":
		return th.Added
	case "conflict":
		return th.Error
	}
	return th.Head
}

func actionStyle(th Theme, act string) lipgloss.Style {
	switch act {
	case git.ActionDrop:
		return th.Removed
	case git.ActionSquash, git.ActionFixup:
		return th.Hunk
	case git.ActionEdit:
		return th.Head
	}
	return th.Added
}

func (a *App) viewScreenPreview(l screenLayout) string {
	s := a.screen
	var lines []string
	switch {
	case s.prevErr != nil:
		lines = []string{a.theme.Error.Render(s.prevErr.Error())}
	case s.prevLoad:
		lines = []string{a.theme.Muted.Render("Loading…")}
	default:
		lines = strings.Split(s.diff.View(), "\n")
	}
	return box(a.theme, "Diff", lines, a.width, l.prevH, s.focusDiff)
}

func (a *App) viewConflict(l screenLayout) string {
	s := a.screen
	i := min(s.list.cursor, len(s.blocks)-1)
	b := s.blocks[i]
	resolved := 0
	for _, c := range s.choices {
		if c != git.ChooseNone {
			resolved++
		}
	}
	h := l.listH
	h1 := max(h/3, 4)
	h2 := max(h/3, 4)
	h3 := max(h-h1-h2, 4)
	w := a.width
	text := func(lines []string) []string {
		out := make([]string, len(lines))
		for j, ln := range lines {
			out[j] = strings.ReplaceAll(strings.TrimRight(ln, "\r\n"), "\t", "    ")
		}
		return out
	}
	choice := map[git.Choice]string{git.ChooseNone: "not chosen", git.ChooseOurs: "ours", git.ChooseTheirs: "theirs", git.ChooseBoth: "both", git.ChooseCustom: "edited by hand"}
	var result []string
	switch s.choices[i] {
	case git.ChooseOurs:
		result = text(b.Ours)
	case git.ChooseTheirs:
		result = text(b.Theirs)
	case git.ChooseBoth:
		result = append(text(b.Ours), text(b.Theirs)...)
	case git.ChooseCustom:
		result = text(splitKeep(s.custom[i]))
		if len(result) == 0 {
			result = []string{a.theme.Muted.Render("(empty: the conflict is removed)")}
		}
	default:
		result = []string{a.theme.Muted.Render("Press o, t, b or m.")}
	}
	note := ""
	if a.work.status.InProgress == "rebase" {
		note = " (during a rebase: ours = the branch you rebase onto, theirs = your commit)"
	}
	ours := box(a.theme, fmt.Sprintf("%s · ours: %s · conflict %d of %d, %d resolved", s.path, orDefault(b.OursLabel, "HEAD"), i+1, len(s.blocks), resolved),
		colorLines(a.theme.Added, text(b.Ours)), w, h1, s.choices[i] == git.ChooseOurs || s.choices[i] == git.ChooseBoth)
	theirs := box(a.theme, "theirs: "+orDefault(b.TheirsLabel, "other")+note,
		colorLines(a.theme.Hunk, text(b.Theirs)), w, h2, s.choices[i] == git.ChooseTheirs || s.choices[i] == git.ChooseBoth)
	res := box(a.theme, "result: "+choice[s.choices[i]], result, w, h3, false)
	return lipgloss.JoinVertical(lipgloss.Left, ours, theirs, res)
}

func orDefault(s, d string) string {
	if s == "" {
		return d
	}
	return s
}

func colorLines(st lipgloss.Style, lines []string) []string {
	out := make([]string, len(lines))
	for i, l := range lines {
		out[i] = st.Render(l)
	}
	return out
}

// editResult opens a text area with the current result of conflict i. ctrl+s keeps the text
// as the result of that conflict. The line endings of the file stay the same.
func (a *App) editResult(i int) tea.Cmd {
	s := a.screen
	b := s.blocks[i]
	var start string
	switch s.choices[i] {
	case git.ChooseOurs:
		start = strings.Join(b.Ours, "")
	case git.ChooseTheirs:
		start = strings.Join(b.Theirs, "")
	case git.ChooseCustom:
		start = s.custom[i]
	default: // no choice yet, or both: show both sides, the user removes what is not needed
		start = strings.Join(b.Ours, "") + strings.Join(b.Theirs, "")
	}
	start = strings.ReplaceAll(start, "\r\n", "\n")
	title := fmt.Sprintf("Edit conflict %d of %d (%s)", i+1, len(s.blocks), s.path)
	seq := s.seq
	m, cmd := newEditModal(title, start, func(text string) tea.Cmd {
		if a.screen == nil || a.screen.seq != seq || i >= len(a.screen.blocks) {
			return nil
		}
		sc := a.screen
		sc.custom[i] = git.NormalizeLines(text, b.LineEnding())
		sc.choices[i] = git.ChooseCustom
		if i < len(sc.blocks)-1 {
			sc.list.move(1, len(sc.blocks), 1)
		}
		return nil
	})
	a.modal = m
	return cmd
}
