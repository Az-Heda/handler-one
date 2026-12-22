package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"handler-one/apps/postcli/internal/config"
	"handler-one/apps/postcli/internal/core"
	"handler-one/apps/postcli/internal/store"
	"handler-one/apps/postcli/internal/ui/mouse"
)

const (
	tw = 120
	th = 36
)

type clock struct{ t time.Time }

func (c *clock) now() time.Time { return c.t }

// harness drives the model like a user.
type harness struct {
	t     *testing.T
	m     *Model
	ws    *store.Workspace
	clock *clock
	clip  string
}

func init() {
	writeClipboard = func(string) error { return nil }
}

// newHarness creates a workspace with: API/{Users/{list,create}, health}
func newHarness(t *testing.T) *harness {
	t.Helper()
	ws, err := store.Open(filepath.Join(t.TempDir(), "ws"))
	if err != nil {
		t.Fatal(err)
	}
	cp, _ := ws.NewCollection("API")
	tr, _ := ws.Load()
	fp, _ := ws.NewFolder(tr.Find(cp), "Users")
	tr, _ = ws.Load()
	for _, n := range []string{"list", "create"} {
		if _, err := ws.NewRequest(tr.Find(fp), n); err != nil {
			t.Fatal(err)
		}
		tr, _ = ws.Load()
	}
	if _, err := ws.NewRequest(tr.Find(cp), "health"); err != nil {
		t.Fatal(err)
	}
	return newHarnessOn(t, ws)
}

func newHarnessOn(t *testing.T, ws *store.Workspace) *harness {
	t.Helper()
	c := &clock{t: time.Unix(1000, 0)}
	m, err := New(Options{Workspace: ws, Mouse: true, NoWatch: true, Now: c.now})
	if err != nil {
		t.Fatal(err)
	}
	h := &harness{t: t, m: m, ws: ws, clock: c}
	m.Update(tea.WindowSizeMsg{Width: tw, Height: th})
	h.view()
	return h
}

// view draws the screen. It registers the mouse zones, like the real program does after each update.
func (h *harness) view() string {
	return ansi.Strip(h.m.render())
}

func parseKey(s string) tea.KeyPressMsg {
	var mod tea.KeyMod
	for {
		switch {
		case strings.HasPrefix(s, "ctrl+") && len(s) > 5:
			mod |= tea.ModCtrl
			s = s[5:]
			continue
		case strings.HasPrefix(s, "alt+") && len(s) > 4:
			mod |= tea.ModAlt
			s = s[4:]
			continue
		case strings.HasPrefix(s, "shift+") && len(s) > 6:
			mod |= tea.ModShift
			s = s[6:]
			continue
		}
		break
	}
	named := map[string]rune{
		"tab": tea.KeyTab, "enter": tea.KeyEnter, "esc": tea.KeyEscape, "up": tea.KeyUp, "down": tea.KeyDown,
		"left": tea.KeyLeft, "right": tea.KeyRight, "pgup": tea.KeyPgUp, "pgdown": tea.KeyPgDown,
		"home": tea.KeyHome, "end": tea.KeyEnd, "backspace": tea.KeyBackspace, "delete": tea.KeyDelete,
		"f2": tea.KeyF2,
	}
	if code, ok := named[s]; ok {
		return tea.KeyPressMsg{Code: code, Mod: mod}
	}
	if s == "space" {
		return tea.KeyPressMsg{Code: tea.KeySpace, Text: " ", Mod: mod}
	}
	r := []rune(s)
	msg := tea.KeyPressMsg{Code: r[0], Mod: mod}
	if mod&(tea.ModCtrl|tea.ModAlt) == 0 {
		msg.Text = s
	}
	return msg
}

// key sends one key. It returns the command of the update.
func (h *harness) key(s string) tea.Cmd {
	h.t.Helper()
	_, cmd := h.m.Update(parseKey(s))
	h.view()
	return cmd
}

// keys sends several keys, separated by spaces.
func (h *harness) keys(s string) {
	h.t.Helper()
	for _, k := range strings.Fields(s) {
		h.key(k)
	}
}

// typeText types text, one key for each character.
func (h *harness) typeText(s string) {
	h.t.Helper()
	for _, r := range s {
		if r == ' ' {
			h.key("space")
			continue
		}
		h.key(string(r))
	}
}

// run runs a command and gives its message to the model.
func (h *harness) run(cmd tea.Cmd) {
	h.t.Helper()
	if cmd == nil {
		return
	}
	msg := cmd()
	if _, ok := msg.(tea.BatchMsg); ok {
		return
	}
	_, next := h.m.Update(msg)
	h.view()
	if next != nil {
		h.run(next)
	}
}

func (h *harness) mouseAt(x, y int, b tea.MouseButton) {
	h.m.Update(tea.MouseClickMsg{X: x, Y: y, Button: b})
}

