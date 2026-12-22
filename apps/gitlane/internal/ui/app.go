// Package ui holds the Bubble Tea models and views.
package ui

import (
	"context"
	"fmt"
	"strings"
	"time"

	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"handler-one/apps/gitlane/internal/config"
	"handler-one/apps/gitlane/internal/git"
)

// ApplyConfig applies the settings of the configuration file. Call it before the program starts.
func (a *App) ApplyConfig(cfg config.Config) error {
	if err := cfg.Validate(); err != nil {
		return err
	}
	if err := CheckColors(cfg.Colors); err != nil {
		return err
	}
	keys := config.DefaultKeys()
	if err := cfg.ApplyKeys(&keys); err != nil {
		return err
	}
	if cfg.View.IgnoreWhitespace != a.cfg.View.IgnoreWhitespace {
		a.ignoreWS = cfg.View.IgnoreWhitespace // a runtime toggle stays until the setting itself changes
	}
	a.cfg, a.keys = cfg, keys
	a.theme = a.newTheme(a.isDark)
	a.graph.ascii = cfg.Layout.ASCIIGraph
	a.sbs = cfg.Layout.SideBySide
	a.work.pollEach = time.Duration(cfg.Layout.PollMS) * time.Millisecond
	a.renderDiff()
	if a.work.rawPatch != "" {
		a.renderWorkDiff()
	}
	a.resize()
	return nil
}

func (a *App) newTheme(isDark bool) Theme {
	t := NewTheme(isDark).withColors(a.cfg.EffectiveColors(), isDark)
	t.Tab = strings.Repeat(" ", a.cfg.View.TabWidth)
	t.Syntax, t.WordDiff = a.cfg.View.Syntax, a.cfg.View.WordDiff
	return t
}

const (
	pageSize        = 200  // first page: the list appears fast
	laterPageSize   = 1000 // later pages: each git call walks the history again, so fewer calls are better
	loadMoreMargin  = 25
	selectDebounce  = 120 * time.Millisecond
	minWidth        = 60
	minHeight       = 14
	minCommitsW     = 30
	refreshStatusOK = "reloaded"
)

type pane int

const (
	paneCommits pane = iota
	paneRefs
	paneFiles
	paneDiff
)

// App is the root model.
type App struct {
	noRepo bool // no repository is open: the projects view cannot be closed

	clock   func() time.Time // replaces time.Now in tests
	cmdOK   map[string]bool  // custom commands that the user confirmed in this session
	repo    git.Client
	keys    config.KeyMap
	cfg     config.Config
	cfgPath string
	open    Opener
	isDark  bool
	theme   Theme
	width   int
	height  int

	mode       viewMode
	screen     *screen
	screenSeq  int
	work       workState
	modal      *modal
	focus      pane
	showHelp   bool
	helpScroll int
	status     string

	commits        []git.Commit
	commitsList    listState
	commitsLoading bool
	commitsDone    bool
	commitsErr     error
	commitsGen     int // changes on reload to drop stale pages
	graph          graphState

	filter     git.RefFilter // which references the graph follows
	jumpTarget string        // hash that a running jump looks for
	cmpBase    *cmpTarget    // first side of a comparison

	refs     []git.Ref
	refsGit  []git.Ref // refs in the order of git, before pinned refs move up
	remotes  []string
	opSeq    int
	refsList listState
	refsErr  error

	selSeq        int
	detailHash    string
	detail        git.Commit
	detailLoading bool
	detailErr     error
	cancelDetail  context.CancelFunc

	files     []git.FileChange
	filesList listState

	diff        viewport.Model
	diffRaw     string // patch text of the shown diff
	sbs         bool   // side-by-side diff
	ignoreWS    bool   // diffs ignore white space (git diff -w)
	diffKey     string
	diffLoading bool
	diffErr     error
	diffEmpty   bool
	cancelDiff  context.CancelFunc
}

// noRepository is the client of an App that has no repository yet. Only Root is safe to call.
type noRepository struct{ git.Client }

func (noRepository) Root() string { return "" }

// NewPicker returns an App without a repository. It shows only the projects view, until the user opens a project.
func NewPicker() *App {
	a := New(noRepository{})
	a.noRepo = true
	return a
}

// New creates the root model.
func New(repo git.Client) *App {
	a := &App{
		repo:   repo,
		keys:   config.DefaultKeys(),
		cfg:    config.Default(),
		open:   defaultOpener,
		isDark: true,
		theme:  NewTheme(true),
		diff:   viewport.New(),
	}
	a.work.init()
	return a
}

