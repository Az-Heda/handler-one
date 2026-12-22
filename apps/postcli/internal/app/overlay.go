package app

import (
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"handler-one/apps/postcli/internal/core"
	"handler-one/apps/postcli/internal/store"
	"handler-one/apps/postcli/internal/ui/components"
	"handler-one/apps/postcli/internal/ui/keymap"
	"handler-one/apps/postcli/internal/ui/mouse"
)

// overlay is a full dialog with pages. It edits variables, or the headers, auth and
// variables of a collection or a folder. Each page is a table or a form.
type overlay struct {
	title  string
	hint   string
	pages  []overlayPage
	tabs   components.Tabs
	onTabs bool
	save   func() error
	rect   mouse.Rect
	body   mouse.Rect
}

type overlayPage struct {
	table  *components.KVTable
	form   *components.Form
	note   string
	noteFn func() string // note that depends on the selected field. It has priority over note.
}

func (o *overlay) page() overlayPage { return o.pages[o.tabs.Active] }

func (p overlayPage) widget() contentWidget {
	if p.table != nil {
		return p.table
	}
	return p.form
}

func (o *overlay) paste(s string) { o.page().widget().HandlePaste(s) }

func (m *Model) newOverlay(title string, labels []string, pages []overlayPage, save func() error) *overlay {
	o := &overlay{title: title, pages: pages, save: save}
	for _, l := range labels {
		o.tabs.Items = append(o.tabs.Items, components.TabItem{Label: l})
	}
	return o
}

// openEnvOverlay edits the global, environment and private variables.
func (m *Model) openEnvOverlay() {
	c := m.currentCollection()
	if c == nil {
		m.say("There is no collection")
		return
	}
	ce := m.envs.coll[c.Path]
	var d *Doc
	has := func(string) bool { return true }
	if d = m.curDoc(); d != nil {
		has = d.has
	}
	mk := func(rows []core.KV, secret bool) *components.KVTable {
		t := components.NewKVTable()
		t.Secret = secret
		t.Has = has
		t.SetRows(rows)
		return t
	}
	globals := mk(m.envs.globals, true)
	local := mk(ce.local.Variables, false)
	labels := []string{"Globals"}
	pages := []overlayPage{{table: globals, note: "Global variables are used by all collections."}}
	var env *components.KVTable
	active := ce.local.ActiveEnv
	if active != "" {
		env = mk(ce.env.Variables, true)
		labels = append(labels, "Environment: "+active)
		pages = append(pages, overlayPage{table: env, note: "Variables of the active environment. Mark secrets with the Sec column: they go to a private file."})
	}
	labels = append(labels, "Private")
	pages = append(pages, overlayPage{table: local, note: "Your own variables. They are not for Git (file .local.yaml)."})

	m.overlay = m.newOverlay("Variables of "+c.Name, labels, pages, func() error {
		if err := m.ws.SaveGlobals(globals.Clean()); err != nil {
			return err
		}
		if env != nil {
			if err := m.ws.SaveEnv(c.Path, core.Environment{Name: active, Variables: env.Clean()}); err != nil {
				return err
			}
		}
		l := ce.local
		l.Variables = local.Clean()
		if err := m.ws.SaveLocal(c.Path, l); err != nil {
			return err
		}
		m.loadEnvs()
		m.refreshAllRes()
		return nil
	})
	m.overlay.hint = "Use {{name}} in requests. Variables of the Private page win over the environment, and the environment wins over the globals."
}

// openMetaOverlay edits the headers, auth and variables of the selected collection or folder.
func (m *Model) openMetaOverlay() {
	n := m.side.selected()
	if n == nil || !n.IsDir() {
		m.say("Select a collection or a folder")
		return
	}
	headers := components.NewKVTable()
	headers.SetRows(n.Meta.Headers)
	vars := components.NewKVTable()
	vars.SetRows(n.Meta.Variables)

	a := n.Meta.Auth
	kind := string(a.Kind)
	if kind == "" {
		kind = string(core.AuthInherit)
	}
	kinds := make([]string, len(core.AuthKinds))
	for i, k := range core.AuthKinds {
		kinds[i] = string(k)
	}
	auth := components.NewForm()
	auth.AddChoice("Type", kinds, kind)
	auth.AddText("Username", a.Username, "", false)
	auth.AddText("Password", a.Password, "", true)
	auth.AddText("Token", a.Token, "", false)
	auth.AddText("Key", a.Key, "", false)
	auth.AddText("Value", a.Value, "", false)
	in := a.In
	if in == "" {
		in = "header"
	}
	auth.AddChoice("Add to", []string{"header", "query"}, in)
	auth.Note = "Username and Password: basic, digest. Token: bearer. Key, Value, Add to: API key."

	pages := []overlayPage{
		{table: headers, note: "Headers are sent with all requests below. A request can replace or disable them."},
		{form: auth, note: ""},
		{table: vars, note: "Variables of this " + map[bool]string{true: "folder", false: "collection"}[n.Kind == store.KindFolder] + ". Environments and globals win over them."},
	}
	m.overlay = m.newOverlay("Settings of "+n.Name, []string{"Headers", "Auth", "Variables"}, pages, func() error {
		node := m.tree.Find(n.Path)
		if node == nil {
			return nil
		}
		node.Meta.Headers = headers.Clean()
		node.Meta.Variables = vars.Clean()
		k := core.AuthKind(auth.Value(0))
		na := core.Auth{Kind: k}
		switch k {
		case core.AuthBasic, core.AuthDigest:
			na.Username, na.Password = auth.Value(1), auth.Value(2)
		case core.AuthBearer:
			na.Token = auth.Value(3)
		case core.AuthAPIKey:
			na.Key, na.Value, na.In = auth.Value(4), auth.Value(5), auth.Value(6)
			if na.In == "header" {
				na.In = ""
			}
		}
		node.Meta.Auth = na
		if err := m.ws.SaveMeta(node); err != nil {
			return err
		}
		return m.reload()
	})
}

