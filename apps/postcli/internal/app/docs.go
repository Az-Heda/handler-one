package app

import (
	tea "charm.land/bubbletea/v2"

	"handler-one/apps/postcli/internal/store"
	"handler-one/apps/postcli/internal/ui/components"
)

// openDoc opens a request in a tab, or selects the tab if it is open.
func (m *Model) openDoc(path string) *Doc {
	for i, d := range m.docs {
		if d.path == path {
			m.cur = i
			m.ensureFocus()
			return d
		}
	}
	n := m.tree.Find(path)
	if n == nil || n.Kind != store.KindRequest {
		return nil
	}
	d := newDoc(n)
	m.refreshRes(d)
	m.docs = append(m.docs, d)
	m.cur = len(m.docs) - 1
	m.ensureFocus()
	return d
}

// closeDoc closes a tab. With unsaved changes it asks first, unless force is true.
func (m *Model) closeDoc(i int, force bool) tea.Cmd {
	if i < 0 || i >= len(m.docs) {
		return nil
	}
	d := m.docs[i]
	if d.pinned && !force {
		m.say("The tab is pinned. Unpin it first (alt+p).")
		return nil
	}
	if d.dirty && !force {
		m.modal = components.NewConfirm("close_dirty", "Unsaved changes",
			"Request \""+d.node.Name+"\" has unsaved changes.", "Cancel", "Save", "Discard")
		m.modal.Data = d.path
		return nil
	}
	d.stop()
	m.docs = append(m.docs[:i], m.docs[i+1:]...)
	if i < m.cur {
		m.cur--
	}
	m.cur = min(max(m.cur, 0), max(len(m.docs)-1, 0))
	m.ensureFocus()
	return nil
}

func (m *Model) closeDocByPath(path string) {
	for i, d := range m.docs {
		if d.path == path {
			m.closeDoc(i, true)
			return
		}
	}
}

func (m *Model) switchDoc(d int) {
	if n := len(m.docs); n > 0 {
		m.cur = ((m.cur+d)%n + n) % n
		m.ensureFocus()
	}
}

// moveDoc moves a tab to a new place.
func (m *Model) moveDoc(from, to int) {
	if from < 0 || from >= len(m.docs) || to < 0 || to >= len(m.docs) || from == to {
		return
	}
	d := m.docs[from]
	m.docs = append(m.docs[:from], m.docs[from+1:]...)
	m.docs = append(m.docs[:to], append([]*Doc{d}, m.docs[to:]...)...)
	m.cur = to
}

// saveCurrent writes the current request to its file.
func (m *Model) saveCurrent() {
	if d := m.curDoc(); d != nil {
		m.save(d)
	}
}

func (m *Model) save(d *Doc) bool {
	if d.node == nil {
		return false
	}
	req := d.pull()
	n := d.node
	old := n.Req
	n.Req = &req
	if err := m.ws.SaveRequest(n); err != nil {
		n.Req = old
		m.fail("Cannot save: %v", err)
		return false
	}
	d.req = req
	d.baseline = d.snapshot()
	d.dirty, d.gone = false, false
	d.updateTabLabels()
	m.say("Saved %s", n.Name)
	return true
}

// snapshotOf returns the baseline text of a stored request.
func snapshotOf(n *store.Node) string { return newDoc(n).baseline }
