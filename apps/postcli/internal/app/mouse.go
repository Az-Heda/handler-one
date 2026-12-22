package app

import (
	"strings"

	tea "charm.land/bubbletea/v2"

	"handler-one/apps/postcli/internal/ui/keymap"
)

func (m *Model) onClick(msg tea.MouseClickMsg) tea.Cmd {
	if m.modal != nil {
		if msg.Button == tea.MouseLeft {
			return m.finishModal(m.modal.Click(msg.X, msg.Y))
		}
		return nil
	}
	if m.overlay != nil {
		m.overlayClick(msg)
		return nil
	}
	id, ok := m.zones.Hit(msg.X, msg.Y)
	if !ok {
		return nil
	}
	if msg.Button == tea.MouseRight {
		if m.cfg.Mouse.RightClickMenu {
			m.onRightClick(id, msg)
		}
		return nil
	}
	if msg.Button != tea.MouseLeft {
		return nil
	}
	double := m.clicks.Register(id, m.now())
	d := m.curDoc()
	switch {
	case id == "handle:v":
		if double {
			m.sidebarW = m.cfg.UI.Sidebar.Width
			m.relayout()
		} else {
			m.drag = dragVertical
		}
	case id == "handle:h":
		if double {
			m.reqFrac = m.cfg.UI.RequestShare
			m.relayout()
		} else {
			m.drag = dragHorizontal
		}
	case strings.HasPrefix(id, "help:"):
		cmd, _ := m.do(keymap.Action(strings.TrimPrefix(id, "help:")))
		return cmd
	case id == "status:env":
		m.openEnvPicker()
	case id == "status:settings":
		m.openSettings()
	case id == "side:plus":
		m.setFocus(fSidebar)
		m.openContextMenu()
	case id == "side:rows":
		m.setFocus(fSidebar)
		m.sidebarClick(msg, double)
	case id == "doctab:new":
		m.askNewRequest()
	case id == "doctab":
		m.docTabClick(msg)
	case id == "pane:sidebar":
		m.setFocus(fSidebar)
	case d == nil:
		// The other zones need an open request.
	case id == "method":
		m.setFocus(fMethod)
		m.openMethodPicker()
	case id == "url":
		m.setFocus(fURL)
		d.url.Click(msg.X, msg.Y)
	case id == "send":
		m.setFocus(fSend)
		cmd, _ := m.do(keymap.Send)
		return cmd
	case id == "reqtabs":
		if i, _, ok := d.reqTabs.Hit(msg.X, msg.Y); ok {
			d.reqTabs.Active = i
			m.ensureFocus()
		}
		m.setFocus(fReqTabs)
	case id == "kind":
		m.setFocus(fKind)
		m.openKindPicker()
	case id == "content" || id == "content2":
		a, b := d.contents()
		w := a
		f := fContent
		if id == "content2" {
			w, f = b, fContent2
		}
		if w != nil {
			m.setFocus(f)
			w.Click(msg.X, msg.Y)
			m.afterEdit()
		}
	case id == "resptabs":
		if i, _, ok := d.respTabs.Hit(msg.X, msg.Y); ok {
			d.respTabs.Active = i
		}
		m.setFocus(fRespTabs)
	case id == "respbody" || id == "pane:response":
		m.setFocus(fRespBody)
	case id == "pane:request":
		m.setFocus(fURL)
	}
	return nil
}

func (m *Model) onRightClick(id string, msg tea.MouseClickMsg) {
	switch id {
	case "side:rows":
		if i, ok := m.side.rowAt(msg.X, msg.Y); ok {
			m.side.selectIndex(i)
		}
		m.setFocus(fSidebar)
		m.openContextMenu()
	case "doctab":
		if i, _, ok := m.doctabs.Hit(msg.X, msg.Y); ok {
			m.cur = i
			m.ensureFocus()
			m.setFocus(fDocTabs)
			m.openDocMenu()
		}
	}
}