func (h *harness) click(x, y int) tea.Cmd {
	h.view()
	_, cmd := h.m.Update(tea.MouseClickMsg{X: x, Y: y, Button: tea.MouseLeft})
	h.m.Update(tea.MouseReleaseMsg{X: x, Y: y, Button: tea.MouseLeft})
	h.view()
	return cmd
}

func (h *harness) rightClick(x, y int) {
	h.view()
	h.m.Update(tea.MouseClickMsg{X: x, Y: y, Button: tea.MouseRight})
	h.m.Update(tea.MouseReleaseMsg{X: x, Y: y, Button: tea.MouseRight})
	h.view()
}

func (h *harness) zone(id string) mouse.Rect {
	h.t.Helper()
	h.view()
	r, ok := h.m.zones.Find(id)
	if !ok {
		h.t.Fatalf("zone %q not found", id)
	}
	return r
}

// clickZone clicks the middle of a zone.
func (h *harness) clickZone(id string) tea.Cmd {
	h.t.Helper()
	r := h.zone(id)
	return h.click(r.X+r.W/2, r.Y+r.H/2)
}

// clickText clicks the first place where the text is on the screen.
func (h *harness) clickText(text string) tea.Cmd {
	h.t.Helper()
	x, y := h.find(text)
	return h.click(x, y)
}

// find returns the screen position of a text.
func (h *harness) find(text string) (int, int) {
	h.t.Helper()
	for y, line := range strings.Split(h.view(), "\n") {
		if i := strings.Index(line, text); i >= 0 {
			return ansi.StringWidth(line[:i]), y
		}
	}
	h.t.Fatalf("text %q is not on the screen:\n%s", text, h.view())
	return 0, 0
}

func (h *harness) rowOf(name string) int {
	h.t.Helper()
	for i, r := range h.m.side.rows {
		if r.node.Name == name {
			return i
		}
	}
	h.t.Fatalf("no tree row %q", name)
	return -1
}

// clickRow clicks a row of the tree by the name of its node.
func (h *harness) clickRow(name string) {
	h.t.Helper()
	h.view()
	i := h.rowOf(name)
	r := h.m.side.rect
	h.click(r.X+r.W/2, r.Y+i-h.m.side.top)
}

func (h *harness) rightClickRow(name string) {
	h.t.Helper()
	h.view()
	i := h.rowOf(name)
	r := h.m.side.rect
	h.rightClick(r.X+r.W/2, r.Y+i-h.m.side.top)
}

func (h *harness) selectRow(name string) {
	h.t.Helper()
	h.m.side.selectIndex(h.rowOf(name))
	h.view()
}

func (h *harness) node(names ...string) *store.Node {
	h.t.Helper()
	tr, err := h.ws.Load()
	if err != nil {
		h.t.Fatal(err)
	}
	var found *store.Node
	for _, c := range tr.Collections {
		c.Walk(func(n *store.Node) {
			path := []string{}
			for p := n; p != nil; p = p.Parent {
				path = append([]string{p.Name}, path...)
			}
			if strings.Join(path, "/") == strings.Join(names, "/") {
				found = n
			}
		})
	}
	if found == nil {
		h.t.Fatalf("node %v not found", names)
	}
	return found
}

func (h *harness) exists(names ...string) bool {
	tr, _ := h.ws.Load()
	for _, c := range tr.Collections {
		var ok bool
		c.Walk(func(n *store.Node) {
			path := []string{}
			for p := n; p != nil; p = p.Parent {
				path = append([]string{p.Name}, path...)
			}
			if strings.Join(path, "/") == strings.Join(names, "/") {
				ok = true
			}
		})
		if ok {
			return true
		}
	}
	return false
}

// open opens a request and focuses the URL field.
func (h *harness) open(names ...string) *Doc {
	h.t.Helper()
	n := h.node(names...)
	if err := h.m.reload(); err != nil {
		h.t.Fatal(err)
	}
	h.m.reveal(n.Path)
	d := h.m.openDoc(n.Path)
	if d == nil {
		h.t.Fatalf("cannot open %v", names)
	}
	h.m.setFocus(fURL)
	h.view()
	return d
}

func (h *harness) doc() *Doc {
	h.t.Helper()
	d := h.m.curDoc()
	if d == nil {
		h.t.Fatal("no open request")
	}
	return d
}

func (h *harness) mustContain(parts ...string) {
	h.t.Helper()
	s := h.view()
	for _, p := range parts {
		if !strings.Contains(s, p) {
			h.t.Errorf("the screen lacks %q:\n%s", p, s)
		}
	}
}

