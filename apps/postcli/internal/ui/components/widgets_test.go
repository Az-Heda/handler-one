package components

import (
	"reflect"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"handler-one/apps/postcli/internal/core"
	"handler-one/apps/postcli/internal/ui/mouse"
	"handler-one/apps/postcli/internal/ui/theme"
)

var th = theme.Dark()

func typeInto(h func(k string), s string) {
	for _, r := range s {
		h(string(r))
	}
}

// ---------- KVTable ----------

func tableOf(rows ...core.KV) *KVTable {
	t := NewKVTable()
	t.SetRows(rows)
	return t
}

func press(t *KVTable, k string) bool { return t.HandleKey(key(k)) }

func TestKVTableTypeAndNavigate(t *testing.T) {
	tb := NewKVTable()
	// Type into the blank row: a row is created.
	typeInto(func(k string) { press(tb, k) }, "Accept")
	press(tb, "enter") // go to the value cell
	typeInto(func(k string) { press(tb, k) }, "json")
	press(tb, "enter") // next row, key cell
	typeInto(func(k string) { press(tb, k) }, "X")
	want := []core.KV{{Key: "Accept", Value: "json"}, {Key: "X"}}
	if !reflect.DeepEqual(tb.Rows, want) {
		t.Fatalf("rows = %+v", tb.Rows)
	}
	if r, c := tb.Selected(); r != 1 || c != colKey {
		t.Errorf("selected = %d,%d", r, c)
	}
	// There is always a blank row after the last one.
	press(tb, "down")
	if r, _ := tb.Selected(); r != 2 {
		t.Errorf("row = %d, want the blank row", r)
	}
	if press(tb, "down") {
		t.Error("down on the blank row must go to the parent")
	}
	// An empty cell on the blank row does not create a row.
	press(tb, "backspace")
	press(tb, "up")
	press(tb, "up")
	if press(tb, "up") {
		t.Error("up on the first row must go to the parent")
	}
	if len(tb.Rows) != 2 {
		t.Errorf("rows = %d", len(tb.Rows))
	}
}

func TestKVTableCellNavigationWithLeftRight(t *testing.T) {
	tb := tableOf(core.KV{Key: "ab", Value: "cd"})
	tb.Secret = true
	// Start: key cell, cursor at the end.
	press(tb, "left")
	press(tb, "left")
	if _, c := tb.Selected(); c != colKey {
		t.Fatalf("col = %d", c)
	}
	press(tb, "left") // at the start of the key: go to the check box
	if _, c := tb.Selected(); c != colCheck {
		t.Errorf("col = %d, want check", c)
	}
	if press(tb, "left") {
		t.Error("left on the check box must go to the parent")
	}
	press(tb, "right")
	press(tb, "end")
	press(tb, "right") // end of the key: value cell
	if _, c := tb.Selected(); c != colValue {
		t.Errorf("col = %d, want value", c)
	}
	press(tb, "end")
	press(tb, "right") // end of the value: secret column
	if _, c := tb.Selected(); c != colSec {
		t.Errorf("col = %d, want secret", c)
	}
	if press(tb, "right") {
		t.Error("right on the last column must go to the parent")
	}
	press(tb, "space")
	if !tb.Rows[0].Secret {
		t.Error("space on the secret column must toggle it")
	}
	press(tb, "left")
	if tb.ed.Mask != true {
		t.Error("the value of a secret row must be masked")
	}
}

func TestKVTableToggleAndDelete(t *testing.T) {
	tb := tableOf(core.KV{Key: "a", Value: "1"}, core.KV{Key: "b", Value: "2"})
	press(tb, "home")
	press(tb, "left") // check box
	press(tb, "space")
	if !tb.Rows[0].Disabled || tb.CountEnabled() != 1 {
		t.Errorf("rows = %+v", tb.Rows)
	}
	press(tb, "enter")
	if tb.Rows[0].Disabled {
		t.Error("enter on the check box must toggle it")
	}
	v := tb.Version
	press(tb, "ctrl+d")
	if len(tb.Rows) != 1 || tb.Rows[0].Key != "b" || tb.Version == v {
		t.Errorf("rows = %+v", tb.Rows)
	}
	press(tb, "ctrl+d")
	press(tb, "ctrl+d") // nothing to delete
	if len(tb.Rows) != 0 {
		t.Errorf("rows = %+v", tb.Rows)
	}
}

