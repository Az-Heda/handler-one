package app

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"handler-one/apps/postcli/internal/store"
	"handler-one/apps/postcli/internal/ui/keymap"
)

func TestNewRequiresWorkspace(t *testing.T) {
	if _, err := New(Options{}); err == nil {
		t.Error("a workspace is required")
	}
}

func TestFirstScreen(t *testing.T) {
	h := newHarness(t)
	h.mustContain("Collections", "API", "No request is open", "no environment", "mouse on")
	if h.m.focus != fSidebar {
		t.Errorf("focus = %q", h.m.focus)
	}
}

func TestRenderSizeMatchesTerminal(t *testing.T) {
	for _, sz := range [][2]int{{50, 14}, {80, 24}, {120, 36}, {200, 60}} {
		for _, hide := range []bool{false, true} {
			h := newHarness(t)
			h.m.Update(tea.WindowSizeMsg{Width: sz[0], Height: sz[1]})
			if hide {
				h.key("ctrl+b")
			}
			h.open("API", "health")
			lines := strings.Split(h.view(), "\n")
			if len(lines) != sz[1] {
				t.Errorf("%v hide=%v: %d lines, want %d", sz, hide, len(lines), sz[1])
			}
			for i, l := range lines {
				if w := ansi.StringWidth(l); w != sz[0] {
					t.Errorf("%v hide=%v: line %d has width %d, want %d: %q", sz, hide, i, w, sz[0], l)
					break
				}
			}
		}
	}
}

func TestTooSmallTerminalDoesNotCrash(t *testing.T) {
	h := newHarness(t)
	h.m.Update(tea.WindowSizeMsg{Width: 30, Height: 8})
	h.mustContain("too small")
	h.click(5, 5)
	h.key("tab")
	h.key("ctrl+down")
	h.key("ctrl+r")
	h.m.Update(tea.MouseWheelMsg{X: 3, Y: 3, Button: tea.MouseWheelDown})
	// Back to a normal size: everything works again.
	h.m.Update(tea.WindowSizeMsg{Width: tw, Height: th})
	h.mustContain("Collections")
}

func TestRenderBeforeFirstSize(t *testing.T) {
	h := newHarness(t)
	m, err := New(Options{Workspace: h.ws, NoWatch: true})
	if err != nil {
		t.Fatal(err)
	}
	if out := m.render(); out != "" {
		t.Errorf("got %q, want empty", out)
	}
}

// ---------- sidebar: keyboard ----------

func TestSidebarKeyboard(t *testing.T) {
	h := newHarness(t)
	sel := func() string { return h.m.side.selected().Name }
	if sel() != "API" {
		t.Fatalf("selected = %q", sel())
	}
	h.key("down") // Users
	if sel() != "Users" {
		t.Errorf("selected = %q", sel())
	}
	h.key("right") // expand
	h.mustContain("GET   list", "GET   create")
	h.key("right") // go to the first child
	if sel() != "list" {
		t.Errorf("selected = %q", sel())
	}
	h.key("j")
	if sel() != "create" {
		t.Errorf("j: selected = %q", sel())
	}
	h.key("k")
	h.key("left") // from a request: go to the parent
	if sel() != "Users" {
		t.Errorf("left: selected = %q", sel())
	}
	h.key("left") // collapse
	h.mustNotContain("GET   create")
	h.key("end")
	if sel() != "health" {
		t.Errorf("end: selected = %q", sel())
	}
	h.key("home")
	if sel() != "API" {
		t.Errorf("home: selected = %q", sel())
	}
	h.key("pgdown")
	if sel() != "health" {
		t.Errorf("pgdown: selected = %q", sel())
	}
	h.key("pgup")
	if sel() != "API" {
		t.Errorf("pgup: selected = %q", sel())
	}
	h.key("enter") // collapse the collection
	h.mustNotContain("health")
	h.key("enter")
	h.mustContain("health")
}

func TestSidebarEnterOpensRequest(t *testing.T) {
	h := newHarness(t)
	h.selectRow("health")
	h.key("enter")
	if d := h.m.curDoc(); d == nil || d.node.Name != "health" {
		t.Fatal("enter must open the request")
	}
	if h.m.focus != fURL {
		t.Errorf("focus = %q", h.m.focus)
	}
	h.mustContain("[GET ▾]", "Params", "Headers", "Body", "Auth", "Settings", "[ Send ]")
	// Enter on a request that is open selects the tab, it does not open it twice.
	h.m.setFocus(fSidebar)
	h.key("enter")
	if len(h.m.docs) != 1 {
		t.Errorf("docs = %d", len(h.m.docs))
	}
}

