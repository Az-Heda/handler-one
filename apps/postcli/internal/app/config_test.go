package app

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"handler-one/apps/postcli/internal/config"
	"handler-one/apps/postcli/internal/core"
	"handler-one/apps/postcli/internal/store"
	"handler-one/apps/postcli/internal/ui/layout"
)

func TestLayoutOptions(t *testing.T) {
	h := newCfgHarness(t, "ui:\n  layout: vertical\n  sidebar:\n    position: right\n    width: 24\n", nil)
	l := h.m.lay
	if !l.Vertical || l.Sidebar.X != tw-24 || l.Request.X != 0 || l.Response.X != l.Request.W {
		t.Fatalf("layout = %+v", l)
	}
	h.open("API", "health")
	h.mustContain("Body", "Press ctrl+r")
	// Mouse: drag the border between the panes. The request pane gets wider.
	before := h.m.lay.Request.W
	hh := h.m.lay.HHandle
	h.press(hh.X, hh.Y+2)
	h.motion(hh.X+10, hh.Y+2)
	h.release(hh.X+10, hh.Y+2)
	if h.m.lay.Request.W <= before {
		t.Errorf("request width %d -> %d", before, h.m.lay.Request.W)
	}
	// Keyboard: ctrl+down makes the request pane larger.
	w := h.m.lay.Request.W
	h.key("ctrl+down")
	if h.m.lay.Request.W <= w {
		t.Error("ctrl+down did not change the split")
	}
	// Mouse: drag the sidebar border to the left to make the sidebar wider.
	sw := h.m.lay.SidebarW
	vh := h.m.lay.VHandle
	h.press(vh.X, vh.Y+3)
	h.motion(vh.X-8, vh.Y+3)
	h.release(vh.X-8, vh.Y+3)
	if h.m.lay.SidebarW <= sw {
		t.Errorf("sidebar width %d -> %d", sw, h.m.lay.SidebarW)
	}
	// The click on the sidebar still works on the right side.
	h.clickRow("API")
	if h.m.focus != fSidebar {
		t.Errorf("focus = %s", h.m.focus)
	}
}

func TestHiddenPanesAndZen(t *testing.T) {
	h := newCfgHarness(t, "ui:\n  show_response: false\n  show_help_bar: false\n", nil)
	h.open("API", "health")
	if h.m.lay.Response.W != 0 || h.m.lay.Help.W != 0 {
		t.Fatalf("layout = %+v", h.m.lay)
	}
	for _, f := range h.m.ring() {
		if f == fRespBody || f == fRespTabs {
			t.Error("a hidden pane is in the focus ring")
		}
	}
	h.mustNotContain("ctrl+r send", "Timing")
	// Zen mode with the keyboard.
	h.key("alt+z")
	if h.m.sidebarShown() || h.m.lay.Status.W != 0 {
		t.Error("zen mode must hide the sidebar and the status bar")
	}
	h.key("alt+z")
	if !h.m.sidebarShown() {
		t.Error("zen mode must toggle")
	}
	// Zen mode with the mouse: the menu of the tabs.
	h.rightClick(h.zone("doctab").X+2, h.zone("doctab").Y)
	h.clickText("Zen mode")
	if !h.m.zen {
		t.Error("the menu item did not start zen mode")
	}
	h.m.setFocus(fDocTabs)
	h.key("m")
	h.clickText("Zen mode")
	if h.m.zen {
		t.Error("the menu item did not stop zen mode")
	}
	// The layout is the same as the package default when the options are default.
	d := newCfgHarness(t, "", nil)
	if d.m.lay.Sidebar.W != layout.DefaultSidebarW || d.m.lay.Vertical {
		t.Errorf("default layout = %+v", d.m.lay)
	}
}