func TestKVTableCleanAndSetRows(t *testing.T) {
	tb := tableOf(core.KV{Key: "a"}, core.KV{}, core.KV{Value: "v"})
	if got := tb.Clean(); len(got) != 2 {
		t.Errorf("clean = %+v", got)
	}
	in := []core.KV{{Key: "x"}}
	tb.SetRows(in)
	tb.Rows[0].Key = "changed"
	if in[0].Key != "x" {
		t.Error("SetRows must copy the rows")
	}
}

func TestKVTableRenderAndMouse(t *testing.T) {
	tb := tableOf(core.KV{Key: "alpha", Value: "1"}, core.KV{Key: "beta", Value: "2", Disabled: true}, core.KV{Key: "gamma", Value: "{{v}}"})
	tb.Has = func(string) bool { return true }
	r := mouse.Rect{X: 10, Y: 5, W: 50, H: 6}
	out := tb.Render(r, true, th)
	rows := strings.Split(out, "\n")
	if len(rows) != 6 {
		t.Fatalf("rows = %d", len(rows))
	}
	for i, l := range rows {
		if w := ansi.StringWidth(l); w != 50 {
			t.Errorf("row %d width = %d", i, w)
		}
	}
	plain := ansi.Strip(out)
	for _, want := range []string{"Key", "Value", "[x]", "[ ]", "alpha", "beta", "×"} {
		if !strings.Contains(plain, want) {
			t.Errorf("output lacks %q:\n%s", want, plain)
		}
	}
	// Click on the check box of row 1 (screen y = 5 + 1 header + 1).
	tb.Click(10+1, 5+1+1)
	if tb.Rows[1].Disabled {
		t.Error("click on the check box must toggle it")
	}
	// Click on the value cell of row 0.
	tb.Click(10+30, 5+1)
	if r, c := tb.Selected(); r != 0 || c != colValue {
		t.Errorf("selected = %d,%d", r, c)
	}
	// Click on the key cell of the blank row.
	tb.Render(r2(r), true, th)
	tb.Click(10+5, 5+1+3)
	if r, c := tb.Selected(); r != 3 || c != colKey {
		t.Errorf("selected = %d,%d", r, c)
	}
	// Click on the delete mark of row 2.
	tb.Click(10+48, 5+1+2)
	if len(tb.Rows) != 2 || tb.Rows[1].Key != "beta" {
		t.Errorf("rows = %+v", tb.Rows)
	}
	// Click on the header does nothing.
	n := len(tb.Rows)
	tb.Click(10+48, 5)
	if len(tb.Rows) != n {
		t.Error("header click must do nothing")
	}
}

func r2(r mouse.Rect) mouse.Rect { return r }

func TestKVTableScrollKeepsSelectionVisible(t *testing.T) {
	var rows []core.KV
	for i := 0; i < 20; i++ {
		rows = append(rows, core.KV{Key: "k"})
	}
	tb := tableOf(rows...)
	r := mouse.Rect{X: 0, Y: 0, W: 40, H: 5}
	for i := 0; i < 10; i++ {
		press(tb, "down")
		tb.Render(r, true, th)
	}
	if tb.top != 10-3 {
		t.Errorf("top = %d", tb.top)
	}
	tb.Wheel(-100)
	if tb.top != 0 {
		t.Errorf("top = %d", tb.top)
	}
	tb.Wheel(100)
	if tb.top != 20 {
		t.Errorf("top = %d", tb.top)
	}
}

