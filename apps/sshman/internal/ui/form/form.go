// Package form is the connection form. New and Update share it.
package form

import (
	"fmt"
	"strconv"
	"strings"

	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"

	"handler-one/apps/sshman/internal/model"
	"handler-one/apps/sshman/internal/theme"
	"handler-one/apps/sshman/internal/ui/nav"
)

type fieldID int

// Fields in display order. fAuth is a selector and has no text input.
const (
	fName fieldID = iota
	fHost
	fPort
	fUser
	fAuth
	fKeyPath
	fPassword
	fDescription
	fOS
	fTags
	fNotes
	fieldCount
)

var labels = [fieldCount]string{
	fName:        "Name",
	fHost:        "Host",
	fPort:        "Port",
	fUser:        "User",
	fAuth:        "Authentication",
	fKeyPath:     "Key path",
	fPassword:    "Password",
	fDescription: "Description",
	fOS:          "OS",
	fTags:        "Tags",
	fNotes:       "Notes",
}

var placeholders = [fieldCount]string{
	fName:        "unique display name",
	fHost:        "IP address or host name",
	fPort:        "22",
	fKeyPath:     "empty: ssh-agent and ~/.ssh keys",
	fPassword:    "optional",
	fDescription: "about this machine",
	fOS:          "example: Ubuntu 24.04",
	fTags:        "comma-separated",
	fNotes:       "free text",
}

type keyMap struct {
	Next, Prev, Save, Cancel, Toggle key.Binding
}

func (k keyMap) ShortHelp() []key.Binding {
	return []key.Binding{k.Next, k.Prev, k.Toggle, k.Save, k.Cancel}
}

func (k keyMap) FullHelp() [][]key.Binding { return [][]key.Binding{k.ShortHelp()} }

var keys = keyMap{
	Next:   key.NewBinding(key.WithKeys("tab", "down"), key.WithHelp("tab", "next")),
	Prev:   key.NewBinding(key.WithKeys("shift+tab", "up"), key.WithHelp("shift+tab", "previous")),
	Save:   key.NewBinding(key.WithKeys("ctrl+s"), key.WithHelp("ctrl+s", "save")),
	Cancel: key.NewBinding(key.WithKeys("esc"), key.WithHelp("esc", "cancel")),
	Toggle: key.NewBinding(key.WithKeys("left", "right", "space", " "), key.WithHelp("←/→", "change auth")),
}

var enterKey = key.NewBinding(key.WithKeys("enter"))

// Model is the connection form.
type Model struct {
	theme  theme.Theme
	help   help.Model
	orig   model.Connection // Keeps ID and timestamps of an existing connection.
	isNew  bool
	inputs [fieldCount]textinput.Model
	auth   string
	focus  fieldID
	err    string
}

// New creates the form. A nil conn creates an empty form for a new
// connection. A non-nil conn pre-fills the form for an update.
func New(th theme.Theme, conn *model.Connection) *Model {
	h := help.New()
	h.Styles = th.HelpStyles()
	m := &Model{theme: th, help: h, isNew: conn == nil, auth: model.AuthPassword}
	var c model.Connection
	if conn != nil {
		c = *conn
		m.orig = c
		if c.AuthMethod != "" {
			m.auth = c.AuthMethod
		}
	}
	for i := range m.inputs {
		in := textinput.New()
		in.Prompt = ""
		in.Placeholder = placeholders[i]
		in.SetWidth(40)
		in.SetStyles(th.InputStyles())
		m.inputs[i] = in
	}
	m.inputs[fPassword].EchoMode = textinput.EchoPassword
	if !m.isNew {
		m.inputs[fPassword].Placeholder = "empty keeps the saved password"
	}
	m.inputs[fName].SetValue(c.Name)
	m.inputs[fHost].SetValue(c.Host)
	if conn != nil && c.Port != 0 {
		m.inputs[fPort].SetValue(strconv.Itoa(c.Port))
	}
	m.inputs[fPort].CharLimit = 5
	m.inputs[fUser].SetValue(c.User)
	m.inputs[fKeyPath].SetValue(c.KeyPath)
	m.inputs[fDescription].SetValue(c.Description)
	m.inputs[fOS].SetValue(c.OS)
	m.inputs[fTags].SetValue(c.Tags)
	m.inputs[fNotes].SetValue(c.Notes)
	m.setFocus(fName)
	return m
}

// SetError shows an error message on the form.
func (m *Model) SetError(msg string) { m.err = msg }

// Init implements nav.Screen.
func (m *Model) Init() tea.Cmd { return m.setFocus(m.focus) }

func (m *Model) visible(f fieldID) bool {
	switch f {
	case fKeyPath:
		return m.auth == model.AuthKey
	case fPassword:
		return m.auth == model.AuthPassword
	}
	return true
}

