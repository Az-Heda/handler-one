// Package theme defines the colors used by the UI.
package theme

import (
	"image/color"

	"charm.land/lipgloss/v2"

	shared "handler-one/shared/theme"
)

// Theme is a set of color tokens.
type Theme struct {
	Name        string
	BorderFocus color.Color
	Border      color.Color
	Title       color.Color
	Text        color.Color
	Muted       color.Color
	StatusBG    color.Color
	StatusFG    color.Color
	HelpKey     color.Color
	HelpBG      color.Color
	Warning     color.Color

	Accent  color.Color // resolved variables, active items
	Good    color.Color // 2xx
	Bad     color.Color // 4xx, 5xx, errors
	Info    color.Color // 3xx
	SelBG   color.Color // selected row, active tab
	SelFG   color.Color
	JSONKey color.Color
	JSONStr color.Color
	JSONNum color.Color
	JSONLit color.Color
	Tag     color.Color
}

// Dark returns the default theme for a dark background.
func Dark() Theme {
	t, _ := Builtin(shared.Default, true)
	return t
}

// Builtin returns a theme of the shared set for a dark or a light background. Normal text
// keeps the color of the terminal.
func Builtin(name string, dark bool) (Theme, bool) {
	p, ok := shared.Get(name, dark)
	if !ok {
		return Theme{}, false
	}
	c := lipgloss.Color
	none := lipgloss.NoColor{}
	return Theme{
		Name:        name,
		BorderFocus: c(p.Blue),
		Border:      c(p.Border),
		Title:       none,
		Text:        none,
		Muted:       c(p.Muted),
		StatusBG:    c(p.BG1),
		StatusFG:    none,
		HelpKey:     c(p.Yellow),
		HelpBG:      none,
		Warning:     c(p.Red),
		Accent:      c(p.Cyan),
		Good:        c(p.Green),
		Bad:         c(p.Red),
		Info:        c(p.Yellow),
		SelBG:       c(p.BG1),
		SelFG:       none,
		JSONKey:     c(p.Blue),
		JSONStr:     c(p.Green),
		JSONNum:     c(p.Orange),
		JSONLit:     c(p.Magenta),
		Tag:         c(p.Cyan),
	}, true
}
