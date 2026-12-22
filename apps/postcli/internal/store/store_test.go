package store

import (
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"

	"handler-one/apps/postcli/internal/core"
)

func newWS(t *testing.T) *Workspace {
	t.Helper()
	w, err := Open(filepath.Join(t.TempDir(), "ws"))
	if err != nil {
		t.Fatal(err)
	}
	return w
}

func load(t *testing.T, w *Workspace) *Tree {
	t.Helper()
	tr, err := w.Load()
	if err != nil {
		t.Fatal(err)
	}
	if len(tr.Errors) > 0 {
		t.Fatalf("load errors: %v", tr.Errors)
	}
	return tr
}

func names(list []*Node) []string {
	var out []string
	for _, n := range list {
		out = append(out, n.Name)
	}
	return out
}

// build creates: API/{Users(folder){list,create}, health}
func build(t *testing.T, w *Workspace) (*Tree, *Node) {
	t.Helper()
	cp, err := w.NewCollection("API")
	if err != nil {
		t.Fatal(err)
	}
	tr := load(t, w)
	coll := tr.Find(cp)
	fp, err := w.NewFolder(coll, "Users")
	if err != nil {
		t.Fatal(err)
	}
	tr = load(t, w)
	folder := tr.Find(fp)
	for _, n := range []string{"list", "create"} {
		if _, err := w.NewRequest(folder, n); err != nil {
			t.Fatal(err)
		}
		tr = load(t, w)
		folder = tr.Find(fp)
	}
	if _, err := w.NewRequest(tr.Find(cp), "health"); err != nil {
		t.Fatal(err)
	}
	tr = load(t, w)
	return tr, tr.Find(cp)
}

func TestCreateAndLoad(t *testing.T) {
	w := newWS(t)
	_, coll := build(t, w)
	if got := names(coll.Children); !reflect.DeepEqual(got, []string{"Users", "health"}) {
		t.Errorf("collection children = %v", got)
	}
	users := coll.Children[0]
	// Items keep creation order, not alphabetical order.
	if got := names(users.Children); !reflect.DeepEqual(got, []string{"list", "create"}) {
		t.Errorf("folder children = %v", got)
	}
	req := users.Children[0]
	if req.Req.Method != "GET" || req.Parent != users || req.Collection() != coll {
		t.Errorf("request: %+v", req.Req)
	}
	if _, err := os.Stat(filepath.Join(w.Root, ".gitignore")); err != nil {
		t.Error(".gitignore missing")
	}
}

func TestGitignoreIsKeptAndExtended(t *testing.T) {
	root := filepath.Join(t.TempDir(), "ws")
	os.MkdirAll(root, 0o755)
	os.WriteFile(filepath.Join(root, ".gitignore"), []byte("node_modules"), 0o644)
	if _, err := Open(root); err != nil {
		t.Fatal(err)
	}
	if _, err := Open(root); err != nil { // twice: no duplicates
		t.Fatal(err)
	}
	data, _ := os.ReadFile(filepath.Join(root, ".gitignore"))
	want := "node_modules\n*.secrets.yaml\n.local.yaml\n"
	if string(data) != want {
		t.Errorf("gitignore = %q, want %q", data, want)
	}
}

func TestNameErrorsAndUniqueFiles(t *testing.T) {
	w := newWS(t)
	if _, err := w.NewCollection("  "); err == nil {
		t.Error("empty name must fail")
	}
	p1, _ := w.NewCollection("My API")
	p2, _ := w.NewCollection("My API")
	if p1 == p2 || filepath.Base(p1) != "my-api" || filepath.Base(p2) != "my-api-2" {
		t.Errorf("paths: %s %s", p1, p2)
	}
	tr := load(t, w)
	if _, err := w.NewRequest(nil, "x"); err == nil {
		t.Error("nil parent must fail")
	}
	r, _ := w.NewRequest(tr.Collections[0], "a")
	tr = load(t, w)
	if _, err := w.NewRequest(tr.Find(r), "b"); err == nil {
		t.Error("a request cannot be a parent")
	}
	if got := slug("  Ünï/Cøde ?! "); got != "n-c-de" {
		t.Errorf("slug = %q", got)
	}
}

