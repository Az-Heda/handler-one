package app

import (
	"os"
	"os/exec"
	"strings"

	tea "charm.land/bubbletea/v2"

	"handler-one/apps/postcli/internal/core"
	"handler-one/apps/postcli/internal/ui/components"
)

// execProcess runs a program on the terminal. Tests replace it.
var execProcess = func(c *exec.Cmd, fn func(error) tea.Msg) tea.Cmd { return tea.ExecProcess(c, fn) }

type externalDoneMsg struct {
	tmp, docPath, focus string
	err                 error
}

type pagerDoneMsg struct {
	tmp string
	err error
}

// splitCommand splits a command line into words. Double quotes keep spaces in a word.
func splitCommand(s string) []string {
	var out []string
	var cur strings.Builder
	inQuote, has := false, false
	for _, r := range s {
		switch {
		case r == '"':
			inQuote, has = !inQuote, true
		case (r == ' ' || r == '\t') && !inQuote:
			if has {
				out = append(out, cur.String())
				cur.Reset()
				has = false
			}
		default:
			cur.WriteRune(r)
			has = true
		}
	}
	if has {
		out = append(out, cur.String())
	}
	return out
}

// editorCommand returns the words of the editor command: the setting, then $VISUAL, then $EDITOR.
func (m *Model) editorCommand() []string {
	for _, s := range []string{m.cfg.Editor.External, os.Getenv("VISUAL"), os.Getenv("EDITOR")} {
		if w := splitCommand(s); len(w) > 0 {
			return w
		}
	}
	return nil
}

func bodyExtension(k core.BodyKind, second bool) string {
	if second {
		return ".json"
	}
	switch k {
	case core.BodyJSON:
		return ".json"
	case core.BodyXML:
		return ".xml"
	case core.BodyHTML:
		return ".html"
	case core.BodyGraphQL:
		return ".graphql"
	}
	return ".txt"
}

// editExternal edits the text of the focused body editor in the external editor.
func (m *Model) editExternal() (tea.Cmd, bool) {
	d := m.curDoc()
	ed, ok := m.focusWidget().(*components.Editor)
	if d == nil || !ok {
		return nil, false
	}
	words := m.editorCommand()
	if len(words) == 0 {
		m.fail("No editor. Set editor.external or the EDITOR variable.")
		return nil, true
	}
	f, err := os.CreateTemp("", "postcli-*"+bodyExtension(d.req.Body.Kind, m.focus == fContent2))
	if err != nil {
		m.fail("Cannot create a temporary file: %v", err)
		return nil, true
	}
	tmp := f.Name()
	_, werr := f.WriteString(ed.Text())
	if cerr := f.Close(); werr == nil {
		werr = cerr
	}
	if werr != nil {
		_ = os.Remove(tmp)
		m.fail("Cannot write the temporary file: %v", werr)
		return nil, true
	}
	c := exec.Command(words[0], append(words[1:], tmp)...)
	docPath, focus := d.path, m.focus
	return execProcess(c, func(err error) tea.Msg {
		return externalDoneMsg{tmp: tmp, docPath: docPath, focus: focus, err: err}
	}), true
}

func (m *Model) onExternalDone(msg externalDoneMsg) {
	data, rerr := os.ReadFile(msg.tmp)
	_ = os.Remove(msg.tmp)
	if msg.err != nil {
		m.fail("The editor failed: %v", msg.err)
		return
	}
	if rerr != nil {
		m.fail("Cannot read the edited text: %v", rerr)
		return
	}
	for _, d := range m.docs {
		if d.path != msg.docPath {
			continue
		}
		a, b := d.contents()
		w := a
		if msg.focus == fContent2 {
			w = b
		}
		if ed, ok := w.(*components.Editor); ok {
			ed.SetText(strings.TrimSuffix(string(data), "\n"))
			d.refreshDirty()
			m.say("Text updated from the editor")
		}
		return
	}
}

// pagerBytes returns the text for the pager.
func (m *Model) pagerBytes(d *Doc) []byte {
	if d.resp == nil {
		return nil
	}
	lines, kind := components.PrettyBodyWith(d.resp.ContentType, d.resp.Body, components.BodyOptions{AutoFormat: m.cfg.Response.AutoFormat})
	if kind == components.BodyBinaryKind {
		return d.resp.Body
	}
	return []byte(strings.Join(lines, "\n") + "\n")
}

// openPager shows the response body in the pager.
func (m *Model) openPager() (tea.Cmd, bool) {
	d := m.curDoc()
	if d == nil || d.resp == nil {
		m.say("There is no response to show")
		return nil, true
	}
	words := splitCommand(m.cfg.Response.Pager)
	if len(words) == 0 {
		m.fail("No pager. Set response.pager, for example less.")
		return nil, true
	}
	f, err := os.CreateTemp("", "postcli-*.txt")
	if err != nil {
		m.fail("Cannot create a temporary file: %v", err)
		return nil, true
	}
	tmp := f.Name()
	_, werr := f.Write(m.pagerBytes(d))
	if cerr := f.Close(); werr == nil {
		werr = cerr
	}
	if werr != nil {
		_ = os.Remove(tmp)
		m.fail("Cannot write the temporary file: %v", werr)
		return nil, true
	}
	c := exec.Command(words[0], append(words[1:], tmp)...)
	return execProcess(c, func(err error) tea.Msg { return pagerDoneMsg{tmp: tmp, err: err} }), true
}

func (m *Model) onPagerDone(msg pagerDoneMsg) {
	_ = os.Remove(msg.tmp)
	if msg.err != nil {
		m.fail("The pager failed: %v", msg.err)
	}
}

// autoPager returns a command that opens the pager for a long response.
func (m *Model) autoPager(d *Doc) tea.Cmd {
	limit := m.cfg.Response.AutoPagerLines
	if limit <= 0 || m.cfg.Response.Pager == "" || d.resp == nil || d != m.curDoc() {
		return nil
	}
	if strings.Count(string(m.pagerBytes(d)), "\n") <= limit {
		return nil
	}
	cmd, _ := m.openPager()
	return cmd
}
