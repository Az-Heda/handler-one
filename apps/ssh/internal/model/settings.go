package model

// DefaultTheme is the name of the default Tailwind color.
const DefaultTheme = "indigo"

// Settings holds the application settings.
type Settings struct {
	Theme string // Name of a Tailwind color. Example: "indigo".
}

// DefaultSettings returns the settings used when nothing is saved.
func DefaultSettings() Settings {
	return Settings{Theme: DefaultTheme}
}