// ---------- sidebar: mouse ----------

func TestSidebarMouse(t *testing.T) {
	h := newHarness(t)
	h.clickRow("Users") // click on a folder opens it
	h.mustContain("GET   list", "GET   create")
	if h.m.focus != fSidebar || h.m.side.selected().Name != "Users" {
		t.Errorf("focus %q selected %q", h.m.focus, h.m.side.selected().Name)
	}
	h.clickRow("Users") // and closes it
	h.mustNotContain("GET   create")
	h.clickRow("health") // click on a request opens it
	if d := h.m.curDoc(); d == nil || d.node.Name != "health" {
		t.Fatal("click must open the request")
	}
	if h.m.focus != fSidebar {
		t.Errorf("one click keeps the focus in the tree, got %q", h.m.focus)
	}
	h.clickRow("health") // second click in a row: double click
	if h.m.focus != fURL {
		t.Errorf("double click must focus the URL, got %q", h.m.focus)
	}
}

func TestSidebarWheelScrolls(t *testing.T) {
	h := newHarness(t)
	// Make many requests so that the tree is longer than the pane.
	coll := h.node("API")
	for i := 0; i < 40; i++ {
		if _, err := h.ws.NewRequest(coll, "r"+string(rune('a'+i%26))+string(rune('a'+i/26))); err != nil {
			t.Fatal(err)
		}
		tr, _ := h.ws.Load()
		coll = tr.Find(coll.Path)
	}
	if err := h.m.reload(); err != nil {
		t.Fatal(err)
	}
	h.view()
	r := h.m.side.rect
	h.m.Update(tea.MouseWheelMsg{X: r.X + 2, Y: r.Y + 2, Button: tea.MouseWheelDown})
	if h.m.side.top != h.m.wheelStep {
		t.Errorf("top = %d", h.m.side.top)
	}
	h.view()
	if h.m.side.top != h.m.wheelStep {
		t.Errorf("a redraw must not undo the scroll: top = %d", h.m.side.top)
	}
	h.m.Update(tea.MouseWheelMsg{X: r.X + 2, Y: r.Y + 2, Button: tea.MouseWheelUp})
	h.m.Update(tea.MouseWheelMsg{X: r.X + 2, Y: r.Y + 2, Button: tea.MouseWheelUp})
	if h.m.side.top != 0 {
		t.Errorf("top = %d", h.m.side.top)
	}
	// Moving the selection scrolls the view.
	h.key("end")
	h.view()
	if h.m.side.top == 0 {
		t.Error("selecting the last row must scroll")
	}
}

// ---------- focus ----------

func TestFocusRingKeyboard(t *testing.T) {
	h := newHarness(t)
	if got := h.m.ring(); len(got) != 1 || got[0] != fSidebar {
		t.Fatalf("ring without a request = %v", got)
	}
	h.open("API", "health")
	want := []string{fSidebar, fDocTabs, fMethod, fURL, fSend, fReqTabs, fContent, fRespTabs, fRespBody}
	got := h.m.ring()
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("ring = %v, want %v", got, want)
	}
	h.m.setFocus(fSidebar)
	for i := 1; i < len(want); i++ {
		h.key("tab")
		if h.m.focus != want[i] {
			t.Errorf("tab %d: focus = %q, want %q", i, h.m.focus, want[i])
		}
	}
	h.key("tab")
	if h.m.focus != fSidebar {
		t.Errorf("wrap: focus = %q", h.m.focus)
	}
	h.key("shift+tab")
	if h.m.focus != fRespBody {
		t.Errorf("shift+tab wrap: focus = %q", h.m.focus)
	}
	h.key("alt+1")
	if h.m.focus != fSidebar {
		t.Errorf("alt+1: %q", h.m.focus)
	}
	h.key("alt+2")
	if h.m.focus != fURL {
		t.Errorf("alt+2: %q", h.m.focus)
	}
	h.key("alt+3")
	if h.m.focus != fRespBody {
		t.Errorf("alt+3: %q", h.m.focus)
	}
}

