package app

import (
	"context"
	"strconv"
	"strings"

	tea "charm.land/bubbletea/v2"
	"gopkg.in/yaml.v3"

	"handler-one/apps/postcli/internal/core"
	"handler-one/apps/postcli/internal/store"
	"handler-one/apps/postcli/internal/ui/components"
	"handler-one/apps/postcli/internal/ui/mouse"
	"handler-one/apps/postcli/internal/ui/theme"
)

// Request tabs.
const (
	tabParams = iota
	tabHeaders
	tabBody
	tabAuth
	tabSettings
)

// Response tabs.
const (
	rtabBody = iota
	rtabHeaders
	rtabCookies
	rtabTiming
	rtabRaw
)

var (
	reqTabNames  = []string{"Params", "Headers", "Body", "Auth", "Settings"}
	respTabNames = []string{"Body", "Headers", "Cookies", "Timing", "Raw"}
)

// contentWidget is the widget in the content area of a request tab.
type contentWidget interface {
	HandleKey(tea.KeyPressMsg) bool
	HandlePaste(string)
	Click(x, y int)
	Wheel(int)
	Render(rect mouse.Rect, focused bool, th theme.Theme) string
}

// Doc is an open request: a working copy with its editor widgets and its last response.
type Doc struct {
	path   string
	node   *store.Node
	req    core.Request // working copy. The widgets hold the current text.
	pinned bool
	dirty  bool
	gone   bool // the file was deleted on disk

	baseline  string    // YAML of the saved request, to detect changes
	authStash core.Auth // values of all auth kinds, kept while the user switches kinds

	url      *components.Editor
	params   *components.KVTable
	headers  *components.KVTable
	form     *components.KVTable
	raw      *components.Editor
	query    *components.Editor
	vars     *components.Editor
	binary   *components.Form
	auth     *components.Form
	settings *components.Form

	reqTabs  components.Tabs
	respTabs components.Tabs
	viewers  [5]components.Viewer

	res core.Resolver // variables, refreshed by the model
	has func(string) bool

	resp     *core.Response
	respErr  string
	sending  bool
	cancel   context.CancelFunc
	seq      int
	missing  []string // variables that were not resolved at the last send
	bodyKind components.BodyKind
}

func newDoc(n *store.Node) *Doc {
	d := &Doc{path: n.Path}
	has := func(name string) bool { return d.res.Has(name) }
	d.has = has
	d.url = components.NewEditor(false)
	d.url.Placeholder = "https://example.com/path?query={{variable}}"
	d.params = components.NewKVTable()
	d.headers = components.NewKVTable()
	d.form = components.NewKVTable()
	d.raw = components.NewEditor(true)
	d.query = components.NewEditor(true)
	d.vars = components.NewEditor(true)
	for _, e := range []*components.Editor{d.url, d.raw, d.query, d.vars} {
		e.Has = has
	}
	for _, t := range []*components.KVTable{d.params, d.headers, d.form} {
		t.Has = has
	}
	d.reqTabs = components.Tabs{Items: make([]components.TabItem, len(reqTabNames))}
	d.respTabs = components.Tabs{Items: make([]components.TabItem, len(respTabNames))}
	for i, n := range respTabNames {
		d.respTabs.Items[i].Label = n
	}
	d.bind(n)
	return d
}

// bind loads the request of a node into the widgets.
func (d *Doc) bind(n *store.Node) {
	has := d.has
	d.node, d.path = n, n.Path
	r := *n.Req
	r.Params = append([]core.KV(nil), r.Params...)
	r.Headers = append([]core.KV(nil), r.Headers...)
	r.Body.Form = append([]core.KV(nil), r.Body.Form...)
	if r.Method == "" {
		r.Method = "GET"
	}
	if r.Body.Kind == "" {
		r.Body.Kind = core.BodyNone
	}
	if r.Auth.Kind == "" {
		r.Auth.Kind = core.AuthInherit
	}
	d.req = r
	d.url.SetText(r.URL)
	d.params.SetRows(r.Params)
	d.headers.SetRows(r.Headers)
	d.form.SetRows(r.Body.Form)
	d.raw.SetText(r.Body.Raw)
	d.query.SetText(r.Body.Query)
	d.vars.SetText(r.Body.Vars)
	d.binary = components.NewForm()
	d.binary.Has = has
	d.binary.AddText("File", r.Body.File, "path of the file to send", false)
	d.rebuildAuth("")
	d.rebuildSettings()
	d.baseline = d.snapshot()
	d.dirty = false
	d.updateTabLabels()
}

// pull builds the request from the widgets.
func (d *Doc) pull() core.Request {
	r := d.req
	r.URL = d.url.Text()
	r.Params = d.params.Clean()
	r.Headers = d.headers.Clean()

	b := core.Body{Kind: r.Body.Kind, OpName: r.Body.OpName}
	switch r.Body.Kind {
	case core.BodyJSON, core.BodyXML, core.BodyText, core.BodyHTML:
		b.Raw = d.raw.Text()
	case core.BodyForm, core.BodyMultipart:
		b.Form = d.form.Clean()
	case core.BodyBinary:
		b.File = d.binary.Value(0)
	case core.BodyGraphQL:
		b.Query, b.Vars = d.query.Text(), d.vars.Text()
	}
	r.Body = b
	r.Auth = d.pullAuth()
	r.Settings = d.pullSettings()
	return r
}

func (d *Doc) snapshot() string {
	out, err := yaml.Marshal(d.pull())
	if err != nil {
		return ""
	}
	return string(out)
}

// refreshDirty compares the widgets with the saved request.
func (d *Doc) refreshDirty() {
	d.dirty = d.snapshot() != d.baseline
	d.updateTabLabels()
}

