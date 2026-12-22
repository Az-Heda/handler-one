package app

import (
	"fmt"
	"os"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/atotto/clipboard"

	"handler-one/apps/postcli/internal/core"
	"handler-one/apps/postcli/internal/store"
	"handler-one/apps/postcli/internal/ui/components"
)

// writeClipboard writes to the system clipboard. Tests replace it.
var writeClipboard = clipboard.WriteAll

func (m *Model) modalKey(msg tea.KeyPressMsg) tea.Cmd {
	return m.finishModal(m.modal.HandleKey(msg))
}

// finishModal runs the action of a dialog that was accepted or cancelled.
func (m *Model) finishModal(res components.ModalResult) tea.Cmd {
	md := m.modal
	if md == nil || res == components.ModalNone {
		return nil
	}
	if res == components.ModalCancel {
		m.modal = nil
		return nil
	}
	switch md.Tag {
	case "new_request", "new_folder", "new_collection":
		parent, _ := md.Data.(string)
		if err := m.createItem(md.Tag, parent, md.Ed.Text()); err != nil {
			md.Err = err.Error()
			return nil
		}
	case "rename":
		if err := m.doRename(md.Data.(string), md.Ed.Text()); err != nil {
			md.Err = err.Error()
			return nil
		}
	case "delete":
		m.modal = nil
		if md.Choice() == 1 {
			m.doDelete(md.Data.(string))
		}
		return nil
	case "quit":
		m.modal = nil
		if md.Choice() == 1 {
			return tea.Quit
		}
		return nil
	case "close_dirty":
		m.modal = nil
		path, _ := md.Data.(string)
		for i, d := range m.docs {
			if d.path != path {
				continue
			}
			switch md.Choice() {
			case 1:
				if m.save(d) {
					m.closeDoc(i, true)
				}
			case 2:
				m.closeDoc(i, true)
			}
			break
		}
		return nil
	case "method":
		it, _ := md.Chosen()
		m.modal = nil
		if v, _ := it.Value.(string); v == "" {
			m.modal = components.NewPrompt("method_custom", "HTTP method", "")
		} else if d := m.curDoc(); d != nil {
			d.req.Method = v
			d.refreshDirty()
		}
		return nil
	case "method_custom":
		if d := m.curDoc(); d != nil {
			if name := strings.ToUpper(strings.TrimSpace(md.Ed.Text())); name != "" {
				d.req.Method = name
				d.refreshDirty()
			}
		}
	case "bodykind":
		it, _ := md.Chosen()
		if d := m.curDoc(); d != nil {
			d.req.Body.Kind = it.Value.(core.BodyKind)
			d.updateTabLabels()
			d.refreshDirty()
			m.ensureFocus()
		}
	case "authkind":
		it, _ := md.Chosen()
		if d := m.curDoc(); d != nil {
			d.setAuthKind(it.Value.(core.AuthKind), "")
			m.ensureFocus()
		}
	case "env":
		it, _ := md.Chosen()
		m.modal = nil
		m.chooseEnv(it.Value.(string))
		return nil
	case "newenv":
		name := strings.TrimSpace(md.Ed.Text())
		if name == "" {
			md.Err = "the name is empty"
			return nil
		}
		if err := m.createEnv(md.Data.(string), name); err != nil {
			md.Err = err.Error()
			return nil
		}
	case "delenv":
		m.modal = nil
		if md.Choice() == 1 {
			m.deleteActiveEnv()
		}
		return nil
	case "ctx_tree", "ctx_doc":
		it, _ := md.Chosen()
		m.modal = nil
		return m.runMenu(it.Value.(string))
	case "search":
		it, _ := md.Chosen()
		m.modal = nil
		path := it.Value.(string)
		m.reveal(path)
		if m.openDoc(path) != nil {
			m.setFocus(fURL)
		}
		return nil
	case "save_resp":
		if err := m.writeResponse(md); err != nil {
			md.Err = err.Error()
			return nil
		}
	}
	if m.modal == md {
		m.modal = nil
	}
	return nil
}