func (m *Model) closeOverlay() {
	if m.overlay == nil {
		return
	}
	if err := m.overlay.save(); err != nil {
		m.fail("Cannot save: %v", err)
		return
	}
	m.overlay = nil
	m.say("Saved")
}

func (m *Model) overlayKey(msg tea.KeyPressMsg) tea.Cmd {
	o := m.overlay
	key := msg.String()
	if a, ok := m.keys.Match(key); ok && a == keymap.Quit {
		return m.quit()
	}
	switch key {
	case "esc":
		m.closeOverlay()
		return nil
	case "ctrl+s":
		if err := o.save(); err != nil {
			m.fail("Cannot save: %v", err)
		} else {
			m.say("Saved")
		}
		return nil
	case "tab", "shift+tab":
		o.onTabs = !o.onTabs
		return nil
	case "alt+left":
		o.tabs.Prev()
		return nil
	case "alt+right":
		o.tabs.Next()
		return nil
	}
	if o.onTabs {
		switch key {
		case "left":
			o.tabs.Prev()
		case "right":
			o.tabs.Next()
		case "down", "enter":
			o.onTabs = false
		}
		return nil
	}
	if w := o.page().widget(); !w.HandleKey(msg) && key == "up" {
		o.onTabs = true
	}
	return nil
}

func (m *Model) overlayClick(msg tea.MouseClickMsg) {
	o := m.overlay
	if msg.Button != tea.MouseLeft {
		return
	}
	if !o.rect.Contains(msg.X, msg.Y) {
		m.closeOverlay()
		return
	}
	if i, _, ok := o.tabs.Hit(msg.X, msg.Y); ok {
		o.tabs.Active, o.onTabs = i, true
		return
	}
	if o.body.Contains(msg.X, msg.Y) {
		o.onTabs = false
		o.page().widget().Click(msg.X, msg.Y)
	}
}

// renderOverlay draws the overlay on top of a screen.
func (m *Model) renderOverlay(base string) string {
	o := m.overlay
	bw := min(max(m.w-4, 20), 110)
	bh := min(max(m.h-4, 8), 28)
	x, y := (m.w-bw)/2, (m.h-bh)/2
	o.rect = mouse.Rect{X: x, Y: y, W: bw, H: bh}
	iw, ih := bw-4, bh-2

	title := lipgloss.NewStyle().Foreground(m.th.Title).Bold(true)
	muted := lipgloss.NewStyle().Foreground(m.th.Muted)
	rows := []string{title.Render(ansi.Truncate(o.title, iw, "…"))}
	rows = append(rows, o.tabs.Render(mouse.Rect{X: x + 2, Y: y + 2, W: iw, H: 1}, o.onTabs, m.th))
	o.body = mouse.Rect{X: x + 2, Y: y + 3, W: iw, H: max(ih-4, 1)}
	rows = append(rows, strings.Split(o.page().widget().Render(o.body, !o.onTabs, m.th), "\n")...)
	note := o.page().note
	if fn := o.page().noteFn; fn != nil {
		note = fn()
	}
	if note == "" {
		note = o.hint
	}
	rows = append(rows, muted.Render(ansi.Truncate(note, iw, "…")))
	rows = append(rows, muted.Render(ansi.Truncate("esc: save and close   ctrl+s: save   tab: tabs or page   ctrl+d: delete row", iw, "…")))
	for len(rows) < ih {
		rows = append(rows, "")
	}
	rows = rows[:ih]
	for i, r := range rows {
		if pad := iw - ansi.StringWidth(r); pad > 0 {
			rows[i] = r + strings.Repeat(" ", pad)
		}
	}
	box := lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(m.th.BorderFocus).Padding(0, 1).
		Render(strings.Join(rows, "\n"))
	return components.Overlay(base, box, x, y)
}
