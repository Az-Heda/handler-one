package ui

import (
	"context"
	"fmt"
	"strings"

	"charm.land/bubbles/v2/textarea"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"handler-one/apps/gitlane/internal/config"
)

type modalKind int

const (
	modalConfirm modalKind = iota
	modalMessage
	modalInput
	modalCommit
	modalProgress
	modalChoice
	modalPalette
	modalEdit    // free text with a text area: title, initial text, submit
	modalCommand // the command line at the bottom
)

// modal is a dialog above the main view.
type modal struct {
	kind   modalKind
	title  string
	text   string
	onYes  func() tea.Cmd
	submit func(string) tea.Cmd
	area   textarea.Model
	input  textinput.Model
	amend  bool
	prev   string // message loaded for amend or reword
	reword string // hash of the commit to reword, or ""
	errMsg string

	choices []choice

	// command palette
	items  []config.Binding
	shown  []config.Binding
	cursor listState

	// progress
	id     int
	ch     chan tea.Msg
	lines  []string
	cancel context.CancelFunc
}

const maxProgressLines = 12

func (m *modal) addLine(l string) {
	m.lines = append(m.lines, l)
	if len(m.lines) > maxProgressLines {
		m.lines = m.lines[len(m.lines)-maxProgressLines:]
	}
}

// choice is one option of a choice dialog.
type choice struct {
	key   string
	label string
	run   func() tea.Cmd
}

func newChoice(title, text string, choices []choice) *modal {
	return &modal{kind: modalChoice, title: title, text: text, choices: choices}
}

func newConfirm(title, text string, yes func() tea.Cmd) *modal {
	return &modal{kind: modalConfirm, title: title, text: text, onYes: yes}
}

func newMessage(title, text string) *modal {
	return &modal{kind: modalMessage, title: title, text: text}
}

func newInput(title, prompt, initial string, submit func(string) tea.Cmd) *modal {
	ti := textinput.New()
	ti.Prompt = "> "
	ts := ti.Styles()
	ts.Cursor.Blink = false // a steady cursor needs no timer messages
	ti.SetStyles(ts)
	ti.SetValue(initial)
	ti.Focus()
	return &modal{kind: modalInput, title: title, text: prompt, input: ti, submit: submit}
}

// newEditModal opens a text area. ctrl+s calls submit with the text.
func newEditModal(title, initial string, submit func(string) tea.Cmd) (*modal, tea.Cmd) {
	m, cmd := newCommitModal(false, initial)
	m.kind, m.title, m.submit = modalEdit, title, submit
	return m, cmd
}

func newCommitModal(amend bool, initial string) (*modal, tea.Cmd) {
	ta := textarea.New()
	ta.ShowLineNumbers = false
	ta.Prompt = ""
	as := ta.Styles()
	as.Cursor.Blink = false
	ta.SetStyles(as)
	ta.SetValue(initial)
	cmd := ta.Focus()
	return &modal{kind: modalCommit, area: ta, amend: amend, prev: initial}, cmd
}

// headMessageMsg returns a commit message for the amend or reword dialog.
// hash is "" for the message of HEAD (amend).
type headMessageMsg struct {
	hash string
	msg  string
	err  error
}

// onModalKey handles a key while a dialog is open.
func (a *App) onModalKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	m := a.modal
	k := msg.String()
	if k == "ctrl+c" {
		if m.cancel != nil {
			m.cancel()
		}
		return a, tea.Quit
	}
	switch m.kind {
	case modalProgress:
		if k == "esc" && m.cancel != nil {
			m.cancel()
			m.addLine("canceling…")
		}
	case modalMessage:
		a.modal = nil
	case modalPalette:
		return a.onPaletteKey(msg)
	case modalCommand:
		return a.onCommandKey(msg)
	case modalChoice:
		a.modal = nil
		for _, c := range m.choices {
			if c.key == k {
				return a, c.run()
			}
		}
	case modalConfirm:
		a.modal = nil
		if k == "y" || k == "enter" {
			return a, m.onYes()
		}
	case modalInput:
		switch k {
		case "esc":
			a.modal = nil
		case "enter":
			a.modal = nil
			return a, m.submit(strings.TrimSpace(m.input.Value()))
		default:
			var cmd tea.Cmd
			m.input, cmd = m.input.Update(msg)
			return a, cmd
		}
	case modalEdit:
		switch k {
		case "esc":
			a.modal = nil
		case "ctrl+s":
			text := m.area.Value()
			a.modal = nil
			return a, m.submit(text)
		default:
			var cmd tea.Cmd
			m.area, cmd = m.area.Update(msg)
			return a, cmd
		}
	case modalCommit:
		switch k {
		case "esc":
			a.modal = nil
		case "ctrl+s":
			text := strings.TrimSpace(m.area.Value())
			if text == "" {
				m.errMsg = "The message is empty."
				return a, nil
			}
			amend := m.amend
			a.modal = nil
			if hash := m.reword; hash != "" {
				return a, a.runOp("reword "+shortRef(hash), true, func(ctx context.Context) error {
					return a.repo.Reword(ctx, hash, text)
				})
			}
			label := "commit"
			if amend {
				label = "amend"
			}
			return a, a.runOp(label, true, func(ctx context.Context) error {
				return a.repo.Commit(ctx, text, amend)
			})
		case "ctrl+t":
			if m.reword != "" {
				return a, nil
			}
			m.amend = !m.amend
			m.errMsg = ""
			if m.amend {
				repo := a.repo
				return a, func() tea.Msg {
					s, err := repo.HeadMessage(context.Background())
					return headMessageMsg{msg: s, err: err}
				}
			}
			if m.area.Value() == m.prev {
				m.area.SetValue("")
			}
		default:
			m.errMsg = ""
			var cmd tea.Cmd
			m.area, cmd = m.area.Update(msg)
			return a, cmd
		}
	}
	return a, nil
}