func TestChordKeys(t *testing.T) {
	h := newCfgHarness(t, "ui:\n  keymap: emacs\n", nil)
	d := h.open("API", "health")
	h.setURL("http://example.com/x")
	if !d.dirty {
		t.Fatal("the request must be changed")
	}
	h.key("ctrl+x")
	h.mustContain("ctrl+x …", "waiting for the next key")
	h.key("ctrl+s")
	if d.dirty {
		t.Error("the chord ctrl+x ctrl+s did not save")
	}
	h.mustNotContain("waiting for the next key")
	// Esc cancels the chord.
	h.key("ctrl+x")
	h.key("esc")
	h.mustNotContain("waiting for the next key")
	// A key that does not continue the chord works as a normal key.
	h.m.setFocus(fURL)
	h.key("ctrl+x")
	h.typeText("z")
	if !strings.HasSuffix(d.url.Text(), "z") || h.m.chord != "" {
		t.Errorf("url = %q chord = %q", d.url.Text(), h.m.chord)
	}
	// A user chord from the keys section.
	u := newCfgHarness(t, "keys:\n  zen: [\"ctrl+g ctrl+z\"]\n", nil)
	u.open("API", "health")
	u.keys("ctrl+g ctrl+z")
	if !u.m.zen {
		t.Error("the user chord did not work")
	}
}

func TestKeyOverridesAndPresets(t *testing.T) {
	h := newCfgHarness(t, "ui:\n  keymap: vim\nkeys:\n  send: [\"ctrl+j\"]\n", nil)
	h.open("API", "health")
	if a, ok := h.m.keys.Match("ctrl+j"); !ok || a != "send" {
		t.Errorf("override: %q", a)
	}
	if _, ok := h.m.keys.Match("ctrl+r"); ok {
		t.Error("the old key must be removed")
	}
	h.m.setFocus(fSidebar)
	h.key("ctrl+d")
	// ZZ quits when no text field has the focus (the quit action returns a command).
	cmd := h.key("Z")
	if cmd != nil {
		t.Error("the first Z must wait")
	}
	cmd = h.key("Z")
	if cmd == nil {
		t.Error("Z Z must quit")
	}
}

func TestLiveReloadAndErrors(t *testing.T) {
	h := newCfgHarness(t, "ui:\n  theme: dark\n", nil)
	h.open("API", "health")
	if h.m.th.Name != "dark" || !h.m.mouseOn {
		t.Fatal("start values")
	}
	h.writeConfig("ui:\n  theme: nord\n  mouse: false\n  sidebar:\n    width: 40\nmouse:\n  scroll_speed: 7\n")
	h.reload()
	if h.m.th.Name != "nord" || h.m.mouseOn || h.m.wheelStep != 7 || h.m.lay.SidebarW != 40 {
		t.Errorf("reload: theme=%s mouse=%v wheel=%d sidebar=%d", h.m.th.Name, h.m.mouseOn, h.m.wheelStep, h.m.lay.SidebarW)
	}
	if h.m.View().MouseMode != tea.MouseModeNone {
		t.Error("the mouse must be off in the view")
	}
	h.mustContain("Settings reloaded", "mouse off")
	// A resize with the keyboard stays after a reload that does not change the width.
	h.key("ctrl+right")
	w := h.m.lay.SidebarW
	h.writeConfig("ui:\n  theme: nord\n  mouse: false\n  sidebar:\n    width: 40\nmouse:\n  scroll_speed: 9\n")
	h.reload()
	if h.m.lay.SidebarW != w || h.m.wheelStep != 9 {
		t.Errorf("sidebar = %d (want %d), wheel = %d", h.m.lay.SidebarW, w, h.m.wheelStep)
	}
	// A wrong file keeps the old settings and shows the error.
	h.writeConfig("ui:\n  theme: dracula\n  sidebar:\n    width: 999\n")
	h.reload()
	if h.m.th.Name != "nord" {
		t.Errorf("theme = %s: a wrong file must not change the settings", h.m.th.Name)
	}
	h.mustContain("Configuration not changed", "ui.sidebar.width")
	// An unknown theme is an error too.
	h.writeConfig("ui:\n  theme: nothing\n")
	h.reload()
	h.mustContain("Configuration not changed", "unknown theme")
	if h.m.th.Name != "nord" {
		t.Error("theme changed")
	}
	// A user theme file in the theme folder.
	h.writeFile(strings.TrimSuffix(h.userFile, "config.yaml")+"themes/mine.yaml", "name: mine\nbase: nord\ncolors:\n  accent: \"#112233\"\n")
	h.writeConfig("ui:\n  theme: mine\n")
	h.reload()
	if h.m.th.Name != "mine" {
		t.Errorf("theme = %s", h.m.th.Name)
	}
}