// Init asks the terminal for its background color and loads the data.
func (a *App) Init() tea.Cmd {
	if a.noRepo {
		return tea.Batch(tea.RequestBackgroundColor, a.openProjects())
	}
	return tea.Batch(tea.RequestBackgroundColor, a.reload())
}

// reload clears the data and loads commits and branches again.
func (a *App) reload() tea.Cmd {
	a.commitsGen++
	a.commits, a.commitsDone, a.commitsErr = nil, false, nil
	a.graph.reset()
	a.commitsList = listState{}
	a.refs, a.refsErr = nil, nil
	a.detailHash = ""
	a.clearDetail()
	return tea.Batch(a.loadCommits(0), a.loadRefs())
}

func (a *App) loadCommits(skip int) tea.Cmd {
	a.commitsLoading = true
	repo, gen, filter := a.repo, a.commitsGen, a.filter
	limit := pageSize
	if skip > 0 {
		limit = laterPageSize
	}
	return func() tea.Msg {
		cs, err := repo.FilteredCommits(context.Background(), filter, skip, limit)
		return commitsMsg{skip: skip, limit: limit, commits: cs, err: err, gen: gen}
	}
}

func (a *App) loadRefs() tea.Cmd {
	repo := a.repo
	return func() tea.Msg {
		refs, err := repo.Refs(context.Background())
		remotes, _ := repo.Remotes(context.Background())
		return refsMsg{refs: refs, remotes: remotes, err: err}
	}
}

// scheduleSelect loads the selected commit after a short delay.
func (a *App) scheduleSelect() tea.Cmd {
	a.selSeq++
	seq := a.selSeq
	return tea.Tick(selectDebounce, func(time.Time) tea.Msg { return selectTimerMsg{seq: seq} })
}

func (a *App) clearDetail() {
	if a.cancelDetail != nil {
		a.cancelDetail()
		a.cancelDetail = nil
	}
	a.detail, a.files, a.detailErr, a.detailLoading = git.Commit{}, nil, nil, false
	a.filesList = listState{}
	a.clearDiff()
}

func (a *App) clearDiff() {
	if a.cancelDiff != nil {
		a.cancelDiff()
		a.cancelDiff = nil
	}
	a.diffKey, a.diffErr, a.diffLoading, a.diffEmpty = "", nil, false, false
	a.diffRaw = ""
	a.diff.SetContent("")
}

// loadSelected loads the details of the selected commit.
func (a *App) loadSelected() tea.Cmd {
	if len(a.commits) == 0 {
		return nil
	}
	hash := a.commits[a.commitsList.cursor].Hash
	if hash == a.detailHash {
		return nil
	}
	a.clearDetail()
	a.detailHash = hash
	a.detailLoading = true
	ctx, cancel := context.WithCancel(context.Background())
	a.cancelDetail = cancel
	repo := a.repo
	return func() tea.Msg {
		c, err := repo.CommitDetail(ctx, hash)
		if err != nil {
			return detailMsg{hash: hash, err: err}
		}
		files, err := repo.CommitFiles(ctx, hash)
		return detailMsg{hash: hash, commit: c, files: files, err: err}
	}
}

// loadDiff loads the patch of the selected file.
func (a *App) loadDiff() tea.Cmd {
	if a.detailHash == "" || a.detailLoading || a.detailErr != nil {
		return nil
	}
	var paths []string
	key := a.detailHash
	if len(a.files) > 0 {
		f := a.files[min(a.filesList.cursor, len(a.files)-1)]
		paths = []string{f.Path}
		if f.OldPath != "" {
			paths = append(paths, f.OldPath)
		}
		key += "\x00" + f.Path
	}
	key += a.wsKey()
	if key == a.diffKey {
		return nil
	}
	if a.cancelDiff != nil {
		a.cancelDiff()
	}
	a.diffKey, a.diffLoading, a.diffErr = key, true, nil
	a.diffRaw = ""
	a.diff.SetContent("")
	ctx, cancel := context.WithCancel(context.Background())
	a.cancelDiff = cancel
	repo, hash, opts := a.repo, a.detailHash, a.diffOpts()
	return func() tea.Msg {
		text, err := repo.Diff(ctx, hash, opts, paths...)
		return diffMsg{key: key, text: text, err: err}
	}
}

// loadMore loads the next page of commits when the cursor is near the end.
func (a *App) loadMore() tea.Cmd {
	if a.commitsLoading || a.commitsDone || a.commitsErr != nil {
		return nil
	}
	if a.commitsList.cursor >= len(a.commits)-loadMoreMargin {
		return a.loadCommits(len(a.commits))
	}
	return nil
}

