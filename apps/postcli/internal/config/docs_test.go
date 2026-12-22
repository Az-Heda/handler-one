package config

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

var update = flag.Bool("update", false, "rewrite the settings table in docs/configuration.md")

const (
	startMark = "<!-- settings:start -->"
	endMark   = "<!-- settings:end -->"
)

func docPath() string { return filepath.Join("..", "..", "docs", "configuration.md") }

// settingsTable builds the reference table from the schema.
func settingsTable() string {
	schema := mustSchema()
	var b strings.Builder
	b.WriteString("| Setting | Type | Default | Environment variable | Description |\n|---|---|---|---|---|\n")
	row := func(path string, sc *Schema) {
		typ := sc.Type
		if len(sc.Enum) > 0 {
			var vals []string
			for _, e := range sc.Enum {
				vals = append(vals, fmt.Sprint(e))
			}
			typ = strings.Join(vals, " \\| ")
		}
		def := formatValue(sc.Default)
		if def == "" {
			def = "(empty)"
		}
		fmt.Fprintf(&b, "| `%s` | %s | `%s` | `%s` | %s |\n", path, typ, def, EnvName(path), sc.Description)
	}
	row("profile", schema.Properties["profile"])
	for _, lf := range schema.Leaves() {
		row(lf.Path, lf.Schema)
	}
	return b.String()
}

func TestDocsMatchSchema(t *testing.T) {
	data, err := os.ReadFile(docPath())
	if err != nil {
		t.Fatalf("docs/configuration.md is missing: %v", err)
	}
	doc := string(data)
	i, j := strings.Index(doc, startMark), strings.Index(doc, endMark)
	if i < 0 || j < i {
		t.Fatalf("docs/configuration.md must have the lines %s and %s", startMark, endMark)
	}
	want := doc[:i+len(startMark)] + "\n" + settingsTable() + doc[j:]
	if *update {
		if err := os.WriteFile(docPath(), []byte(want), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	if doc != want {
		t.Error("the settings table in docs/configuration.md does not match schema.json. Run: go test ./internal/config -update")
	}
	// Each setting must appear in the doc by its name.
	for _, lf := range mustSchema().Leaves() {
		if !strings.Contains(doc, "`"+lf.Path+"`") {
			t.Errorf("setting %s is not documented", lf.Path)
		}
	}
}

// TestSchemaMatchesStruct checks that each setting of the schema has a field in Config and a default.
func TestSchemaMatchesStruct(t *testing.T) {
	schema := mustSchema()
	paths := map[string]bool{"profile": true}
	for _, lf := range schema.Leaves() {
		paths[lf.Path] = true
		if lf.Schema.Default == nil {
			t.Errorf("setting %s has no default", lf.Path)
		}
		if lf.Schema.Description == "" {
			t.Errorf("setting %s has no description", lf.Path)
		}
	}
	var fields []string
	var walk func(prefix string, t reflect.Type)
	walk = func(prefix string, rt reflect.Type) {
		for i := 0; i < rt.NumField(); i++ {
			f := rt.Field(i)
			name := strings.Split(f.Tag.Get("yaml"), ",")[0]
			p := name
			if prefix != "" {
				p = prefix + "." + name
			}
			if f.Type.Kind() == reflect.Struct {
				walk(p, f.Type)
				continue
			}
			fields = append(fields, p)
		}
	}
	walk("", reflect.TypeOf(Config{}))
	have := map[string]bool{}
	for _, f := range fields {
		have[f] = true
		if !paths[f] {
			t.Errorf("Config field %s is not in the schema", f)
		}
	}
	for p := range paths {
		if !have[p] {
			t.Errorf("schema setting %s has no field in Config", p)
		}
	}
}

func TestEnvNamesAreUnique(t *testing.T) {
	seen := map[string]string{}
	for _, lf := range mustSchema().Leaves() {
		n := EnvName(lf.Path)
		if other, ok := seen[n]; ok {
			t.Errorf("%s and %s have the same variable %s", lf.Path, other, n)
		}
		seen[n] = lf.Path
	}
}
