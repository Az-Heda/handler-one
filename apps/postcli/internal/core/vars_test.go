package core

import (
	"reflect"
	"regexp"
	"testing"
	"time"
)

func TestFindVars(t *testing.T) {
	got := FindVars("a {{x}} b {{ y.z }} {{}} {x}")
	want := []VarSpan{{2, 7, "x"}, {10, 19, "y.z"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestResolve(t *testing.T) {
	r := Resolver{Scopes: []Scope{
		{"host": "local.test", "a": "1"},
		{"host": "other", "b": "{{a}}2", "loop": "{{loop}}"},
	}}
	tests := []struct {
		in, want string
		missing  []string
	}{
		{"https://{{host}}/x", "https://local.test/x", nil},
		{"{{b}}", "12", nil}, // nested
		{"{{nope}} {{nope}} {{a}}", "{{nope}} {{nope}} 1", []string{"nope"}}, // missing once
		{"{{ a }}", "1", nil}, // spaces
		{"no vars", "no vars", nil},
	}
	for _, tt := range tests {
		got, miss := r.Resolve(tt.in)
		if got != tt.want || !reflect.DeepEqual(miss, tt.missing) {
			t.Errorf("Resolve(%q) = %q, %v; want %q, %v", tt.in, got, miss, tt.want, tt.missing)
		}
	}
	// A self reference must end. It must not loop for ever.
	if got, _ := r.Resolve("{{loop}}"); got != "{{loop}}" {
		t.Errorf("loop: got %q", got)
	}
}

func TestDynamicVariables(t *testing.T) {
	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	r := Resolver{Now: func() time.Time { return now }}
	if got, _ := r.Resolve("{{$timestamp}}"); got != "1767323045" {
		t.Errorf("timestamp = %q", got)
	}
	if got, _ := r.Resolve("{{$isoTimestamp}}"); got != "2026-01-02T03:04:05Z" {
		t.Errorf("iso = %q", got)
	}
	uuid, _ := r.Resolve("{{$uuid}}")
	if !regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`).MatchString(uuid) {
		t.Errorf("uuid = %q", uuid)
	}
	if n, _ := r.Resolve("{{$randomInt}}"); n == "" || n == "{{$randomInt}}" {
		t.Errorf("randomInt = %q", n)
	}
	if r.Has("$nope") {
		t.Error("unknown dynamic variable must not resolve")
	}
	if !r.Has("$uuid") {
		t.Error("$uuid must resolve")
	}
}

func TestScopeFromKV(t *testing.T) {
	s := ScopeFromKV(
		[]KV{{Key: "a", Value: "1"}, {Key: "b", Value: "2", Disabled: true}, {Key: "", Value: "x"}},
		[]KV{{Key: "a", Value: "3"}},
	)
	if !reflect.DeepEqual(s, Scope{"a": "3"}) {
		t.Errorf("got %v", s)
	}
}
