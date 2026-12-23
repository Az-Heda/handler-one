package settings

import (
	"testing"

	"handler-one/apps/sshman/internal/theme"
	"handler-one/apps/sshman/internal/ui/nav"
	"handler-one/apps/sshman/internal/ui/uitest"
)

func press(m *Model, k string) any {
	_, cmd := m.Update(uitest.Press(k))
	return uitest.Msg(cmd)
}

func TestStartsOnCurrentTheme(t *testing.T) {
	m := New(theme.New("dracula", true))
	if m.names[m.cursor] != "dracula" {
		t.Errorf("cursor on %q", m.names[m.cursor])
	}
}

func TestChooseAppliesAndSaves(t *testing.T) {
	m := New(theme.New("default", true))
	got := press(m, "down")
	save, ok := got.(nav.SaveThemeMsg)
	if !ok || save.Name != theme.Next("default") {
		t.Fatalf("got %#v", got)
	}
	if m.theme.Name != save.Name {
		t.Errorf("screen theme = %q, want %q", m.theme.Name, save.Name)
	}
	got = press(m, "up")
	if save, ok := got.(nav.SaveThemeMsg); !ok || save.Name != "default" {
		t.Errorf("got %#v", got)
	}
}

func TestWraps(t *testing.T) {
	names := theme.Names()
	m := New(theme.New(names[0], true))
	got := press(m, "up")
	if save, ok := got.(nav.SaveThemeMsg); !ok || save.Name != names[len(names)-1] {
		t.Errorf("got %#v", got)
	}
}

func TestBack(t *testing.T) {
	if got := press(New(theme.New("default", true)), "esc"); got != (nav.OpenMenuMsg{}) {
		t.Errorf("got %#v", got)
	}
}
