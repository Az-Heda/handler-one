package app

import (
	"strings"
	"testing"

	"handler-one/apps/postcli/internal/core"
)

// ---------- method ----------

func TestMethodPickerKeyboard(t *testing.T) {
	h := newHarness(t)
	d := h.open("API", "health")
	h.m.setFocus(fMethod)
	h.key("enter")
	h.mustContain("HTTP method", "POST", "DELETE", "Other…")
	h.key("down")
	h.key("down") // GET, POST, PUT
	h.key("enter")
	if d.req.Method != "PUT" || !d.dirty {
		t.Errorf("method = %q dirty=%v", d.req.Method, d.dirty)
	}
	h.mustContain("[PUT ▾]")
	// left and right on the button cycle the method without a dialog.
	h.key("right")
	if d.req.Method != "PATCH" {
		t.Errorf("right: %q", d.req.Method)
	}
	h.key("left")
	h.key("left")
	if d.req.Method != "POST" {
		t.Errorf("left: %q", d.req.Method)
	}
	// A custom method.
	h.key("space")
	h.key("end")
	h.key("enter")
	h.typeText("purge")
	h.key("enter")
	if d.req.Method != "PURGE" {
		t.Errorf("custom: %q", d.req.Method)
	}
}

func TestMethodPickerMouse(t *testing.T) {
	h := newHarness(t)
	d := h.open("API", "health")
	h.clickZone("method")
	h.clickText("DELETE")
	if d.req.Method != "DELETE" {
		t.Errorf("method = %q", d.req.Method)
	}
	if h.m.modal != nil {
		t.Error("the picker must close")
	}
}

// ---------- URL, dirty, save ----------

func TestEditSaveAndDirtyMarker(t *testing.T) {
	h := newHarness(t)
	d := h.open("API", "health")
	if d.dirty {
		t.Fatal("a new tab is not dirty")
	}
	h.typeText("https://x.test/a")
	if !d.dirty {
		t.Fatal("typing must make the tab dirty")
	}
	h.mustContain("● health")
	h.key("ctrl+s")
	if d.dirty {
		t.Error("save must clear the dirty mark")
	}
	h.mustContain("Saved health")
	h.mustNotContain("● health")
	if got := h.node("API", "health").Req.URL; got != "https://x.test/a" {
		t.Errorf("saved url = %q", got)
	}
	// Undo to the saved text: the tab is clean again.
	h.typeText("z")
	if !d.dirty {
		t.Error("dirty")
	}
	h.key("backspace")
	if d.dirty {
		t.Error("the same text as the file is not a change")
	}
	// Ctrl+z works in the URL field.
	h.typeText("q")
	h.key("ctrl+z")
	if d.url.Text() != "https://x.test/a" {
		t.Errorf("undo: %q", d.url.Text())
	}
}

func TestEnterInURLSends(t *testing.T) {
	h := newHarness(t)
	d := h.open("API", "health")
	h.setURL("http://127.0.0.1:1/")
	cmd := h.key("enter")
	if cmd == nil || !d.sending {
		t.Error("enter in the URL field must send")
	}
	d.stop()
}

func TestPaste(t *testing.T) {
	h := newHarness(t)
	d := h.open("API", "health")
	h.m.Update(pasteMsg("https://pasted.test/x\n"))
	if d.url.Text() != "https://pasted.test/x " {
		t.Errorf("url = %q", d.url.Text())
	}
	if !d.dirty {
		t.Error("paste must mark the tab dirty")
	}
	h.key("n")
	h.key("n")
	h.m.setFocus(fSidebar)
	h.m.Update(pasteMsg("ignored")) // no text field: nothing happens
	if d.url.Text() != "https://pasted.test/x nn" {
		t.Errorf("url = %q", d.url.Text())
	}
}

// ---------- close ----------

