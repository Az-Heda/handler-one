package sshclient

// These tests do not open network connections. They test the host key
// callback, the key loading and the prompts with local files only.

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/pem"
	"errors"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/crypto/ssh"

	"handler-one/apps/sshman/internal/model"
)

// fakePrompter answers from fixed values and records the questions.
type fakePrompter struct {
	confirm   bool
	secret    string
	err       error
	questions []string
	secrets   []string
}

func (f *fakePrompter) Confirm(q string) (bool, error) {
	f.questions = append(f.questions, q)
	return f.confirm, f.err
}

func (f *fakePrompter) Secret(p string) (string, error) {
	f.secrets = append(f.secrets, p)
	return f.secret, f.err
}

func newKey(t *testing.T) ssh.PublicKey {
	t.Helper()
	pub, _, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	k, err := ssh.NewPublicKey(pub)
	if err != nil {
		t.Fatal(err)
	}
	return k
}

var addr = &net.TCPAddr{IP: net.ParseIP("192.0.2.10"), Port: 22}

func tempKnownHosts(t *testing.T) string {
	t.Helper()
	return filepath.Join(t.TempDir(), "sub", "known_hosts")
}

func TestUnknownHostAcceptedIsSaved(t *testing.T) {
	path := tempKnownHosts(t) // The folder and the file do not exist yet.
	key := newKey(t)
	p := &fakePrompter{confirm: true}
	cb, err := HostKeyCallback(path, p)
	if err != nil {
		t.Fatal(err)
	}
	if err := cb("example.test:22", addr, key); err != nil {
		t.Fatalf("first connection: %v", err)
	}
	if len(p.questions) != 1 || !strings.Contains(p.questions[0], ssh.FingerprintSHA256(key)) {
		t.Errorf("the question does not show the fingerprint: %v", p.questions)
	}
	data, _ := os.ReadFile(path)
	if !strings.Contains(string(data), "example.test") {
		t.Errorf("known_hosts = %q", data)
	}

	// A new callback reads the file. The same key is now known: no question.
	p2 := &fakePrompter{}
	cb2, err := HostKeyCallback(path, p2)
	if err != nil {
		t.Fatal(err)
	}
	if err := cb2("example.test:22", addr, key); err != nil {
		t.Fatalf("second connection: %v", err)
	}
	if len(p2.questions) != 0 {
		t.Error("a known host must not ask a question")
	}
}

func TestUnknownHostRejected(t *testing.T) {
	path := tempKnownHosts(t)
	cb, _ := HostKeyCallback(path, &fakePrompter{confirm: false})
	err := cb("example.test:22", addr, newKey(t))
	if !errors.Is(err, ErrHostKeyRejected) {
		t.Errorf("got %v, want ErrHostKeyRejected", err)
	}
	if data, _ := os.ReadFile(path); len(data) != 0 {
		t.Errorf("a rejected key was saved: %q", data)
	}
}

func TestChangedKeyIsRefusedWithoutQuestion(t *testing.T) {
	path := tempKnownHosts(t)
	cb, _ := HostKeyCallback(path, &fakePrompter{confirm: true})
	if err := cb("example.test:22", addr, newKey(t)); err != nil {
		t.Fatal(err)
	}

	p := &fakePrompter{confirm: true}
	cb2, _ := HostKeyCallback(path, p)
	err := cb2("example.test:22", addr, newKey(t)) // Another key for the same host.
	if err == nil {
		t.Fatal("a changed host key must be refused")
	}
	if len(p.questions) != 0 {
		t.Error("the user must not be able to accept a changed key")
	}
	if !strings.Contains(err.Error(), "does not match") {
		t.Errorf("error = %v", err)
	}
}

func TestPromptErrorIsReturned(t *testing.T) {
	cb, _ := HostKeyCallback(tempKnownHosts(t), &fakePrompter{err: errors.New("no terminal")})
	if err := cb("example.test:22", addr, newKey(t)); err == nil {
		t.Error("expected an error")
	}
}

