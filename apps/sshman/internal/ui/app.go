// Package ui holds the root model. It routes messages between screens and
// runs the database work in commands.
package ui

import (
	"errors"
	"fmt"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"handler-one/apps/sshman/internal/model"
	"handler-one/apps/sshman/internal/secret"
	"handler-one/apps/sshman/internal/sshclient"
	"handler-one/apps/sshman/internal/theme"
	"handler-one/apps/sshman/internal/ui/confirm"
	"handler-one/apps/sshman/internal/ui/form"
	"handler-one/apps/sshman/internal/ui/menu"
	"handler-one/apps/sshman/internal/ui/nav"
	"handler-one/apps/sshman/internal/ui/picker"
	"handler-one/apps/sshman/internal/ui/settings"
)

// Store is the data access that the root model needs.
// The package store implements it.
type Store interface {
	List() ([]model.Connection, error)
	Create(c *model.Connection) error
	Update(c *model.Connection) error
	Delete(id int64) error
	SaveSettings(s model.Settings) error
	TouchLastConnected(id int64, t time.Time) error
}

// Secrets is the password storage that the root model needs.
// The package secret implements it. Errors never contain a password.
type Secrets interface {
	Get(id int64) (string, error)
	Set(id int64, secret string) error
	Delete(id int64) error
}

// Results of the commands that use the store.
type (
	listedMsg struct {
		mode  nav.Mode
		conns []model.Connection
		err   error
	}
	savedMsg struct {
		name      string
		isNew     bool
		err       error // The connection was not saved.
		secretErr error // The connection was saved. The password was not.
	}
	deletedMsg struct {
		name      string
		err       error // The connection was not deleted.
		secretErr error // The connection was deleted. The password was not.
	}
	themeSavedMsg struct{ err error }
	preparedMsg   struct {
		conn     model.Connection
		password string
		err      error
	}
	sessionEndedMsg struct {
		conn      model.Connection
		err       error
		connected bool
	}
	touchedMsg struct{ err error }
)

// Model is the root model.
type Model struct {
	store     Store
	secrets   Secrets
	connector sshclient.Connector
	theme     theme.Theme
	screen    nav.Screen
	width     int
	height    int
	status    string
	statusErr bool
}

// New creates the root model. It starts on the main menu.
func New(st Store, sec Secrets, conn sshclient.Connector, s model.Settings) *Model {
	th := theme.New(s.Theme, true)
	return &Model{store: st, secrets: sec, connector: conn, theme: th, screen: menu.New(th)}
}

// Init implements tea.Model.
func (m *Model) Init() tea.Cmd { return tea.Batch(tea.RequestBackgroundColor, m.screen.Init()) }

// Update implements tea.Model.
func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.BackgroundColorMsg:
		m.theme = theme.New(m.theme.Name, msg.IsDark())
		// The answer comes at the start, when the menu is open. Other screens get the
		// theme when they open.
		if _, ok := m.screen.(*menu.Model); ok {
			return m, m.show(menu.New(m.theme))
		}
		return m, nil
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
	case tea.KeyPressMsg:
		if msg.String() == "ctrl+c" {
			return m, tea.Quit
		}
		m.status = ""
	case nav.QuitMsg:
		return m, tea.Quit
	case nav.OpenMenuMsg:
		return m, m.show(menu.New(m.theme))
	case nav.OpenPickerMsg:
		return m, m.list(msg.Mode)
	case listedMsg:
		return m.onListed(msg)
	case nav.OpenFormMsg:
		return m, m.show(form.New(m.theme, msg.Conn))
	case nav.OpenConfirmMsg:
		return m, m.show(confirm.New(m.theme, msg.Conn))
	case nav.OpenSettingsMsg:
		return m, m.show(settings.New(m.theme))
	case nav.SaveConnectionMsg:
		return m, m.save(msg.Conn, msg.Password)
	case savedMsg:
		return m.onSaved(msg)
	case nav.DeleteConnectionMsg:
		return m, m.remove(msg.Conn)
	case deletedMsg:
		return m.onDeleted(msg)
	case nav.SaveThemeMsg:
		m.theme = theme.New(msg.Name, m.theme.Dark)
		return m, m.saveTheme(m.theme.Name)
	case themeSavedMsg:
		if msg.err != nil {
			m.setStatus(fmt.Sprintf("Cannot save the theme: %v", msg.err), true)
		}
		return m, nil
	case nav.ConnectMsg:
		return m, m.prepare(msg.Conn)
	case preparedMsg:
		return m.onPrepared(msg)
	case sessionEndedMsg:
		return m.onSessionEnded(msg)
	case touchedMsg:
		if msg.err != nil {
			m.setStatus(fmt.Sprintf("Cannot save the connection time: %v", msg.err), true)
		}
		return m, nil
	}
	var cmd tea.Cmd
	m.screen, cmd = m.screen.Update(msg)
	return m, cmd
}

