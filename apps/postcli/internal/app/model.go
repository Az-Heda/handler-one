// Package app holds the root Bubble Tea model. It routes messages, owns the focus
// and connects the keyboard and the mouse to the same actions.
package app

import (
	"context"
	"fmt"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	"handler-one/apps/postcli/internal/config"
	"handler-one/apps/postcli/internal/core"
	"handler-one/apps/postcli/internal/engine"
	"handler-one/apps/postcli/internal/store"
	"handler-one/apps/postcli/internal/ui/components"
	"handler-one/apps/postcli/internal/ui/keymap"
	"handler-one/apps/postcli/internal/ui/layout"
	"handler-one/apps/postcli/internal/ui/mouse"
	"handler-one/apps/postcli/internal/ui/theme"
)

// Options configure the model.
type Options struct {
	Workspace *store.Workspace // required
	Keymap    *keymap.Map      // nil means the default key map
	Mouse     bool             // false disables the mouse
	Theme     *theme.Theme
	Defaults  *engine.Defaults
	NoWatch   bool             // do not poll the disk for changes
	Config    *config.Result   // nil means the built-in defaults
	Loader    *config.Loader   // reloads the configuration when its files change. nil means no reload.
	Now       func() time.Time // clock, for tests
}

// Focus targets. The focus order (the "ring") is built from the visible targets.
const (
	fSidebar  = "sidebar"
	fDocTabs  = "doctabs"
	fMethod   = "method"
	fURL      = "url"
	fSend     = "send"
	fReqTabs  = "reqtabs"
	fKind     = "kind"
	fContent  = "content"
	fContent2 = "content2"
	fRespTabs = "resptabs"
	fRespBody = "respbody"
)

type dragKind int

const (
	dragNone dragKind = iota
	dragVertical
	dragHorizontal
	dragTreeRow
	dragDocTab
)

const ()

// Model is the root model.
type Model struct {
	ws       *store.Workspace
	tree     *store.Tree
	treeSig  string
	keys     *keymap.Map
	th       theme.Theme
	lightBG  bool // the terminal has a light background
	mouseOn  bool
	now      func() time.Time
	defaults engine.Defaults
	noWatch  bool

	cfg      config.Config
	cfgRes   *config.Result
	loader   *config.Loader
	cfgFP    string
	themeDir string

	zen       bool
	wheelStep int
	chord     string // keys of a chord that waits for the next key

	w, h int

	sidebarW       int
	sidebarVisible bool
	reqFrac        float64

	focus string
	side  sidebar

	docs    []*Doc
	cur     int
	doctabs components.Tabs

	modal   *components.Modal
	overlay *overlay

	envs envState

	drag      dragKind
	dragPath  string // tree row or doc being dragged
	dragIdx   int
	dragMoved bool
	dropRow   int

	clicks mouse.ClickTracker
	zones  mouse.Registry
	lay    layout.Result

	flash      string
	flashErr   bool
	flashUntil time.Time
	fp         string
}

// New creates the model. It loads the workspace.
func New(o Options) (*Model, error) {
	if o.Workspace == nil {
		return nil, fmt.Errorf("a workspace is required")
	}
	m := &Model{
		ws:      o.Workspace,
		now:     o.Now,
		noWatch: o.NoWatch,
		loader:  o.Loader,
		focus:   fSidebar,
		dropRow: -1,
	}
	res := o.Config
	if res == nil {
		var err error
		if res, err = (config.Loader{Env: func(string) string { return "" }}).Load(); err != nil {
			return nil, err
		}
	}
	userFile := ""
	if o.Loader != nil {
		userFile = o.Loader.UserFile
	}
	rt, err := BuildRuntime(res.Config, userFile)
	if err != nil {
		return nil, err
	}
	m.cfgRes = res
	m.applyRuntime(rt, nil)
	m.cfgFP = m.configFingerprint()
	if o.Config == nil {
		// Without a configuration, the options of the caller give the values.
		m.mouseOn = o.Mouse
		if o.Keymap != nil {
			m.keys = o.Keymap
		}
		if o.Theme != nil {
			m.th = *o.Theme
		}
		if o.Defaults != nil {
			m.defaults = *o.Defaults
		}
	}
	if m.now == nil {
		m.now = time.Now
	}
	m.side.expanded = map[string]bool{}
	if err := m.reload(); err != nil {
		return nil, err
	}
	for _, c := range m.tree.Collections {
		m.side.expanded[c.Path] = true
	}
	m.side.rebuild(m.tree)
	if len(m.side.rows) > 0 {
		m.side.sel = m.side.rows[0].node.Path
	}
	return m, nil
}