func TestCloseTabCleanAndDirty(t *testing.T) {
	h := newHarness(t)
	h.open("API", "health")
	h.key("ctrl+w")
	if len(h.m.docs) != 0 {
		t.Fatal("a clean tab closes at once")
	}
	h.mustContain("No request is open")

	// Dirty: Cancel (default), Save, Discard.
	d := h.open("API", "health")
	h.typeText("abc")
	h.key("ctrl+w")
	h.mustContain("Unsaved changes", "[ Cancel ]", "[ Save ]", "[ Discard ]")
	h.key("enter")
	if len(h.m.docs) != 1 {
		t.Fatal("enter keeps the tab")
	}
	h.key("ctrl+w")
	h.key("esc")
	if len(h.m.docs) != 1 {
		t.Fatal("esc keeps the tab")
	}
	h.key("ctrl+w")
	h.key("s")
	if len(h.m.docs) != 0 {
		t.Fatal("save closes the tab")
	}
	if h.node("API", "health").Req.URL != "abc" {
		t.Error("the request was not saved")
	}
	d = h.open("API", "health")
	h.typeText("def")
	h.key("ctrl+w")
	h.key("d")
	if len(h.m.docs) != 0 || h.node("API", "health").Req.URL != "abc" {
		t.Error("discard must close without saving")
	}
	_ = d
}

func TestCloseTabMouse(t *testing.T) {
	h := newHarness(t)
	h.open("API", "health")
	h.open("API", "Users", "list")
	if len(h.m.docs) != 2 {
		t.Fatal("setup")
	}
	h.view()
	x, y := h.find("×")
	h.click(x, y)
	if len(h.m.docs) != 1 {
		t.Errorf("docs = %d", len(h.m.docs))
	}
	// The + button creates a request.
	h.clickZone("doctab:new")
	h.mustContain("New request")
	h.key("esc")
}

func TestSwitchTabsKeyboardAndMouse(t *testing.T) {
	h := newHarness(t)
	h.open("API", "health")
	h.open("API", "Users", "list")
	h.open("API", "Users", "create")
	if h.m.cur != 2 {
		t.Fatalf("cur = %d", h.m.cur)
	}
	h.key("alt+,")
	if h.m.cur != 1 {
		t.Errorf("alt+, : %d", h.m.cur)
	}
	h.key("alt+.")
	h.key("alt+.")
	if h.m.cur != 0 {
		t.Errorf("wrap: %d", h.m.cur)
	}
	// With the focus on the tabs, left and right switch.
	h.m.setFocus(fDocTabs)
	h.key("right")
	if h.m.cur != 1 {
		t.Errorf("right: %d", h.m.cur)
	}
	h.key("home")
	h.key("end")
	if h.m.cur != 2 {
		t.Errorf("end: %d", h.m.cur)
	}
	h.key("enter")
	if h.m.focus != fURL {
		t.Errorf("enter must go to the URL: %q", h.m.focus)
	}
	// Click on the first tab.
	x, y := h.find("health")
	// The name is also in the status bar and the tree: use the tab row.
	_ = x
	r := h.zone("doctab")
	h.click(r.X+3, r.Y)
	if h.m.cur != 0 {
		t.Errorf("click: %d (y=%d)", h.m.cur, y)
	}
}

func TestPinAndReorderTabs(t *testing.T) {
	h := newHarness(t)
	h.open("API", "health")
	h.open("API", "Users", "list")
	h.key("alt+p")
	if !h.doc().pinned {
		t.Fatal("alt+p must pin")
	}
	h.mustContain("▪ list")
	h.key("ctrl+w")
	if len(h.m.docs) != 2 {
		t.Error("a pinned tab cannot be closed")
	}
	h.mustContain("pinned")
	h.key("alt+p")
	// Reorder with the keyboard.
	h.m.setFocus(fDocTabs)
	h.key("shift+left")
	if h.m.docs[0].node.Name != "list" || h.m.cur != 0 {
		t.Errorf("shift+left: first = %q cur=%d", h.m.docs[0].node.Name, h.m.cur)
	}
	h.key("shift+left") // at the edge
	h.key("shift+right")
	if h.m.docs[1].node.Name != "list" {
		t.Error("shift+right")
	}
	// Reorder with the mouse: drag the first tab onto the second one.
	h.view()
	r := h.zone("doctab")
	first := h.m.docs[0].node.Name
	tx := r.X + 3
	for x := r.X; x < r.X+r.W; x++ {
		if i, _, ok := h.m.doctabs.Hit(x, r.Y); ok && i == 1 {
			tx = x
			break
		}
	}
	h.press(r.X+3, r.Y)
	h.motion(tx, r.Y)
	h.release(tx, r.Y)
	if h.m.docs[1].node.Name != first {
		t.Errorf("drag: order = %q, %q", h.m.docs[0].node.Name, h.m.docs[1].node.Name)
	}
}

