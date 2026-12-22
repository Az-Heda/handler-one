// Package theme holds the Tailwind palette and the Lip Gloss styles.
// All colors of the application come from this package.
package theme

import "handler-one/apps/ssh/internal/model"

// swatch is one entry of the palette: a Tailwind color name and its 500 shade.
type swatch struct {
	name string
	hex  string
}

// palette lists the Tailwind v3 colors (500 shade) in display order.
var palette = []swatch{
	{"cyan", "#06b6d4"},
	{"sky", "#0ea5e9"},
	{"blue", "#3b82f6"},
	{"indigo", "#6366f1"},
	{"violet", "#8b5cf6"},
	{"purple", "#a855f7"},
	{"fuchsia", "#d946ef"},
	{"pink", "#ec4899"},
	{"rose", "#f43f5e"},
	{"red", "#ef4444"},
	{"orange", "#f97316"},
	{"amber", "#f59e0b"},
	{"yellow", "#eab308"},
	{"lime", "#84cc16"},
	{"green", "#22c55e"},
	{"emerald", "#10b981"},
	{"teal", "#14b8a6"},
}

// Fixed colors for the neutral parts of the interface.
const (
	hexText    = "#e5e7eb" // Tailwind gray-200.
	hexMuted   = "#6b7280" // Tailwind gray-500.
	hexError   = "#ef4444" // Tailwind red-500.
	hexSuccess = "#22c55e" // Tailwind green-500.
)

// Names returns the names of all palette colors in display order.
func Names() []string {
	names := make([]string, len(palette))
	for i, c := range palette {
		names[i] = c.name
	}
	return names
}

// Hex returns the hex value of a palette color.
func Hex(name string) (string, bool) {
	for _, c := range palette {
		if c.name == name {
			return c.hex, true
		}
	}
	return "", false
}

// Valid reports whether name is a palette color.
func Valid(name string) bool {
	_, ok := Hex(name)
	return ok
}

// DisplayName returns the display form of a color name. Example: "rose-500".
func DisplayName(name string) string {
	return name + "-500"
}

// Normalize returns name when it is a palette color. Otherwise it returns
// the default theme name.
func Normalize(name string) string {
	if Valid(name) {
		return name
	}
	return model.DefaultTheme
}

// Next returns the name that follows name in the palette. It wraps at the end.
func Next(name string) string { return step(name, 1) }

// Prev returns the name that precedes name in the palette. It wraps at the start.
func Prev(name string) string { return step(name, -1) }

func step(name string, delta int) string {
	n := len(palette)
	for i, c := range palette {
		if c.name == name {
			return palette[((i+delta)%n+n)%n].name
		}
	}
	return model.DefaultTheme
}
