package app

import (
	"fmt"
	"path/filepath"
	"strings"

	"handler-one/apps/postcli/internal/store"
	"handler-one/apps/postcli/internal/ui/components"
)

func treeSignature(t *store.Tree) string {
	var b strings.Builder
	for _, c := range t.Collections {
		c.Walk(func(n *store.Node) {
			b.WriteString(n.Path)
			b.WriteByte('|')
			b.WriteString(n.Name)
			if n.Req != nil {
				b.WriteByte('|')
				b.WriteString(n.Req.Method)
			}
			b.WriteByte('\n')
		})
	}
	return b.String()
}

// reload reads the workspace again and updates the open requests.
func (m *Model) reload() error {
	t, err := m.ws.Load()
	if err != nil {
		return err
	}
	m.tree = t
	m.treeSig = treeSignature(t)
	m.loadEnvs()
	m.side.rebuild(t)
	for _, d := range m.docs {
		n := t.Find(d.path)
		if n == nil {
			d.gone = true
			continue
		}
		d.gone = false
		d.node = n
		if snapshotOf(n) == d.baseline {
			continue
		}
		if d.dirty {
			m.fail("%s changed on disk. Your unsaved edits are kept.", n.Name)
			continue
		}
		d.bind(n)
	}
	m.refreshAllRes()
	if len(t.Errors) > 0 {
		m.fail("%d file(s) could not be read: %v", len(t.Errors), t.Errors[0])
	}
	return nil
}

// reloadFromDisk is called when the watcher sees a change.
func (m *Model) reloadFromDisk() {
	before, flashBefore := m.treeSig, m.flashUntil
	if err := m.reload(); err != nil {
		m.fail("Reload failed: %v", err)
		return
	}
	// Do not hide a warning of the reload with a general message.
	if m.treeSig != before && m.flashUntil.Equal(flashBefore) {
		m.say("Reloaded from disk")
	}
}

// remap updates the paths of the tree state after a rename or a move.
func (m *Model) remap(oldPath, newPath string) {
	for _, d := range m.docs {
		if p, ok := store.RemapPath(d.path, oldPath, newPath); ok {
			d.path = p
		}
	}
	if p, ok := store.RemapPath(m.side.sel, oldPath, newPath); ok {
		m.side.sel = p
	}
	exp := map[string]bool{}
	for k, v := range m.side.expanded {
		if p, ok := store.RemapPath(k, oldPath, newPath); ok {
			k = p
		}
		exp[k] = v
	}
	m.side.expanded = exp
}

// newParent returns the node that gets a new item.
func (m *Model) newParent() *store.Node {
	if n := m.side.selected(); n != nil {
		if n.IsDir() {
			return n
		}
		return n.Parent
	}
	if len(m.tree.Collections) > 0 {
		return m.tree.Collections[0]
	}
	return nil
}

func (m *Model) askNewRequest() {
	p := m.newParent()
	if p == nil {
		m.askNewCollection()
		return
	}
	m.modal = components.NewPrompt("new_request", "New request in "+p.Name, "New request")
	m.modal.Data = p.Path
}

func (m *Model) askNewFolder() {
	p := m.newParent()
	if p == nil {
		m.askNewCollection()
		return
	}
	m.modal = components.NewPrompt("new_folder", "New folder in "+p.Name, "New folder")
	m.modal.Data = p.Path
}

func (m *Model) askNewCollection() {
	m.modal = components.NewPrompt("new_collection", "New collection", "My collection")
}

func (m *Model) askRename() {
	n := m.side.selected()
	if n == nil {
		return
	}
	m.modal = components.NewPrompt("rename", "Rename "+n.Name, n.Name)
	m.modal.Data = n.Path
}