func (d *Doc) updateTabLabels() {
	label := func(name string, n int) string {
		if n > 0 {
			return name + " (" + strconv.Itoa(n) + ")"
		}
		return name
	}
	d.reqTabs.Items[tabParams].Label = label("Params", d.params.CountEnabled())
	d.reqTabs.Items[tabHeaders].Label = label("Headers", d.headers.CountEnabled())
	body := "Body"
	if d.req.Body.Kind != core.BodyNone {
		body += " •"
	}
	d.reqTabs.Items[tabBody].Label = body
	auth := "Auth"
	if k := d.req.Auth.Kind; k != core.AuthNone && k != core.AuthInherit {
		auth += " •"
	}
	d.reqTabs.Items[tabAuth].Label = auth
	d.reqTabs.Items[tabSettings].Label = "Settings"
}

// --- auth form ---

// rebuildAuth builds the auth form for the current auth kind. note is shown under the fields.
func (d *Doc) rebuildAuth(note string) {
	a := d.req.Auth
	f := components.NewForm()
	f.Has = d.has
	switch a.Kind {
	case core.AuthBasic, core.AuthDigest:
		f.AddText("Username", a.Username, "", false)
		f.AddText("Password", a.Password, "", true)
	case core.AuthBearer:
		f.AddText("Token", a.Token, "", false)
	case core.AuthAPIKey:
		f.AddText("Key", a.Key, "header or parameter name", false)
		f.AddText("Value", a.Value, "", false)
		in := a.In
		if in == "" {
			in = "header"
		}
		f.AddChoice("Add to", []string{"header", "query"}, in)
	}
	f.Note = note
	d.auth = f
}

func (d *Doc) pullAuth() core.Auth {
	a := core.Auth{Kind: d.req.Auth.Kind}
	f := d.auth
	switch a.Kind {
	case core.AuthBasic, core.AuthDigest:
		a.Username, a.Password = f.Value(0), f.Value(1)
	case core.AuthBearer:
		a.Token = f.Value(0)
	case core.AuthAPIKey:
		a.Key, a.Value, a.In = f.Value(0), f.Value(1), f.Value(2)
		if a.In == "header" {
			a.In = ""
		}
	}
	return a
}

// setAuthKind changes the auth kind and rebuilds the form. The values of the old kind are kept in the request.
func (d *Doc) setAuthKind(k core.AuthKind, note string) {
	cur := d.pullAuth()
	d.authStash = mergeAuth(d.authStash, cur)
	d.req.Auth = d.authStash
	d.req.Auth.Kind = k
	d.rebuildAuth(note)
	d.refreshDirty()
}

// --- settings form ---

var tri = []string{"default", "yes", "no"}

func triValue(b *bool) string {
	switch {
	case b == nil:
		return "default"
	case *b:
		return "yes"
	}
	return "no"
}

func triPtr(s string) *bool {
	switch s {
	case "yes":
		v := true
		return &v
	case "no":
		v := false
		return &v
	}
	return nil
}

func (d *Doc) rebuildSettings() {
	s := d.req.Settings
	f := components.NewForm()
	f.Has = d.has
	f.AddText("Timeout", s.Timeout, "default 30s (for example 10s, 2m)", false)
	f.AddChoice("Follow redirects", tri, triValue(s.FollowRedirects))
	mr := ""
	if s.MaxRedirects > 0 {
		mr = strconv.Itoa(s.MaxRedirects)
	}
	f.AddText("Max redirects", mr, "default 10", false)
	f.AddChoice("Verify TLS", tri, triValue(s.VerifyTLS))
	f.Note = "default: use the global setting."
	d.settings = f
}

func (d *Doc) pullSettings() core.Settings {
	f := d.settings
	mr, _ := strconv.Atoi(strings.TrimSpace(f.Value(2)))
	return core.Settings{
		Timeout:         strings.TrimSpace(f.Value(0)),
		FollowRedirects: triPtr(f.Value(1)),
		MaxRedirects:    max(mr, 0),
		VerifyTLS:       triPtr(f.Value(3)),
	}
}

// --- content widgets ---

// contents returns the widgets of the content area of the active request tab.
// The second widget is only used by GraphQL (the variables).
func (d *Doc) contents() (a, b contentWidget) {
	switch d.reqTabs.Active {
	case tabParams:
		return d.params, nil
	case tabHeaders:
		return d.headers, nil
	case tabBody:
		switch d.req.Body.Kind {
		case core.BodyJSON, core.BodyXML, core.BodyText, core.BodyHTML:
			return d.raw, nil
		case core.BodyForm, core.BodyMultipart:
			return d.form, nil
		case core.BodyBinary:
			return d.binary, nil
		case core.BodyGraphQL:
			return d.query, d.vars
		}
	case tabAuth:
		if len(d.auth.Fields) > 0 {
			return d.auth, nil
		}
	case tabSettings:
		return d.settings, nil
	}
	return nil, nil
}

// hasKindRow reports whether the active tab has a "type" selector above the content.
func (d *Doc) hasKindRow() bool {
	return d.reqTabs.Active == tabBody || d.reqTabs.Active == tabAuth
}

// stop cancels a running request.
func (d *Doc) stop() {
	if d.cancel != nil {
		d.cancel()
	}
}

// mergeAuth copies the fields that belong to the kind of cur over base.
func mergeAuth(base, cur core.Auth) core.Auth {
	switch cur.Kind {
	case core.AuthBasic, core.AuthDigest:
		base.Username, base.Password = cur.Username, cur.Password
	case core.AuthBearer:
		base.Token = cur.Token
	case core.AuthAPIKey:
		base.Key, base.Value, base.In = cur.Key, cur.Value, cur.In
	}
	return base
}