type tickMsg struct{}
type fpMsg struct{ fp, cfg string }
type sendDoneMsg struct {
	path string
	seq  int
	resp *core.Response
	err  error
}

// Init implements tea.Model.
func (m *Model) Init() tea.Cmd {
	if m.noWatch {
		return tea.RequestBackgroundColor
	}
	return tea.Batch(tea.RequestBackgroundColor, m.watch())
}

func (m *Model) watch() tea.Cmd {
	return tea.Tick(time.Duration(m.cfg.UI.WatchMS)*time.Millisecond, func(time.Time) tea.Msg { return tickMsg{} })
}

// Update implements tea.Model. It never blocks on the network or the disk watcher.
func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.w, m.h = msg.Width, msg.Height
		m.relayout()
	case tea.BackgroundColorMsg:
		m.lightBG = !msg.IsDark()
		m.useTheme()
	case tea.KeyPressMsg:
		return m, m.onKey(msg)
	case tea.PasteMsg:
		m.onPaste(string(msg.Content))
	case tea.MouseClickMsg:
		if m.mouseOn {
			return m, m.onClick(msg)
		}
	case tea.MouseMotionMsg:
		if m.mouseOn {
			m.onMotion(msg)
		}
	case tea.MouseReleaseMsg:
		if m.mouseOn {
			return m, m.onRelease(msg)
		}
	case tea.MouseWheelMsg:
		if m.mouseOn {
			m.onWheel(msg)
		}
	case sendDoneMsg:
		return m, m.onSendDone(msg)
	case externalDoneMsg:
		m.onExternalDone(msg)
	case pagerDoneMsg:
		m.onPagerDone(msg)
	case tickMsg:
		ws, files := m.ws, m.configFiles()
		return m, func() tea.Msg {
			fp, _ := ws.Fingerprint()
			return fpMsg{fp: fp, cfg: fingerprintFiles(files)}
		}
	case fpMsg:
		if m.fp != "" && msg.fp != m.fp {
			m.reloadFromDisk()
		}
		m.fp = msg.fp
		if m.cfgFP != "" && msg.cfg != m.cfgFP {
			m.reloadConfig(false)
		}
		if !m.noWatch {
			return m, m.watch()
		}
	}
	return m, nil
}

// --- focus ---

func (m *Model) curDoc() *Doc {
	if m.cur < 0 || m.cur >= len(m.docs) {
		return nil
	}
	return m.docs[m.cur]
}

// ring returns the focus targets that are visible now, in tab order.
func (m *Model) ring() []string {
	var r []string
	if m.sidebarShown() {
		r = append(r, fSidebar)
	}
	d := m.curDoc()
	if d == nil {
		return r
	}
	r = append(r, fDocTabs, fMethod, fURL, fSend, fReqTabs)
	if d.hasKindRow() {
		r = append(r, fKind)
	}
	a, b := d.contents()
	if a != nil {
		r = append(r, fContent)
	}
	if b != nil {
		r = append(r, fContent2)
	}
	if !m.responseShown() {
		return r
	}
	return append(r, fRespTabs, fRespBody)
}

func (m *Model) setFocus(f string) {
	for _, v := range m.ring() {
		if v == f {
			m.focus = f
			return
		}
	}
}

func (m *Model) ensureFocus() {
	r := m.ring()
	for _, v := range r {
		if v == m.focus {
			return
		}
	}
	if len(r) > 0 {
		m.focus = r[0]
	}
}

func (m *Model) moveFocus(dir int) {
	r := m.ring()
	if len(r) == 0 {
		return
	}
	idx := -1
	for i, v := range r {
		if v == m.focus {
			idx = i
		}
	}
	if idx < 0 {
		m.focus = r[0]
		return
	}
	m.focus = r[((idx+dir)%len(r)+len(r))%len(r)]
}

// isText reports whether the focus target takes typed text.
func (m *Model) isText(f string) bool { return f == fURL || f == fContent || f == fContent2 }

// focusWidget returns the text widget of the focus target.
func (m *Model) focusWidget() contentWidget {
	d := m.curDoc()
	if d == nil {
		return nil
	}
	switch m.focus {
	case fURL:
		return d.url
	case fContent:
		a, _ := d.contents()
		return a
	case fContent2:
		_, b := d.contents()
		return b
	}
	return nil
}

// --- messages to the user ---

func (m *Model) say(format string, args ...any) {
	m.flash, m.flashErr = fmt.Sprintf(format, args...), false
	m.flashUntil = m.now().Add(time.Duration(m.cfg.UI.MessageSecs) * time.Second)
}

func (m *Model) fail(format string, args ...any) {
	m.flash, m.flashErr = fmt.Sprintf(format, args...), true
	m.flashUntil = m.now().Add(time.Duration(m.cfg.UI.MessageSecs) * time.Second)
}