func TestSaveRequestRoundTrip(t *testing.T) {
	w := newWS(t)
	tr, coll := build(t, w)
	n := coll.Children[1] // health
	n.Req.URL = "https://x/{{id}}"
	n.Req.Method = "POST"
	n.Req.Params = []core.KV{{Key: "a", Value: "1"}, {Key: "b", Value: "2", Disabled: true}}
	n.Req.Body = core.Body{Kind: core.BodyJSON, Raw: "{\n  \"a\": 1\n}"}
	n.Req.Auth = core.Auth{Kind: core.AuthBearer, Token: "{{t}}"}
	if err := w.SaveRequest(n); err != nil {
		t.Fatal(err)
	}
	tr = load(t, w)
	got := tr.Find(n.Path)
	if !reflect.DeepEqual(got.Req, n.Req) {
		t.Errorf("got %+v\nwant %+v", got.Req, n.Req)
	}
}

func TestMetaRoundTrip(t *testing.T) {
	w := newWS(t)
	_, coll := build(t, w)
	coll.Meta.Headers = []core.KV{{Key: "X-A", Value: "1"}}
	coll.Meta.Auth = core.Auth{Kind: core.AuthBasic, Username: "u"}
	coll.Meta.Variables = []core.KV{{Key: "base", Value: "http://h"}}
	if err := w.SaveMeta(coll); err != nil {
		t.Fatal(err)
	}
	got := load(t, w).Find(coll.Path)
	if !reflect.DeepEqual(got.Meta.Headers, coll.Meta.Headers) || got.Meta.Auth != coll.Meta.Auth || !reflect.DeepEqual(got.Meta.Variables, coll.Meta.Variables) {
		t.Errorf("meta: %+v", got.Meta)
	}
	// Request below must see the inherited data.
	req := got.Children[1]
	eff := core.Effective(*req.Req, req.Parents())
	if len(eff.Headers) != 1 || eff.Auth.Kind != core.AuthBasic {
		t.Errorf("effective: %+v", eff)
	}
}

func TestBrokenFileIsReportedNotFatal(t *testing.T) {
	w := newWS(t)
	_, coll := build(t, w)
	os.WriteFile(filepath.Join(coll.Path, "bad.yaml"), []byte("name: [unclosed"), 0o644)
	tr, err := w.Load()
	if err != nil {
		t.Fatal(err)
	}
	if len(tr.Errors) != 1 || !strings.Contains(tr.Errors[0].Error(), "bad.yaml") {
		t.Errorf("errors: %v", tr.Errors)
	}
	if len(tr.Find(coll.Path).Children) != 2 {
		t.Error("other files must still load")
	}
}

func TestRename(t *testing.T) {
	w := newWS(t)
	_, coll := build(t, w)
	req := coll.Children[1]
	p, err := w.Rename(req, "Health Check")
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(p) != "health-check.yaml" {
		t.Errorf("path = %s", p)
	}
	tr := load(t, w)
	n := tr.Find(p)
	if n == nil || n.Name != "Health Check" || n.Req.Name != "Health Check" {
		t.Errorf("node: %+v", n)
	}
	if tr.Find(req.Path) != nil {
		t.Error("old file must be gone")
	}
	// Folder rename keeps the children.
	folder := tr.Find(coll.Path).Children[0]
	fp, err := w.Rename(folder, "People")
	if err != nil {
		t.Fatal(err)
	}
	tr = load(t, w)
	f := tr.Find(fp)
	if f == nil || f.Name != "People" || len(f.Children) != 2 {
		t.Errorf("folder: %+v", f)
	}
	if _, err := w.Rename(f, " "); err == nil {
		t.Error("empty name must fail")
	}
}