func (m *Model) doRename(path, name string) error {
	n := m.tree.Find(path)
	if n == nil {
		return fmt.Errorf("the item does not exist any more")
	}
	newPath, err := m.ws.Rename(n, name)
	if err != nil {
		return err
	}
	m.remap(path, newPath)
	m.afterTreeChange(newPath)
	return nil
}

func (m *Model) doDelete(path string) {
	n := m.tree.Find(path)
	if n == nil {
		return
	}
	if err := m.ws.Delete(n); err != nil {
		m.fail("Cannot delete: %v", err)
		return
	}
	for i := len(m.docs) - 1; i >= 0; i-- {
		if _, ok := store.RemapPath(m.docs[i].path, path, path); ok {
			m.closeDoc(i, true)
		}
	}
	idx := m.side.selIndex()
	m.afterTreeChange("")
	m.side.selectIndex(min(idx, len(m.side.rows)-1))
	m.say("Deleted %s", n.Name)
}

// --- pickers ---

func (m *Model) openMethodPicker() {
	if m.curDoc() == nil {
		return
	}
	var items []components.PickerItem
	for _, v := range core.MethodList {
		items = append(items, components.PickerItem{Label: v, Value: v})
	}
	items = append(items, components.PickerItem{Label: "Other…", Detail: "type a method", Value: ""})
	m.modal = components.NewPicker("method", "HTTP method", items, false)
}

func (m *Model) openKindPicker() {
	d := m.curDoc()
	if d == nil {
		return
	}
	switch d.reqTabs.Active {
	case tabBody:
		var items []components.PickerItem
		desc := map[core.BodyKind]string{
			core.BodyNone: "no body", core.BodyJSON: "application/json", core.BodyXML: "application/xml",
			core.BodyText: "text/plain", core.BodyHTML: "text/html", core.BodyForm: "x-www-form-urlencoded",
			core.BodyMultipart: "multipart/form-data (@file for a file)", core.BodyBinary: "one file",
			core.BodyGraphQL: "query and variables",
		}
		for _, k := range core.BodyKinds {
			items = append(items, components.PickerItem{Label: string(k), Detail: desc[k], Value: k})
		}
		m.modal = components.NewPicker("bodykind", "Body type", items, false)
	case tabAuth:
		var items []components.PickerItem
		desc := map[core.AuthKind]string{
			core.AuthInherit: "use the folder or collection", core.AuthNone: "no authentication",
			core.AuthBasic: "user and password", core.AuthBearer: "token", core.AuthAPIKey: "key in header or query",
			core.AuthDigest: "user and password (digest)",
		}
		for _, k := range core.AuthKinds {
			items = append(items, components.PickerItem{Label: string(k), Detail: desc[k], Value: k})
		}
		m.modal = components.NewPicker("authkind", "Authentication", items, false)
	}
}

func (m *Model) openSearch() {
	var items []components.PickerItem
	for _, c := range m.tree.Collections {
		c.Walk(func(n *store.Node) {
			if n.Kind != store.KindRequest {
				return
			}
			var trail []string
			for p := n.Parent; p != nil; p = p.Parent {
				trail = append([]string{p.Name}, trail...)
			}
			detail := strings.Join(trail, " / ") + "  " + methodShort(n.Req.Method) + " " + n.Req.URL
			items = append(items, components.PickerItem{Label: n.Name, Detail: detail, Value: n.Path})
		})
	}
	if len(items) == 0 {
		m.say("There are no requests to search")
		return
	}
	m.modal = components.NewPicker("search", "Search requests", items, true)
}

// --- context menus ---

func (m *Model) openContextMenu() {
	if m.focus == fDocTabs {
		m.openDocMenu()
		return
	}
	n := m.side.selected()
	var items []components.PickerItem
	add := func(label, key string) { items = append(items, components.PickerItem{Label: label, Value: key}) }
	switch {
	case n == nil:
		add("New collection", "new_collection")
	case n.Kind == store.KindRequest:
		add("Open", "open")
		add("Rename", "rename")
		add("Duplicate", "duplicate")
		add("Move up", "up")
		add("Move down", "down")
		add("New request here", "new_request")
		add("New folder here", "new_folder")
		add("Delete", "delete")
	default:
		add("New request", "new_request")
		add("New folder", "new_folder")
		add("Settings: headers, auth, variables", "settings")
		add("Rename", "rename")
		if n.Kind == store.KindFolder {
			add("Duplicate", "duplicate")
			add("Move up", "up")
			add("Move down", "down")
		} else {
			add("New collection", "new_collection")
		}
		add("Delete", "delete")
	}
	title := "Actions"
	if n != nil {
		title = n.Name
	}
	m.modal = components.NewPicker("ctx_tree", title, items, false)
}

