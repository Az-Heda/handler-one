package config

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strconv"

	"handler-one/shared/theme"
)

// ThemePresets are the names that "theme" accepts. "default" keeps the built-in colors.
var ThemePresets = theme.Names()

// colors maps the color names of the interface (see ui.ColorNames) to the slots.
func paletteColors(p theme.Palette) map[string]string {
	m := map[string]string{
		"title": p.BG2, "selected": p.BG1, "status": p.Muted, "muted": p.Muted, "error": p.Red,
		"border": p.Border, "border_focus": p.Blue, "hash": p.Yellow, "author": p.Cyan, "date": p.Muted,
		"added": p.Green, "removed": p.Red, "hunk": p.Cyan, "head": p.Orange, "branch": p.Green,
		"remote": p.Red, "tag": p.Yellow,
		"syntax_keyword": p.Magenta, "syntax_string": p.Green, "syntax_comment": p.Muted, "syntax_number": p.Orange,
	}
	lanes := []string{p.Blue, p.Green, p.Yellow, p.Magenta, p.Cyan, p.Orange, p.Red, p.Muted}
	for i, c := range lanes {
		m["lane_"+strconv.Itoa(i+1)] = c
	}
	return m
}

// ThemePreset returns the colors of a preset. The "default" preset has no colors.
func ThemePreset(name string) map[string]ColorValue {
	lp, ok := theme.Get(name, false)
	if !ok || name == theme.Default {
		return nil
	}
	dp, _ := theme.Get(name, true)
	light, dark := paletteColors(lp), paletteColors(dp)
	out := make(map[string]ColorValue, len(light))
	for n, l := range light {
		out[n] = ColorValue{Light: l, Dark: dark[n]}
	}
	return out
}

// EffectiveColors returns the colors of the preset with the own colors of the user on top.
func (c Config) EffectiveColors() map[string]ColorValue {
	out := ThemePreset(c.Theme)
	if out == nil {
		out = map[string]ColorValue{}
	}
	for n, v := range c.Colors {
		out[n] = v
	}
	return out
}

// ThemeFile is the content of an exported theme file.
type ThemeFile struct {
	Colors map[string]ColorValue `json:"colors"`
}

// MarshalTheme writes a theme file.
func MarshalTheme(colors map[string]ColorValue) ([]byte, error) {
	data, err := json.MarshalIndent(ThemeFile{Colors: colors}, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(data, '\n'), nil
}

// ParseTheme reads a theme file. Unknown fields are errors. The caller checks the color names.
func ParseTheme(data []byte) (map[string]ColorValue, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	var f ThemeFile
	if err := dec.Decode(&f); err != nil {
		return nil, fmt.Errorf("theme file: %w", err)
	}
	if len(f.Colors) == 0 {
		return nil, fmt.Errorf("theme file: \"colors\" is missing or empty")
	}
	return f.Colors, nil
}