func TestKVTablePaste(t *testing.T) {
	tb := NewKVTable()
	tb.HandlePaste("Content-Type")
	if len(tb.Rows) != 1 || tb.Rows[0].Key != "Content-Type" {
		t.Errorf("rows = %+v", tb.Rows)
	}
}

// ---------- Form ----------

func TestFormEditing(t *testing.T) {
	f := NewForm()
	f.AddText("User", "bob", "", false)
	f.AddText("Pass", "", "secret", true)
	f.AddChoice("In", []string{"header", "query"}, "query")
	if f.Value(0) != "bob" || f.Value(2) != "query" {
		t.Fatalf("values: %q %q", f.Value(0), f.Value(2))
	}
	h := func(k string) { f.HandleKey(key(k)) }
	typeInto(h, "by")
	h("enter")
	typeInto(h, "pw")
	if f.Value(0) != "bobby" || f.Value(1) != "pw" || f.Selected() != 1 {
		t.Errorf("values: %q %q sel=%d", f.Value(0), f.Value(1), f.Selected())
	}
	h("down")
	v := f.Version
	h("space")
	if f.Value(2) != "header" || f.Version == v {
		t.Errorf("choice = %q", f.Value(2))
	}
	h("left")
	if f.Value(2) != "query" {
		t.Errorf("choice = %q", f.Value(2))
	}
	h("right")
	h("enter")
	if f.Value(2) != "query" {
		t.Errorf("choice = %q", f.Value(2))
	}
	if f.HandleKey(key("down")) {
		t.Error("down on the last field must go to the parent")
	}
	if f.HandleKey(key("x")) {
		t.Error("a letter on a choice field is not used")
	}
	h("up")
	h("up")
	if f.HandleKey(key("up")) {
		t.Error("up on the first field must go to the parent")
	}
	f.HandlePaste("!")
	if f.Value(0) != "bobby!" {
		t.Errorf("paste: %q", f.Value(0))
	}
}

func TestFormRenderAndClick(t *testing.T) {
	f := NewForm()
	f.AddText("Username", "", "name", false)
	f.AddText("Password", "pw", "", true)
	f.AddChoice("Send in", []string{"header", "query"}, "header")
	f.Note = "Note line"
	r := mouse.Rect{X: 4, Y: 3, W: 40, H: 6}
	out := f.Render(r, true, th)
	rows := strings.Split(out, "\n")
	if len(rows) != 6 {
		t.Fatalf("rows = %d", len(rows))
	}
	for i, l := range rows {
		if w := ansi.StringWidth(l); w != 40 && l != "" {
			t.Errorf("row %d width = %d", i, w)
		}
	}
	plain := ansi.Strip(out)
	if !strings.Contains(plain, "Username:") || !strings.Contains(plain, "name") || !strings.Contains(plain, "••") || !strings.Contains(plain, "‹ header ›") || !strings.Contains(plain, "Note line") {
		t.Errorf("output:\n%s", plain)
	}
	f.Click(4+20, 3+1)
	if f.Selected() != 1 {
		t.Errorf("selected = %d", f.Selected())
	}
	f.Click(4+20, 3+2) // click on the choice cycles it
	if f.Value(2) != "query" || f.Selected() != 2 {
		t.Errorf("choice = %q", f.Value(2))
	}
	f.Click(4, 3+9) // outside
	if f.Selected() != 2 {
		t.Error("click outside must do nothing")
	}
}

// ---------- Tabs ----------

