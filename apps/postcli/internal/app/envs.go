package app

import (
	"handler-one/apps/postcli/internal/core"
	"handler-one/apps/postcli/internal/store"
)

type collEnv struct {
	local store.Local
	env   core.Environment // the active environment (empty when there is none)
	names []string
}

type envState struct {
	globals []core.KV
	coll    map[string]*collEnv
}

// loadEnvs reads the global variables and, for each collection, the private data and the active environment.
func (m *Model) loadEnvs() {
	m.envs = envState{coll: map[string]*collEnv{}}
	if g, err := m.ws.LoadGlobals(); err == nil {
		m.envs.globals = g
	} else {
		m.fail("Cannot read globals: %v", err)
	}
	for _, c := range m.tree.Collections {
		ce := &collEnv{}
		if l, err := m.ws.LoadLocal(c.Path); err == nil {
			ce.local = l
		}
		ce.names, _ = m.ws.ListEnvs(c.Path)
		if ce.local.ActiveEnv != "" {
			if env, err := m.ws.LoadEnv(c.Path, ce.local.ActiveEnv); err == nil {
				ce.env = env
			}
		}
		m.envs.coll[c.Path] = ce
	}
}

// refreshRes rebuilds the variables of a request.
// Order of priority: private variables, active environment, globals, folders (nearest first), collection.
func (m *Model) refreshRes(d *Doc) {
	var scopes []core.Scope
	if d.node != nil {
		if ce := m.envs.coll[d.node.Collection().Path]; ce != nil {
			scopes = append(scopes, core.ScopeFromKV(ce.local.Variables), core.ScopeFromKV(ce.env.Variables))
		}
	}
	scopes = append(scopes, core.ScopeFromKV(m.envs.globals))
	if d.node != nil {
		for p := d.node.Parent; p != nil; p = p.Parent {
			scopes = append(scopes, core.ScopeFromKV(p.Meta.Variables))
		}
	}
	d.res = core.Resolver{Scopes: scopes}
}

func (m *Model) refreshAllRes() {
	for _, d := range m.docs {
		m.refreshRes(d)
	}
}

// activeEnvName returns the name of the active environment of the current collection.
func (m *Model) activeEnvName() string {
	if c := m.currentCollection(); c != nil {
		if ce := m.envs.coll[c.Path]; ce != nil {
			return ce.local.ActiveEnv
		}
	}
	return ""
}

// currentCollection is the collection of the current request, or of the selected tree node.
func (m *Model) currentCollection() *store.Node {
	if d := m.curDoc(); d != nil && d.node != nil && m.focus != fSidebar {
		return d.node.Collection()
	}
	if n := m.side.selected(); n != nil {
		return n.Collection()
	}
	if d := m.curDoc(); d != nil && d.node != nil {
		return d.node.Collection()
	}
	if len(m.tree.Collections) > 0 {
		return m.tree.Collections[0]
	}
	return nil
}
