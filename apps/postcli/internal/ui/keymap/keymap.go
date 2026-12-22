// Package keymap maps key strings to named actions.
// Views and the app use action names. They never use key strings.
//
// A binding can have a scope. A scope limits the binding to one focus target:
//
//	"ctrl+q"       global binding, always active
//	"nontext:/"    active when the focus is not on a text field
//	"sidebar:n"    active when the sidebar has the focus
//
// The scopes are the focus IDs, plus "nontext" and "global". Text fields use only
// the global bindings, so a plain letter key can never block typing.
package keymap

import (
	"fmt"
	"os"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

// Action is the name of a user action.
type Action string

// Scopes.
const (
	ScopeGlobal  = "global"
	ScopeNonText = "nontext"
)

// Binding is a key with its scope.
type Binding struct{ Key, Scope string }

// String returns the text form: "key" for global, "scope:key" for the others.
func (b Binding) String() string {
	if b.Scope == ScopeGlobal || b.Scope == "" {
		return b.Key
	}
	return b.Scope + ":" + b.Key
}

// Map holds the bindings.
type Map struct {
	bind  map[Action][]Binding
	desc  map[Action]string
	order []Action
}

// Default returns a map with the default bindings.
func Default() *Map {
	m := &Map{bind: map[Action][]Binding{}, desc: map[Action]string{}}
	for _, d := range defaults {
		for _, k := range d.Keys {
			b, err := parseBinding(k)
			if err != nil {
				panic(err) // a wrong default is a programming error
			}
			m.bind[d.Action] = append(m.bind[d.Action], b)
		}
		m.desc[d.Action] = d.Desc
		m.order = append(m.order, d.Action)
	}
	if err := m.check(m.bind); err != nil {
		panic(err)
	}
	return m
}

// Actions returns all action names in a fixed order.
func (m *Map) Actions() []Action { return append([]Action(nil), m.order...) }

// Keys returns the bindings of an action in text form ("key" or "scope:key").
func (m *Map) Keys(a Action) []string {
	var out []string
	for _, b := range m.bind[a] {
		out = append(out, b.String())
	}
	return out
}

// Describe returns the short description of an action.
func (m *Map) Describe(a Action) string { return m.desc[a] }

// FirstKey returns the key of the first binding of an action, without the scope, or an empty string.
func (m *Map) FirstKey(a Action) string {
	if b := m.bind[a]; len(b) > 0 {
		return b[0].Key
	}
	return ""
}

// Match returns the action bound to a key string such as "ctrl+q".
// scopes lists the active scopes. An earlier scope has priority over a later scope.
// The global scope is always active, as the last scope.
func (m *Map) Match(key string, scopes ...string) (Action, bool) {
	key = normalize(key)
	for _, sc := range append(append([]string(nil), scopes...), ScopeGlobal) {
		for _, a := range m.order {
			for _, b := range m.bind[a] {
				if b.Key == key && b.Scope == sc {
					return a, true
				}
			}
		}
	}
	return "", false
}

// Override replaces the bindings of the listed actions. An empty list removes all bindings of an action.
// It returns an error for an unknown action or when two actions use the same key in the same scope.
// On error the map does not change.
func (m *Map) Override(overrides map[string][]string) error {
	next := make(map[Action][]Binding, len(m.bind))
	for a, b := range m.bind {
		next[a] = b
	}
	names := make([]string, 0, len(overrides))
	for name := range overrides {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		a := Action(name)
		if _, ok := m.bind[a]; !ok {
			return fmt.Errorf("unknown action %q", name)
		}
		var list []Binding
		for _, k := range overrides[name] {
			b, err := parseBinding(k)
			if err != nil {
				return fmt.Errorf("action %q: %w", name, err)
			}
			list = append(list, b)
		}
		next[a] = list
	}
	if err := m.check(next); err != nil {
		return err
	}
	m.bind = next
	return nil
}

func (m *Map) check(bind map[Action][]Binding) error {
	seen := map[Binding]Action{}
	for _, a := range m.order {
		for _, b := range bind[a] {
			if other, dup := seen[b]; dup && other != a {
				return fmt.Errorf("key %q is bound to both %q and %q", b.String(), other, a)
			}
			seen[b] = a
		}
	}
	return nil
}

var knownScopes = map[string]bool{
	ScopeGlobal: true, ScopeNonText: true,
	"sidebar": true, "doctabs": true, "method": true, "url": true, "send": true,
	"reqtabs": true, "kind": true, "content": true, "resptabs": true, "respbody": true,
}

// parseBinding reads "key" or "scope:key".
func parseBinding(s string) (Binding, error) {
	s = normalize(s)
	if s == "" {
		return Binding{}, fmt.Errorf("empty key")
	}
	if i := strings.Index(s, ":"); i > 0 && knownScopes[s[:i]] {
		scope, key := s[:i], s[i+1:]
		if key == "" {
			return Binding{}, fmt.Errorf("empty key in %q", s)
		}
		return Binding{Key: key, Scope: scope}, nil
	}
	return Binding{Key: s, Scope: ScopeGlobal}, nil
}

// file is the YAML layout of a key file.
type file struct {
	Keys map[string][]string `yaml:"keys"`
}

// LoadFile reads a YAML key file and applies it on top of the defaults.
//
//	keys:
//	  quit: ["ctrl+q"]
//	  tree_new_request: ["sidebar:n", "sidebar:a"]
func LoadFile(path string) (*Map, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var f file
	if err := yaml.Unmarshal(data, &f); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	m := Default()
	if err := m.Override(f.Keys); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return m, nil
}

func normalize(k string) string {
	k = strings.TrimSpace(k)
	scope := ""
	if i := strings.Index(k, ":"); i > 0 && knownScopes[strings.ToLower(k[:i])] {
		scope, k = strings.ToLower(k[:i])+":", k[i+1:]
	}
	// A chord has several keys separated by spaces, for example "ctrl+x ctrl+s".
	words := strings.Fields(k)
	for i, w := range words {
		// A single character without a modifier keeps its case (n and N are different keys).
		if len([]rune(w)) > 1 {
			words[i] = strings.ToLower(w)
		}
	}
	return scope + strings.Join(words, " ")
}

// HasPrefix reports whether a binding in the active scopes starts with the keys of seq and has more keys.
// The app uses it to wait for the next key of a chord.
func (m *Map) HasPrefix(seq string, scopes ...string) bool {
	seq = normalize(seq) + " "
	for _, sc := range append(append([]string(nil), scopes...), ScopeGlobal) {
		for _, a := range m.order {
			for _, b := range m.bind[a] {
				if b.Scope == sc && strings.HasPrefix(b.Key, seq) {
					return true
				}
			}
		}
	}
	return false
}