func (m *Model) askDelete() {
	n := m.side.selected()
	if n == nil {
		return
	}
	what := "request"
	switch n.Kind {
	case store.KindFolder:
		what = "folder and everything in it"
	case store.KindCollection:
		what = "collection and everything in it"
	}
	m.modal = components.NewConfirm("delete", "Delete",
		fmt.Sprintf("Delete the %s \"%s\" from the disk? You cannot undo this.", what, n.Name), "Cancel", "Delete")
	m.modal.Data = n.Path
}

func (m *Model) duplicateSelected() {
	n := m.side.selected()
	if n == nil {
		return
	}
	p, err := m.ws.Duplicate(n)
	if err != nil {
		m.fail("Cannot duplicate: %v", err)
		return
	}
	m.afterTreeChange(p)
	m.say("Duplicated %s", n.Name)
}

// afterTreeChange reloads the tree and selects a path.
func (m *Model) afterTreeChange(selectPath string) {
	if err := m.reload(); err != nil {
		m.fail("Reload failed: %v", err)
		return
	}
	if selectPath != "" {
		m.reveal(selectPath)
	}
}

func (m *Model) shiftSelected(delta int) {
	n := m.side.selected()
	if n == nil || n.Kind == store.KindCollection {
		return
	}
	moved, err := m.ws.Shift(n, delta)
	if err != nil {
		m.fail("Cannot move: %v", err)
		return
	}
	if !moved {
		m.say("Already at the edge")
		return
	}
	m.afterTreeChange(n.Path)
}

func (m *Model) moveNode(n *store.Node, target *store.Node, index int) {
	old := n.Path
	p, err := m.ws.Move(n, target, index)
	if err != nil {
		m.fail("Cannot move: %v", err)
		return
	}
	m.remap(old, p)
	m.side.expanded[target.Path] = true
	m.afterTreeChange(p)
}

func (m *Model) moveOut() {
	n := m.side.selected()
	if n == nil || n.Kind == store.KindCollection {
		return
	}
	p := n.Parent
	if p == nil || p.Parent == nil {
		m.say("Already at the top of the collection")
		return
	}
	idx := 0
	for i, s := range p.Parent.Children {
		if s == p {
			idx = i + 1
		}
	}
	m.moveNode(n, p.Parent, idx)
}

func (m *Model) moveIn() {
	n := m.side.selected()
	if n == nil || n.Kind == store.KindCollection || n.Parent == nil {
		return
	}
	sibs := n.Parent.Children
	for i, s := range sibs {
		if s == n && i > 0 && sibs[i-1].IsDir() {
			m.moveNode(n, sibs[i-1], len(sibs[i-1].Children))
			return
		}
	}
	m.say("There is no folder above to move into")
}

// dropOnRow moves a node to a row of the tree (mouse drag and drop).
func (m *Model) dropOnRow(srcPath string, row int) {
	src := m.tree.Find(srcPath)
	if src == nil || src.Kind == store.KindCollection || row < 0 || row >= len(m.side.rows) {
		return
	}
	t := m.side.rows[row].node
	if t == src {
		return
	}
	if t.IsDir() {
		m.moveNode(src, t, len(t.Children))
		return
	}
	idx := 0
	for i, s := range t.Parent.Children {
		if s == t {
			idx = i
		}
	}
	m.moveNode(src, t.Parent, idx)
}

// createDone runs after a prompt for a new item was accepted.
func (m *Model) createItem(tag, parentPath, name string) error {
	parent := m.tree.Find(parentPath)
	var (
		p   string
		err error
	)
	switch tag {
	case "new_collection":
		p, err = m.ws.NewCollection(name)
		if err == nil {
			m.side.expanded[p] = true
		}
	case "new_folder":
		p, err = m.ws.NewFolder(parent, name)
	case "new_request":
		p, err = m.ws.NewRequest(parent, name)
	}
	if err != nil {
		return err
	}
	if parent != nil {
		m.side.expanded[parent.Path] = true
	}
	m.afterTreeChange(p)
	if tag == "new_request" {
		m.openDoc(p)
		m.setFocus(fURL)
	}
	m.say("Created %s", filepath.Base(p))
	return nil
}
