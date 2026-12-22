package config

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

//go:embed schema.json
var schemaJSON []byte

// SchemaJSON returns the JSON Schema of the configuration file.
func SchemaJSON() []byte { return append([]byte(nil), schemaJSON...) }

// Schema is the part of JSON Schema that postcli uses.
// It supports type, enum, minimum, maximum, pattern, minLength, items, properties,
// additionalProperties, default, description and local $ref.
type Schema struct {
	Type        string
	Enum        []any
	Min, Max    *float64
	Pattern     *regexp.Regexp
	MinLength   int
	Default     any
	Description string
	Items       *Schema
	Properties  map[string]*Schema
	Additional  *Schema // schema of the extra keys; nil means no extra keys
	Closed      bool    // an object that does not accept other keys
	Ref         string
	root        *Schema
}

type rawSchema struct {
	Type                 string               `json:"type"`
	Enum                 []any                `json:"enum"`
	Minimum              *float64             `json:"minimum"`
	Maximum              *float64             `json:"maximum"`
	Pattern              string               `json:"pattern"`
	MinLength            int                  `json:"minLength"`
	Default              any                  `json:"default"`
	Description          string               `json:"description"`
	Items                *rawSchema           `json:"items"`
	Properties           map[string]rawSchema `json:"properties"`
	AdditionalProperties json.RawMessage      `json:"additionalProperties"`
	Ref                  string               `json:"$ref"`
	Definitions          map[string]rawSchema `json:"definitions"`
}

var (
	defaultSchema *Schema
	schemaErr     error
)

// LoadSchema parses the embedded schema.
func LoadSchema() (*Schema, error) {
	if defaultSchema != nil || schemaErr != nil {
		return defaultSchema, schemaErr
	}
	defaultSchema, schemaErr = ParseSchema(schemaJSON)
	return defaultSchema, schemaErr
}

// mustSchema returns the embedded schema. A broken embedded schema is a programming error.
func mustSchema() *Schema {
	s, err := LoadSchema()
	if err != nil {
		panic(err)
	}
	return s
}

// ParseSchema parses a JSON Schema document.
func ParseSchema(data []byte) (*Schema, error) {
	var raw rawSchema
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("schema: %w", err)
	}
	defs := map[string]*Schema{}
	root := &Schema{}
	for name, d := range raw.Definitions {
		s, err := convert(d, root)
		if err != nil {
			return nil, err
		}
		defs[name] = s
	}
	s, err := convert(raw, root)
	if err != nil {
		return nil, err
	}
	*root = *s
	root.root = root
	return resolve(root, defs, 0)
}

func convert(r rawSchema, root *Schema) (*Schema, error) {
	s := &Schema{
		Type: r.Type, Enum: r.Enum, Min: r.Minimum, Max: r.Maximum, MinLength: r.MinLength,
		Default: r.Default, Description: r.Description, Ref: r.Ref, root: root,
	}
	if r.Pattern != "" {
		re, err := regexp.Compile(r.Pattern)
		if err != nil {
			return nil, fmt.Errorf("schema: pattern %q: %w", r.Pattern, err)
		}
		s.Pattern = re
	}
	if r.Items != nil {
		it, err := convert(*r.Items, root)
		if err != nil {
			return nil, err
		}
		s.Items = it
	}
	if len(r.Properties) > 0 {
		s.Properties = map[string]*Schema{}
		for k, v := range r.Properties {
			p, err := convert(v, root)
			if err != nil {
				return nil, err
			}
			s.Properties[k] = p
		}
	}
	if len(r.AdditionalProperties) > 0 {
		var b bool
		if err := json.Unmarshal(r.AdditionalProperties, &b); err == nil {
			s.Closed = !b
		} else {
			var ar rawSchema
			if err := json.Unmarshal(r.AdditionalProperties, &ar); err != nil {
				return nil, fmt.Errorf("schema: additionalProperties: %w", err)
			}
			a, err := convert(ar, root)
			if err != nil {
				return nil, err
			}
			s.Additional = a
		}
	}
	return s, nil
}

