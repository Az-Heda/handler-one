package ui

import (
	"fmt"

	"handler-one/apps/gitlane/internal/config"
)

// ExportTheme returns a theme file with every color of the interface, as the user sees it now
// (the preset and the own colors together).
func ExportTheme(cfg config.Config) ([]byte, error) {
	colors := map[string]config.ColorValue{}
	for _, n := range ColorNames() {
		colors[n] = config.ColorValue{
			Light: colorToHex(effectiveColor(cfg, n, false)),
			Dark:  colorToHex(effectiveColor(cfg, n, true)),
		}
	}
	return config.MarshalTheme(colors)
}

// ImportTheme sets the colors of cfg from the content of a theme file. The preset becomes "default",
// so the file alone decides the colors. A theme file may hold only some colors.
func ImportTheme(cfg *config.Config, data []byte) error {
	colors, err := config.ParseTheme(data)
	if err != nil {
		return err
	}
	if err := CheckColors(colors); err != nil {
		return fmt.Errorf("theme file: %w", err)
	}
	cfg.Colors = colors
	cfg.Theme = config.ThemePresets[0]
	return nil
}
