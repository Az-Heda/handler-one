package theme

import (
	"fmt"
	"image/color"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"charm.land/lipgloss/v2"
	"gopkg.in/yaml.v3"

	shared "handler-one/shared/theme"
)

// tokens returns the color fields of a theme by their file key.
func tokens(t *Theme) map[string]*color.Color {
	return map[string]*color.Color{
		"border_focus": &t.BorderFocus, "border": &t.Border, "title": &t.Title, "text": &t.Text,
		"muted": &t.Muted, "status_bg": &t.StatusBG, "status_fg": &t.StatusFG,
		"help_key": &t.HelpKey, "help_bg": &t.HelpBG, "warning": &t.Warning,
		"accent": &t.Accent, "good": &t.Good, "bad": &t.Bad, "info": &t.Info,
		"sel_bg": &t.SelBG, "sel_fg": &t.SelFG,
		"json_key": &t.JSONKey, "json_str": &t.JSONStr, "json_num": &t.JSONNum, "json_lit": &t.JSONLit,
		"tag": &t.Tag,
	}
}

// TokenNames returns the color keys of a theme file, sorted.
func TokenNames() []string {
	t := Dark()
	var out []string
	for k := range tokens(&t) {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

var colorRe = regexp.MustCompile(`^(#[0-9a-fA-F]{6}|#[0-9a-fA-F]{3}|[0-9]{1,3})$`)

// ParseColor reads "#rrggbb", "#rgb" or an ANSI color number (0-255).
func ParseColor(s string) (color.Color, error) {
	s = strings.TrimSpace(s)
	if !colorRe.MatchString(s) {
		return nil, fmt.Errorf("invalid color %q (use #rrggbb, #rgb or a number from 0 to 255)", s)
	}
	if s[0] != '#' {
		var n int
		fmt.Sscanf(s, "%d", &n)
		if n > 255 {
			return nil, fmt.Errorf("invalid color %q: the number must be from 0 to 255", s)
		}
	}
	return lipgloss.Color(s), nil
}

// BuiltinNames returns the names of the built-in themes.
func BuiltinNames() []string { return shared.Names() }

// file is the layout of a user theme file.
//
//	name: my-theme
//	base: nord          # optional built-in theme
//	colors:
//	  accent: "#ff8800"
type file struct {
	Name   string            `yaml:"name"`
	Base   string            `yaml:"base"`
	Colors map[string]string `yaml:"colors"`
}

// Parse reads the YAML of a user theme. The source is used in error messages.
func Parse(source string, data []byte, dark bool) (Theme, error) {
	var f file
	dec := yaml.NewDecoder(strings.NewReader(string(data)))
	dec.KnownFields(true)
	if err := dec.Decode(&f); err != nil {
		return Theme{}, fmt.Errorf("%s: %w", source, err)
	}
	t, _ := Builtin(shared.Default, dark)
	if f.Base != "" {
		b, ok := Builtin(f.Base, dark)
		if !ok {
			return Theme{}, fmt.Errorf("%s: key base: unknown built-in theme %q (use one of: %s)", source, f.Base, strings.Join(BuiltinNames(), ", "))
		}
		t = b
	}
	t.Name = f.Name
	if t.Name == "" {
		t.Name = strings.TrimSuffix(filepath.Base(source), filepath.Ext(source))
	}
	tk := tokens(&t)
	keys := make([]string, 0, len(f.Colors))
	for k := range f.Colors {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		p, ok := tk[k]
		if !ok {
			return Theme{}, fmt.Errorf("%s: key colors.%s: unknown color (use one of: %s)", source, k, strings.Join(TokenNames(), ", "))
		}
		c, err := ParseColor(f.Colors[k])
		if err != nil {
			return Theme{}, fmt.Errorf("%s: key colors.%s: %w", source, k, err)
		}
		*p = c
	}
	return t, nil
}

// Load finds a theme by name. A user theme in dir (name.yaml) has priority over a built-in theme.
func Load(name, dir string, dark bool) (Theme, error) {
	if dir != "" {
		for _, ext := range []string{".yaml", ".yml"} {
			p := filepath.Join(dir, name+ext)
			if data, err := os.ReadFile(p); err == nil {
				return Parse(p, data, dark)
			}
		}
	}
	if t, ok := Builtin(name, dark); ok {
		return t, nil
	}
	return Theme{}, fmt.Errorf("unknown theme %q (built-in: %s)", name, strings.Join(BuiltinNames(), ", "))
}

// Names lists the built-in themes and the user themes in dir.
func Names(dir string) []string {
	out := BuiltinNames()
	if dir == "" {
		return out
	}
	entries, _ := os.ReadDir(dir)
	for _, e := range entries {
		n := e.Name()
		if ext := filepath.Ext(n); ext == ".yaml" || ext == ".yml" {
			out = append(out, strings.TrimSuffix(n, ext))
		}
	}
	return out
}
