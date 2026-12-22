// Package theme defines the colors used by the UI.
// Phase 3 adds theme files and more built-in themes.
package theme

import (
	"image/color"

	"charm.land/lipgloss/v2"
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

// Dark returns the default theme.
func Dark() Theme {
	return Theme{
		Name:        "dark",
		BorderFocus: lipgloss.Color("#7aa2f7"),
		Border:      lipgloss.Color("#565f89"),
		Title:       lipgloss.Color("#c0caf5"),
		Text:        lipgloss.Color("#a9b1d6"),
		Muted:       lipgloss.Color("#737aa2"),
		StatusBG:    lipgloss.Color("#292e42"),
		StatusFG:    lipgloss.Color("#c0caf5"),
		HelpKey:     lipgloss.Color("#e0af68"),
		HelpBG:      lipgloss.Color("#1f2335"),
		Warning:     lipgloss.Color("#f7768e"),
		Accent:      lipgloss.Color("#7dcfff"),
		Good:        lipgloss.Color("#9ece6a"),
		Bad:         lipgloss.Color("#f7768e"),
		Info:        lipgloss.Color("#e0af68"),
		SelBG:       lipgloss.Color("#3b4261"),
		SelFG:       lipgloss.Color("#ffffff"),
		JSONKey:     lipgloss.Color("#7aa2f7"),
		JSONStr:     lipgloss.Color("#9ece6a"),
		JSONNum:     lipgloss.Color("#ff9e64"),
		JSONLit:     lipgloss.Color("#bb9af7"),
		Tag:         lipgloss.Color("#7dcfff"),
	}
}
