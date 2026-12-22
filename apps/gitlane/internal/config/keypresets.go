package config

import "strings"

// KeyPresets are the names that "keymap" accepts.
var KeyPresets = []string{"default", "vim"}

type presetKey struct {
	keys  []string
	label string // text in the help view; empty = the keys joined with "/"
}

// keyPreset returns the bindings that a preset changes. The "keys" section of the file is applied after it.
func keyPreset(name string) map[string]presetKey {
	if name != "vim" {
		return nil
	}
	return map[string]presetKey{
		// Vim scrolls with ctrl+f and ctrl+b. The two keys move to other bindings.
		"page_down":  {[]string{"pgdown", "ctrl+d", "ctrl+f"}, "pgdn/ctrl+f"},
		"page_up":    {[]string{"pgup", "ctrl+u", "ctrl+b"}, "pgup/ctrl+b"},
		"blame":      {[]string{"ctrl+g"}, "ctrl+g"},
		"force_push": {[]string{"ctrl+x"}, "ctrl+x"},
	}
}

func setKeys(b *Binding, keys []string, label string) {
	b.Keys = append([]string(nil), keys...)
	b.Key = label
	if label == "" {
		b.Key = strings.Join(keys, "/")
	}
}
