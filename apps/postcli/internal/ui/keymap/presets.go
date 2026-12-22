package keymap

import (
	"fmt"
	"sort"
)

// Preset is a named set of key overrides. Each value replaces the keys of the action.
type Preset struct {
	Name      string
	Overrides map[string][]string
}

// Presets lists the built-in presets. The default preset has no overrides.
func Presets() []Preset {
	return []Preset{
		{Name: "default"},
		{Name: "vim", Overrides: map[string][]string{
			string(NavPgDown): {"nontext:pgdown", "nontext:ctrl+d", "nontext:ctrl+f"},
			string(NavPgUp):   {"nontext:pgup", "nontext:ctrl+u"},
			string(Quit):      {"ctrl+q", "ctrl+c", "nontext:Z Z"},
		}},
		{Name: "emacs", Overrides: map[string][]string{
			string(NavUp):     {"nontext:up", "nontext:ctrl+p"},
			string(NavDown):   {"nontext:down", "nontext:ctrl+n"},
			string(NavPgDown): {"nontext:pgdown", "nontext:ctrl+v"},
			string(NavPgUp):   {"nontext:pgup", "nontext:alt+v"},
			string(Save):      {"ctrl+s", "ctrl+x ctrl+s"},
			string(Quit):      {"ctrl+q", "ctrl+c", "ctrl+x ctrl+c"},
			string(CloseDoc):  {"ctrl+w", "ctrl+x k"},
		}},
	}
}

// PresetNames returns the names of the presets.
func PresetNames() []string {
	var out []string
	for _, p := range Presets() {
		out = append(out, p.Name)
	}
	return out
}

// New returns the default map with a preset and then user overrides applied.
// An empty preset name means "default".
func New(preset string, overrides map[string][]string) (*Map, error) {
	m := Default()
	found := preset == "" || preset == "default"
	for _, p := range Presets() {
		if p.Name == preset {
			found = true
			if err := m.Override(p.Overrides); err != nil {
				return nil, fmt.Errorf("preset %q: %w", preset, err)
			}
		}
	}
	if !found {
		return nil, fmt.Errorf("unknown key preset %q (use one of: %v)", preset, PresetNames())
	}
	if err := m.Override(overrides); err != nil {
		return nil, err
	}
	return m, nil
}

// ActionNames returns all action names, sorted.
func ActionNames() []string {
	var out []string
	for _, a := range Default().Actions() {
		out = append(out, string(a))
	}
	sort.Strings(out)
	return out
}