// move changes the focus to the next (delta 1) or previous (delta -1)
// visible field. It wraps at the ends.
func (m *Model) move(delta int) tea.Cmd {
	f := m.focus
	for {
		f = fieldID((int(f) + delta + int(fieldCount)) % int(fieldCount))
		if m.visible(f) {
			return m.setFocus(f)
		}
	}
}

func (m *Model) setFocus(f fieldID) tea.Cmd {
	m.focus = f
	var cmd tea.Cmd
	for i := range m.inputs {
		if fieldID(i) == f && f != fAuth {
			cmd = m.inputs[i].Focus()
		} else {
			m.inputs[i].Blur()
		}
	}
	return cmd
}

// Update implements nav.Screen.
func (m *Model) Update(msg tea.Msg) (nav.Screen, tea.Cmd) {
	press, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return m, m.forward(msg)
	}
	switch {
	case key.Matches(press, keys.Cancel):
		return m, nav.Send(nav.OpenMenuMsg{})
	case key.Matches(press, keys.Save):
		return m, m.save()
	case key.Matches(press, keys.Next):
		return m, m.move(1)
	case key.Matches(press, keys.Prev):
		return m, m.move(-1)
	case key.Matches(press, enterKey):
		if m.focus == fNotes {
			return m, m.save()
		}
		return m, m.move(1)
	case m.focus == fAuth:
		if key.Matches(press, keys.Toggle) {
			m.toggleAuth()
		}
		return m, nil
	}
	return m, m.forward(msg)
}

// forward sends a message to the focused text input.
func (m *Model) forward(msg tea.Msg) tea.Cmd {
	if m.focus == fAuth {
		return nil
	}
	var cmd tea.Cmd
	m.inputs[m.focus], cmd = m.inputs[m.focus].Update(msg)
	return cmd
}

func (m *Model) toggleAuth() {
	if m.auth == model.AuthPassword {
		m.auth = model.AuthKey
	} else {
		m.auth = model.AuthPassword
	}
}

func (m *Model) save() tea.Cmd {
	c, err := m.build()
	if err != nil {
		m.err = err.Error()
		return nil
	}
	m.err = ""
	return nav.Send(nav.SaveConnectionMsg{Conn: c, Password: m.password()})
}

// build makes a validated Connection from the field values.
func (m *Model) build() (model.Connection, error) {
	c := m.orig
	c.Name = m.inputs[fName].Value()
	c.Host = m.inputs[fHost].Value()
	c.User = m.inputs[fUser].Value()
	c.AuthMethod = m.auth
	c.KeyPath = ""
	if m.auth == model.AuthKey {
		c.KeyPath = m.inputs[fKeyPath].Value()
	}
	c.Description = m.inputs[fDescription].Value()
	c.OS = m.inputs[fOS].Value()
	c.Tags = m.inputs[fTags].Value()
	c.Notes = m.inputs[fNotes].Value()

	c.Port = 0
	if p := strings.TrimSpace(m.inputs[fPort].Value()); p != "" {
		n, err := strconv.Atoi(p)
		if err != nil {
			return c, fmt.Errorf("port must be a number")
		}
		c.Port = n
	}
	if err := c.Validate(); err != nil {
		return c, err
	}
	return c, nil
}

// View implements nav.Screen.
func (m *Model) View() string {
	title := "New connection"
	if !m.isNew {
		title = "Update connection"
	}
	var b strings.Builder
	b.WriteString(m.theme.Title.Render(title))
	b.WriteString("\n\n")
	for i := fieldID(0); i < fieldCount; i++ {
		if !m.visible(i) {
			continue
		}
		b.WriteString(m.row(i))
		b.WriteString("\n")
	}
	b.WriteString("\n")
	if m.err != "" {
		b.WriteString(m.theme.Error.Render(m.err))
		b.WriteString("\n")
	}
	b.WriteString(m.help.View(keys))
	return m.theme.Box.Render(b.String())
}

func (m *Model) row(f fieldID) string {
	style := m.theme.Label
	if f == m.focus {
		style = m.theme.Focus
	}
	label := style.Render(fmt.Sprintf("%-15s", labels[f]))
	if f == fAuth {
		return label + m.authView()
	}
	return label + m.inputs[f].View()
}

func (m *Model) authView() string {
	opt := func(name string) string {
		if m.auth == name {
			return m.theme.Selected.Render("[" + name + "]")
		}
		return m.theme.Muted.Render(" " + name + " ")
	}
	return opt(model.AuthPassword) + " " + opt(model.AuthKey)
}

// password returns the new password. It is empty when the user did not type
// one, and always empty for key authentication.
func (m *Model) password() string {
	if m.auth != model.AuthPassword {
		return ""
	}
	return m.inputs[fPassword].Value()
}