func TestSettingsScreenKeyboard(t *testing.T) {
	h := newCfgHarness(t, "# my settings\nui:\n  theme: dark\n", nil)
	h.open("API", "health")
	h.key("ctrl+,")
	h.mustContain("Settings", "General", "Interface", "Request", "Network", "Editor", "Response", "History", "Mouse", "Headers", "Keys")
	// Go to the Interface page with the keyboard.
	h.key("right")
	if h.m.overlay.tabs.Active != 0 {
		// The focus starts in the page: use tab to go to the page tabs.
	}
	h.key("tab")
	h.key("right")
	h.mustContain("sidebar.width", "layout", "theme")
	h.key("down")
	// Find the layout field and change it with the keyboard.
	page := h.m.overlay.page()
	for i, f := range page.form.Fields {
		if f.Label == "layout" {
			for page.form.Selected() < i {
				h.key("down")
			}
		}
	}
	h.key("space")
	h.mustContain("ui.layout: horizontal: the request pane is above")
	h.key("esc")
	if h.m.overlay != nil {
		t.Fatal("the settings screen did not close")
	}
	if !h.m.lay.Vertical {
		t.Error("the new layout is not applied")
	}
	data, _ := os.ReadFile(h.userFile)
	if !strings.Contains(string(data), "# my settings") || !strings.Contains(string(data), "layout: vertical") {
		t.Errorf("file:\n%s", data)
	}
}

func TestSettingsScreenMouse(t *testing.T) {
	h := newCfgHarness(t, "", map[string]string{"mouse.scroll_speed": "5"})
	h.open("API", "health")
	h.clickText("settings")
	h.mustContain("Interface", "Mouse")
	h.clickOverlay("Mouse")
	h.mustContain("double_click_ms", "right_click_menu", "scroll_speed")
	// A setting of a flag shows the layer.
	h.clickText("scroll_speed")
	h.mustContain("Now set by: flag")
	h.clickText("right_click_menu")
	// Click outside of the box: the screen saves and closes.
	h.click(0, 0)
	if h.m.overlay != nil {
		t.Fatal("the settings screen did not close")
	}
	if h.m.cfg.Mouse.RightClickMenu {
		t.Error("right_click_menu must be off")
	}
	data, _ := os.ReadFile(h.userFile)
	if !strings.Contains(string(data), "right_click_menu: false") || strings.Contains(string(data), "scroll_speed") {
		t.Errorf("only the changed setting goes into the file:\n%s", data)
	}
	// The right click does not open the menu now.
	h.rightClickRow("API")
	if h.m.modal != nil {
		t.Error("the context menu must be off")
	}
	// The keyboard still opens the menu.
	h.m.setFocus(fSidebar)
	h.key("m")
	if h.m.modal == nil {
		t.Error("the keyboard menu must work")
	}
}