func TestFocusMouse(t *testing.T) {
	h := newHarness(t)
	h.open("API", "health")
	cases := map[string]string{
		"method": fMethod, "url": fURL, "send": fSend, "reqtabs": fReqTabs,
		"resptabs": fRespTabs, "respbody": fRespBody,
	}
	for zone, want := range cases {
		h.m.setFocus(fSidebar)
		h.view()
		if zone == "method" || zone == "send" {
			// These also act: a picker opens, or the request is sent. Close them.
			cmd := h.clickZone(zone)
			h.m.modal = nil
			if cmd != nil {
				h.m.curDoc().stop()
			}
		} else {
			h.clickZone(zone)
		}
		if h.m.focus != want {
			t.Errorf("click %s: focus = %q, want %q", zone, h.m.focus, want)
		}
	}
	h.clickZone("content")
	if h.m.focus != fContent {
		t.Errorf("click content: %q", h.m.focus)
	}
	h.clickZone("pane:sidebar")
	if h.m.focus != fSidebar {
		t.Errorf("click sidebar: %q", h.m.focus)
	}
	h.m.setFocus(fSidebar)
	h.clickZone("doctab")
	if h.m.focus != fDocTabs {
		t.Errorf("click tab: %q", h.m.focus)
	}
}

func TestPlainLettersAreTypedInTextFields(t *testing.T) {
	h := newHarness(t)
	h.open("API", "health")
	h.typeText("njxkNCDmr/")
	if got := h.doc().url.Text(); got != "njxkNCDmr/" {
		t.Errorf("url = %q", got)
	}
	if h.m.modal != nil {
		t.Error("typing in the URL field must not open a dialog")
	}
	// The same letters in the sidebar are commands.
	h.m.setFocus(fSidebar)
	h.key("n")
	if h.m.modal == nil || h.m.modal.Tag != "new_request" {
		t.Error("n in the sidebar must ask for a new request")
	}
}

// ---------- resize and layout ----------

func TestResizeKeyboardAndMouse(t *testing.T) {
	h := newHarness(t)
	w0, r0 := h.m.lay.SidebarW, h.m.lay.RequestH
	h.key("ctrl+right")
	if h.m.lay.SidebarW != w0+h.m.cfg.UI.ResizeStep {
		t.Errorf("sidebar = %d", h.m.lay.SidebarW)
	}
	h.key("ctrl+left")
	h.key("ctrl+left")
	if h.m.lay.SidebarW != w0-h.m.cfg.UI.ResizeStep {
		t.Errorf("sidebar = %d", h.m.lay.SidebarW)
	}
	h.key("ctrl+down")
	if h.m.lay.RequestH != r0+h.m.cfg.UI.ResizeStep {
		t.Errorf("request = %d", h.m.lay.RequestH)
	}
	h.key("ctrl+up")
	h.key("ctrl+up")
	if h.m.lay.RequestH != r0-h.m.cfg.UI.ResizeStep {
		t.Errorf("request = %d", h.m.lay.RequestH)
	}
	for i := 0; i < 100; i++ {
		h.key("ctrl+left")
		h.key("ctrl+up")
	}
	if h.m.lay.SidebarW < 14 || h.m.lay.RequestH < 5 {
		t.Errorf("below the limit: %d %d", h.m.lay.SidebarW, h.m.lay.RequestH)
	}
	ws := h.m.lay.SidebarW
	h.key("ctrl+right")
	if h.m.lay.SidebarW != ws+h.m.cfg.UI.ResizeStep {
		t.Errorf("one step after the limit: %d, want %d", h.m.lay.SidebarW, ws+h.m.cfg.UI.ResizeStep)
	}

	// Mouse: drag the sidebar border.
	vx := h.zone("handle:v").X
	h.press(vx, 5)
	if h.m.drag != dragVertical {
		t.Fatal("click on the border starts a drag")
	}
	h.motion(45, 5)
	if h.m.lay.SidebarW != 46 {
		t.Errorf("width = %d, want 46", h.m.lay.SidebarW)
	}
	h.m.Update(tea.MouseReleaseMsg{X: 45, Y: 5, Button: tea.MouseLeft})
	h.m.Update(tea.MouseMotionMsg{X: 70, Y: 5, Button: tea.MouseLeft})
	if h.m.lay.SidebarW != 46 {
		t.Error("motion after the release must not resize")
	}
	// Drag the split border.
	hy := h.zone("handle:h")
	h.press(hy.X+10, hy.Y)
	h.motion(hy.X+10, 15)
	if h.m.lay.RequestH != 15 {
		t.Errorf("request height = %d, want 15", h.m.lay.RequestH)
	}
	h.m.Update(tea.MouseReleaseMsg{X: hy.X + 10, Y: 15, Button: tea.MouseLeft})
	// Double click resets.
	vx = h.zone("handle:v").X
	h.click(vx, 5)
	h.clock.t = h.clock.t.Add(100e6)
	h.click(vx, 5)
	if h.m.lay.SidebarW != 30 || h.m.drag != dragNone {
		t.Errorf("double click: width %d drag %v", h.m.lay.SidebarW, h.m.drag)
	}
}