// Update handles messages.
func (a *App) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		a.width, a.height = msg.Width, msg.Height
		a.resize()
	case tea.BackgroundColorMsg:
		a.isDark = msg.IsDark()
		a.theme = a.newTheme(a.isDark)
		if a.work.rawPatch != "" {
			a.renderWorkDiff()
		}
		a.renderDiff()
	case commitsMsg:
		return a, a.onCommits(msg)
	case refsMsg:
		a.setRefs(msg.refs)
		a.refsErr, a.remotes = msg.err, msg.remotes
		a.refsList.set(a.refsList.cursor, len(a.refs), a.lay().refsH-2)
	case selectTimerMsg:
		if msg.seq == a.selSeq {
			return a, a.loadSelected()
		}
	case detailMsg:
		return a, a.onDetail(msg)
	case diffMsg:
		a.onDiff(msg)
	case progressMsg:
		if m := a.modal; m != nil && m.kind == modalProgress && m.id == msg.id {
			m.addLine(msg.line)
			return a, waitMsg(m.ch)
		}
	case progressDoneMsg:
		return a, a.onProgressDone(msg)
	case userCmdMsg:
		return a, a.onUserCmd(msg)
	case workStatusMsg:
		return a, a.onWorkStatus(msg)
	case workDiffMsg:
		a.onWorkDiff(msg)
	case workTickMsg:
		return a, a.onWorkTick()
	case workSelectMsg:
		if msg.seq == a.work.seq {
			return a, a.syncWorkDiff()
		}
	case projectAddedMsg:
		a.onProjectAdded(msg)
	case projectOpenedMsg:
		return a, a.onProjectOpened(msg)
	case screenDataMsg:
		return a, a.onScreenData(msg)
	case screenDiffMsg:
		a.onScreenDiff(msg)
	case screenTimerMsg:
		return a, a.onScreenTimer(msg)
	case opMsg:
		return a, a.onOp(msg)
	case headMessageMsg:
		a.onMessageLoaded(msg)
	case undoPlanMsg:
		a.onUndoPlan(msg)
	case jumpResolvedMsg:
		return a, a.onJumpResolved(msg)
	case tea.KeyPressMsg:
		return a.onKey(msg)
	case tea.MouseMsg:
		return a, a.onMouse(msg)
	default:
		if a.modal != nil {
			return a, a.updateModal(msg)
		}
	}
	return a, nil
}

func (a *App) onCommits(msg commitsMsg) tea.Cmd {
	if msg.gen != a.commitsGen {
		return nil
	}
	a.commitsLoading = false
	if msg.err != nil {
		a.commitsErr = msg.err
		return nil
	}
	if msg.skip != len(a.commits) {
		return nil
	}
	a.commits = append(a.commits, msg.commits...)
	a.graph.add(msg.commits)
	if len(msg.commits) < msg.limit {
		a.commitsDone = true
	}
	if a.jumpTarget != "" {
		return a.continueJump()
	}
	if msg.skip == 0 {
		return a.loadSelected()
	}
	return nil
}

func (a *App) onDetail(msg detailMsg) tea.Cmd {
	if msg.hash != a.detailHash {
		return nil
	}
	a.detailLoading = false
	if msg.err != nil {
		a.detailErr = msg.err
		return nil
	}
	a.detail, a.files = msg.commit, msg.files
	a.filesList = listState{}
	if len(a.files) == 0 {
		a.diffKey = a.detailHash
		a.diffEmpty = true
		a.diff.SetContent(a.theme.Muted.Render("(no file changes)"))
		return nil
	}
	return a.loadDiff()
}

func (a *App) onDiff(msg diffMsg) {
	if msg.key != a.diffKey {
		return
	}
	a.diffLoading = false
	if msg.err != nil {
		a.diffErr = msg.err
		return
	}
	a.diffRaw = msg.text
	a.renderDiff()
	a.diff.GotoTop()
	a.diff.SetXOffset(0)
}

// renderDiff styles the raw patch of the history diff.
func (a *App) renderDiff() {
	if a.diffRaw == "" {
		return
	}
	y := a.diff.YOffset()
	if a.sbs {
		a.diff.SetContent(styleSideBySide(a.theme, a.diffRaw, a.diff.Width()))
	} else {
		a.diff.SetContent(styleDiff(a.theme, a.diffRaw))
	}
	a.diff.SetYOffset(y)
}

func (a *App) onKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	k := msg.String()
	if a.modal != nil {
		return a.onModalKey(msg)
	}
	if cmd, ok := a.commandOnlyKey(k); ok {
		return a, cmd
	}
	return a.handleKey(msg)
}