func TestSettingsHeadersAndKeysPages(t *testing.T) {
	srv, s := echoServer(t)
	h := newCfgHarness(t, "", nil)
	h.open("API", "health")
	h.setURL(srv.URL)
	h.key("ctrl+,")
	h.clickOverlay("Headers")
	h.key("tab") // into the table
	h.typeText("X-Global")
	h.key("enter")
	h.typeText("yes")
	h.clickOverlay("Keys")
	h.key("tab")
	h.typeText("zen")
	h.key("enter")
	h.typeText("ctrl+g")
	h.key("esc")
	h.send()
	if r, _ := s.get(); r == nil || r.Header.Get("X-Global") != "yes" {
		t.Errorf("the default header was not sent: %v", r)
	}
	if a, ok := h.m.keys.Match("ctrl+g"); !ok || a != "zen" {
		t.Errorf("key binding = %q", a)
	}
	// Remove both rows: the file keeps no entry.
	h.key("ctrl+,")
	h.clickOverlay("Keys")
	h.key("tab")
	h.key("ctrl+d")
	h.clickOverlay("Headers")
	h.key("tab")
	h.key("ctrl+d")
	h.key("esc")
	data, _ := os.ReadFile(h.userFile)
	if strings.Contains(string(data), "ctrl+g") || strings.Contains(string(data), "X-Global") {
		t.Errorf("file:\n%s", data)
	}
	if _, ok := h.m.keys.Match("ctrl+g"); ok {
		t.Error("the key binding must be removed")
	}
}

func TestSettingsWrongValueStaysOpen(t *testing.T) {
	h := newCfgHarness(t, "", nil)
	h.open("API", "health")
	h.key("ctrl+,")
	h.clickOverlay("Network")
	h.key("tab")
	// Fields are sorted: ca_file, client_cert, client_key, http_version, no_proxy, proxy.
	h.typeText("/nonexistent/ca.pem")
	h.key("esc")
	if h.m.overlay == nil {
		t.Fatal("a wrong value must keep the screen open")
	}
	h.mustContain("ca_file")
}

func TestRequestAndResponseOptions(t *testing.T) {
	srv, s := echoServer(t)
	h := newCfgHarness(t, "request:\n  user_agent: my-agent\n  headers:\n    X-Org: acme\nresponse:\n  max_body_mb: 3\n  auto_format: false\n", nil)
	d := h.open("API", "health")
	if h.m.defaults.MaxBodyBytes != 3<<20 {
		t.Errorf("max body = %d", h.m.defaults.MaxBodyBytes)
	}
	h.setURL(srv.URL)
	h.send()
	r, _ := s.get()
	if r == nil || r.Header.Get("User-Agent") != "my-agent" || r.Header.Get("X-Org") != "acme" {
		t.Fatalf("headers = %v", r)
	}
	// auto_format is off: the JSON stays on one line.
	h.mustContain(`{"ok":true`)
	if len(d.viewers[rtabBody].Lines) != 1 {
		t.Errorf("lines = %d", len(d.viewers[rtabBody].Lines))
	}
	// The setting applies at a reload to an existing response.
	h.writeConfig("response:\n  auto_format: true\n")
	h.reload()
	if len(d.viewers[rtabBody].Lines) < 3 {
		t.Errorf("lines after reload = %d", len(d.viewers[rtabBody].Lines))
	}
}

func TestBinaryHexOption(t *testing.T) {
	srv := newBinaryServer(t)
	h := newCfgHarness(t, "response:\n  binary: hex\n", nil)
	d := h.open("API", "health")
	h.setURL(srv.URL)
	h.send()
	h.mustContain("00000000  00 01 02 ff")
	_ = d
	h.writeConfig("response:\n  binary: placeholder\n")
	h.reload()
	h.mustContain("binary data, 4 bytes")
}

func TestMouseOptions(t *testing.T) {
	h := newCfgHarness(t, "mouse:\n  double_click_ms: 1000\n  scroll_speed: 2\n", nil)
	h.open("API", "health")
	// Two clicks 800 ms apart are a double click now.
	h.clickRow("API")
	h.clock.t = h.clock.t.Add(800 * 1e6)
	h.clickRow("API")
	if h.m.wheelStep != 2 {
		t.Errorf("wheel step = %d", h.m.wheelStep)
	}
	if h.m.clicks.Threshold.Milliseconds() != 1000 {
		t.Errorf("threshold = %v", h.m.clicks.Threshold)
	}
}

// helperEditor is a fake editor. The test binary runs it with the file as the last argument.
func TestHelperEditor(t *testing.T) {
	if os.Getenv("POSTCLI_HELPER") != "1" {
		return
	}
	args := os.Args
	file := args[len(args)-1]
	data, _ := os.ReadFile(file)
	_ = os.WriteFile(file, append([]byte("EDITED:"), data...), 0o644)
	os.Exit(0)
}