func (m *Model) openDocMenu() {
	d := m.curDoc()
	if d == nil {
		return
	}
	pin := "Pin tab"
	if d.pinned {
		pin = "Unpin tab"
	}
	items := []components.PickerItem{
		{Label: "Save", Value: "save"},
		{Label: pin, Value: "pin"},
		{Label: "Close", Value: "close"},
		{Label: "Close other tabs", Value: "close_others"},
		{Label: "Zen mode", Value: "zen"},
		{Label: "Show in the tree", Value: "reveal"},
	}
	m.modal = components.NewPicker("ctx_doc", d.node.Name, items, false)
}

func (m *Model) runMenu(key string) tea.Cmd {
	switch key {
	case "open":
		if n := m.side.selected(); n != nil && m.openDoc(n.Path) != nil {
			m.setFocus(fURL)
		}
	case "rename":
		m.askRename()
	case "duplicate":
		m.duplicateSelected()
	case "up":
		m.shiftSelected(-1)
	case "down":
		m.shiftSelected(1)
	case "delete":
		m.askDelete()
	case "new_request":
		m.askNewRequest()
	case "new_folder":
		m.askNewFolder()
	case "new_collection":
		m.askNewCollection()
	case "settings":
		m.openMetaOverlay()
	case "save":
		m.saveCurrent()
	case "pin":
		if d := m.curDoc(); d != nil {
			d.pinned = !d.pinned
		}
	case "close":
		return m.closeDoc(m.cur, false)
	case "zen":
		m.zen = !m.zen
		m.relayout()
		m.ensureFocus()
	case "close_others":
		keep := m.curDoc()
		for i := len(m.docs) - 1; i >= 0; i-- {
			if m.docs[i] != keep && !m.docs[i].pinned && !m.docs[i].dirty {
				m.closeDoc(i, true)
			}
		}
	case "reveal":
		if d := m.curDoc(); d != nil {
			m.reveal(d.path)
			m.setFocus(fSidebar)
		}
	}
	return nil
}

// --- environments ---

const (
	envNone = ""
	envNew  = "\x00new"
	envDel  = "\x00del"
	envEdit = "\x00edit"
)

func (m *Model) openEnvPicker() {
	c := m.currentCollection()
	if c == nil {
		m.say("There is no collection")
		return
	}
	ce := m.envs.coll[c.Path]
	active := ce.local.ActiveEnv
	mark := func(name string) string {
		if name == active {
			return "✓ " + name
		}
		return "  " + name
	}
	items := []components.PickerItem{{Label: mark(envNone) + "(no environment)", Value: envNone}}
	if active == "" {
		items[0].Label = "✓ (no environment)"
	} else {
		items[0].Label = "  (no environment)"
	}
	for _, n := range ce.names {
		items = append(items, components.PickerItem{Label: mark(n), Value: n})
	}
	items = append(items, components.PickerItem{Label: "+ New environment…", Value: envNew})
	if active != "" {
		items = append(items, components.PickerItem{Label: "- Delete environment \"" + active + "\"…", Value: envDel})
	}
	items = append(items, components.PickerItem{Label: "Edit variables…", Value: envEdit})
	m.modal = components.NewPicker("env", "Environment of "+c.Name, items, false)
	m.modal.Data = c.Path
	// Start on the active environment.
	for i, it := range items {
		if it.Value == active {
			for j := 0; j < i; j++ {
				m.modal.HandleKey(tea.KeyPressMsg{Code: tea.KeyDown})
			}
			break
		}
	}
}