// handleKey runs the function of a key when no dialog is open.
func (a *App) handleKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	k := msg.String()
	if a.screen != nil {
		return a.onScreenKey(msg)
	}
	if a.keys.Quit.Matches(k) {
		return a, tea.Quit
	}
	if a.showHelp {
		return a, a.onHelpKey(k)
	}
	a.jumpTarget = "" // any key cancels a running jump
	a.status = ""
	if a.keys.Mode.Matches(k) {
		if a.mode == modeChanges {
			a.mode = modeHistory
			a.resize()
			return a, nil
		}
		return a, a.enterChanges()
	}
	if cmd, ok := a.onGlobalKey(k); ok {
		return a, cmd
	}
	if a.mode == modeChanges && !a.keys.Help.Matches(k) {
		return a.onWorkKey(msg)
	}
	if cmd, ok := a.onHistoryAction(k); ok {
		return a, cmd
	}
	switch {
	case a.keys.Help.Matches(k):
		a.showHelp, a.helpScroll = true, 0
	case a.keys.Esc.Matches(k):
		if a.cmpBase != nil {
			a.cmpBase = nil
			a.status = "Compare canceled."
		}
	case a.keys.NextPane.Matches(k):
		a.cycleFocus(1)
	case a.keys.PrevPane.Matches(k):
		a.cycleFocus(-1)
	case a.keys.Refresh.Matches(k):
		a.status = refreshStatusOK
		return a, a.reload()
	case a.keys.Enter.Matches(k):
		return a, a.jumpToRef()
	case a.keys.Left.Matches(k):
		if a.focus == paneDiff {
			a.diff.ScrollLeft(4)
		}
	case a.keys.Right.Matches(k):
		if a.focus == paneDiff {
			a.diff.ScrollRight(4)
		}
	default:
		if delta, ok := a.navDelta(k); ok {
			return a, a.navigate(delta)
		}
	}
	return a, nil
}

const farAway = 1 << 30