func TestTabs(t *testing.T) {
	tb := &Tabs{Items: []TabItem{{Label: "Params"}, {Label: "Headers", Prefix: "●"}, {Label: "Body", Closable: true}}}
	r := mouse.Rect{X: 2, Y: 4, W: 60, H: 1}
	out := tb.Render(r, true, th)
	if w := ansi.StringWidth(out); w != 60 {
		t.Errorf("width = %d", w)
	}
	plain := ansi.Strip(out)
	if !strings.Contains(plain, "● Headers") || !strings.Contains(plain, "Body ×") {
		t.Errorf("output %q", plain)
	}
	idx, closeHit, ok := tb.Hit(2+2, 4)
	if !ok || idx != 0 || closeHit {
		t.Errorf("hit = %d %v %v", idx, closeHit, ok)
	}
	x := ansi.StringWidth(plain[:strings.Index(plain, "Headers")])
	if idx, _, ok := tb.Hit(2+x, 4); !ok || idx != 1 {
		t.Errorf("hit headers = %d %v", idx, ok)
	}
	cx := ansi.StringWidth(plain[:strings.Index(plain, "×")])
	if idx, closeHit, ok := tb.Hit(2+cx, 4); !ok || idx != 2 || !closeHit {
		t.Errorf("hit close = %d %v %v", idx, closeHit, ok)
	}
	if _, _, ok := tb.Hit(2+2, 5); ok {
		t.Error("another row must not hit")
	}
	if _, _, ok := tb.Hit(2+59, 4); ok {
		t.Error("empty space must not hit")
	}
	tb.Next()
	tb.Next()
	tb.Next()
	if tb.Active != 0 {
		t.Errorf("active = %d", tb.Active)
	}
	tb.Prev()
	if tb.Active != 2 {
		t.Errorf("active = %d", tb.Active)
	}
	// A narrow area cuts the tabs and does not overflow.
	out = tb.Render(mouse.Rect{X: 0, Y: 0, W: 14, H: 1}, false, th)
	if w := ansi.StringWidth(out); w != 14 {
		t.Errorf("narrow width = %d", w)
	}
}

// ---------- fuzzy ----------

func TestFuzzy(t *testing.T) {
	if _, ok := FuzzyScore("", "anything"); !ok {
		t.Error("empty pattern matches")
	}
	if _, ok := FuzzyScore("xyz", "list users"); ok {
		t.Error("no match expected")
	}
	if _, ok := FuzzyScore("usl", "list users"); ok {
		t.Error("order matters")
	}
	a, _ := FuzzyScore("lu", "List Users")
	b, _ := FuzzyScore("lu", "calculus")
	if a <= b {
		t.Errorf("word starts must score higher: %d vs %d", a, b)
	}
	c, _ := FuzzyScore("user", "get user")
	d, _ := FuzzyScore("user", "xuxsxexr thing")
	if c <= d {
		t.Errorf("consecutive letters must score higher: %d vs %d", c, d)
	}
	if _, ok := FuzzyScore("LIST", "list"); !ok {
		t.Error("case must be ignored")
	}
}

// ---------- modal ----------

func items(labels ...string) []PickerItem {
	var out []PickerItem
	for i, l := range labels {
		out = append(out, PickerItem{Label: l, Value: i})
	}
	return out
}

func TestPrompt(t *testing.T) {
	m := NewPrompt("rename", "Rename", "old")
	m.Err = "bad"
	h := func(k string) ModalResult { return m.HandleKey(key(k)) }
	h("backspace")
	if m.Err != "" {
		t.Error("typing must clear the error")
	}
	typeInto(func(k string) { h(k) }, "er")
	if m.Ed.Text() != "oler" {
		t.Errorf("text = %q", m.Ed.Text())
	}
	if h("enter") != ModalOK {
		t.Error("enter must accept")
	}
	if h("esc") != ModalCancel {
		t.Error("esc must cancel")
	}
	m.HandlePaste("!")
	if m.Ed.Text() != "oler!" {
		t.Errorf("paste: %q", m.Ed.Text())
	}
	box, rect := m.Render(80, 24, th)
	if !strings.Contains(ansi.Strip(box), "Rename") || rect.W == 0 || rect.Y < 0 {
		t.Errorf("render: %v\n%s", rect, ansi.Strip(box))
	}
	if h2 := len(strings.Split(box, "\n")); h2 != rect.H {
		t.Errorf("box height %d != rect %d", h2, rect.H)
	}
	if got := m.Click(0, 0); got != ModalCancel {
		t.Error("click outside must cancel")
	}
	if got := m.Click(rect.X+3, rect.Y+2); got != ModalNone {
		t.Error("click inside must not close")
	}
}

