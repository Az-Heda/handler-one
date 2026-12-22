package secret

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/zalando/go-keyring"
)

func init() {
	// Cheap parameters keep the tests fast. The file stores its parameters.
	defaultParams = kdfParams{Time: 1, Memory: 64, Threads: 1}
}

func tempPath(t *testing.T) string {
	t.Helper()
	return filepath.Join(t.TempDir(), FileName)
}

func TestFileRoundTrip(t *testing.T) {
	path := tempPath(t)
	f, err := OpenFile(path, "master")
	if err != nil {
		t.Fatal(err)
	}
	if err := f.Set(1, "s3cret-one"); err != nil {
		t.Fatal(err)
	}
	if err := f.Set(2, "s3cret-two"); err != nil {
		t.Fatal(err)
	}
	if err := f.Set(1, "changed"); err != nil {
		t.Fatal(err)
	}

	g, err := OpenFile(path, "master") // Reopen: data must persist.
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	if v, err := g.Get(1); err != nil || v != "changed" {
		t.Errorf("Get(1) = %q, %v", v, err)
	}
	if v, err := g.Get(2); err != nil || v != "s3cret-two" {
		t.Errorf("Get(2) = %q, %v", v, err)
	}
}

func TestFileDoesNotContainPlaintext(t *testing.T) {
	path := tempPath(t)
	f, _ := OpenFile(path, "master")
	if err := f.Set(1, "very-secret-value"); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(raw, []byte("very-secret-value")) {
		t.Error("the secret is in the file in plain text")
	}
	if bytes.Contains(raw, []byte("master")) {
		t.Error("the master password is in the file")
	}
}

func TestFileWrongPassword(t *testing.T) {
	path := tempPath(t)
	f, _ := OpenFile(path, "master")
	if err := f.Set(1, "x"); err != nil {
		t.Fatal(err)
	}
	if _, err := OpenFile(path, "other"); !errors.Is(err, ErrWrongPassword) {
		t.Errorf("got %v, want ErrWrongPassword", err)
	}
}