func TestDuplicateAndDelete(t *testing.T) {
	w := newWS(t)
	_, coll := build(t, w)
	users, health := coll.Children[0], coll.Children[1]

	cp, err := w.Duplicate(health)
	if err != nil {
		t.Fatal(err)
	}
	dp, err := w.Duplicate(users)
	if err != nil {
		t.Fatal(err)
	}
	tr := load(t, w)
	if n := tr.Find(cp); n == nil || n.Name != "health copy" {
		t.Errorf("request copy: %+v", n)
	}
	if n := tr.Find(dp); n == nil || n.Name != "Users copy" || len(n.Children) != 2 {
		t.Errorf("folder copy: %+v", n)
	}
	if _, err := w.Duplicate(coll); err == nil {
		t.Error("collection duplicate must fail")
	}

	if err := w.Delete(tr.Find(dp)); err != nil {
		t.Fatal(err)
	}
	if err := w.Delete(tr.Find(cp)); err != nil {
		t.Fatal(err)
	}
	tr = load(t, w)
	if tr.Find(dp) != nil || tr.Find(cp) != nil {
		t.Error("deleted nodes still exist")
	}
	// Never delete outside of the workspace.
	outside := &Node{Kind: KindRequest, Path: filepath.Dir(w.Root)}
	if err := w.Delete(outside); err == nil {
		t.Error("delete outside the workspace must fail")
	}
	if err := w.Delete(&Node{Kind: KindCollection, Path: w.Root}); err == nil {
		t.Error("delete of the root must fail")
	}
}

func TestShift(t *testing.T) {
	w := newWS(t)
	_, coll := build(t, w)
	users := coll.Children[0]
	create := users.Children[1]

	moved, err := w.Shift(create, -1)
	if err != nil || !moved {
		t.Fatalf("moved=%v err=%v", moved, err)
	}
	tr := load(t, w)
	if got := names(tr.Find(users.Path).Children); !reflect.DeepEqual(got, []string{"create", "list"}) {
		t.Errorf("after up: %v", got)
	}
	// At the edge nothing happens.
	first := tr.Find(users.Path).Children[0]
	if moved, err := w.Shift(first, -1); err != nil || moved {
		t.Errorf("edge: moved=%v err=%v", moved, err)
	}
	// Move the folder below the request in the collection.
	tr = load(t, w)
	if moved, _ := w.Shift(tr.Find(users.Path), 1); !moved {
		t.Error("folder must move down")
	}
	tr = load(t, w)
	if got := names(tr.Find(coll.Path).Children); !reflect.DeepEqual(got, []string{"health", "Users"}) {
		t.Errorf("collection order: %v", got)
	}
}

func TestMove(t *testing.T) {
	w := newWS(t)
	_, coll := build(t, w)
	users, health := coll.Children[0], coll.Children[1]

	p, err := w.Move(health, users, 1)
	if err != nil {
		t.Fatal(err)
	}
	tr := load(t, w)
	if got := names(tr.Find(users.Path).Children); !reflect.DeepEqual(got, []string{"list", "health", "create"}) {
		t.Errorf("users children: %v", got)
	}
	if tr.Find(p).Parent.Path != users.Path {
		t.Error("wrong parent")
	}

	// Move out to the collection, at the start.
	p, err = w.Move(tr.Find(p), tr.Find(coll.Path), 0)
	if err != nil {
		t.Fatal(err)
	}
	tr = load(t, w)
	if got := names(tr.Find(coll.Path).Children); !reflect.DeepEqual(got, []string{"health", "Users"}) {
		t.Errorf("collection children: %v", got)
	}

	// A folder cannot move into itself or into its own child.
	users = tr.Find(users.Path)
	if _, err := w.Move(users, users, 0); err == nil {
		t.Error("move into itself must fail")
	}
	if _, err := w.Move(tr.Find(coll.Path).Children[1], tr.Find(coll.Path), 5); err != nil {
		t.Errorf("index above the end must be accepted: %v", err)
	}
	if _, err := w.Move(tr.Find(coll.Path), users, 0); err == nil {
		t.Error("collection move must fail")
	}
}

func TestMoveNameConflict(t *testing.T) {
	w := newWS(t)
	_, coll := build(t, w)
	users := coll.Children[0]
	a, _ := w.NewRequest(coll, "list") // same name as users/list
	tr := load(t, w)
	p, err := w.Move(tr.Find(a), tr.Find(users.Path), 0)
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(p) != "list-2.yaml" {
		t.Errorf("path = %s", p)
	}
}

func TestRemapPath(t *testing.T) {
	sep := string(filepath.Separator)
	got, ok := RemapPath("a"+sep+"b"+sep+"c.yaml", "a"+sep+"b", "a"+sep+"x")
	if !ok || got != filepath.Join("a", "x", "c.yaml") {
		t.Errorf("got %q %v", got, ok)
	}
	if got, ok := RemapPath("a"+sep+"bb", "a"+sep+"b", "z"); ok {
		t.Errorf("a sibling with the same prefix must not match: %q", got)
	}
	if got, ok := RemapPath("a"+sep+"b", "a"+sep+"b", "z"); !ok || got != "z" {
		t.Errorf("same path: %q %v", got, ok)
	}
}

