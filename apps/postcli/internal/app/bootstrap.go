package app

import (
	"handler-one/apps/postcli/internal/core"
	"handler-one/apps/postcli/internal/store"
)

// Bootstrap creates a sample collection when the workspace has no collection.
func Bootstrap(ws *store.Workspace) error {
	t, err := ws.Load()
	if err != nil {
		return err
	}
	if len(t.Collections) > 0 {
		return nil
	}
	cp, err := ws.NewCollection("My collection")
	if err != nil {
		return err
	}
	t, err = ws.Load()
	if err != nil {
		return err
	}
	coll := t.Find(cp)
	rp, err := ws.NewRequest(coll, "Sample request")
	if err != nil {
		return err
	}
	t, err = ws.Load()
	if err != nil {
		return err
	}
	n := t.Find(rp)
	n.Req.URL = "{{base_url}}/get"
	n.Req.Headers = []core.KV{{Key: "Accept", Value: "application/json"}}
	if err := ws.SaveRequest(n); err != nil {
		return err
	}
	if err := ws.SaveEnv(cp, core.Environment{Name: "example", Variables: []core.KV{{Key: "base_url", Value: "https://httpbin.org"}}}); err != nil {
		return err
	}
	return ws.SaveLocal(cp, store.Local{ActiveEnv: "example"})
}
