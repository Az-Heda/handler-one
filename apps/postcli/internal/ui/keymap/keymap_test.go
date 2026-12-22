package keymap

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

func TestDefaultsAreValid(t *testing.T) {
	m := Default() // panics on a duplicate default
	if len(m.Actions()) < 40 {
		t.Errorf("only %d actions", len(m.Actions()))
	}
	for _, a := range m.Actions() {
		if m.Describe(a) == "" {
			t.Errorf("action %q has no description", a)
		}
	}
}

// The default keys must equal the strings that Bubble Tea produces.
func TestDefaultKeysMatchBubbleTeaStrings(t *testing.T) {
	m := Default()
	tests := []struct {
		msg    tea.KeyPressMsg
		scopes []string
		want   Action
	}{
		{tea.KeyPressMsg{Code: 'q', Mod: tea.ModCtrl}, nil, Quit},
		{tea.KeyPressMsg{Code: tea.KeyTab}, []string{"url"}, FocusNext},
		{tea.KeyPressMsg{Code: tea.KeyTab, Mod: tea.ModShift}, nil, FocusPrev},
		{tea.KeyPressMsg{Code: '1', Mod: tea.ModAlt}, nil, FocusSidebar},
		{tea.KeyPressMsg{Code: 'b', Mod: tea.ModCtrl}, nil, ToggleSidebar},
		{tea.KeyPressMsg{Code: tea.KeyRight, Mod: tea.ModCtrl}, nil, GrowSidebar},
		{tea.KeyPressMsg{Code: tea.KeyUp, Mod: tea.ModCtrl}, nil, ShrinkRequest},
		{tea.KeyPressMsg{Code: tea.KeyUp}, []string{"sidebar", ScopeNonText}, NavUp},
		{tea.KeyPressMsg{Code: tea.KeyPgUp}, []string{ScopeNonText}, NavPgUp},
		{tea.KeyPressMsg{Code: tea.KeyPgDown}, []string{ScopeNonText}, NavPgDown},
		{tea.KeyPressMsg{Code: 'r', Mod: tea.ModCtrl}, nil, Send},
		{tea.KeyPressMsg{Code: tea.KeyEnter}, []string{"url"}, Send},
		{tea.KeyPressMsg{Code: tea.KeyEnter}, []string{"sidebar", ScopeNonText}, NavSelect},
		{tea.KeyPressMsg{Code: tea.KeyEscape}, nil, Cancel},
		{tea.KeyPressMsg{Code: 'n', Text: "n"}, []string{"sidebar", ScopeNonText}, TreeNewRequest},
		{tea.KeyPressMsg{Code: 'n', Text: "N", ShiftedCode: 'N', Mod: tea.ModShift}, []string{"sidebar", ScopeNonText}, TreeNewFolder},
		{tea.KeyPressMsg{Code: tea.KeyUp, Mod: tea.ModAlt}, []string{"sidebar", ScopeNonText}, TreeMoveUp},
		{tea.KeyPressMsg{Code: '/', Text: "/"}, []string{ScopeNonText}, Search},
		{tea.KeyPressMsg{Code: tea.KeyLeft, Mod: tea.ModShift}, []string{"doctabs", ScopeNonText}, MoveDocLeft},
		{tea.KeyPressMsg{Code: tea.KeyF2}, []string{"sidebar", ScopeNonText}, TreeRename},
		{tea.KeyPressMsg{Code: tea.KeySpace, Text: " "}, []string{"sidebar", ScopeNonText}, NavSelect},
	}
	for _, tt := range tests {
		got, ok := m.Match(tt.msg.String(), tt.scopes...)
		if !ok || got != tt.want {
			t.Errorf("key %q scopes %v: got %q (ok=%v), want %q", tt.msg.String(), tt.scopes, got, ok, tt.want)
		}
	}
}

func TestScopesLimitBindings(t *testing.T) {
	m := Default()
	// A plain letter must not match when the focus is a text field.
	if a, ok := m.Match("n", "url"); ok {
		t.Errorf("n in a text field matched %q", a)
	}
	if a, ok := m.Match("j", "url"); ok {
		t.Errorf("j in a text field matched %q", a)
	}
	// A sidebar key must not match in another place.
	if a, ok := m.Match("n", "respbody", ScopeNonText); ok {
		t.Errorf("n in the response matched %q", a)
	}
	// The more specific scope wins.
	if a, _ := m.Match("enter", "send", ScopeNonText); a != Send {
		t.Errorf("enter on send = %q", a)
	}
	if a, _ := m.Match("enter", "method", ScopeNonText); a != SelectMethod {
		t.Errorf("enter on method = %q", a)
	}
	// Global keys work everywhere.
	if a, _ := m.Match("ctrl+q", "url"); a != Quit {
		t.Errorf("quit = %q", a)
	}
}

func TestOverride(t *testing.T) {
	m := Default()
	if err := m.Override(map[string][]string{"quit": {" Ctrl+X "}, "tree_new_request": {"sidebar:a"}}); err != nil {
		t.Fatal(err)
	}
	if a, ok := m.Match("ctrl+x"); !ok || a != Quit {
		t.Errorf("ctrl+x: got %q, %v", a, ok)
	}
	if _, ok := m.Match("ctrl+q"); ok {
		t.Error("ctrl+q must not match after override")
	}
	if a, ok := m.Match("a", "sidebar", ScopeNonText); !ok || a != TreeNewRequest {
		t.Errorf("a: got %q, %v", a, ok)
	}
	if got := m.Keys(TreeNewRequest); len(got) != 1 || got[0] != "sidebar:a" {
		t.Errorf("Keys = %v", got)
	}
	if m.FirstKey(TreeNewRequest) != "a" {
		t.Errorf("FirstKey = %q", m.FirstKey(TreeNewRequest))
	}
}