// resolve replaces each $ref with a copy of the definition. Refs are not recursive.
func resolve(s *Schema, defs map[string]*Schema, depth int) (*Schema, error) {
	if depth > 20 {
		return nil, fmt.Errorf("schema: $ref is too deep")
	}
	if s.Ref != "" {
		name := strings.TrimPrefix(s.Ref, "#/definitions/")
		d, ok := defs[name]
		if !ok {
			return nil, fmt.Errorf("schema: unknown $ref %q", s.Ref)
		}
		c := *d
		if s.Description != "" {
			c.Description = s.Description
		}
		s = &c
	}
	if s.Items != nil {
		it, err := resolve(s.Items, defs, depth+1)
		if err != nil {
			return nil, err
		}
		s.Items = it
	}
	if s.Additional != nil {
		a, err := resolve(s.Additional, defs, depth+1)
		if err != nil {
			return nil, err
		}
		s.Additional = a
	}
	for k, p := range s.Properties {
		r, err := resolve(p, defs, depth+1)
		if err != nil {
			return nil, err
		}
		s.Properties[k] = r
	}
	return s, nil
}

// Field returns the schema of a path such as "ui.sidebar.width".
// For a map schema, the rest of the path is one key.
func (s *Schema) Field(path string) (*Schema, bool) {
	if path == "" {
		return s, true
	}
	cur := s
	parts := strings.Split(path, ".")
	for i := 0; i < len(parts); i++ {
		if p, ok := cur.Properties[parts[i]]; ok {
			cur = p
			continue
		}
		if cur.Additional != nil && i < len(parts) {
			cur = cur.Additional
			// Keys of a map can contain dots. The rest of the path is the key.
			return cur, true
		}
		return nil, false
	}
	return cur, true
}

// IsMap reports whether the schema is an object with free keys.
func (s *Schema) IsMap() bool {
	return s.Type == "object" && s.Additional != nil && len(s.Properties) == 0
}

// Leaf is a setting that has a value: a scalar, a list or a map.
type Leaf struct {
	Path   string
	Schema *Schema
}

// Leaves returns all settings in a stable order, without the profiles section.
func (s *Schema) Leaves() []Leaf {
	var out []Leaf
	var walk func(prefix string, n *Schema)
	walk = func(prefix string, n *Schema) {
		if n.Type == "object" && len(n.Properties) > 0 {
			keys := make([]string, 0, len(n.Properties))
			for k := range n.Properties {
				keys = append(keys, k)
			}
			sort.Strings(keys)
			for _, k := range keys {
				if prefix == "" && k == "profiles" {
					continue
				}
				p := k
				if prefix != "" {
					p = prefix + "." + k
				}
				walk(p, n.Properties[k])
			}
			return
		}
		out = append(out, Leaf{Path: prefix, Schema: n})
	}
	walk("", s)
	return out
}

// Defaults builds the tree of the default values.
func (s *Schema) Defaults() map[string]any {
	tree := map[string]any{}
	for _, l := range s.Leaves() {
		if l.Schema.Default == nil {
			continue
		}
		setPath(tree, strings.Split(l.Path, "."), cloneValue(l.Schema.Default))
	}
	return tree
}

func setPath(tree map[string]any, parts []string, v any) {
	for _, p := range parts[:len(parts)-1] {
		next, ok := tree[p].(map[string]any)
		if !ok {
			next = map[string]any{}
			tree[p] = next
		}
		tree = next
	}
	tree[parts[len(parts)-1]] = v
}

func cloneValue(v any) any {
	switch t := v.(type) {
	case map[string]any:
		out := make(map[string]any, len(t))
		for k, x := range t {
			out[k] = cloneValue(x)
		}
		return out
	case []any:
		out := make([]any, len(t))
		for i, x := range t {
			out[i] = cloneValue(x)
		}
		return out
	}
	return v
}

// Error is a problem found in a configuration source.
type Error struct {
	Source string // a file path, or a description such as "environment variable POSTCLI_UI_THEME"
	Line   int    // 0 when unknown
	Key    string
	Msg    string
}

func (e *Error) Error() string {
	var b strings.Builder
	b.WriteString(e.Source)
	if e.Line > 0 {
		fmt.Fprintf(&b, ":%d", e.Line)
	}
	b.WriteString(": ")
	if e.Key != "" {
		b.WriteString(e.Key + ": ")
	}
	b.WriteString(e.Msg)
	return b.String()
}

// Errors is a list of problems.
type Errors []*Error

func (e Errors) Error() string {
	parts := make([]string, len(e))
	for i, x := range e {
		parts[i] = x.Error()
	}
	return strings.Join(parts, "\n")
}

// Validate checks a YAML document against the schema. It returns all problems, not only the first.
func (s *Schema) Validate(source string, doc *yaml.Node) Errors {
	var errs Errors
	n := doc
	if n.Kind == yaml.DocumentNode && len(n.Content) > 0 {
		n = n.Content[0]
	}
	s.check(source, "", n, &errs)
	return errs
}