// sidebarClick selects a row. A click on a request opens it. A click on a folder opens or closes it.
func (m *Model) sidebarClick(msg tea.MouseClickMsg, double bool) {
	i, ok := m.side.rowAt(msg.X, msg.Y)
	if !ok {
		return
	}
	row := m.side.rows[i]
	m.side.selectIndex(i)
	n := row.node
	m.drag, m.dragPath, m.dragMoved = dragTreeRow, n.Path, false
	if n.IsDir() {
		return // a folder opens or closes when the button is released, so a drag does not close it
	}
	if m.openDoc(n.Path) != nil && double {
		m.setFocus(fURL)
	}
}

func (m *Model) docTabClick(msg tea.MouseClickMsg) {
	i, onClose, ok := m.doctabs.Hit(msg.X, msg.Y)
	if !ok {
		m.setFocus(fDocTabs)
		return
	}
	if onClose {
		m.closeDoc(i, false)
		return
	}
	m.cur = i
	m.ensureFocus()
	m.setFocus(fDocTabs)
	m.drag, m.dragIdx, m.dragMoved = dragDocTab, i, false
}

func (m *Model) onMotion(msg tea.MouseMotionMsg) {
	switch m.drag {
	case dragVertical:
		if m.cfg.UI.Sidebar.Position == "right" {
			m.sidebarW = m.w - msg.X
		} else {
			m.sidebarW = msg.X + 1
		}
		m.relayout()
	case dragHorizontal:
		switch {
		case m.lay.Vertical && m.lay.MainW > 0:
			m.reqFrac = float64(msg.X+1-m.lay.Request.X) / float64(m.lay.MainW)
			m.relayout()
		case m.lay.MainH > 0:
			m.reqFrac = float64(msg.Y) / float64(m.lay.MainH)
			m.relayout()
		}
	case dragTreeRow:
		m.dragMoved = true
		m.dropRow = -1
		if i, ok := m.side.rowAt(msg.X, msg.Y); ok && m.side.rows[i].node.Path != m.dragPath {
			m.dropRow = i
		}
	case dragDocTab:
		m.dragMoved = true
	}
}

func (m *Model) onRelease(msg tea.MouseReleaseMsg) tea.Cmd {
	kind, moved := m.drag, m.dragMoved
	m.drag, m.dragMoved = dragNone, false
	switch kind {
	case dragTreeRow:
		row := m.dropRow
		m.dropRow = -1
		switch {
		case moved && row >= 0:
			m.dropOnRow(m.dragPath, row)
		case !moved:
			if n := m.tree.Find(m.dragPath); n != nil && n.IsDir() {
				m.side.expanded[n.Path] = !m.side.expanded[n.Path]
				m.side.rebuild(m.tree)
			}
		}
	case dragDocTab:
		if moved {
			if i, _, ok := m.doctabs.Hit(msg.X, msg.Y); ok {
				m.moveDoc(m.dragIdx, i)
			}
		}
	}
	return nil
}

func (m *Model) onWheel(msg tea.MouseWheelMsg) {
	dir := 0
	switch msg.Button {
	case tea.MouseWheelUp:
		dir = -1
	case tea.MouseWheelDown:
		dir = 1
	default:
		return
	}
	if m.modal != nil {
		m.modal.Wheel(dir)
		return
	}
	if m.overlay != nil {
		if m.overlay.body.Contains(msg.X, msg.Y) {
			m.overlay.page().widget().Wheel(dir * m.wheelStep)
		}
		return
	}
	id, ok := m.zones.Hit(msg.X, msg.Y)
	if !ok {
		return
	}
	d := m.curDoc()
	switch {
	case id == "side:rows" || id == "pane:sidebar" || id == "handle:v":
		s := &m.side
		s.top = min(max(s.top+dir*m.wheelStep, 0), max(len(s.rows)-s.rect.H, 0))
	case d == nil:
	case id == "content" || id == "content2":
		a, b := d.contents()
		w := a
		if id == "content2" {
			w = b
		}
		if w != nil {
			w.Wheel(dir * m.wheelStep)
		}
	case id == "respbody" || id == "resptabs" || id == "pane:response":
		d.viewers[d.respTabs.Active].Scroll(dir*m.wheelStep, 0)
	}
}