// show makes s the current screen and gives it the window size.
func (m *Model) show(s nav.Screen) tea.Cmd {
	m.screen = s
	if m.width > 0 {
		m.screen, _ = s.Update(tea.WindowSizeMsg{Width: m.width, Height: m.height})
	}
	return s.Init()
}

func (m *Model) setStatus(text string, isErr bool) {
	m.status, m.statusErr = text, isErr
}

func (m *Model) list(mode nav.Mode) tea.Cmd {
	return func() tea.Msg {
		conns, err := m.store.List()
		return listedMsg{mode: mode, conns: conns, err: err}
	}
}

func (m *Model) onListed(msg listedMsg) (tea.Model, tea.Cmd) {
	if msg.err != nil {
		m.setStatus(fmt.Sprintf("Cannot read the connections: %v", msg.err), true)
		return m, nil
	}
	return m, m.show(picker.New(m.theme, msg.mode, msg.conns))
}

func (m *Model) save(c model.Connection, password string) tea.Cmd {
	return func() tea.Msg {
		isNew := c.ID == 0
		var err error
		if isNew {
			err = m.store.Create(&c)
		} else {
			err = m.store.Update(&c)
		}
		if err != nil {
			return savedMsg{name: c.Name, isNew: isNew, err: err}
		}
		return savedMsg{name: c.Name, isNew: isNew, secretErr: m.keepSecret(c, password)}
	}
}

// keepSecret saves a new password. Key authentication has no password, so it
// removes an old one. An empty password keeps the saved password.
func (m *Model) keepSecret(c model.Connection, password string) error {
	switch {
	case c.AuthMethod == model.AuthKey:
		if err := m.secrets.Delete(c.ID); err != nil && !errors.Is(err, secret.ErrNotFound) {
			return err
		}
	case password != "":
		return m.secrets.Set(c.ID, password)
	}
	return nil
}

func (m *Model) onSaved(msg savedMsg) (tea.Model, tea.Cmd) {
	if msg.err != nil {
		// Stay on the form so that the user can fix the data.
		if f, ok := m.screen.(*form.Model); ok {
			f.SetError(describe(msg.err))
		} else {
			m.setStatus(describe(msg.err), true)
		}
		return m, nil
	}
	verb := "updated"
	if msg.isNew {
		verb = "created"
	}
	if msg.secretErr != nil {
		m.setStatus(fmt.Sprintf("Connection %q %s, but the password was not saved: %v",
			msg.name, verb, msg.secretErr), true)
	} else {
		m.setStatus(fmt.Sprintf("Connection %q %s.", msg.name, verb), false)
	}
	return m, m.show(menu.New(m.theme))
}

// remove deletes the connection and then its secret.
func (m *Model) remove(c model.Connection) tea.Cmd {
	return func() tea.Msg {
		msg := deletedMsg{name: c.Name, err: m.store.Delete(c.ID)}
		if err := m.secrets.Delete(c.ID); err != nil && !errors.Is(err, secret.ErrNotFound) {
			msg.secretErr = err
		}
		return msg
	}
}