func TestToggleSidebar(t *testing.T) {
	h := newHarness(t)
	h.open("API", "health")
	h.m.setFocus(fSidebar)
	h.key("ctrl+b")
	h.mustNotContain("Collections")
	if h.m.focus == fSidebar {
		t.Error("focus must leave a hidden pane")
	}
	h.key("alt+1")
	if h.m.focus == fSidebar {
		t.Error("a hidden pane cannot take the focus")
	}
	h.key("ctrl+b")
	h.mustContain("Collections")
}

func TestHelpBarKeepsQuitAndIsClickable(t *testing.T) {
	for w := 50; w <= 140; w += 3 {
		h := newHarness(t)
		h.m.Update(tea.WindowSizeMsg{Width: w, Height: th})
		found := false
		for _, e := range h.m.helpEntries() {
			if e.x+e.w > w {
				t.Fatalf("width %d: %q is outside", w, e.label)
			}
			found = found || e.action == keymap.Quit
		}
		if !found {
			t.Fatalf("width %d: no quit item", w)
		}
	}
	h := newHarness(t)
	h.clickZone("help:toggle_sidebar")
	if h.m.sidebarVisible {
		t.Error("click on a help item must run the action")
	}
	cmd := h.clickZone("help:quit")
	if cmd == nil {
		t.Fatal("quit must return a command")
	}
	if _, ok := cmd().(tea.QuitMsg); !ok {
		t.Error("quit command")
	}
}

func TestHelpBarFollowsFocus(t *testing.T) {
	h := newHarness(t)
	h.mustContain("n new", "f2 rename", "delete delete")
	h.open("API", "health")
	h.m.setFocus(fRespBody)
	h.mustContain("alt+c copy", "alt+o save body")
}

func TestMouseDisabled(t *testing.T) {
	h := newHarness(t)
	m, _ := New(Options{Workspace: h.ws, Mouse: false, NoWatch: true})
	m.Update(tea.WindowSizeMsg{Width: tw, Height: th})
	if v := m.View(); v.MouseMode != tea.MouseModeNone {
		t.Error("mouse mode must be off")
	}
	m.render()
	r := m.side.rect
	m.Update(tea.MouseClickMsg{X: r.X + 2, Y: r.Y + 1, Button: tea.MouseLeft})
	m.Update(tea.MouseWheelMsg{X: r.X + 2, Y: r.Y + 1, Button: tea.MouseWheelDown})
	if len(m.docs) != 0 || m.side.top != 0 {
		t.Error("mouse input must be ignored")
	}
	m.Update(parseKey("tab"))
	m.Update(parseKey("down"))
	if m.side.selected().Name != "Users" {
		t.Error("keyboard must work when the mouse is off")
	}
	if !strings.Contains(ansi.Strip(m.render()), "mouse off") {
		t.Error("status bar must say that the mouse is off")
	}
}

func TestMouseEnabledView(t *testing.T) {
	h := newHarness(t)
	if v := h.m.View(); v.MouseMode != tea.MouseModeCellMotion || !v.AltScreen {
		t.Errorf("view: mouse=%v alt=%v", v.MouseMode, v.AltScreen)
	}
}

func TestCustomKeymap(t *testing.T) {
	h := newHarness(t)
	km := keymap.Default()
	if err := km.Override(map[string][]string{"quit": {"ctrl+x"}, "tree_new_request": {"sidebar:a"}}); err != nil {
		t.Fatal(err)
	}
	m, _ := New(Options{Workspace: h.ws, Keymap: km, Mouse: true, NoWatch: true})
	m.Update(tea.WindowSizeMsg{Width: tw, Height: th})
	if _, cmd := m.Update(parseKey("ctrl+q")); cmd != nil {
		t.Error("the old key must not quit")
	}
	if _, cmd := m.Update(parseKey("ctrl+x")); cmd == nil {
		t.Error("the new key must quit")
	}
	m.Update(parseKey("a"))
	if m.modal == nil || m.modal.Tag != "new_request" {
		t.Error("the new key must ask for a new request")
	}
	if !strings.Contains(ansi.Strip(m.render()), "ctrl+x quit") {
		t.Error("the help bar must show the new key")
	}
}

var _ = store.KindRequest