func TestFingerprint(t *testing.T) {
	w := newWS(t)
	_, coll := build(t, w)
	f1, _ := w.Fingerprint()
	f2, _ := w.Fingerprint()
	if f1 != f2 {
		t.Error("fingerprint must be stable")
	}
	coll.Children[1].Req.URL = "changed-url"
	if err := w.SaveRequest(coll.Children[1]); err != nil {
		t.Fatal(err)
	}
	if f3, _ := w.Fingerprint(); f3 == f1 {
		t.Error("fingerprint must change after a write")
	}
}

func TestEnvironmentsAndSecrets(t *testing.T) {
	w := newWS(t)
	_, coll := build(t, w)
	env := core.Environment{Name: "Staging", Variables: []core.KV{
		{Key: "host", Value: "stg.test"},
		{Key: "token", Value: "s3cret", Secret: true},
		{Key: "", Value: "ignored"},
	}}
	if err := w.SaveEnv(coll.Path, env); err != nil {
		t.Fatal(err)
	}
	main, _ := os.ReadFile(filepath.Join(coll.Path, "environments", "staging.yaml"))
	if strings.Contains(string(main), "s3cret") {
		t.Errorf("secret is in the main file:\n%s", main)
	}
	secPath := filepath.Join(coll.Path, "environments", "staging.secrets.yaml")
	sec, err := os.ReadFile(secPath)
	if err != nil || !strings.Contains(string(sec), "s3cret") {
		t.Fatalf("secrets file: %v %s", err, sec)
	}
	if runtime.GOOS != "windows" {
		if info, _ := os.Stat(secPath); info.Mode().Perm() != 0o600 {
			t.Errorf("secrets permission = %v", info.Mode().Perm())
		}
	}
	got, err := w.LoadEnv(coll.Path, "Staging")
	if err != nil {
		t.Fatal(err)
	}
	want := []core.KV{{Key: "host", Value: "stg.test"}, {Key: "token", Value: "s3cret", Secret: true}}
	if !reflect.DeepEqual(got.Variables, want) {
		t.Errorf("got %+v", got.Variables)
	}
	if names, _ := w.ListEnvs(coll.Path); !reflect.DeepEqual(names, []string{"Staging"}) {
		t.Errorf("list = %v", names)
	}

	// Unmark the secret: the secrets file must go away.
	env.Variables[1].Secret = false
	if err := w.SaveEnv(coll.Path, env); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(secPath); err == nil {
		t.Error("secrets file must be removed")
	}

	if err := w.DeleteEnv(coll.Path, "Staging"); err != nil {
		t.Fatal(err)
	}
	if names, _ := w.ListEnvs(coll.Path); len(names) != 0 {
		t.Errorf("list after delete = %v", names)
	}
	if env, err := w.LoadEnv(coll.Path, "missing"); err != nil || len(env.Variables) != 0 {
		t.Errorf("missing env: %+v %v", env, err)
	}
}

func TestGlobalsAndLocal(t *testing.T) {
	w := newWS(t)
	_, coll := build(t, w)
	if g, err := w.LoadGlobals(); err != nil || len(g) != 0 {
		t.Errorf("empty globals: %v %v", g, err)
	}
	in := []core.KV{{Key: "a", Value: "1"}, {Key: "pw", Value: "x", Secret: true}}
	if err := w.SaveGlobals(in); err != nil {
		t.Fatal(err)
	}
	if g, _ := w.LoadGlobals(); !reflect.DeepEqual(g, in) {
		t.Errorf("globals = %+v", g)
	}

	l := Local{ActiveEnv: "Staging", Variables: []core.KV{{Key: "me", Value: "x"}}}
	if err := w.SaveLocal(coll.Path, l); err != nil {
		t.Fatal(err)
	}
	got, err := w.LoadLocal(coll.Path)
	if err != nil || !reflect.DeepEqual(got, l) {
		t.Errorf("local = %+v %v", got, err)
	}
	// Local files are not requests.
	if n := len(load(t, w).Find(coll.Path).Children); n != 2 {
		t.Errorf("children = %d", n)
	}
}