func TestConfirm(t *testing.T) {
	m := NewConfirm("del", "Delete", "Delete 'x' for ever?", "Yes", "No")
	m.Render(80, 24, th)
	if m.HandleKey(key("n")) != ModalOK || m.Choice() != 1 {
		t.Errorf("n: choice %d", m.Choice())
	}
	if m.HandleKey(key("Y")) != ModalOK || m.Choice() != 0 {
		t.Errorf("Y: choice %d", m.Choice())
	}
	m.HandleKey(key("right"))
	if m.Choice() != 1 {
		t.Errorf("right: %d", m.Choice())
	}
	m.HandleKey(key("left"))
	m.HandleKey(key("left"))
	if m.Choice() != 1 {
		t.Errorf("wrap: %d", m.Choice())
	}
	if m.HandleKey(key("space")) != ModalOK || m.Choice() != 1 {
		t.Error("space accepts the selected button")
	}
	if m.HandleKey(key("enter")) != ModalOK || m.Choice() != 0 {
		t.Error("enter accepts the first button")
	}
	if m.HandleKey(key("q")) != ModalNone {
		t.Error("another key does nothing")
	}
	// Mouse: click the second button.
	m.Render(80, 24, th)
	b := m.btnRects[1]
	if m.Click(b.X+1, b.Y) != ModalOK || m.Choice() != 1 {
		t.Errorf("click: choice %d", m.Choice())
	}
	if m.Click(m.outer.X+1, m.outer.Y+1) != ModalNone {
		t.Error("click on the text does nothing")
	}
}

func TestPickerKeyboardAndFilter(t *testing.T) {
	m := NewPicker("p", "Pick", items("alpha", "beta", "gamma", "delta"), true)
	if m.Count() != 4 {
		t.Fatalf("count = %d", m.Count())
	}
	m.HandleKey(key("down"))
	m.HandleKey(key("down"))
	if it, _ := m.Chosen(); it.Label != "gamma" {
		t.Errorf("chosen = %q", it.Label)
	}
	m.HandleKey(key("up"))
	m.HandleKey(key("end"))
	if it, _ := m.Chosen(); it.Label != "delta" {
		t.Errorf("end = %q", it.Label)
	}
	m.HandleKey(key("home"))
	typeInto(func(k string) { m.HandleKey(key(k)) }, "ta")
	if m.Count() != 2 { // beta, delta
		t.Errorf("filtered count = %d", m.Count())
	}
	if m.HandleKey(key("enter")) != ModalOK {
		t.Error("enter must accept")
	}
	typeInto(func(k string) { m.HandleKey(key(k)) }, "zzz")
	if m.Count() != 0 {
		t.Errorf("count = %d", m.Count())
	}
	if m.HandleKey(key("enter")) != ModalNone {
		t.Error("enter with no match must not accept")
	}
	if _, ok := m.Chosen(); ok {
		t.Error("nothing chosen")
	}
	m.HandlePaste("")
	if m.HandleKey(key("esc")) != ModalCancel {
		t.Error("esc cancels")
	}
	// Not filterable: letters do nothing.
	np := NewPicker("p", "Pick", items("a", "b"), false)
	np.HandleKey(key("b"))
	if np.Count() != 2 {
		t.Error("a list without filter must ignore letters")
	}
}

func TestPickerMouse(t *testing.T) {
	m := NewPicker("p", "Pick", items("one", "two", "three"), false)
	box, rect := m.Render(80, 24, th)
	if !strings.Contains(ansi.Strip(box), "three") {
		t.Fatal("items missing")
	}
	if m.Click(m.listRect.X+1, m.listRect.Y+2) != ModalOK {
		t.Fatal("click on an item must accept")
	}
	if it, _ := m.Chosen(); it.Label != "three" {
		t.Errorf("chosen = %q", it.Label)
	}
	m.Wheel(-5)
	if it, _ := m.Chosen(); it.Label != "one" {
		t.Errorf("wheel up = %q", it.Label)
	}
	m.Wheel(1)
	if it, _ := m.Chosen(); it.Label != "two" {
		t.Errorf("wheel down = %q", it.Label)
	}
	if m.Click(rect.X+1, rect.Y) != ModalNone {
		t.Error("click on the title does nothing")
	}
	if m.Click(rect.X+rect.W+3, rect.Y) != ModalCancel {
		t.Error("click outside cancels")
	}
}

