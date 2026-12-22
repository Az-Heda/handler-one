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

func fromPalette(name string, p map[string]string) Theme {
	t := Dark()
	t.Name = name
	tk := tokens(&t)
	for k, v := range p {
		*tk[k] = lipgloss.Color(v)
	}
	return t
}

// BuiltinNames returns the names of the built-in themes.
func BuiltinNames() []string {
	return []string{"dark", "light", "high-contrast", "solarized", "dracula", "nord", "tokyo-night"}
}

// Builtin returns a built-in theme.
func Builtin(name string) (Theme, bool) {
	switch name {
	case "dark":
		return Dark(), true
	case "light":
		return fromPalette("light", map[string]string{
			"border_focus": "#2e7de9", "border": "#9699a3", "title": "#3760bf", "text": "#3760bf", "muted": "#848cb5",
			"status_bg": "#d5d6db", "status_fg": "#3760bf", "help_key": "#8c6c3e", "help_bg": "#e1e2e7", "warning": "#f52a65",
			"accent": "#007197", "good": "#587539", "bad": "#f52a65", "info": "#8c6c3e", "sel_bg": "#b7c1e3", "sel_fg": "#000000",
			"json_key": "#2e7de9", "json_str": "#587539", "json_num": "#b15c00", "json_lit": "#9854f1", "tag": "#007197",
		}), true
	case "high-contrast":
		return fromPalette("high-contrast", map[string]string{
			"border_focus": "#ffff00", "border": "#ffffff", "title": "#ffffff", "text": "#ffffff", "muted": "#c0c0c0",
			"status_bg": "#000000", "status_fg": "#ffffff", "help_key": "#ffff00", "help_bg": "#000000", "warning": "#ff5555",
			"accent": "#00ffff", "good": "#00ff00", "bad": "#ff5555", "info": "#ffff00", "sel_bg": "#ffffff", "sel_fg": "#000000",
			"json_key": "#00ffff", "json_str": "#00ff00", "json_num": "#ffaa00", "json_lit": "#ff77ff", "tag": "#00ffff",
		}), true
	case "solarized":
		return fromPalette("solarized", map[string]string{
			"border_focus": "#268bd2", "border": "#586e75", "title": "#93a1a1", "text": "#839496", "muted": "#657b83",
			"status_bg": "#073642", "status_fg": "#93a1a1", "help_key": "#b58900", "help_bg": "#002b36", "warning": "#dc322f",
			"accent": "#2aa198", "good": "#859900", "bad": "#dc322f", "info": "#b58900", "sel_bg": "#073642", "sel_fg": "#eee8d5",
			"json_key": "#268bd2", "json_str": "#859900", "json_num": "#cb4b16", "json_lit": "#6c71c4", "tag": "#2aa198",
		}), true
	case "dracula":
		return fromPalette("dracula", map[string]string{
			"border_focus": "#bd93f9", "border": "#6272a4", "title": "#f8f8f2", "text": "#f8f8f2", "muted": "#6272a4",
			"status_bg": "#44475a", "status_fg": "#f8f8f2", "help_key": "#f1fa8c", "help_bg": "#282a36", "warning": "#ff5555",
			"accent": "#8be9fd", "good": "#50fa7b", "bad": "#ff5555", "info": "#f1fa8c", "sel_bg": "#44475a", "sel_fg": "#ffffff",
			"json_key": "#8be9fd", "json_str": "#f1fa8c", "json_num": "#bd93f9", "json_lit": "#ff79c6", "tag": "#ff79c6",
		}), true
	case "tokyo-night":
		return fromPalette("tokyo-night", map[string]string{
			"border_focus": "#7aa2f7", "border": "#3b4261", "title": "#c0caf5", "text": "#c0caf5", "muted": "#565f89",
			"status_bg": "#292e42", "status_fg": "#c0caf5", "help_key": "#e0af68", "help_bg": "#16161e", "warning": "#f7768e",
			"accent": "#7dcfff", "good": "#9ece6a", "bad": "#f7768e", "info": "#e0af68", "sel_bg": "#283457", "sel_fg": "#c0caf5",
			"json_key": "#7aa2f7", "json_str": "#9ece6a", "json_num": "#ff9e64", "json_lit": "#bb9af7", "tag": "#2ac3de",
		}), true
	case "nord":
		return fromPalette("nord", map[string]string{
			"border_focus": "#88c0d0", "border": "#4c566a", "title": "#eceff4", "text": "#d8dee9", "muted": "#7b88a1",
			"status_bg": "#3b4252", "status_fg": "#eceff4", "help_key": "#ebcb8b", "help_bg": "#2e3440", "warning": "#bf616a",
			"accent": "#8fbcbb", "good": "#a3be8c", "bad": "#bf616a", "info": "#ebcb8b", "sel_bg": "#434c5e", "sel_fg": "#eceff4",
			"json_key": "#81a1c1", "json_str": "#a3be8c", "json_num": "#d08770", "json_lit": "#b48ead", "tag": "#8fbcbb",
		}), true
	}
	return Theme{}, false
}

// file is the layout of a user theme file.
//
//	name: my-theme
//	base: dark          # optional built-in theme
//	colors:
//	  accent: "#ff8800"
type file struct {
	Name   string            `yaml:"name"`
	Base   string            `yaml:"base"`
	Colors map[string]string `yaml:"colors"`
}

// Parse reads the YAML of a user theme. The source is used in error messages.
func Parse(source string, data []byte) (Theme, error) {
	var f file
	dec := yaml.NewDecoder(strings.NewReader(string(data)))
	dec.KnownFields(true)
	if err := dec.Decode(&f); err != nil {
		return Theme{}, fmt.Errorf("%s: %w", source, err)
	}
	t := Dark()
	if f.Base != "" {
		b, ok := Builtin(f.Base)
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
func Load(name, dir string) (Theme, error) {
	if dir != "" {
		for _, ext := range []string{".yaml", ".yml"} {
			p := filepath.Join(dir, name+ext)
			if data, err := os.ReadFile(p); err == nil {
				return Parse(p, data)
			}
		}
	}
	if t, ok := Builtin(name); ok {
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