func (h *harness) mustNotContain(parts ...string) {
	h.t.Helper()
	s := h.view()
	for _, p := range parts {
		if strings.Contains(s, p) {
			h.t.Errorf("the screen has %q:\n%s", p, s)
		}
	}
}

// setURL puts a URL into the URL field of the current request.
func (h *harness) setURL(u string) {
	h.t.Helper()
	h.m.setFocus(fURL)
	h.doc().url.SetText(u)
	h.m.afterEdit()
	h.view()
}

// send sends the current request and waits for the answer.
func (h *harness) send() {
	h.t.Helper()
	h.run(h.key("ctrl+r"))
}

func (h *harness) writeFile(path, content string) {
	h.t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		h.t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		h.t.Fatal(err)
	}
}

var _ = core.KV{}

// press sends a mouse button press without the release (the start of a drag).
func (h *harness) press(x, y int) {
	h.view()
	h.m.Update(tea.MouseClickMsg{X: x, Y: y, Button: tea.MouseLeft})
	h.view()
}

func (h *harness) release(x, y int) {
	h.m.Update(tea.MouseReleaseMsg{X: x, Y: y, Button: tea.MouseLeft})
	h.view()
}

func (h *harness) motion(x, y int) {
	h.m.Update(tea.MouseMotionMsg{X: x, Y: y, Button: tea.MouseLeft})
	h.view()
}

func pasteMsg(s string) tea.PasteMsg { return tea.PasteMsg{Content: s} }

func wheelDown(x, y int) tea.MouseWheelMsg {
	return tea.MouseWheelMsg{X: x, Y: y, Button: tea.MouseWheelDown}
}

// clickIn clicks a text inside a mouse zone.
func (h *harness) clickIn(zone, text string) tea.Cmd {
	h.t.Helper()
	r := h.zone(zone)
	lines := strings.Split(h.view(), "\n")
	for y := r.Y; y < r.Y+r.H && y < len(lines); y++ {
		if i := strings.Index(lines[y], text); i >= 0 {
			if x := ansi.StringWidth(lines[y][:i]); x >= r.X && x < r.X+r.W {
				return h.click(x, y)
			}
		}
	}
	h.t.Fatalf("text %q is not in zone %q:\n%s", text, zone, h.view())
	return nil
}

// cfgHarness is a harness with a real configuration loader.
type cfgHarness struct {
	*harness
	userFile string
	loader   *config.Loader
}

func noEnv(string) string { return "" }

func newCfgHarness(t *testing.T, userYAML string, set map[string]string) *cfgHarness {
	t.Helper()
	ws, err := store.Open(filepath.Join(t.TempDir(), "ws"))
	if err != nil {
		t.Fatal(err)
	}
	cp, _ := ws.NewCollection("API")
	tr, _ := ws.Load()
	if _, err := ws.NewRequest(tr.Find(cp), "health"); err != nil {
		t.Fatal(err)
	}
	userFile := filepath.Join(t.TempDir(), "cfg", "config.yaml")
	if userYAML != "" {
		if err := os.MkdirAll(filepath.Dir(userFile), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(userFile, []byte(userYAML), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	loader := &config.Loader{UserFile: userFile, Env: noEnv, Set: set}
	res, err := loader.Load()
	if err != nil {
		t.Fatal(err)
	}
	c := &clock{t: time.Unix(1000, 0)}
	m, err := New(Options{Workspace: ws, NoWatch: true, Now: c.now, Config: res, Loader: loader})
	if err != nil {
		t.Fatal(err)
	}
	h := &harness{t: t, m: m, ws: ws, clock: c}
	m.Update(tea.WindowSizeMsg{Width: tw, Height: th})
	h.view()
	return &cfgHarness{harness: h, userFile: userFile, loader: loader}
}

// reload tells the model that the configuration files changed, like the watcher does.
func (h *cfgHarness) reload() {
	h.t.Helper()
	h.m.Update(fpMsg{fp: h.m.fp, cfg: fingerprintFiles(h.m.configFiles()) + "changed"})
	h.view()
}

func (h *cfgHarness) writeConfig(body string) {
	h.t.Helper()
	h.writeFile(h.userFile, body)
}

// clickOverlay clicks a text that is inside the open overlay.
func (h *harness) clickOverlay(text string) tea.Cmd {
	h.t.Helper()
	if h.m.overlay == nil {
		h.t.Fatal("no overlay")
	}
	r := h.m.overlay.rect
	lines := strings.Split(h.view(), "\n")
	for y := r.Y; y < r.Y+r.H && y < len(lines); y++ {
		if i := strings.Index(lines[y], text); i >= 0 {
			if x := ansi.StringWidth(lines[y][:i]); x > r.X && x < r.X+r.W {
				return h.click(x, y)
			}
		}
	}
	h.t.Fatalf("text %q is not in the overlay:\n%s", text, h.view())
	return nil
}