func TestPickerManyItemsScrollsAndRenders(t *testing.T) {
	var labels []string
	for i := 0; i < 50; i++ {
		labels = append(labels, "item "+itoa(i))
	}
	m := NewPicker("p", "Pick", items(labels...), true)
	for i := 0; i < 30; i++ {
		m.HandleKey(key("down"))
	}
	box, rect := m.Render(100, 30, th)
	plain := ansi.Strip(box)
	if !strings.Contains(plain, "item 30") || strings.Contains(plain, "item 0 ") {
		t.Errorf("window does not follow the selection:\n%s", plain)
	}
	if got := len(strings.Split(box, "\n")); got != rect.H {
		t.Errorf("height %d != %d", got, rect.H)
	}
	// Small terminal: the box must fit.
	_, rect = m.Render(30, 12, th)
	if rect.Y+rect.H > 12 || rect.X < 0 || rect.X+rect.W > 30 {
		t.Errorf("box %v does not fit in 30x12", rect)
	}
}

func TestOverlay(t *testing.T) {
	base := strings.Join([]string{"aaaaaaaaaa", "bbbbbbbbbb", "cccccccccc"}, "\n")
	got := ansi.Strip(Overlay(base, "XX\nYY", 3, 1))
	want := "aaaaaaaaaa\nbbbXXbbbbb\ncccYYccccc"
	if got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
	// A box outside of the screen does not crash.
	_ = Overlay(base, "ZZ", 8, 5)
	if got := ansi.Strip(Overlay(base, "ZZZZ", 8, 0)); !strings.HasPrefix(got, "aaaaaaaaZZZZ") {
		t.Errorf("box over the edge: %q", got)
	}
}

// ---------- body formatting and viewer ----------

func TestPrettyBody(t *testing.T) {
	lines, kind := PrettyBody("application/json", []byte(`{"a":1,"b":[true,null]}`))
	if kind != BodyJSONKind || len(lines) != 7 || lines[1] != `  "a": 1,` {
		t.Errorf("json: %v %v", kind, lines)
	}
	// JSON without a content type is detected.
	if _, kind := PrettyBody("text/plain", []byte(` [1,2] `)); kind != BodyJSONKind {
		t.Errorf("detect json: %v", kind)
	}
	// Broken JSON stays as it is.
	lines, kind = PrettyBody("application/json", []byte(`{"a":`))
	if kind != BodyPlain || len(lines) != 1 || lines[0] != `{"a":` {
		t.Errorf("broken json: %v %v", kind, lines)
	}
	lines, kind = PrettyBody("application/xml", []byte(`<a><b>x</b></a>`))
	if kind != BodyMarkupKind || len(lines) < 3 || !strings.HasPrefix(lines[1], "  <b>") {
		t.Errorf("xml: %v %v", kind, lines)
	}
	lines, kind = PrettyBody("text/html", []byte("<p>hi</p>\r\n\t<b>x</b>\n"))
	if kind != BodyMarkupKind || len(lines) != 2 || lines[1] != "    <b>x</b>" {
		t.Errorf("html: %v %q", kind, lines)
	}
	lines, kind = PrettyBody("application/octet-stream", []byte{0x89, 'P', 0, 1})
	if kind != BodyBinaryKind || !strings.Contains(lines[0], "binary data, 4 bytes") {
		t.Errorf("binary: %v %v", kind, lines)
	}
	if lines, _ := PrettyBody("", nil); lines != nil {
		t.Errorf("empty: %v", lines)
	}
}