func TestDocMenu(t *testing.T) {
	h := newHarness(t)
	h.open("API", "health")
	h.open("API", "Users", "list")
	h.typeText("x")
	h.m.setFocus(fDocTabs)
	h.key("m")
	h.mustContain("Save", "Pin tab", "Close other tabs", "Show in the tree")
	h.clickText("Pin tab")
	if !h.doc().pinned {
		t.Error("menu: pin")
	}
	// Right click on a tab opens the same menu.
	r := h.zone("doctab")
	h.rightClick(r.X+3, r.Y)
	h.mustContain("Close other tabs")
	h.clickText("Close other tabs")
	// The pinned tab and the tab with unsaved changes stay open.
	if len(h.m.docs) != 2 {
		t.Errorf("docs = %d", len(h.m.docs))
	}
	keep := h.m.docs[1]
	h.m.docs[0].dirty = false
	h.m.docs[0].pinned = false
	h.m.cur = 1
	h.m.docs[1].dirty = true
	h.m.docs[1].pinned = false
	h.m.setFocus(fDocTabs)
	h.key("m")
	h.clickText("Close other tabs")
	if len(h.m.docs) != 1 || h.doc() != keep {
		t.Errorf("docs = %d", len(h.m.docs))
	}
}

func TestQuitAsksWhenDirty(t *testing.T) {
	h := newHarness(t)
	h.open("API", "health")
	if _, ok := h.key("ctrl+q")().(interface{ String() string }); !ok && h.m.modal != nil {
		t.Fatal("clean: quit at once")
	}
	h.typeText("x")
	cmd := h.key("ctrl+q")
	if cmd != nil || h.m.modal == nil {
		t.Fatal("dirty: must ask")
	}
	h.mustContain("Unsaved requests: health")
	h.key("enter") // cancel
	if h.m.modal != nil {
		t.Error("enter cancels")
	}
	h.key("ctrl+q")
	cmd = h.key("q")
	if cmd == nil {
		t.Error("the Quit button must quit")
	}
}

// ---------- tabs of the request ----------

func TestRequestTabsKeyboardAndMouse(t *testing.T) {
	h := newHarness(t)
	d := h.open("API", "health")
	h.m.setFocus(fReqTabs)
	h.key("right")
	if d.reqTabs.Active != tabHeaders {
		t.Errorf("right: %d", d.reqTabs.Active)
	}
	h.key("end")
	if d.reqTabs.Active != tabSettings {
		t.Errorf("end: %d", d.reqTabs.Active)
	}
	h.key("home")
	h.key("left") // wraps
	if d.reqTabs.Active != tabSettings {
		t.Errorf("wrap: %d", d.reqTabs.Active)
	}
	h.key("alt+right")
	if d.reqTabs.Active != tabParams {
		t.Errorf("alt+right: %d", d.reqTabs.Active)
	}
	h.key("enter") // go into the content
	if h.m.focus != fContent {
		t.Errorf("enter: %q", h.m.focus)
	}
	// Mouse.
	x, y := h.find("Auth")
	h.click(x, y)
	if d.reqTabs.Active != tabAuth || h.m.focus != fReqTabs {
		t.Errorf("click Auth: tab %d focus %q", d.reqTabs.Active, h.m.focus)
	}
	h.mustContain("Auth type: ‹ inherit ›", "Inherited from the folders and the collection: none.")
}

// ---------- params and headers ----------

func TestParamsAndHeadersTables(t *testing.T) {
	h := newHarness(t)
	d := h.open("API", "health")
	h.m.setFocus(fReqTabs)
	h.key("enter") // Params content
	h.typeText("page")
	h.key("enter")
	h.typeText("2")
	h.key("enter")
	h.typeText("limit")
	h.key("enter")
	h.typeText("10")
	if got := d.params.Clean(); len(got) != 2 || got[0].Key != "page" || got[1].Value != "10" {
		t.Fatalf("params = %+v", got)
	}
	h.mustContain("Params (2)", "page", "limit")
	if !d.dirty {
		t.Error("dirty")
	}
	// Disable the first row with the keyboard: left to the check box, space.
	h.key("up")
	h.key("home")
	h.key("left")
	h.key("home")
	h.key("left")
	h.key("space")
	if !d.params.Rows[0].Disabled {
		t.Errorf("rows = %+v", d.params.Rows)
	}
	h.mustContain("Params (1)")
	// Headers tab with the mouse.
	h.clickText("Headers")
	h.key("enter")
	h.typeText("X-Token")
	if len(d.headers.Clean()) != 1 {
		t.Error("header not added")
	}
	h.mustContain("Headers (1)")
	// Delete the header row with the mouse: click the × of the row.
	r := h.zone("content")
	h.click(r.X+r.W-1, r.Y+1)
	if len(d.headers.Rows) != 0 {
		t.Errorf("rows = %+v", d.headers.Rows)
	}
}

