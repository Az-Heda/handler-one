package app

import (
	"bytes"
	"io"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"handler-one/apps/postcli/internal/store"
)

// TestProgramRuns starts the real program with a fake terminal and quits with the keyboard.
func TestProgramRuns(t *testing.T) {
	ws, err := store.Open(filepath.Join(t.TempDir(), "ws"))
	if err != nil {
		t.Fatal(err)
	}
	if err := Bootstrap(ws); err != nil {
		t.Fatal(err)
	}
	m, err := New(Options{Workspace: ws, Mouse: true, NoWatch: true})
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	in, w := io.Pipe()
	p := tea.NewProgram(m, tea.WithInput(in), tea.WithOutput(&out), tea.WithWindowSize(100, 30))
	done := make(chan error, 1)
	go func() { _, err := p.Run(); done <- err }()
	time.Sleep(300 * time.Millisecond)
	p.Send(tea.KeyPressMsg{Code: 'q', Mod: tea.ModCtrl})
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("run: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the program did not quit")
	}
	_ = w.Close()
	if !strings.Contains(out.String(), "Collections") {
		t.Error("the sidebar was not drawn")
	}
}