// --- layout ---

func (m *Model) relayout() {
	m.lay = layout.Compute(layout.Params{
		Width: m.w, Height: m.h,
		SidebarW: m.sidebarW, SidebarVisible: m.sidebarShown(),
		RequestFrac:   m.reqFrac,
		SplitVertical: m.cfg.UI.Layout == "vertical",
		SidebarRight:  m.cfg.UI.Sidebar.Position == "right",
		HideResponse:  !m.responseShown(),
		HideStatus:    !m.statusShown(),
		HideHelp:      !m.helpShown(),
	})
	if m.lay.OK {
		if m.sidebarShown() {
			m.sidebarW = m.lay.SidebarW
		}
		if m.responseShown() {
			m.reqFrac = m.lay.SplitFrac()
		}
	}
}

func (m *Model) stepRequest(rows int) {
	if !m.lay.OK || !m.responseShown() {
		return
	}
	if m.lay.Vertical {
		m.reqFrac = float64(m.lay.RequestW+rows) / float64(m.lay.MainW)
	} else {
		m.reqFrac = float64(m.lay.RequestH+rows) / float64(m.lay.MainH)
	}
	m.relayout()
}

// --- actions ---

// do runs an action. Keys, clicks and the help bar all call it.
// It returns false when the action does not apply, so that the key can be used in another way.
func (m *Model) do(a keymap.Action) (tea.Cmd, bool) {
	d := m.curDoc()
	switch a {
	case keymap.Quit:
		return m.quit(), true
	case keymap.FocusNext:
		m.moveFocus(1)
	case keymap.FocusPrev:
		m.moveFocus(-1)
	case keymap.FocusSidebar:
		m.setFocus(fSidebar)
	case keymap.FocusRequest:
		m.setFocus(fURL)
	case keymap.FocusResponse:
		m.setFocus(fRespBody)
	case keymap.ToggleSidebar:
		m.sidebarVisible = !m.sidebarVisible
		m.relayout()
		m.ensureFocus()
	case keymap.Settings:
		m.openSettings()
	case keymap.Zen:
		m.zen = !m.zen
		m.relayout()
		m.ensureFocus()
	case keymap.InsertTab:
		ed, ok := m.focusWidget().(*components.Editor)
		if !ok {
			return nil, false
		}
		ed.InsertTab()
		m.afterEdit()
	case keymap.EditExternal:
		return m.editExternal()
	case keymap.OpenPager:
		return m.openPager()
	case keymap.GrowSidebar:
		m.sidebarW += m.cfg.UI.ResizeStep
		m.relayout()
	case keymap.ShrinkSidebar:
		m.sidebarW -= m.cfg.UI.ResizeStep
		m.relayout()
	case keymap.GrowRequest:
		m.stepRequest(m.cfg.UI.ResizeStep)
	case keymap.ShrinkRequest:
		m.stepRequest(-m.cfg.UI.ResizeStep)

	case keymap.Send:
		if d == nil {
			return nil, true
		}
		if d.sending {
			d.stop()
			return nil, true
		}
		return m.send(d), true
	case keymap.Cancel:
		if d == nil || !d.sending {
			return nil, false
		}
		d.stop()
	case keymap.Save:
		m.saveCurrent()
	case keymap.CopyResponse:
		return m.copyResponse(), true
	case keymap.SaveResponse:
		m.askSaveResponse()
	case keymap.NewRequest:
		m.askNewRequest()
	case keymap.CloseDoc:
		return m.closeDoc(m.cur, false), true
	case keymap.NextDoc:
		m.switchDoc(1)
	case keymap.PrevDoc:
		m.switchDoc(-1)
	case keymap.PinDoc:
		if d != nil {
			d.pinned = !d.pinned
		}
	case keymap.MoveDocLeft:
		m.moveDoc(m.cur, m.cur-1)
	case keymap.MoveDocRight:
		m.moveDoc(m.cur, m.cur+1)
	case keymap.Search:
		m.openSearch()
	case keymap.SwitchEnv:
		m.openEnvPicker()
	case keymap.EditEnv:
		m.openEnvOverlay()
	case keymap.ContextMenu:
		m.openContextMenu()
	case keymap.SelectMethod:
		m.openMethodPicker()
	case keymap.NextReqTab, keymap.PrevReqTab:
		if d == nil {
			return nil, false
		}
		if a == keymap.NextReqTab {
			d.reqTabs.Next()
		} else {
			d.reqTabs.Prev()
		}
		m.ensureFocus()

	case keymap.NavUp, keymap.NavDown, keymap.NavLeft, keymap.NavRight,
		keymap.NavPgUp, keymap.NavPgDown, keymap.NavHome, keymap.NavEnd, keymap.NavSelect:
		return m.nav(a)
	case keymap.TreeNewRequest:
		m.askNewRequest()
	case keymap.TreeNewFolder:
		m.askNewFolder()
	case keymap.TreeNewCollection:
		m.askNewCollection()
	case keymap.TreeRename:
		m.askRename()
	case keymap.TreeDuplicate:
		m.duplicateSelected()
	case keymap.TreeDelete:
		m.askDelete()
	case keymap.TreeMoveUp:
		m.shiftSelected(-1)
	case keymap.TreeMoveDown:
		m.shiftSelected(1)
	case keymap.TreeMoveOut:
		m.moveOut()
	case keymap.TreeMoveIn:
		m.moveIn()
	default:
		return nil, false
	}
	return nil, true
}

