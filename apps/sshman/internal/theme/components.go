package theme

import (
	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/textinput"
	"charm.land/lipgloss/v2"
)

// HelpStyles returns the styles of the help bar.
func (t Theme) HelpStyles() help.Styles {
	key := lipgloss.NewStyle().Foreground(t.Accent)
	return help.Styles{
		Ellipsis:       t.Muted,
		ShortKey:       key,
		ShortDesc:      t.Muted,
		ShortSeparator: t.Muted,
		FullKey:        key,
		FullDesc:       t.Muted,
		FullSeparator:  t.Muted,
	}
}

// InputStyles returns the styles of a text input.
func (t Theme) InputStyles() textinput.Styles {
	s := textinput.DefaultStyles(t.Dark)
	s.Focused.Prompt = t.Focus
	s.Focused.Text = t.Item
	s.Focused.Placeholder = t.Muted
	s.Focused.Suggestion = t.Muted
	s.Blurred.Prompt = t.Muted
	s.Blurred.Text = t.Item
	s.Blurred.Placeholder = t.Muted
	s.Blurred.Suggestion = t.Muted
	s.Cursor.Color = t.Accent
	return s
}
