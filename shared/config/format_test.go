package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

type sample struct {
	Name  string            `json:"name_value"`
	Date  string            `json:"date"`
	Big   int64             `json:"big"`
	Share float64           `json:"share"`
	On    bool              `json:"on"`
	List  []string          `json:"list"`
	Empty []string          `json:"empty"`
	Map   map[string]string `json:"map"`
}

func TestRoundTrip(t *testing.T) {
	want := sample{
		Name: "yes", Date: "2006-01-02", Big: 1766448000123, Share: 0.5, On: true,
		List: []string{"a", "#ff0000"}, Map: map[string]string{"/home/me/my repo": "42"},
	}
	for name, f := range map[string]Format{"json": JSON, "yaml": YAML, "toml": TOML} {
		data, err := Marshal(want, f)
		if err != nil {
			t.Fatalf("%s: marshal: %v", name, err)
		}
		js, err := ToJSON(data, f)
		if err != nil {
			t.Fatalf("%s: %v\n%s", name, err, data)
		}
		var got sample
		if err := json.Unmarshal(js, &got); err != nil {
			t.Fatalf("%s: %v\n%s", name, err, data)
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s: got %+v, want %+v\n%s", name, got, want, data)
		}
	}
}

func TestToJSON(t *testing.T) {
	tests := []struct {
		name   string
		format Format
		in     string
		want   string // empty means an error
	}{
		{"yaml date stays text", YAML, "date: 2006-01-02\n", `{"date":"2006-01-02"}`},
		{"toml date stays text", TOML, "date = 2006-01-02\n", `{"date":"2006-01-02"}`},
		{"empty yaml", YAML, "# nothing\n", `{}`},
		{"empty toml", TOML, "", `{}`},
		{"two yaml documents", YAML, "a: 1\n---\nb: 2\n", ""},
		{"bad yaml", YAML, "a: [\n", ""},
		{"bad toml", TOML, "a = \n", ""},
	}
	for _, tt := range tests {
		got, err := ToJSON([]byte(tt.in), tt.format)
		if tt.want == "" {
			if err == nil {
				t.Errorf("%s: no error, got %s", tt.name, got)
			}
		} else if err != nil || string(got) != tt.want {
			t.Errorf("%s: got %s, %v", tt.name, got, err)
		}
	}
}

func TestFind(t *testing.T) {
	dir := t.TempDir()
	check := func(want string) {
		t.Helper()
		got, err := Find(dir, "config")
		if err != nil || got != filepath.Join(dir, want) {
			t.Errorf("Find = %q, %v; want %s", got, err, want)
		}
	}
	write := func(name string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	check("config.yaml")
	write("config.toml")
	check("config.toml")
	write("config.json")
	if _, err := Find(dir, "config"); err == nil || !strings.Contains(err.Error(), "config.json, config.toml") {
		t.Errorf("two files: %v", err)
	}
}
