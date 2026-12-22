package core

import (
	"crypto/rand"
	"fmt"
	"math/big"
	"regexp"
	"strconv"
	"strings"
	"time"
)

var varPattern = regexp.MustCompile(`\{\{\s*([^{}\s]+)\s*\}\}`)

// VarSpan is the position of a {{name}} reference in a string (byte offsets).
type VarSpan struct {
	Start, End int
	Name       string
}

// FindVars returns all variable references in s.
func FindVars(s string) []VarSpan {
	var out []VarSpan
	for _, m := range varPattern.FindAllStringSubmatchIndex(s, -1) {
		out = append(out, VarSpan{Start: m[0], End: m[1], Name: s[m[2]:m[3]]})
	}
	return out
}

// Scope is a set of variables. Earlier scopes win over later scopes.
type Scope map[string]string

// Resolver resolves variables from a list of scopes and from dynamic variables.
type Resolver struct {
	Scopes []Scope
	Now    func() time.Time // for tests
}

// Has reports whether a variable name can be resolved.
func (r Resolver) Has(name string) bool {
	_, ok := r.lookup(name)
	return ok
}

func (r Resolver) lookup(name string) (string, bool) {
	if strings.HasPrefix(name, "$") {
		return r.dynamic(name)
	}
	for _, s := range r.Scopes {
		if v, ok := s[name]; ok {
			return v, true
		}
	}
	return "", false
}

// Resolve replaces each {{name}} with its value. Variable values can contain
// other variables. Resolve expands them up to 5 levels. It returns the names
// that it could not resolve. Those references stay unchanged in the text.
func (r Resolver) Resolve(s string) (string, []string) {
	var missing []string
	seen := map[string]bool{}
	out := s
	for depth := 0; depth < 5; depth++ {
		changed := false
		out = varPattern.ReplaceAllStringFunc(out, func(m string) string {
			name := varPattern.FindStringSubmatch(m)[1]
			v, ok := r.lookup(name)
			if !ok {
				if !seen[name] {
					seen[name] = true
					missing = append(missing, name)
				}
				return m
			}
			changed = true
			return v
		})
		if !changed {
			break
		}
	}
	return out, missing
}

func (r Resolver) dynamic(name string) (string, bool) {
	now := time.Now
	if r.Now != nil {
		now = r.Now
	}
	switch name {
	case "$uuid":
		return newUUID(), true
	case "$timestamp":
		return strconv.FormatInt(now().Unix(), 10), true
	case "$isoTimestamp":
		return now().UTC().Format(time.RFC3339), true
	case "$randomInt":
		n, err := rand.Int(rand.Reader, big.NewInt(1000))
		if err != nil {
			return "0", true
		}
		return n.String(), true
	}
	return "", false
}

// DynamicNames lists the dynamic variables.
var DynamicNames = []string{"$uuid", "$timestamp", "$isoTimestamp", "$randomInt"}

func newUUID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "00000000-0000-4000-8000-000000000000"
	}
	b[6] = b[6]&0x0f | 0x40
	b[8] = b[8]&0x3f | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:])
}

// ScopeFromKV builds a scope from enabled rows. A later row with the same key wins.
func ScopeFromKV(rows ...[]KV) Scope {
	s := Scope{}
	for _, list := range rows {
		for _, kv := range list {
			if kv.Enabled() && kv.Key != "" {
				s[kv.Key] = kv.Value
			}
		}
	}
	return s
}
