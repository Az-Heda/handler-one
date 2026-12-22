package ui

import (
	"charm.land/lipgloss/v2"
)

// Theme holds the styles of the application. Colors adapt to dark and light terminals.
type Theme struct {
	Title    lipgloss.Style
	Status   lipgloss.Style
	Muted    lipgloss.Style
	Error    lipgloss.Style
	Selected lipgloss.Style
	Border   lipgloss.Style
	BorderOn lipgloss.Style
	Hash     lipgloss.Style
	Author   lipgloss.Style
	Date     lipgloss.Style
	Added    lipgloss.Style
	Removed  lipgloss.Style
	Hunk     lipgloss.Style
	Head     lipgloss.Style
	Branch   lipgloss.Style
	Remote   lipgloss.Style
	Tag      lipgloss.Style
	Lanes    []lipgloss.Style
	Tab      string // replaces a tab character in diffs

	SynKeyword lipgloss.Style
	SynString  lipgloss.Style
	SynComment lipgloss.Style
	SynNumber  lipgloss.Style
	Syntax     bool // color code in diffs by file type
	WordDiff   bool // mark the changed words of a changed line
}

// NewTheme builds a Theme for a dark or light background.
func NewTheme(isDark bool) Theme {
	ld := lipgloss.LightDark(isDark)
	c := func(light, dark string) lipgloss.Style {
		return lipgloss.NewStyle().Foreground(ld(lipgloss.Color(light), lipgloss.Color(dark)))
	}
	return Theme{
		Title:    lipgloss.NewStyle().Bold(true).Foreground(ld(lipgloss.Color("#ffffff"), lipgloss.Color("#ffffff"))).Background(ld(lipgloss.Color("#5f5fd7"), lipgloss.Color("#5f5fd7"))).Padding(0, 1),
		Status:   c("#444444", "#bcbcbc"),
		Muted:    c("#767676", "#808080"),
		Error:    c("#d70000", "#ff5f5f").Bold(true),
		Selected: lipgloss.NewStyle().Bold(true).Background(ld(lipgloss.Color("#d7d7ff"), lipgloss.Color("#303060"))),
		Border:   c("#a8a8a8", "#585858"),
		BorderOn: c("#5f5fd7", "#8787ff"),
		Hash:     c("#af8700", "#d7af5f"),
		Author:   c("#008787", "#5fd7d7"),
		Date:     c("#767676", "#808080"),
		Added:    c("#008700", "#5fd75f"),
		Removed:  c("#d70000", "#ff5f5f"),
		Hunk:     c("#0087af", "#5fafd7"),
		Head:     c("#af5f00", "#ffaf5f").Bold(true),
		Branch:   c("#008700", "#87d787").Bold(true),
		Remote:   c("#0087af", "#5fafd7"),
		Tag:      c("#af8700", "#d7af5f"),
		Lanes:    laneStyles(ld),
		Tab:      "    ",

		SynKeyword: c("#8700af", "#d787ff"),
		SynString:  c("#af5f00", "#d7875f"),
		SynComment: c("#6c6c6c", "#7c7c7c").Italic(true),
		SynNumber:  c("#0087af", "#5fd7d7"),
		Syntax:     true,
		WordDiff:   true,
	}
}

// laneStyles returns one style for each graph lane color.
func laneStyles(ld lipgloss.LightDarkFunc) []lipgloss.Style {
	colors := [][2]string{ // light, dark
		{"#005fd7", "#5f87ff"},
		{"#d70087", "#ff5faf"},
		{"#008700", "#5fd75f"},
		{"#af5f00", "#ffaf00"},
		{"#8700d7", "#af87ff"},
		{"#008787", "#00d7d7"},
		{"#d70000", "#ff5f5f"},
		{"#5f8700", "#afd700"},
	}
	out := make([]lipgloss.Style, len(colors))
	for i, c := range colors {
		out[i] = lipgloss.NewStyle().Foreground(ld(lipgloss.Color(c[0]), lipgloss.Color(c[1])))
	}
	return out
}
