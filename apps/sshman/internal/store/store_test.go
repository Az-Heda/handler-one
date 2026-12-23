package store

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"handler-one/apps/sshman/internal/model"
)

func openTemp(t *testing.T) *Store {
	t.Helper()
	s, err := Open(filepath.Join(t.TempDir(), FileName))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

func newConn(name string) *model.Connection {
	return &model.Connection{Name: name, Host: "example.test", User: "root"}
}

func TestCreateAndGet(t *testing.T) {
	s := openTemp(t)
	c := newConn("web")
	c.Tags = "prod,eu"
	if err := s.Create(c); err != nil {
		t.Fatalf("Create: %v", err)
	}
	if c.ID == 0 || c.CreatedAt.IsZero() {
		t.Fatalf("ID or CreatedAt not set: %+v", c)
	}
	got, err := s.Get(c.ID)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if got != *c {
		t.Errorf("Get = %+v, want %+v", got, *c)
	}
	if got.Port != model.DefaultPort || got.AuthMethod != model.AuthPassword {
		t.Errorf("defaults not applied: %+v", got)
	}
	if !got.LastConnectedAt.IsZero() {
		t.Errorf("LastConnectedAt should be zero, got %v", got.LastConnectedAt)
	}
}

func TestCreateRejectsInvalid(t *testing.T) {
	s := openTemp(t)
	bad := []*model.Connection{
		{Host: "h", User: "u"},
		{Name: "n", User: "u"},
		{Name: "n", Host: "h"},
		{Name: "n", Host: "h", User: "u", Port: 70000},
		{Name: "n", Host: "h", User: "u", AuthMethod: "other"},
	}
	for i, c := range bad {
		if err := s.Create(c); err == nil {
			t.Errorf("case %d: expected error", i)
		}
	}
}

func TestDuplicateName(t *testing.T) {
	s := openTemp(t)
	if err := s.Create(newConn("a")); err != nil {
		t.Fatal(err)
	}
	if err := s.Create(newConn("a")); !errors.Is(err, ErrDuplicateName) {
		t.Errorf("Create duplicate: got %v, want ErrDuplicateName", err)
	}
	b := newConn("b")
	if err := s.Create(b); err != nil {
		t.Fatal(err)
	}
	b.Name = "a"
	if err := s.Update(b); !errors.Is(err, ErrDuplicateName) {
		t.Errorf("Update duplicate: got %v, want ErrDuplicateName", err)
	}
}

func TestListSorted(t *testing.T) {
	s := openTemp(t)
	for _, n := range []string{"beta", "Alpha", "gamma"} {
		if err := s.Create(newConn(n)); err != nil {
			t.Fatal(err)
		}
	}
	list, err := s.List()
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"Alpha", "beta", "gamma"}
	if len(list) != len(want) {
		t.Fatalf("len = %d, want %d", len(list), len(want))
	}
	for i, n := range want {
		if list[i].Name != n {
			t.Errorf("list[%d] = %q, want %q", i, list[i].Name, n)
		}
	}
}

func TestListEmpty(t *testing.T) {
	list, err := openTemp(t).List()
	if err != nil || len(list) != 0 {
		t.Errorf("List = %v, %v; want empty, nil", list, err)
	}
}