func (s *Schema) check(source, path string, n *yaml.Node, errs *Errors) {
	add := func(msg string, a ...any) {
		*errs = append(*errs, &Error{Source: source, Line: n.Line, Key: path, Msg: fmt.Sprintf(msg, a...)})
	}
	if n.Kind == yaml.AliasNode && n.Alias != nil {
		n = n.Alias
	}
	switch s.Type {
	case "object":
		if n.Kind != yaml.MappingNode {
			if n.Kind == yaml.ScalarNode && n.Tag == "!!null" && path != "" {
				return // an empty section is the same as no section
			}
			add("must be a mapping")
			return
		}
		for i := 0; i+1 < len(n.Content); i += 2 {
			k, v := n.Content[i], n.Content[i+1]
			sub := k.Value
			if path != "" {
				sub = path + "." + k.Value
			}
			if p, ok := s.Properties[k.Value]; ok {
				p.check(source, sub, v, errs)
				continue
			}
			if s.Additional != nil {
				s.Additional.check(source, sub, v, errs)
				continue
			}
			msg := fmt.Sprintf("unknown setting %q", k.Value)
			if near := s.closest(k.Value); near != "" {
				msg += fmt.Sprintf(" (did you mean %q?)", near)
			}
			*errs = append(*errs, &Error{Source: source, Line: k.Line, Key: path, Msg: msg})
		}
	case "array":
		if n.Kind != yaml.SequenceNode {
			add("must be a list")
			return
		}
		for i, it := range n.Content {
			if s.Items != nil {
				s.Items.check(source, fmt.Sprintf("%s[%d]", path, i), it, errs)
			}
		}
	case "string":
		if n.Kind != yaml.ScalarNode || (n.Tag != "!!str" && n.Tag != "!!null") {
			// A value such as 256 or 1.1 is a number in YAML but a text for postcli.
			if n.Kind != yaml.ScalarNode || (n.Tag != "!!int" && n.Tag != "!!float" && n.Tag != "!!bool") {
				add("must be a text")
				return
			}
		}
		s.checkString(n.Value, add)
	case "boolean":
		if n.Kind != yaml.ScalarNode || n.Tag != "!!bool" {
			add("must be true or false (got %q)", n.Value)
		}
	case "integer", "number":
		if n.Kind != yaml.ScalarNode || (n.Tag != "!!int" && !(s.Type == "number" && n.Tag == "!!float")) {
			add("must be a %s (got %q)", s.Type, n.Value)
			return
		}
		var f float64
		if _, err := fmt.Sscanf(n.Value, "%g", &f); err != nil {
			add("must be a %s (got %q)", s.Type, n.Value)
			return
		}
		if s.Min != nil && f < *s.Min {
			add("must be at least %v (got %v)", *s.Min, f)
		}
		if s.Max != nil && f > *s.Max {
			add("must be at most %v (got %v)", *s.Max, f)
		}
	}
}

func (s *Schema) checkString(v string, add func(string, ...any)) {
	if len(s.Enum) > 0 {
		ok := false
		names := make([]string, len(s.Enum))
		for i, e := range s.Enum {
			names[i] = fmt.Sprint(e)
			if names[i] == v {
				ok = true
			}
		}
		if !ok {
			add("must be one of: %s (got %q)", strings.Join(names, ", "), v)
			return
		}
	}
	if s.MinLength > 0 && len(v) < s.MinLength {
		add("must not be empty")
	}
	if s.Pattern != nil && !s.Pattern.MatchString(v) {
		add("has a wrong format (got %q, expected %s)", v, s.Pattern.String())
	}
}

// closest returns the property name that is most like name, or "".
func (s *Schema) closest(name string) string {
	best, bestD := "", 3
	for k := range s.Properties {
		if d := distance(name, k); d < bestD {
			best, bestD = k, d
		}
	}
	return best
}

func distance(a, b string) int {
	ra, rb := []rune(a), []rune(b)
	prev := make([]int, len(rb)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(ra); i++ {
		cur := make([]int, len(rb)+1)
		cur[0] = i
		for j := 1; j <= len(rb); j++ {
			c := 1
			if ra[i-1] == rb[j-1] {
				c = 0
			}
			cur[j] = min(prev[j]+1, cur[j-1]+1, prev[j-1]+c)
		}
		prev = cur
	}
	return prev[len(rb)]
}
