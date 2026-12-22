package model

// DefaultTheme is the name of the default theme.
const DefaultTheme = "default"

// Settings holds the application settings.
type Settings struct {
	Theme string // Theme name. Example: "nord".
}

// DefaultSettings returns the settings used when nothing is saved.
func DefaultSettings() Settings {
	return Settings{Theme: DefaultTheme}
}