func TestUpdate(t *testing.T) {
	s := openTemp(t)
	c := newConn("web")
	if err := s.Create(c); err != nil {
		t.Fatal(err)
	}
	last := time.Unix(1_700_000_000, 0).UTC()
	if err := s.TouchLastConnected(c.ID, last); err != nil {
		t.Fatal(err)
	}
	c.Host = "other.test"
	c.Port = 2222
	if err := s.Update(c); err != nil {
		t.Fatalf("Update: %v", err)
	}
	got, err := s.Get(c.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Host != "other.test" || got.Port != 2222 {
		t.Errorf("changes not saved: %+v", got)
	}
	if !got.LastConnectedAt.Equal(last) {
		t.Errorf("Update changed LastConnectedAt: %v", got.LastConnectedAt)
	}
}

func TestNotFound(t *testing.T) {
	s := openTemp(t)
	if _, err := s.Get(99); !errors.Is(err, ErrNotFound) {
		t.Errorf("Get: got %v, want ErrNotFound", err)
	}
	c := newConn("x")
	c.ID = 99
	if err := s.Update(c); !errors.Is(err, ErrNotFound) {
		t.Errorf("Update: got %v, want ErrNotFound", err)
	}
	if err := s.Delete(99); !errors.Is(err, ErrNotFound) {
		t.Errorf("Delete: got %v, want ErrNotFound", err)
	}
	if err := s.TouchLastConnected(99, time.Now()); !errors.Is(err, ErrNotFound) {
		t.Errorf("TouchLastConnected: got %v, want ErrNotFound", err)
	}
}

func TestDelete(t *testing.T) {
	s := openTemp(t)
	c := newConn("web")
	if err := s.Create(c); err != nil {
		t.Fatal(err)
	}
	if err := s.Delete(c.ID); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, err := s.Get(c.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("Get after delete: got %v, want ErrNotFound", err)
	}
}

func TestSettings(t *testing.T) {
	s := openTemp(t)
	got, err := s.LoadSettings()
	if err != nil {
		t.Fatal(err)
	}
	if got.Theme != model.DefaultTheme {
		t.Errorf("default theme = %q, want %q", got.Theme, model.DefaultTheme)
	}
	for _, theme := range []string{"rose", "teal"} {
		if err := s.SaveSettings(model.Settings{Theme: theme}); err != nil {
			t.Fatal(err)
		}
		got, err = s.LoadSettings()
		if err != nil || got.Theme != theme {
			t.Errorf("LoadSettings = %+v, %v; want theme %q", got, err, theme)
		}
	}
}

func TestReopenKeepsData(t *testing.T) {
	path := filepath.Join(t.TempDir(), FileName)
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Create(newConn("web")); err != nil {
		t.Fatal(err)
	}
	s.Close()

	s, err = Open(path) // Migrations must not run twice or lose data.
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	defer s.Close()
	list, err := s.List()
	if err != nil || len(list) != 1 {
		t.Errorf("List after reopen = %v, %v", list, err)
	}
}

func TestSchemaVersion(t *testing.T) {
	s := openTemp(t)
	var v int
	if err := s.db.QueryRow("PRAGMA user_version").Scan(&v); err != nil {
		t.Fatal(err)
	}
	if v != len(migrations) {
		t.Errorf("user_version = %d, want %d", v, len(migrations))
	}
}

func TestOpenNewerSchema(t *testing.T) {
	path := filepath.Join(t.TempDir(), FileName)
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Exec("PRAGMA user_version = 999"); err != nil {
		t.Fatal(err)
	}
	s.Close()
	if _, err := Open(path); err == nil {
		t.Error("expected error for a newer schema version")
	}
}

func TestOpenMissingFolder(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing", FileName)
	if _, err := Open(path); err == nil {
		t.Error("expected error for a missing folder")
	}
}

func TestDefaultPath(t *testing.T) {
	p, err := DefaultPath()
	if err != nil {
		t.Fatalf("DefaultPath: %v", err)
	}
	if filepath.Base(p) != FileName || !filepath.IsAbs(p) {
		t.Errorf("DefaultPath = %q", p)
	}
}

func TestDatabaseFileIsOwnerOnly(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows does not use Unix permission bits")
	}
	path := filepath.Join(t.TempDir(), FileName)
	if err := os.WriteFile(path, nil, 0o644); err != nil { // Existing file, open mode.
		t.Fatal(err)
	}
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if perm := info.Mode().Perm(); perm != 0o600 {
		t.Errorf("mode = %o, want 600", perm)
	}
}