func TestKnownHostsWithoutFinalNewline(t *testing.T) {
	path := tempKnownHosts(t)
	cb, _ := HostKeyCallback(path, &fakePrompter{confirm: true})
	if err := cb("a.test:22", addr, newKey(t)); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(path)
	if err := os.WriteFile(path, []byte(strings.TrimRight(string(data), "\n")), 0o600); err != nil {
		t.Fatal(err)
	}
	cb2, _ := HostKeyCallback(path, &fakePrompter{confirm: true})
	if err := cb2("b.test:22", addr, newKey(t)); err != nil {
		t.Fatal(err)
	}
	cb3, err := HostKeyCallback(path, &fakePrompter{})
	if err != nil {
		t.Fatalf("known_hosts is not valid after the append: %v", err)
	}
	_ = cb3
	if lines := strings.Count(strings.TrimSpace(readFile(t, path)), "\n") + 1; lines != 2 {
		t.Errorf("known_hosts has %d lines, want 2", lines)
	}
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// writeKey writes a private key file. passphrase may be empty.
func writeKey(t *testing.T, passphrase string) string {
	t.Helper()
	_, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	var block *pem.Block
	if passphrase == "" {
		block, err = ssh.MarshalPrivateKey(priv, "")
	} else {
		block, err = ssh.MarshalPrivateKeyWithPassphrase(priv, "", []byte(passphrase))
	}
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "id_test")
	if err := os.WriteFile(path, pem.EncodeToMemory(block), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestKeyAuth(t *testing.T) {
	c := model.Connection{AuthMethod: model.AuthKey, KeyPath: writeKey(t, "")}
	p := &fakePrompter{}
	methods, _, err := authMethods(c, "", p)
	if err != nil || len(methods) != 1 {
		t.Fatalf("authMethods = %v, %v", methods, err)
	}
	if len(p.secrets) != 0 {
		t.Error("a key without passphrase must not ask for one")
	}
}

func TestEncryptedKeyAsksPassphrase(t *testing.T) {
	c := model.Connection{AuthMethod: model.AuthKey, KeyPath: writeKey(t, "pass")}

	p := &fakePrompter{secret: "pass"}
	if _, _, err := authMethods(c, "", p); err != nil {
		t.Fatalf("right passphrase: %v", err)
	}
	if len(p.secrets) != 1 {
		t.Errorf("passphrase prompts = %d, want 1", len(p.secrets))
	}

	_, _, err := authMethods(c, "", &fakePrompter{secret: "wrong"})
	if err == nil || !strings.Contains(err.Error(), "wrong passphrase") {
		t.Errorf("wrong passphrase: got %v", err)
	}
}

func TestMissingKeyFile(t *testing.T) {
	c := model.Connection{AuthMethod: model.AuthKey, KeyPath: filepath.Join(t.TempDir(), "none")}
	if _, _, err := authMethods(c, "", &fakePrompter{}); err == nil {
		t.Error("expected an error")
	}
}

func TestPasswordAuthMethods(t *testing.T) {
	c := model.Connection{AuthMethod: model.AuthPassword, User: "u", Host: "h"}
	p := &fakePrompter{}
	methods, _, err := authMethods(c, "saved", p)
	if err != nil || len(methods) != 2 { // Password and keyboard-interactive.
		t.Fatalf("authMethods = %d, %v", len(methods), err)
	}
	if len(p.secrets) != 0 {
		t.Error("a saved password must not be asked again")
	}
}

func TestPasswordSource(t *testing.T) {
	c := model.Connection{User: "u", Host: "h"}
	if pw, _ := passwordSource(c, "saved", &fakePrompter{})(); pw != "saved" {
		t.Errorf("saved password = %q", pw)
	}

	p := &fakePrompter{secret: "typed"}
	get := passwordSource(c, "", p)
	for i := 0; i < 3; i++ {
		if pw, err := get(); err != nil || pw != "typed" {
			t.Fatalf("get = %q, %v", pw, err)
		}
	}
	if len(p.secrets) != 1 {
		t.Errorf("the user was asked %d times, want 1", len(p.secrets))
	}
	if !strings.Contains(p.secrets[0], "u@h") {
		t.Errorf("prompt = %q", p.secrets[0])
	}
}

func TestUnknownAuthMethod(t *testing.T) {
	if _, _, err := authMethods(model.Connection{AuthMethod: "x"}, "", &fakePrompter{}); err == nil {
		t.Error("expected an error")
	}
}

func TestExpandHome(t *testing.T) {
	home, err := os.UserHomeDir()
	if err != nil {
		t.Skip("no home folder")
	}
	got, err := expandHome("~/.ssh/id")
	if err != nil || got != filepath.Join(home, ".ssh", "id") {
		t.Errorf("got %q, %v", got, err)
	}
	if got, _ := expandHome("/abs/key"); got != "/abs/key" {
		t.Errorf("got %q", got)
	}
}

func TestReadLine(t *testing.T) {
	r := strings.NewReader("yes\r\nrest")
	line, err := readLine(r)
	if err != nil || line != "yes" {
		t.Errorf("line = %q, %v", line, err)
	}
	rest := make([]byte, 4)
	n, _ := r.Read(rest)
	if string(rest[:n]) != "rest" {
		t.Errorf("readLine took input after the line: %q", rest[:n])
	}
	if _, err := readLine(strings.NewReader("")); err == nil {
		t.Error("expected an error at end of input")
	}
}

func TestIgnoreExit(t *testing.T) {
	if err := ignoreExit(&ssh.ExitError{}); err != nil {
		t.Errorf("exit error: %v", err)
	}
	if err := ignoreExit(&ssh.ExitMissingError{}); err != nil {
		t.Errorf("exit missing error: %v", err)
	}
	boom := errors.New("boom")
	if err := ignoreExit(boom); err != boom {
		t.Errorf("other error: %v", err)
	}
	if err := ignoreExit(nil); err != nil {
		t.Errorf("nil: %v", err)
	}
}

func TestNewSessionDoesNotConnect(t *testing.T) {
	s := Client{KnownHostsPath: "x"}.NewSession(model.Connection{Host: "192.0.2.1"}, "pw")
	if s.Connected() {
		t.Error("a new session must not be connected")
	}
}

func noAgent() (net.Conn, error) { return nil, errors.New("no agent") }

// copyKey writes a key file with the given name in dir.
func copyKey(t *testing.T, dir, name, passphrase string) {
	t.Helper()
	src := writeKey(t, passphrase)
	data, err := os.ReadFile(src)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, name), data, 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestDefaultKeysFromFiles(t *testing.T) {
	dir := t.TempDir()
	copyKey(t, dir, "id_ed25519", "")
	copyKey(t, dir, "id_rsa", "") // Another key. Any valid key works here.
	d := &defaultAuth{prompter: &fakePrompter{}, sshDir: dir, dialAgent: noAgent}
	signers, err := d.signers()
	if err != nil || len(signers) != 2 {
		t.Fatalf("signers = %d, %v", len(signers), err)
	}
	d.close() // Without an agent connection, close must be safe.
}

func TestDefaultKeysNoneFound(t *testing.T) {
	d := &defaultAuth{prompter: &fakePrompter{}, sshDir: t.TempDir(), dialAgent: noAgent}
	if _, err := d.signers(); err == nil {
		t.Error("expected an error when no key exists")
	}
}

func TestDefaultKeysSkipLockedKey(t *testing.T) {
	dir := t.TempDir()
	copyKey(t, dir, "id_ed25519", "secret")
	copyKey(t, dir, "id_ecdsa", "")
	p := &fakePrompter{secret: "wrong"}
	d := &defaultAuth{prompter: p, sshDir: dir, dialAgent: noAgent}
	signers, err := d.signers()
	if err != nil || len(signers) != 1 {
		t.Fatalf("signers = %d, %v", len(signers), err)
	}
	if len(p.secrets) != 1 || !strings.Contains(p.secrets[0], "id_ed25519") {
		t.Errorf("passphrase prompts = %v", p.secrets)
	}
}

func TestKeyWithoutPathUsesDefaultKeys(t *testing.T) {
	c := model.Connection{AuthMethod: model.AuthKey} // No key path.
	methods, cleanup, err := authMethods(c, "", &fakePrompter{})
	if err != nil || len(methods) != 1 || cleanup == nil {
		t.Fatalf("authMethods = %d, %v", len(methods), err)
	}
	cleanup()
}
