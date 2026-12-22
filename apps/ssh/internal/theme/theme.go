package theme

import (
	"image/color"

	"charm.land/lipgloss/v2"
)

// Theme is a set of Lip Gloss styles built from one accent color.
// Lip Gloss downgrades colors on terminals with limited color support.
type Theme struct {
	Name   string      // Palette name. Example: "indigo".
	Accent color.Color // The 500 shade of the palette color.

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

// New builds a Theme from a palette color name. An unknown name gives the
// default theme.
func New(name string) Theme {
	name = Normalize(name)
	hex, _ := Hex(name)
	accent := lipgloss.Color(hex)
	text := lipgloss.Color(hexText)
	muted := lipgloss.Color(hexMuted)

	return Theme{
		Name:     name,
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
		Error:   lipgloss.NewStyle().Foreground(lipgloss.Color(hexError)),
		Success: lipgloss.NewStyle().Foreground(lipgloss.Color(hexSuccess)),
	}
}
