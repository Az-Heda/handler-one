// Package theme builds the Lip Gloss styles from the shared color themes.
// All colors of the application come from this package.
package theme

import (
	"slices"

	"handler-one/apps/sshman/internal/model"
	shared "handler-one/shared/theme"
)

// Names returns the names of all themes in display order.
func Names() []string { return shared.Names() }

// Valid reports whether name is a theme.
func Valid(name string) bool { return shared.Valid(name) }

// Normalize returns name when it is a theme. Otherwise it returns the default theme.
func Normalize(name string) string {
	if Valid(name) {
		return name
	}
	return model.DefaultTheme
}

// Next returns the color after name. It goes back to the start after the last
// color.
func Next(name string) string {
	return shift(name, 1)
}

// Prev returns the color before name. It goes to the end before the first
// color.
func Prev(name string) string {
	return shift(name, -1)
}

func shift(name string, step int) string {
	names := Names()
	i := slices.Index(names, name)
	if i < 0 {
		return model.DefaultTheme
	}
	return names[(i+step+len(names))%len(names)]
}