func TestFileTamperedData(t *testing.T) {
	path := tempPath(t)
	f, _ := OpenFile(path, "master")
	if err := f.Set(1, "x"); err != nil {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(path)
	// Change one character of the JSON text of the encrypted data.
	i := bytes.Index(raw, []byte(`"data":"`)) + len(`"data":"`)
	if raw[i] == 'A' {
		raw[i] = 'B'
	} else {
		raw[i] = 'A'
	}
	if err := os.WriteFile(path, raw, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := OpenFile(path, "master"); err == nil {
		t.Error("expected an error for a changed file")
	}
}

func TestFileInvalid(t *testing.T) {
	path := tempPath(t)
	if err := os.WriteFile(path, []byte("not json"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := OpenFile(path, "master"); err == nil {
		t.Error("expected an error for an invalid file")
	}
	if _, err := OpenFile(tempPath(t), ""); err == nil {
		t.Error("expected an error for an empty master password")
	}
}

func TestFileNotFoundAndDelete(t *testing.T) {
	f, _ := OpenFile(tempPath(t), "master")
	if _, err := f.Get(9); !errors.Is(err, ErrNotFound) {
		t.Errorf("Get: got %v", err)
	}
	if err := f.Delete(9); !errors.Is(err, ErrNotFound) {
		t.Errorf("Delete: got %v", err)
	}
	if err := f.Set(9, "x"); err != nil {
		t.Fatal(err)
	}
	if err := f.Delete(9); err != nil {
		t.Fatal(err)
	}
	if _, err := f.Get(9); !errors.Is(err, ErrNotFound) {
		t.Errorf("Get after delete: got %v", err)
	}
}

func TestFilePermissions(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows does not use Unix permission bits")
	}
	path := tempPath(t)
	f, _ := OpenFile(path, "master")
	if err := f.Set(1, "x"); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if perm := info.Mode().Perm(); perm != 0o600 {
		t.Errorf("mode = %o, want 600", perm)
	}
}

func TestFileLeavesNoTemporaryFiles(t *testing.T) {
	path := tempPath(t)
	f, _ := OpenFile(path, "master")
	for i := int64(0); i < 3; i++ {
		if err := f.Set(i, "x"); err != nil {
			t.Fatal(err)
		}
	}
	entries, _ := os.ReadDir(filepath.Dir(path))
	if len(entries) != 1 {
		t.Errorf("folder has %d entries, want 1", len(entries))
	}
}

func TestFileSetFailureKeepsMemoryState(t *testing.T) {
	dir := t.TempDir()
	f, _ := OpenFile(filepath.Join(dir, "missing", FileName), "master")
	if err := f.Set(1, "x"); err == nil {
		t.Fatal("expected an error: the folder does not exist")
	}
	if _, err := f.Get(1); !errors.Is(err, ErrNotFound) {
		t.Errorf("failed Set left a value: %v", err)
	}
}

func TestKeyring(t *testing.T) {
	keyring.MockInit()
	var k Keyring
	if err := k.Probe(); err != nil {
		t.Fatalf("Probe: %v", err)
	}
	if _, err := k.Get(1); !errors.Is(err, ErrNotFound) {
		t.Errorf("Get: got %v", err)
	}
	if err := k.Set(1, "pw"); err != nil {
		t.Fatal(err)
	}
	if v, err := k.Get(1); err != nil || v != "pw" {
		t.Errorf("Get = %q, %v", v, err)
	}
	if err := k.Delete(1); err != nil {
		t.Fatal(err)
	}
	if err := k.Delete(1); !errors.Is(err, ErrNotFound) {
		t.Errorf("Delete twice: got %v", err)
	}
}

func TestKeyringProbeFails(t *testing.T) {
	keyring.MockInitWithError(errors.New("no keyring"))
	if err := (Keyring{}).Probe(); err == nil {
		t.Error("expected an error")
	}
}

func TestOpenUsesKeyring(t *testing.T) {
	keyring.MockInit()
	asked := false
	st, backend, err := Open(t.TempDir(), func(bool, int) (string, error) {
		asked = true
		return "", nil
	})
	if err != nil || backend != BackendKeyring || st == nil {
		t.Fatalf("Open = %v, %q, %v", st, backend, err)
	}
	if asked {
		t.Error("the master password must not be asked when the keyring works")
	}
}

func TestOpenFallsBackToFile(t *testing.T) {
	keyring.MockInitWithError(errors.New("no keyring"))
	dir := t.TempDir()

	var created []bool
	ask := func(create bool, _ int) (string, error) {
		created = append(created, create)
		return "master", nil
	}
	st, backend, err := Open(dir, ask)
	if err != nil || backend != BackendFile {
		t.Fatalf("Open = %v, %q, %v", st, backend, err)
	}
	if err := st.Set(1, "pw"); err != nil {
		t.Fatal(err)
	}

	st, _, err = Open(dir, ask) // The file exists now.
	if err != nil {
		t.Fatal(err)
	}
	if v, err := st.Get(1); err != nil || v != "pw" {
		t.Errorf("Get = %q, %v", v, err)
	}
	if len(created) != 2 || !created[0] || created[1] {
		t.Errorf("create flags = %v, want [true false]", created)
	}
}

func TestOpenWrongPasswordRetries(t *testing.T) {
	keyring.MockInitWithError(errors.New("no keyring"))
	dir := t.TempDir()
	f, _ := OpenFile(filepath.Join(dir, FileName), "master")
	if err := f.Set(1, "pw"); err != nil {
		t.Fatal(err)
	}

	answers := []string{"bad", "worse", "master"}
	var attempts []int
	ask := func(_ bool, attempt int) (string, error) {
		attempts = append(attempts, attempt)
		return answers[attempt-1], nil
	}
	if _, _, err := Open(dir, ask); err != nil {
		t.Fatalf("Open: %v", err)
	}
	if len(attempts) != 3 {
		t.Errorf("attempts = %v", attempts)
	}

	always := func(bool, int) (string, error) { return "bad", nil }
	if _, _, err := Open(dir, always); !errors.Is(err, ErrWrongPassword) {
		t.Errorf("got %v, want ErrWrongPassword", err)
	}
}
