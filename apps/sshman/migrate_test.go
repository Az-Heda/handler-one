package sshman

import (
	"os"
	"path/filepath"
	"testing"
)

func TestMigrateDir(t *testing.T) {
	put := func(dir, text string) {
		t.Helper()
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "data"), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	get := func(dir string) string {
		data, _ := os.ReadFile(filepath.Join(dir, "data"))
		return string(data)
	}
	for _, tc := range []struct {
		name             string
		old, new         string // content before; empty = no folder
		wantOld, wantNew string
	}{
		{name: "no folder"},
		{name: "old only", old: "a", wantNew: "a"},
		{name: "new only", new: "b", wantNew: "b"},
		{name: "both", old: "a", new: "b", wantOld: "a", wantNew: "b"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			old, dir := filepath.Join(root, oldDirName), filepath.Join(root, "sshman")
			if tc.old != "" {
				put(old, tc.old)
			}
			if tc.new != "" {
				put(dir, tc.new)
			}
			if err := migrateDir(dir); err != nil {
				t.Fatal(err)
			}
			if get(old) != tc.wantOld || get(dir) != tc.wantNew {
				t.Errorf("old = %q, new = %q", get(old), get(dir))
			}
		})
	}
}