func TestTableMouseEditing(t *testing.T) {
	h := newHarness(t)
	d := h.open("API", "health")
	d.params.SetRows([]core.KV{{Key: "a", Value: "1"}, {Key: "b", Value: "2"}})
	h.view()
	r := h.zone("content")
	// Click the check box of row 1 to disable it.
	h.click(r.X+1, r.Y+2)
	if !d.params.Rows[1].Disabled {
		t.Error("click on the check box")
	}
	// Click in the value cell of row 0 and type.
	h.click(r.X+r.W-6, r.Y+1)
	if h.m.focus != fContent {
		t.Errorf("focus = %q", h.m.focus)
	}
	h.typeText("9")
	if d.params.Rows[0].Value != "19" {
		t.Errorf("value = %q", d.params.Rows[0].Value)
	}
	// The wheel scrolls without changing the focus or the data.
	h.m.setFocus(fSidebar)
	h.m.Update(wheelDown(r.X+3, r.Y+2))
	if h.m.focus != fSidebar {
		t.Error("wheel must not change the focus")
	}
}

// ---------- body ----------

func TestBodyKindsKeyboard(t *testing.T) {
	h := newHarness(t)
	d := h.open("API", "health")
	h.m.setFocus(fReqTabs)
	h.keys("right right") // Body
	if d.reqTabs.Active != tabBody {
		t.Fatalf("tab = %d", d.reqTabs.Active)
	}
	h.mustContain("This request has no body")
	h.key("tab") // kind selector
	if h.m.focus != fKind {
		t.Fatalf("focus = %q", h.m.focus)
	}
	h.key("right") // json
	if d.req.Body.Kind != core.BodyJSON {
		t.Errorf("kind = %q", d.req.Body.Kind)
	}
	h.mustContain("Body type: ‹ json ›", "Body •")
	h.key("tab")
	if h.m.focus != fContent {
		t.Fatalf("focus = %q", h.m.focus)
	}
	h.typeText(`{"a":`)
	h.key("enter")
	h.typeText(`1}`)
	if got := d.pull().Body.Raw; got != "{\"a\":\n1}" {
		t.Errorf("raw = %q", got)
	}
	// Pick a kind from the list.
	h.m.setFocus(fKind)
	h.key("enter")
	h.mustContain("Body type", "multipart", "graphql")
	for i := 0; i < 5; i++ { // none, json, xml, text, html, form
		h.key("down")
	}
	h.key("enter")
	if d.req.Body.Kind != core.BodyForm {
		t.Errorf("kind = %q", d.req.Body.Kind)
	}
	h.key("tab")
	h.typeText("user")
	h.key("enter")
	h.typeText("bob")
	if f := d.pull().Body; f.Kind != core.BodyForm || len(f.Form) != 1 || f.Form[0].Value != "bob" || f.Raw != "" {
		t.Errorf("body = %+v", f)
	}
	// The raw text is not lost when the kind changes and comes back.
	h.m.setFocus(fKind)
	h.key("left")
	h.key("left")
	h.key("left")
	h.key("left") // text, xml, json
	if d.req.Body.Kind != core.BodyJSON {
		t.Fatalf("kind = %q", d.req.Body.Kind)
	}
	if d.raw.Text() != "{\"a\":\n1}" {
		t.Errorf("raw text was lost: %q", d.raw.Text())
	}
	// Save and load again.
	h.key("ctrl+s")
	if b := h.node("API", "health").Req.Body; b.Kind != core.BodyJSON || b.Raw != "{\"a\":\n1}" || len(b.Form) != 0 {
		t.Errorf("saved body = %+v", b)
	}
}