// updateModal forwards other messages (for example cursor blink) to the dialog.
func (a *App) updateModal(msg tea.Msg) tea.Cmd {
	m := a.modal
	var cmd tea.Cmd
	switch m.kind {
	case modalCommit, modalEdit:
		m.area, cmd = m.area.Update(msg)
	case modalInput, modalPalette, modalCommand:
		m.input, cmd = m.input.Update(msg)
	}
	return cmd
}

func (a *App) viewModal(l layout) string {
	m := a.modal
	w := min(a.width-4, 76)
	iw := w - 2
	var lines []string
	title := m.title
	switch m.kind {
	case modalConfirm:
		lines = append(wrapLines(m.text, iw), "", a.theme.Muted.Render("y/enter: yes    any other key: no"))
	case modalMessage:
		lines = append(wrapLines(m.text, iw), "", a.theme.Muted.Render("press any key"))
	case modalPalette:
		lines = a.paletteLines(iw, l.h)
		title = "Command palette"
	case modalChoice:
		lines = wrapLines(m.text, iw)
		lines = append(lines, "")
		for _, c := range m.choices {
			lines = append(lines, "  "+a.theme.Hash.Render(c.key)+"  "+c.label)
		}
		lines = append(lines, "", a.theme.Muted.Render("press a key to choose    any other key: cancel"))
	case modalProgress:
		lines = append(lines, m.lines...)
		if len(lines) == 0 {
			lines = append(lines, a.theme.Muted.Render("Working…"))
		}
		lines = append(lines, "", a.theme.Muted.Render("esc: cancel"))
	case modalInput:
		m.input.SetWidth(max(iw-2, 10))
		lines = append(wrapLines(m.text, iw), m.input.View(), "", a.theme.Muted.Render("enter: ok    esc: cancel"))
	case modalEdit:
		m.area.SetWidth(iw)
		m.area.SetHeight(max(min(l.h-10, 16), 3))
		lines = strings.Split(m.area.View(), "\n")
		lines = append(lines, "", a.theme.Muted.Render("ctrl+s: use this text    esc: cancel"))
	case modalCommit:
		title = "Commit message"
		switch {
		case m.reword != "":
			title = m.title
		case m.amend:
			title = "Amend last commit"
		}
		m.area.SetWidth(iw)
		m.area.SetHeight(max(min(l.h-12, 10), 3))
		lines = strings.Split(m.area.View(), "\n")
		lines = append(lines, "")
		if m.errMsg != "" {
			lines = append(lines, a.theme.Error.Render(m.errMsg))
		}
		if m.reword != "" {
			lines = append(lines, a.theme.Muted.Render("The files of the commit stay the same. Later commits get new hashes."),
				a.theme.Muted.Render("ctrl+s: reword    esc: cancel"))
			break
		}
		on := "off"
		if m.amend {
			on = "on"
			lines = append(lines, a.theme.Muted.Render(fmt.Sprintf("%d staged file(s) go into the amended commit. To change only the message, use reword (W).", len(a.work.staged))))
		}
		lines = append(lines, a.theme.Muted.Render("ctrl+s: commit    ctrl+t: amend ("+on+")    esc: cancel"))
	}
	b := box(a.theme, title, lines, w, len(lines)+2, true)
	body := lipgloss.Place(l.w, max(l.h-2, 1), lipgloss.Center, lipgloss.Center, b)
	return lipgloss.JoinVertical(lipgloss.Left, a.titleBar(), body, a.statusBar())
}

func wrapLines(s string, w int) []string {
	return strings.Split(ansi.Wrap(strings.ReplaceAll(s, "\t", "    "), max(w, 1), ""), "\n")
}
