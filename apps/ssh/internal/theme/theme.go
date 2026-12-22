package theme

import (
	"image/color"

	"charm.land/lipgloss/v2"

	shared "handler-one/shared/theme"
)

// Theme is a set of Lip Gloss styles built from one shared theme.
// Lip Gloss downgrades colors on terminals with limited color support.
type Theme struct {
	Name   string      // Theme name. Example: "nord".
	Dark   bool        // The styles are for a dark background.
	Accent color.Color // The blue of the theme.

	Title    lipgloss.Style // Screen titles.
	Selected lipgloss.Style // Selected list item.
	Item     lipgloss.Style // Normal list item.
	Muted    lipgloss.Style // Help text and secondary text.
	Label    lipgloss.Style // Label of an unfocused form field.
	Focus    lipgloss.Style // Label of the focused form field.
	Box      lipgloss.Style // Bordered panel.
	Error    lipgloss.Style // Error messages.
	Success  lipgloss.Style // Status messages.
}

// New builds a Theme for a dark or a light background. An unknown name gives the default theme.
func New(name string, dark bool) Theme {
	name = Normalize(name)
	p, _ := shared.Get(name, dark)
	accent := lipgloss.Color(p.Blue)
	text := lipgloss.NoColor{} // the color of the terminal
	muted := lipgloss.Color(p.Muted)

	return Theme{
		Name:     name,
		Dark:     dark,
		Accent:   accent,
		Title:    lipgloss.NewStyle().Bold(true).Foreground(accent),
		Selected: lipgloss.NewStyle().Bold(true).Foreground(accent),
		Item:     lipgloss.NewStyle().Foreground(text),
		Muted:    lipgloss.NewStyle().Foreground(muted),
		Label:    lipgloss.NewStyle().Foreground(muted),
		Focus:    lipgloss.NewStyle().Bold(true).Foreground(accent),
		Box: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(accent).
			Padding(1, 2),
		Error:   lipgloss.NewStyle().Foreground(lipgloss.Color(p.Red)),
		Success: lipgloss.NewStyle().Foreground(lipgloss.Color(p.Green)),
	}
}