// navDelta converts a navigation key into a cursor movement.
func (a *App) navDelta(k string) (int, bool) {
	page := max(a.paneHeight(a.focus)-1, 1)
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

// navigate moves the cursor of the focused pane.
func (a *App) navigate(delta int) tea.Cmd {
	h := a.paneHeight(a.focus)
	switch a.focus {
	case paneCommits:
		a.commitsList.move(delta, len(a.commits), h)
		return tea.Batch(a.scheduleSelect(), a.loadMore())
	case paneRefs:
		a.refsList.move(delta, len(a.refs), h)
	case paneFiles:
		a.filesList.move(delta, len(a.files), h)
		return a.loadDiff()
	case paneDiff:
		switch {
		case delta == -farAway:
			a.diff.GotoTop()
		case delta == farAway:
			a.diff.GotoBottom()
		case delta < 0:
			a.diff.ScrollUp(-delta)
		default:
			a.diff.ScrollDown(delta)
		}
	}
	return nil
}

// jumpToRef selects the commit of the selected branch or tag.
func (a *App) jumpToRef() tea.Cmd {
	if a.focus != paneRefs || len(a.refs) == 0 {
		return nil
	}
	return a.startJump(a.refs[a.refsList.cursor].Hash)
}

func (a *App) cycleFocus(dir int) {
	order := []pane{paneCommits, paneFiles, paneDiff}
	if a.lay().refsW > 0 {
		order = []pane{paneRefs, paneCommits, paneFiles, paneDiff}
	}
	idx := 0
	for i, p := range order {
		if p == a.focus {
			idx = i
		}
	}
	a.focus = order[(idx+dir+len(order))%len(order)]
}

func (a *App) paneHeight(p pane) int {
	l := a.lay()
	switch p {
	case paneRefs, paneCommits:
		return l.topH - 2
	case paneFiles:
		return l.filesH - 2
	default:
		return l.diffH - 2
	}
}

func (a *App) resize() {
	a.resizeScreen()
	l := a.lay()
	a.diff.SetWidth(max(l.w-2, 1))
	a.diff.SetHeight(max(l.diffH-2, 1))
	a.renderDiff()
	if l.refsW == 0 && a.focus == paneRefs {
		a.focus = paneCommits
	}
	a.commitsList.set(a.commitsList.cursor, len(a.commits), l.topH-2)
	a.filesList.set(a.filesList.cursor, len(a.files), l.filesH-2)
	wl := a.workLay()
	a.work.diff.SetWidth(max(wl.rw-2, 1))
	a.work.diff.SetHeight(max(wl.bodyH-2, 1))
	a.work.unList.set(a.work.unList.cursor, len(a.work.unstaged), wl.unH-2)
	a.work.stList.set(a.work.stList.cursor, len(a.work.staged), wl.stH-2)
	a.work.shList.set(a.work.shList.cursor, len(a.work.stashes), wl.shH-2)
}

// layout holds the size of every pane.
type layout struct {
	w, h                                int
	refsW, commitsW, rightW             int
	topH, diffH, detailH, filesH, refsH int
	tooSmall                            bool
}

func (a *App) lay() layout {
	l := layout{w: a.width, h: a.height}
	if a.width < minWidth || a.height < minHeight {
		l.tooSmall = true
		return l
	}
	bodyH := a.height - 2
	l.topH = max(bodyH*a.cfg.Layout.TopHeightPercent/100, 7)
	l.diffH = bodyH - l.topH
	if l.diffH < 5 {
		l.diffH = 5
		l.topH = bodyH - 5
	}
	if a.width >= a.cfg.Layout.HideRefsBelow {
		l.refsW = min(max(a.width/5, 18), 32)
		if a.cfg.Layout.RefsWidth > 0 {
			l.refsW = a.cfg.Layout.RefsWidth
		}
	}
	l.rightW = min(max(a.width/3, 28), 50)
	if l.refsW > 0 {
		l.refsW = min(l.refsW, a.width-l.rightW-minCommitsW)
		if l.refsW < 12 {
			l.refsW = 0
		}
	}
	l.commitsW = a.width - l.refsW - l.rightW
	l.refsH = l.topH
	l.detailH = max(l.topH/2, 3)
	if l.topH-l.detailH < 3 {
		l.detailH = l.topH - 3
	}
	l.filesH = l.topH - l.detailH
	return l
}

// View renders the screen.
func (a *App) View() tea.View {
	var s string
	l := a.lay()
	switch {
	case l.tooSmall:
		s = a.theme.Error.Render("Terminal too small") + "\n" +
			a.theme.Muted.Render(fmt.Sprintf("Minimum size: %dx%d", minWidth, minHeight))
	case a.modal != nil && a.modal.kind == modalCommand:
		s = a.viewCommandLine(a.viewBase(l))
	case a.modal != nil:
		s = a.viewModal(l)
	default:
		s = a.viewBase(l)
	}
	v := tea.NewView(s)
	v.AltScreen = true
	if a.cfg.Mouse {
		v.MouseMode = tea.MouseModeCellMotion
	}
	return v
}

// viewBase renders the view without a dialog.
func (a *App) viewBase(l layout) string {
	switch {
	case a.screen != nil:
		return a.viewScreen()
	case a.showHelp:
		return a.viewFrame(a.helpLines(), l)
	case a.mode == modeChanges:
		return a.viewWork(a.workLay())
	default:
		return a.viewMain(l)
	}
}

func (a *App) viewFrame(body []string, l layout) string {
	h := l.h - 2
	scroll := min(max(a.helpScroll, 0), max(len(body)-(h-2), 0))
	body = body[scroll:]
	title := "Help (↑↓ scroll, any other key closes)"
	return lipgloss.JoinVertical(lipgloss.Left, a.titleBar(),
		box(a.theme, title, body, l.w, h, true), a.statusBar())
}

// onHelpKey scrolls the help view or closes it.
func (a *App) onHelpKey(k string) tea.Cmd {
	page := max(a.height-5, 1)
	switch {
	case a.keys.Up.Matches(k):
		a.helpScroll--
	case a.keys.Down.Matches(k):
		a.helpScroll++
	case a.keys.PageUp.Matches(k):
		a.helpScroll -= page
	case a.keys.PageDown.Matches(k):
		a.helpScroll += page
	case a.keys.Top.Matches(k):
		a.helpScroll = 0
	case a.keys.Bottom.Matches(k):
		a.helpScroll = farAway
	default:
		a.showHelp = false
	}
	a.helpScroll = min(max(a.helpScroll, 0), max(len(a.helpLines())-(a.height-4), 0))
	return nil
}

func (a *App) viewMain(l layout) string {
	commits := a.viewCommits(l)
	right := lipgloss.JoinVertical(lipgloss.Left, a.viewDetail(l), a.viewFiles(l))
	parts := []string{}
	if l.refsW > 0 {
		parts = append(parts, a.viewRefs(l))
	}
	parts = append(parts, commits, right)
	top := lipgloss.JoinHorizontal(lipgloss.Top, parts...)
	return lipgloss.JoinVertical(lipgloss.Left, a.titleBar(), top, a.viewDiff(l), a.statusBar())
}

// SetASCII selects ASCII characters for the commit graph.
func (a *App) SetASCII(ascii bool) { a.graph.ascii = ascii }
