// Package nav holds the Screen interface and the messages that screens and
// the root model exchange. A screen never calls another screen. It sends a
// message and the root model acts on it.
package nav

import (
	tea "charm.land/bubbletea/v2"

	"handler-one/apps/sshman/internal/model"
)

// Screen is a sub-model of the root model.
type Screen interface {
	Init() tea.Cmd
	Update(msg tea.Msg) (Screen, tea.Cmd)
	View() string
}

// Send returns a command that delivers msg.
func Send(msg tea.Msg) tea.Cmd {
	return func() tea.Msg { return msg }
}

// Mode is the action of the connection picker.
type Mode int

// Picker modes.
const (
	ModeConnect Mode = iota
	ModeUpdate
	ModeDelete
)

// Title returns the screen title for the mode.
func (m Mode) Title() string {
	switch m {
	case ModeUpdate:
		return "Update a connection"
	case ModeDelete:
		return "Delete a connection"
	default:
		return "Connect"
	}
}

// Navigation messages.
type (
	// OpenMenuMsg shows the main menu.
	OpenMenuMsg struct{}
	// OpenPickerMsg shows the connection list for a mode.
	OpenPickerMsg struct{ Mode Mode }
	// OpenFormMsg shows the form. A nil Conn means a new connection.
	OpenFormMsg struct{ Conn *model.Connection }
	// OpenConfirmMsg shows the delete confirmation.
	OpenConfirmMsg struct{ Conn model.Connection }
	// OpenSettingsMsg shows the settings screen.
	OpenSettingsMsg struct{}
)

// Action messages. The root model runs them.
type (
	// ConnectMsg asks the root model to start an SSH session.
	ConnectMsg struct{ Conn model.Connection }
	// SaveConnectionMsg asks the root model to save a connection. Password is
	// the new password. An empty value keeps the saved password.
	// An ID of 0 means a new connection.
	SaveConnectionMsg struct {
		Conn     model.Connection
		Password string
	}
	// DeleteConnectionMsg asks the root model to delete a connection.
	DeleteConnectionMsg struct{ Conn model.Connection }
	// SaveThemeMsg asks the root model to apply and save a theme.
	SaveThemeMsg struct{ Name string }
	// QuitMsg asks the root model to quit.
	QuitMsg struct{}
)