func TestExternalEditorAndPager(t *testing.T) {
	srv, _ := echoServer(t)
	exe := strings.ReplaceAll(os.Args[0], `\`, "/")
	h := newCfgHarness(t, "editor:\n  external: '\""+exe+"\" -test.run=TestHelperEditor --'\nresponse:\n  pager: '\""+exe+"\" -test.run=TestHelperEditor --'\n  auto_pager_lines: 2\n", nil)
	t.Setenv("POSTCLI_HELPER", "1")
	var ran []string
	old := execProcess
	execProcess = func(c *exec.Cmd, fn func(error) tea.Msg) tea.Cmd {
		return func() tea.Msg {
			ran = append(ran, c.Args[len(c.Args)-1])
			return fn(c.Run())
		}
	}
	defer func() { execProcess = old }()

	d := h.open("API", "health")
	d.req.Body.Kind = core.BodyJSON
	h.clickText("Body")
	h.m.setFocus(fContent)
	h.typeText("abc")
	h.run(h.key("ctrl+o"))
	if got := d.raw.Text(); got != "EDITED:abc" {
		t.Errorf("text = %q", got)
	}
	if !d.dirty {
		t.Error("the request must be marked as changed")
	}
	h.mustContain("Text updated from the editor")

	// The pager: the response has more than 2 lines, so it opens by itself.
	h.setURL(srv.URL)
	ran = nil
	h.send()
	if len(ran) != 1 || !strings.HasSuffix(ran[0], ".txt") {
		t.Errorf("auto pager ran %v", ran)
	}
	// The temporary files are removed.
	for _, f := range ran {
		if _, err := os.Stat(f); err == nil {
			t.Errorf("%s was not removed", f)
		}
	}
	// With the key.
	ran = nil
	h.m.setFocus(fRespBody)
	h.run(h.key("v"))
	if len(ran) != 1 {
		t.Errorf("v ran %v", ran)
	}
}

func TestExternalEditorMissing(t *testing.T) {
	t.Setenv("VISUAL", "")
	t.Setenv("EDITOR", "")
	h := newCfgHarness(t, "", nil)
	h.open("API", "health")
	d := h.doc()
	d.req.Body.Kind = core.BodyJSON
	h.clickText("Body")
	h.m.setFocus(fContent)
	h.key("ctrl+o")
	h.mustContain("No editor")
	h.m.setFocus(fRespBody)
	h.key("v")
	h.mustContain("There is no response to show")
}

func TestEditorOptionsInApp(t *testing.T) {
	h := newCfgHarness(t, "editor:\n  tab_width: 2\n  line_numbers: true\n", nil)
	d := h.open("API", "health")
	d.req.Body.Kind = core.BodyJSON
	h.clickText("Body")
	h.m.setFocus(fContent)
	h.key("ctrl+t")
	if d.raw.Text() != "  " {
		t.Errorf("text = %q", d.raw.Text())
	}
	h.mustContain("1 ")
	h.m.setFocus(fURL)
	h.key("ctrl+t")
	if strings.Contains(d.url.Text(), "  ") {
		t.Error("the URL field does not use the insert_tab action")
	}
}

func TestTimingAndStepSettings(t *testing.T) {
	h := newCfgHarness(t, "ui:\n  resize_step: 5\n  message_seconds: 9\n  watch_interval_ms: 300\n", nil)
	h.open("API", "health")
	w := h.m.lay.SidebarW
	h.key("ctrl+right")
	if h.m.lay.SidebarW != w+5 {
		t.Errorf("sidebar %d -> %d", w, h.m.lay.SidebarW)
	}
	h.m.say("hello")
	if got := h.m.flashUntil.Sub(h.clock.t).Seconds(); got != 9 {
		t.Errorf("message time = %v", got)
	}
}

func TestBuildRuntimeChecks(t *testing.T) {
	cases := map[string]string{
		"unknown theme":    "ui:\n  theme: nothing\n",
		"unknown action":   "keys:\n  nothing: [\"x\"]\n",
		"key conflict":     "keys:\n  send: [\"ctrl+s\"]\n",
		"proxy scheme":     "network:\n  proxy: ftp://x:1\n",
		"cert without key": "network:\n  client_cert: a.pem\n",
		"missing ca":       "network:\n  ca_file: /nonexistent/ca.pem\n",
		"bad regex":        "history:\n  exclude: [\"(\"]\n",
	}
	for name, body := range cases {
		path := filepath.Join(t.TempDir(), "c.yaml")
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		res, err := (config.Loader{UserFile: path, Env: noEnv}).Load()
		if err != nil {
			t.Errorf("%s: the schema must accept it: %v", name, err)
			continue
		}
		if _, err := BuildRuntime(res.Config, path); err == nil {
			t.Errorf("%s: BuildRuntime must fail", name)
		}
	}
}

// TestSettingsScreenCoversTheSchema checks that each setting has a field in the settings screen.
func TestSettingsScreenCoversTheSchema(t *testing.T) {
	h := newCfgHarness(t, "", nil)
	h.key("ctrl+,")
	have := map[string]bool{}
	for i, sec := range settingsSections {
		p := h.m.overlay.pages[i]
		for _, f := range p.form.Fields {
			if sec.prefix == "" {
				have[f.Label] = true
			} else {
				have[sec.prefix+f.Label] = true
			}
		}
	}
	schema, _ := config.LoadSchema()
	want := []string{"profile", "workspace"}
	for _, lf := range schema.Leaves() {
		if lf.Schema.IsMap() {
			continue
		}
		want = append(want, lf.Path)
	}
	for _, p := range want {
		if !have[p] {
			t.Errorf("the settings screen has no field for %s", p)
		}
	}
}

func TestSettingsThemeChoice(t *testing.T) {
	h := newCfgHarness(t, "", nil)
	h.writeFile(strings.TrimSuffix(h.userFile, "config.yaml")+"themes/mine.yaml", "name: mine\nbase: nord\n")
	h.key("ctrl+,")
	h.key("tab")
	h.key("right") // Interface page
	page := h.m.overlay.page()
	var idx int
	for i, f := range page.form.Fields {
		if f.Label == "theme" {
			idx = i
		}
	}
	for page.form.Selected() < idx {
		h.key("down")
	}
	h.mustContain("‹ dark ›")
	// Right goes through the built-in themes in order: dark, light, high-contrast, solarized, dracula, nord, tokyo-night.
	for i := 0; i < 6; i++ {
		h.key("right")
	}
	h.mustContain("‹ tokyo-night ›")
	h.key("right")
	h.mustContain("‹ mine ›") // a user theme
	h.key("left")
	h.key("esc")
	if h.m.th.Name != "tokyo-night" {
		t.Errorf("theme = %s", h.m.th.Name)
	}
	// Mouse: a click on the field changes the theme.
	h.key("ctrl+,")
	h.clickOverlay("Interface")
	h.clickOverlay("‹ tokyo-night ›")
	h.mustContain("‹ mine ›")
}

func TestUserThemeAtStartup(t *testing.T) {
	dir := t.TempDir()
	user := filepath.Join(dir, "config.yaml")
	for p, body := range map[string]string{
		user: "ui:\n  theme: mine\n",
		filepath.Join(dir, "themes", "mine.yaml"): "name: mine\nbase: nord\n",
	} {
		_ = os.MkdirAll(filepath.Dir(p), 0o755)
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	ws, _ := store.Open(filepath.Join(dir, "ws"))
	l := &config.Loader{UserFile: user, Env: noEnv}
	res, err := l.Load()
	if err != nil {
		t.Fatal(err)
	}
	m, err := New(Options{Workspace: ws, NoWatch: true, Config: res, Loader: l})
	if err != nil || m.th.Name != "mine" {
		t.Fatalf("theme = %v, err = %v", m.th.Name, err)
	}
}