func TestColorFunctionsKeepText(t *testing.T) {
	cases := map[string]ColorFunc{
		`  "name": "bob", "n": -1.5e3, "ok": true, "x": null, "esc": "a\"b"`: ColorJSON,
		`<a href="x">text</a> <br/>`:                                         ColorMarkup,
		`Content-Type: text/plain`:                                           ColorHeader,
		`plain`:                                                              ColorPlain,
		`<unclosed`:                                                          ColorMarkup,
		`{"a": "unterminated`:                                                ColorJSON,
	}
	for in, f := range cases {
		if got := ansi.Strip(f(in, th)); got != in {
			t.Errorf("text changed:\n got %q\nwant %q", got, in)
		}
	}
	// Keys and values use different colors.
	out := ColorJSON(`"k": "v"`, th)
	if out == ColorPlain(`"k": "v"`, th) {
		t.Error("JSON must be colored")
	}
}

func TestViewer(t *testing.T) {
	v := &Viewer{}
	var lines []string
	for i := 0; i < 20; i++ {
		lines = append(lines, "line "+itoa(i)+strings.Repeat("-", 30))
	}
	v.SetLines(lines, nil)
	r := mouse.Rect{X: 0, Y: 0, W: 12, H: 5}
	out := v.Render(r, th)
	rows := strings.Split(out, "\n")
	if len(rows) != 5 {
		t.Fatalf("rows = %d", len(rows))
	}
	for i, l := range rows {
		if ansi.StringWidth(l) != 12 {
			t.Errorf("row %d width %d", i, ansi.StringWidth(l))
		}
	}
	v.Scroll(3, 0)
	if v.Top() != 3 {
		t.Errorf("top = %d", v.Top())
	}
	v.Scroll(100, 0)
	if v.Top() != 15 {
		t.Errorf("top = %d, want 15", v.Top())
	}
	v.Scroll(-100, 0)
	v.Scroll(0, 6)
	if !strings.HasPrefix(ansi.Strip(v.Render(r, th)), "------") {
		t.Errorf("horizontal scroll: %q", ansi.Strip(v.Render(r, th)))
	}
	v.Bottom()
	if v.Top() != 15 {
		t.Errorf("bottom = %d", v.Top())
	}
	v.SetLines(nil, nil)
	if got := v.Render(r, th); strings.Count(got, "\n") != 4 {
		t.Error("empty viewer must still fill the rectangle")
	}
	if v.Render(mouse.Rect{}, th) != "" {
		t.Error("empty rect must give an empty string")
	}
}

func TestBodyOptions(t *testing.T) {
	json := []byte(`{"a":1,"b":[1,2]}`)
	lines, kind := PrettyBodyWith("application/json", json, BodyOptions{AutoFormat: true})
	if len(lines) < 5 || kind != BodyJSONKind {
		t.Errorf("formatted = %q", lines)
	}
	lines, kind = PrettyBodyWith("application/json", json, BodyOptions{})
	if len(lines) != 1 || kind != BodyJSONKind {
		t.Errorf("raw = %q", lines)
	}
	bin := append([]byte("hello"), 0, 1, 2, 0xff)
	lines, _ = PrettyBodyWith("application/octet-stream", bin, BodyOptions{})
	if len(lines) != 1 || !strings.Contains(lines[0], "binary data") {
		t.Errorf("placeholder = %q", lines)
	}
	lines, _ = PrettyBodyWith("application/octet-stream", bin, BodyOptions{Hex: true})
	if len(lines) != 1 || !strings.HasPrefix(lines[0], "00000000  68 65 6c 6c 6f 00 01 02  ff") || !strings.HasSuffix(lines[0], "|hello....|") {
		t.Errorf("hex = %q", lines)
	}
	if got := HexDump(make([]byte, maxHexBytes+10)); !strings.Contains(got[len(got)-1], "first") {
		t.Errorf("cut = %q", got[len(got)-1])
	}
}