func (m *Model) onKey(msg tea.KeyPressMsg) tea.Cmd {
	if m.modal != nil {
		return m.modalKey(msg)
	}
	if m.overlay != nil {
		return m.overlayKey(msg)
	}
	scopes := []string{m.focus}
	if !m.isText(m.focus) {
		scopes = append(scopes, keymap.ScopeNonText)
	}
	key := msg.String()
	if m.chord != "" {
		if key == "esc" {
			m.chord = ""
			return nil
		}
		seq := m.chord + " " + key
		if a, ok := m.keys.Match(seq, scopes...); ok {
			m.chord = ""
			cmd, _ := m.do(a)
			return cmd
		}
		if m.keys.HasPrefix(seq, scopes...) {
			m.chord = seq
			return nil
		}
		m.chord = "" // the key does not continue the chord: use it as a normal key
	}
	if a, ok := m.keys.Match(key, scopes...); ok {
		if cmd, handled := m.do(a); handled {
			return cmd
		}
	}
	if m.keys.HasPrefix(key, scopes...) {
		m.chord = key
		return nil
	}
	if w := m.focusWidget(); w != nil {
		if w.HandleKey(msg) {
			m.afterEdit()
		}
	}
	return nil
}

func (m *Model) onPaste(s string) {
	switch {
	case m.modal != nil:
		m.modal.HandlePaste(s)
	case m.overlay != nil:
		m.overlay.paste(s)
	default:
		if w := m.focusWidget(); w != nil {
			w.HandlePaste(s)
			m.afterEdit()
		}
	}
}

// afterEdit updates the state that depends on the text of the request.
func (m *Model) afterEdit() {
	if d := m.curDoc(); d != nil {
		d.refreshDirty()
	}
}

// quit asks before it leaves when a request has unsaved changes.
func (m *Model) quit() tea.Cmd {
	var dirty []string
	for _, d := range m.docs {
		if d.dirty {
			dirty = append(dirty, d.node.Name)
		}
	}
	if len(dirty) == 0 {
		return tea.Quit
	}
	m.modal = components.NewConfirm("quit", "Unsaved changes",
		"Unsaved requests: "+strings.Join(dirty, ", ")+".", "Cancel", "Quit anyway")
	return nil
}

// --- sending ---

func (m *Model) send(d *Doc) tea.Cmd {
	m.refreshRes(d)
	req := d.pull()
	var parents []core.Meta
	if d.node != nil {
		parents = d.node.Parents()
	}
	eff := core.Effective(req, parents)
	res, missing := core.ResolveRequest(eff, d.res)
	d.missing = missing

	ctx, cancel := context.WithCancel(context.Background())
	d.cancel, d.sending, d.respErr = cancel, true, ""
	d.seq++
	seq, path, defaults := d.seq, d.path, m.defaults
	if len(missing) > 0 {
		m.fail("Unresolved variables: %s", strings.Join(missing, ", "))
	}
	return func() tea.Msg {
		resp, err := engine.Send(ctx, res, defaults)
		return sendDoneMsg{path: path, seq: seq, resp: resp, err: err}
	}
}

func (m *Model) onSendDone(msg sendDoneMsg) tea.Cmd {
	for _, d := range m.docs {
		if d.path != msg.path || d.seq != msg.seq {
			continue
		}
		if d.cancel != nil {
			d.cancel()
		}
		d.sending, d.cancel = false, nil
		switch {
		case msg.err == context.Canceled:
			d.respErr = "Request cancelled."
		case msg.err != nil:
			d.respErr = msg.err.Error()
		default:
			d.resp, d.respErr = msg.resp, ""
			if len(d.missing) == 0 {
				m.say("%s  %d ms", msg.resp.StatusText, msg.resp.Timing.Total.Milliseconds())
			}
		}
		d.buildViewers(m.viewOpts())
		return m.autoPager(d)
	}
	return nil
}