func (m *Model) onDeleted(msg deletedMsg) (tea.Model, tea.Cmd) {
	switch {
	case msg.err != nil && !errors.Is(msg.err, model.ErrNotFound):
		m.setStatus(describe(msg.err), true)
	case msg.secretErr != nil:
		m.setStatus(fmt.Sprintf("Connection %q deleted, but its password was not removed: %v",
			msg.name, msg.secretErr), true)
	default:
		m.setStatus(fmt.Sprintf("Connection %q deleted.", msg.name), false)
	}
	return m, m.show(menu.New(m.theme))
}

// prepare reads the saved password of a connection. A missing password is
// normal: the session asks the user for it.
func (m *Model) prepare(c model.Connection) tea.Cmd {
	return func() tea.Msg {
		msg := preparedMsg{conn: c}
		if c.AuthMethod != model.AuthPassword {
			return msg
		}
		pw, err := m.secrets.Get(c.ID)
		if err != nil && !errors.Is(err, secret.ErrNotFound) {
			msg.err = err
			return msg
		}
		msg.password = pw
		return msg
	}
}

// onPrepared starts the SSH session. Bubble Tea releases the terminal to
// the session and restores the interface when the session ends.
func (m *Model) onPrepared(msg preparedMsg) (tea.Model, tea.Cmd) {
	if msg.err != nil {
		m.setStatus(fmt.Sprintf("Cannot read the saved password: %v", msg.err), true)
		return m, m.show(menu.New(m.theme))
	}
	sess := m.connector.NewSession(msg.conn, msg.password)
	return m, tea.Exec(sess, func(err error) tea.Msg {
		return sessionEndedMsg{conn: msg.conn, err: err, connected: sess.Connected()}
	})
}

// onSessionEnded shows the result, goes back to the menu and saves the time
// of the connection.
func (m *Model) onSessionEnded(msg sessionEndedMsg) (tea.Model, tea.Cmd) {
	switch {
	case msg.err != nil && !msg.connected:
		m.setStatus(fmt.Sprintf("Cannot connect to %q: %v", msg.conn.Name, msg.err), true)
	case msg.err != nil:
		m.setStatus(fmt.Sprintf("The session with %q ended with an error: %v", msg.conn.Name, msg.err), true)
	default:
		m.setStatus(fmt.Sprintf("The session with %q ended.", msg.conn.Name), false)
	}
	cmds := []tea.Cmd{m.show(menu.New(m.theme))}
	if msg.connected {
		cmds = append(cmds, m.touch(msg.conn.ID))
	}
	return m, tea.Batch(cmds...)
}

func (m *Model) touch(id int64) tea.Cmd {
	return func() tea.Msg {
		return touchedMsg{err: m.store.TouchLastConnected(id, time.Now())}
	}
}

func (m *Model) saveTheme(name string) tea.Cmd {
	return func() tea.Msg {
		return themeSavedMsg{err: m.store.SaveSettings(model.Settings{Theme: name})}
	}
}

// describe returns a short message for an error.
func describe(err error) string {
	if errors.Is(err, model.ErrDuplicateName) {
		return "A connection with this name already exists."
	}
	if errors.Is(err, model.ErrNotFound) {
		return "The connection does not exist any more."
	}
	return err.Error()
}

// View implements tea.Model.
func (m *Model) View() tea.View {
	content := m.screen.View()
	if m.status != "" {
		style := m.theme.Success
		if m.statusErr {
			style = m.theme.Error
		}
		content = lipgloss.JoinVertical(lipgloss.Left, content, "", style.Render(m.status))
	}
	if m.width > 0 && m.height > 0 {
		content = lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, content)
	}
	v := tea.NewView(content)
	v.AltScreen = true
	return v
}