func TestOverrideErrors(t *testing.T) {
	tests := []struct {
		name string
		in   map[string][]string
		want string
	}{
		{"unknown action", map[string][]string{"fly": {"f"}}, "unknown action"},
		{"empty key", map[string][]string{"quit": {" "}}, "empty key"},
		{"empty key after scope", map[string][]string{"quit": {"sidebar:"}}, "empty key"},
		{"conflict global", map[string][]string{"quit": {"tab"}}, "bound to both"},
		{"conflict in scope", map[string][]string{"tree_delete": {"sidebar:n"}}, "bound to both"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := Default()
			err := m.Override(tt.in)
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("error = %v, want it to contain %q", err, tt.want)
			}
			if a, ok := m.Match("ctrl+q"); !ok || a != Quit {
				t.Error("map changed after a failed override")
			}
		})
	}
	// The same key in two different scopes is allowed.
	m := Default()
	if err := m.Override(map[string][]string{"tree_delete": {"respbody:n"}}); err != nil {
		t.Errorf("same key in another scope must be allowed: %v", err)
	}
}

func TestOverrideEmptyListUnbinds(t *testing.T) {
	m := Default()
	if err := m.Override(map[string][]string{"quit": {}}); err != nil {
		t.Fatal(err)
	}
	if _, ok := m.Match("ctrl+q"); ok {
		t.Error("ctrl+q must be unbound")
	}
	if m.FirstKey(Quit) != "" {
		t.Error("FirstKey must be empty")
	}
}

func TestLoadFile(t *testing.T) {
	dir := t.TempDir()
	good := filepath.Join(dir, "keys.yaml")
	if err := os.WriteFile(good, []byte("keys:\n  toggle_sidebar: [\"f2\"]\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	m, err := LoadFile(good)
	if err != nil {
		t.Fatal(err)
	}
	if a, ok := m.Match("f2"); !ok || a != ToggleSidebar {
		t.Errorf("f2: got %q, %v", a, ok)
	}
	bad := filepath.Join(dir, "bad.yaml")
	if err := os.WriteFile(bad, []byte("keys:\n  nope: [\"x\"]\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadFile(bad); err == nil || !strings.Contains(err.Error(), "bad.yaml") {
		t.Errorf("error must name the file, got %v", err)
	}
	if _, err := LoadFile(filepath.Join(dir, "missing.yaml")); err == nil {
		t.Error("missing file must return an error")
	}
}

func TestChordsAndPresets(t *testing.T) {
	m, err := New("emacs", nil)
	if err != nil {
		t.Fatal(err)
	}
	if a, ok := m.Match("ctrl+x ctrl+s"); !ok || a != Save {
		t.Errorf("chord = %q, %v", a, ok)
	}
	if !m.HasPrefix("ctrl+x") || m.HasPrefix("ctrl+y") {
		t.Error("HasPrefix")
	}
	if a, ok := m.Match("ctrl+n", ScopeNonText); !ok || a != NavDown {
		t.Errorf("ctrl+n in nontext = %q", a)
	}
	v, err := New("vim", map[string][]string{"send": {"ctrl+j"}})
	if err != nil {
		t.Fatal(err)
	}
	if a, ok := v.Match("Z Z", ScopeNonText); !ok || a != Quit {
		t.Errorf("ZZ = %q, %v", a, ok)
	}
	if a, ok := v.Match("ctrl+j"); !ok || a != Send {
		t.Errorf("override = %q", a)
	}
	if _, err := New("nope", nil); err == nil {
		t.Error("unknown preset must fail")
	}
	if _, err := New("", map[string][]string{"nothing": {"x"}}); err == nil {
		t.Error("unknown action must fail")
	}
}

func TestKeysDocIsUpToDate(t *testing.T) {
	var b strings.Builder
	b.WriteString("| Action | Keys | Description |\n|---|---|---|\n")
	m := Default()
	for _, a := range m.Actions() {
		keys := m.Keys(a)
		parts := make([]string, len(keys))
		for i, k := range keys {
			parts[i] = "`" + k + "`"
		}
		fmt.Fprintf(&b, "| `%s` | %s | %s |\n", a, strings.Join(parts, " "), m.Describe(a))
	}
	path := filepath.Join("..", "..", "..", "docs", "keys.md")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("docs/keys.md is missing: %v", err)
	}
	doc := string(data)
	i, j := strings.Index(doc, "<!-- actions:start -->"), strings.Index(doc, "<!-- actions:end -->")
	if i < 0 || j < i {
		t.Fatal("docs/keys.md needs the lines <!-- actions:start --> and <!-- actions:end -->")
	}
	want := doc[:i+len("<!-- actions:start -->")] + "\n" + b.String() + doc[j:]
	if os.Getenv("POSTCLI_UPDATE_DOCS") != "" {
		if err := os.WriteFile(path, []byte(want), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	if doc != want {
		t.Error("docs/keys.md is not up to date. Run the test with POSTCLI_UPDATE_DOCS=1")
	}
	for _, p := range Presets() {
		if !strings.Contains(doc, "`"+p.Name+"`") {
			t.Errorf("preset %s is not documented", p.Name)
		}
	}
}