func TestBodyKindPickerMouse(t *testing.T) {
	h := newHarness(t)
	d := h.open("API", "health")
	h.clickText("Body")
	h.clickZone("kind")
	h.clickText("graphql")
	if d.req.Body.Kind != core.BodyGraphQL {
		t.Fatalf("kind = %q", d.req.Body.Kind)
	}
	h.mustContain("Variables (JSON)")
	// Both editors take the focus in the ring.
	got := strings.Join(h.m.ring(), ",")
	if !strings.Contains(got, "content,content2") {
		t.Errorf("ring = %s", got)
	}
	h.clickZone("content")
	h.typeText("{ me }")
	h.clickZone("content2")
	if h.m.focus != fContent2 {
		t.Fatalf("focus = %q", h.m.focus)
	}
	h.typeText(`{"id":1}`)
	if b := d.pull().Body; b.Query != "{ me }" || b.Vars != `{"id":1}` {
		t.Errorf("body = %+v", b)
	}
	// Binary: a form with one field.
	h.m.setFocus(fKind)
	h.key("left")
	h.key("tab")
	h.typeText("/tmp/file.bin")
	if d.pull().Body.File != "/tmp/file.bin" || d.pull().Body.Kind != core.BodyBinary {
		t.Errorf("body = %+v", d.pull().Body)
	}
}

// ---------- auth ----------

func TestAuthForms(t *testing.T) {
	h := newHarness(t)
	d := h.open("API", "health")
	h.clickText("Auth")
	h.m.setFocus(fKind)
	h.key("enter")
	h.mustContain("Authentication", "bearer", "apikey", "digest")
	h.clickText("basic")
	h.mustContain("Username:", "Password:")
	h.key("tab")
	h.typeText("bob")
	h.key("enter")
	h.typeText("pw")
	h.mustContain("••")
	h.mustNotContain("pw  ")
	a := d.pull().Auth
	if a.Kind != core.AuthBasic || a.Username != "bob" || a.Password != "pw" {
		t.Errorf("auth = %+v", a)
	}
	// Switch to bearer and back: the old values stay.
	h.m.setFocus(fKind)
	h.key("right")
	if d.req.Auth.Kind != core.AuthBearer {
		t.Fatalf("kind = %q", d.req.Auth.Kind)
	}
	h.key("tab")
	h.typeText("tok")
	h.m.setFocus(fKind)
	h.key("left")
	if a := d.pull().Auth; a.Username != "bob" || a.Password != "pw" {
		t.Errorf("basic values were lost: %+v", a)
	}
	// API key with the choice field.
	h.m.setFocus(fKind)
	h.keys("right right") // bearer, apikey
	if d.req.Auth.Kind != core.AuthAPIKey {
		t.Fatalf("kind = %q", d.req.Auth.Kind)
	}
	h.key("tab")
	h.typeText("k")
	h.key("enter")
	h.typeText("v")
	h.key("enter")
	h.key("space") // choice: query
	if a := d.pull().Auth; a.Key != "k" || a.Value != "v" || a.In != "query" {
		t.Errorf("auth = %+v", a)
	}
	// Auth that is none shows a message and has no content field.
	h.m.setFocus(fKind)
	for i := 0; i < 8 && d.req.Auth.Kind != core.AuthNone; i++ {
		h.key("left")
	}
	if d.req.Auth.Kind != core.AuthNone {
		t.Fatalf("kind = %q", d.req.Auth.Kind)
	}
	h.mustContain("No authentication is sent.")
	if strings.Contains(strings.Join(h.m.ring(), ","), fContent) {
		t.Error("no content field without auth fields")
	}
	h.key("ctrl+s")
	if k := h.node("API", "health").Req.Auth.Kind; k != core.AuthNone {
		t.Errorf("saved kind = %q", k)
	}
}

// ---------- settings ----------

func TestSettingsForm(t *testing.T) {
	h := newHarness(t)
	d := h.open("API", "health")
	h.clickText("Settings")
	h.key("tab")
	h.mustContain("Timeout:", "Follow redirects:", "Max redirects:", "Verify TLS:", "‹ default ›")
	h.typeText("5s")
	h.key("down")
	h.key("space") // follow redirects: yes
	h.key("space") // no
	h.key("down")
	h.typeText("3")
	h.key("down")
	h.key("right") // verify TLS: yes
	h.key("right") // no
	s := d.pull().Settings
	if s.Timeout != "5s" || s.FollowRedirects == nil || *s.FollowRedirects || s.MaxRedirects != 3 || s.VerifyTLS == nil || *s.VerifyTLS {
		t.Errorf("settings = %+v", s)
	}
	h.key("ctrl+s")
	got := h.node("API", "health").Req.Settings
	if got.Timeout != "5s" || got.MaxRedirects != 3 || got.VerifyTLS == nil {
		t.Errorf("saved = %+v", got)
	}
}
