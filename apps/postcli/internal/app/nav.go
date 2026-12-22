package app

import (
	tea "charm.land/bubbletea/v2"

	"handler-one/apps/postcli/internal/core"
	"handler-one/apps/postcli/internal/store"
	"handler-one/apps/postcli/internal/ui/keymap"
)

// nav handles the navigation actions for the focus targets that do not take text.
// It returns false when the action does nothing for the focus target.
func (m *Model) nav(a keymap.Action) (tea.Cmd, bool) {
	d := m.curDoc()
	switch m.focus {
	case fSidebar:
		return m.navSidebar(a)
	case fDocTabs:
		switch a {
		case keymap.NavLeft:
			m.switchDoc(-1)
		case keymap.NavRight:
			m.switchDoc(1)
		case keymap.NavHome:
			m.cur = 0
		case keymap.NavEnd:
			m.cur = len(m.docs) - 1
		case keymap.NavSelect, keymap.NavDown:
			m.setFocus(fURL)
		default:
			return nil, false
		}
		return nil, true
	case fMethod:
		if d == nil {
			return nil, false
		}
		switch a {
		case keymap.NavLeft, keymap.NavRight:
			step := 1
			if a == keymap.NavLeft {
				step = -1
			}
			idx := 0
			for i, v := range core.MethodList {
				if v == d.req.Method {
					idx = i
				}
			}
			n := len(core.MethodList)
			d.req.Method = core.MethodList[((idx+step)%n+n)%n]
			d.refreshDirty()
		case keymap.NavSelect:
			m.openMethodPicker()
		default:
			return nil, false
		}
		return nil, true
	case fSend:
		if a == keymap.NavSelect {
			return m.do(keymap.Send)
		}
		return nil, false
	case fReqTabs:
		if d == nil {
			return nil, false
		}
		switch a {
		case keymap.NavLeft:
			d.reqTabs.Prev()
		case keymap.NavRight:
			d.reqTabs.Next()
		case keymap.NavHome:
			d.reqTabs.Active = 0
		case keymap.NavEnd:
			d.reqTabs.Active = len(d.reqTabs.Items) - 1
		case keymap.NavSelect, keymap.NavDown:
			r := m.ring()
			for i, v := range r {
				if v == fReqTabs && i+1 < len(r) {
					m.focus = r[i+1]
				}
			}
		default:
			return nil, false
		}
		m.ensureFocus()
		return nil, true
	case fKind:
		if d == nil {
			return nil, false
		}
		switch a {
		case keymap.NavLeft:
			m.cycleKind(d, -1)
		case keymap.NavRight:
			m.cycleKind(d, 1)
		case keymap.NavSelect:
			m.openKindPicker()
		default:
			return nil, false
		}
		return nil, true
	case fRespTabs:
		if d == nil {
			return nil, false
		}
		switch a {
		case keymap.NavLeft:
			d.respTabs.Prev()
		case keymap.NavRight:
			d.respTabs.Next()
		case keymap.NavHome:
			d.respTabs.Active = 0
		case keymap.NavEnd:
			d.respTabs.Active = len(d.respTabs.Items) - 1
		case keymap.NavSelect, keymap.NavDown:
			m.setFocus(fRespBody)
		default:
			return nil, false
		}
		return nil, true
	case fRespBody:
		if d == nil {
			return nil, false
		}
		v := &d.viewers[d.respTabs.Active]
		switch a {
		case keymap.NavUp:
			v.Scroll(-1, 0)
		case keymap.NavDown:
			v.Scroll(1, 0)
		case keymap.NavPgUp:
			v.Scroll(-v.PageSize(), 0)
		case keymap.NavPgDown:
			v.Scroll(v.PageSize(), 0)
		case keymap.NavHome:
			v.ScrollTo(0)
		case keymap.NavEnd:
			v.Bottom()
		case keymap.NavLeft:
			v.Scroll(0, -4)
		case keymap.NavRight:
			v.Scroll(0, 4)
		default:
			return nil, false
		}
		return nil, true
	}
	return nil, false
}

// cycleKind selects the previous or next body type or auth type.
func (m *Model) cycleKind(d *Doc, step int) {
	switch d.reqTabs.Active {
	case tabBody:
		idx := 0
		for i, k := range core.BodyKinds {
			if k == d.req.Body.Kind {
				idx = i
			}
		}
		n := len(core.BodyKinds)
		d.req.Body.Kind = core.BodyKinds[((idx+step)%n+n)%n]
		d.updateTabLabels()
		d.refreshDirty()
	case tabAuth:
		idx := 0
		for i, k := range core.AuthKinds {
			if k == d.req.Auth.Kind {
				idx = i
			}
		}
		n := len(core.AuthKinds)
		d.setAuthKind(core.AuthKinds[((idx+step)%n+n)%n], "")
	}
	m.ensureFocus()
}

func (m *Model) navSidebar(a keymap.Action) (tea.Cmd, bool) {
	s := &m.side
	n := s.selected()
	switch a {
	case keymap.NavUp:
		s.move(-1)
	case keymap.NavDown:
		s.move(1)
	case keymap.NavPgUp:
		s.move(-max(s.rect.H-1, 1))
	case keymap.NavPgDown:
		s.move(max(s.rect.H-1, 1))
	case keymap.NavHome:
		s.selectIndex(0)
	case keymap.NavEnd:
		s.selectIndex(len(s.rows) - 1)
	case keymap.NavRight:
		if n == nil {
			break
		}
		if n.IsDir() {
			if !s.expanded[n.Path] {
				s.expanded[n.Path] = true
				s.rebuild(m.tree)
			} else if len(n.Children) > 0 {
				s.move(1)
			}
		}
	case keymap.NavLeft:
		if n == nil {
			break
		}
		if n.IsDir() && s.expanded[n.Path] {
			s.expanded[n.Path] = false
			s.rebuild(m.tree)
		} else if n.Parent != nil {
			s.sel = n.Parent.Path
			s.follow = true
		}
	case keymap.NavSelect:
		if n == nil {
			break
		}
		if n.Kind == store.KindRequest {
			if m.openDoc(n.Path) != nil {
				m.setFocus(fURL)
			}
		} else {
			s.expanded[n.Path] = !s.expanded[n.Path]
			s.rebuild(m.tree)
		}
	default:
		return nil, false
	}
	return nil, true
}
