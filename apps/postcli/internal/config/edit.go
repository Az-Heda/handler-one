package config

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

// SetValues writes settings into a YAML file. Comments and other settings stay.
// The values are texts, parsed by the type of each setting. It validates the whole file before it writes.
func SetValues(path string, values map[string]string) error {
	return Update(path, values, nil)
}

// Update removes some settings and writes others in one step. It does nothing when a value is wrong.
func Update(path string, values map[string]string, unset []string) error {
	schema := mustSchema()
	var doc yaml.Node
	data, err := os.ReadFile(path)
	switch {
	case err == nil:
		if err := yaml.Unmarshal(data, &doc); err != nil {
			return fmt.Errorf("%s: %s", path, yamlMessage(err))
		}
	case os.IsNotExist(err):
	default:
		return err
	}
	if doc.Kind == 0 {
		doc = yaml.Node{Kind: yaml.DocumentNode, Content: []*yaml.Node{{Kind: yaml.MappingNode, Tag: "!!map"}}}
	}
	root := doc.Content[0]
	if root.Kind != yaml.MappingNode {
		return fmt.Errorf("%s: the file must contain a mapping", path)
	}

	for _, k := range unset {
		parts := strings.Split(k, ".")
		if parent := parentMap(schema, k); parent != "" {
			parts = append(strings.Split(parent, "."), k[len(parent)+1:])
		}
		removeNode(root, parts)
	}

	keys := make([]string, 0, len(values))
	for k := range values {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		sc, ok := schema.Field(k)
		if k == "profile" || k == "workspace" {
			sc, ok = schema.Properties[k], true
		}
		if !ok || (sc.Type == "object" && len(sc.Properties) > 0) {
			return fmt.Errorf("%s", unknownSetting(schema, k))
		}
		v, err := parseValue(sc, values[k])
		if err != nil {
			return fmt.Errorf("%s: %w", k, err)
		}
		var vn yaml.Node
		if err := vn.Encode(v); err != nil {
			return err
		}
		parts := strings.Split(k, ".")
		if parent := parentMap(schema, k); parent != "" {
			parts = append(strings.Split(parent, "."), k[len(parent)+1:])
		}
		setNode(root, parts, &vn)
	}
	if errs := schema.Validate(path, &doc); len(errs) > 0 {
		return errs
	}
	var buf bytes.Buffer
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(&doc); err != nil {
		return err
	}
	if err := enc.Close(); err != nil {
		return err
	}
	return writeAtomic(path, buf.Bytes())
}

func setNode(m *yaml.Node, parts []string, v *yaml.Node) {
	for _, p := range parts[:len(parts)-1] {
		next := findKey(m, p)
		if next == nil || next.Kind != yaml.MappingNode {
			next = &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
			putKey(m, p, next)
		}
		m = next
	}
	putKey(m, parts[len(parts)-1], v)
}

func findKey(m *yaml.Node, key string) *yaml.Node {
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value == key {
			return m.Content[i+1]
		}
	}
	return nil
}

func putKey(m *yaml.Node, key string, v *yaml.Node) {
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value == key {
			// Keep the comments of the old value.
			v.HeadComment, v.LineComment, v.FootComment = m.Content[i+1].HeadComment, m.Content[i+1].LineComment, m.Content[i+1].FootComment
			m.Content[i+1] = v
			return
		}
	}
	m.Content = append(m.Content, &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: key}, v)
}

func writeAtomic(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".config-*")
	if err != nil {
		return err
	}
	name := tmp.Name()
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		_ = os.Remove(name)
		return err
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(name)
		return err
	}
	if err := os.Rename(name, path); err != nil {
		_ = os.Remove(name)
		return err
	}
	return nil
}

// Value returns the effective value of a setting as text, and the layer that set it.
func (r *Result) Value(path string) (string, string, error) {
	schema := mustSchema()
	sc, ok := schema.Field(path)
	if path == "profile" || path == "workspace" {
		sc, ok = schema.Properties[path], true
	}
	if !ok {
		return "", "", fmt.Errorf("%s", unknownSetting(schema, path))
	}
	var cur any = r.Tree
	for _, p := range strings.Split(path, ".") {
		m, isMap := cur.(map[string]any)
		if !isMap {
			cur = nil
			break
		}
		cur = m[p]
	}
	if cur == nil && sc.Additional != nil {
		// A key of a map: look for the rest of the path as one key.
		if parent := parentMap(schema, path); parent != "" {
			var pm any = r.Tree
			for _, p := range strings.Split(parent, ".") {
				m, _ := pm.(map[string]any)
				pm = m[p]
			}
			m, _ := pm.(map[string]any)
			cur = m[path[len(parent)+1:]]
		}
	}
	src := r.Sources[path]
	if src == "" {
		src = SourceDefault
	}
	return formatValue(cur), src, nil
}

func formatValue(v any) string {
	switch t := v.(type) {
	case nil:
		return ""
	case string:
		return t
	case []any:
		parts := make([]string, len(t))
		for i, x := range t {
			parts[i] = fmt.Sprint(x)
		}
		return strings.Join(parts, ",")
	case map[string]any:
		b, _ := yaml.Marshal(t)
		out := strings.TrimSpace(string(b))
		if out == "{}" {
			return ""
		}
		return strings.ReplaceAll(out, "\n", "; ")
	}
	return fmt.Sprint(v)
}

// Entry is one line of "config list".
type Entry struct {
	Path        string
	Value       string
	Source      string
	Type        string
	Enum        []string
	Description string
}

// Entries lists all settings with the effective value and the layer.
func (r *Result) Entries() []Entry {
	schema := mustSchema()
	leaves := schema.Leaves()
	out := make([]Entry, 0, len(leaves)+1)
	add := func(path string, sc *Schema) {
		v, src, _ := r.Value(path)
		e := Entry{Path: path, Value: v, Source: src, Type: sc.Type, Description: sc.Description}
		for _, x := range sc.Enum {
			e.Enum = append(e.Enum, fmt.Sprint(x))
		}
		out = append(out, e)
	}
	add("profile", schema.Properties["profile"])
	for _, lf := range leaves {
		add(lf.Path, lf.Schema)
	}
	return out
}

func removeNode(m *yaml.Node, parts []string) {
	for _, p := range parts[:len(parts)-1] {
		next := findKey(m, p)
		if next == nil || next.Kind != yaml.MappingNode {
			return
		}
		m = next
	}
	last := parts[len(parts)-1]
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value == last {
			m.Content = append(m.Content[:i], m.Content[i+2:]...)
			return
		}
	}
}