func (m *Model) chooseEnv(value string) {
	c := m.currentCollection()
	if c == nil {
		return
	}
	switch value {
	case envNew:
		m.modal = components.NewPrompt("newenv", "New environment", "staging")
		m.modal.Data = c.Path
		return
	case envDel:
		m.modal = components.NewConfirm("delenv", "Delete environment",
			"Delete the environment \""+m.envs.coll[c.Path].local.ActiveEnv+"\"? You cannot undo this.", "Cancel", "Delete")
		return
	case envEdit:
		m.openEnvOverlay()
		return
	}
	ce := m.envs.coll[c.Path]
	ce.local.ActiveEnv = value
	if err := m.ws.SaveLocal(c.Path, ce.local); err != nil {
		m.fail("Cannot save: %v", err)
		return
	}
	m.loadEnvs()
	m.refreshAllRes()
	if value == "" {
		m.say("No environment")
	} else {
		m.say("Environment: %s", value)
	}
}

func (m *Model) createEnv(collPath, name string) error {
	if err := m.ws.SaveEnv(collPath, core.Environment{Name: name}); err != nil {
		return err
	}
	ce := m.envs.coll[collPath]
	ce.local.ActiveEnv = name
	if err := m.ws.SaveLocal(collPath, ce.local); err != nil {
		return err
	}
	m.loadEnvs()
	m.refreshAllRes()
	m.say("Environment %s created. Press alt+e to add variables.", name)
	return nil
}

func (m *Model) deleteActiveEnv() {
	c := m.currentCollection()
	if c == nil {
		return
	}
	ce := m.envs.coll[c.Path]
	name := ce.local.ActiveEnv
	if err := m.ws.DeleteEnv(c.Path, name); err != nil {
		m.fail("Cannot delete: %v", err)
		return
	}
	ce.local.ActiveEnv = ""
	_ = m.ws.SaveLocal(c.Path, ce.local)
	m.loadEnvs()
	m.refreshAllRes()
	m.say("Deleted environment %s", name)
}

// --- response: copy and save ---

func (m *Model) copyResponse() tea.Cmd {
	d := m.curDoc()
	if d == nil || d.resp == nil {
		m.say("There is no response to copy")
		return nil
	}
	text := string(d.resp.Body)
	if d.respTabs.Active == rtabHeaders || d.respTabs.Active == rtabRaw || d.respTabs.Active == rtabCookies || d.respTabs.Active == rtabTiming {
		text = strings.Join(d.viewers[d.respTabs.Active].Lines, "\n")
	}
	if err := writeClipboard(text); err != nil {
		// The terminal clipboard (OSC 52) can still work, for example over SSH.
		m.say("Copied with the terminal clipboard (%d bytes)", len(text))
	} else {
		m.say("Copied %d bytes", len(text))
	}
	return tea.SetClipboard(text)
}

type saveState struct{ confirmed string }

func (m *Model) askSaveResponse() {
	d := m.curDoc()
	if d == nil || d.resp == nil {
		m.say("There is no response to save")
		return
	}
	ext := ".txt"
	ct := strings.ToLower(d.resp.ContentType)
	switch {
	case strings.Contains(ct, "json"):
		ext = ".json"
	case strings.Contains(ct, "html"):
		ext = ".html"
	case strings.Contains(ct, "xml"):
		ext = ".xml"
	case components.IsBinary(d.resp.Body):
		ext = ".bin"
	}
	m.modal = components.NewPrompt("save_resp", "Save the response body to a file", "response"+ext)
	m.modal.Data = &saveState{}
}

func (m *Model) writeResponse(md *components.Modal) error {
	d := m.curDoc()
	if d == nil || d.resp == nil {
		return fmt.Errorf("there is no response")
	}
	path := strings.TrimSpace(md.Ed.Text())
	if path == "" {
		return fmt.Errorf("the path is empty")
	}
	st := md.Data.(*saveState)
	if _, err := os.Stat(path); err == nil && st.confirmed != path {
		st.confirmed = path
		return fmt.Errorf("the file exists. Press enter again to replace it")
	}
	if err := os.WriteFile(path, d.resp.Body, 0o644); err != nil {
		return err
	}
	m.say("Saved %d bytes to %s", len(d.resp.Body), path)
	return nil
}
