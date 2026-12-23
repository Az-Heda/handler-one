package confirm

import (
	"testing"

	"handler-one/apps/sshman/internal/model"
	"handler-one/apps/sshman/internal/theme"
	"handler-one/apps/sshman/internal/ui/nav"
	"handler-one/apps/sshman/internal/ui/uitest"
)

func press(m *Model, k string) any {
	_, cmd := m.Update(uitest.Press(k))
	return uitest.Msg(cmd)
}

func newModel() *Model {
	return New(theme.New("default", true), model.Connection{ID: 7, Name: "web"})
}

func TestDefaultIsNo(t *testing.T) {
	if got := press(newModel(), "enter"); got != (nav.OpenMenuMsg{}) {
		t.Errorf("got %#v", got)
	}
}

func TestToggleThenAccept(t *testing.T) {
	m := newModel()
	press(m, "right")
	got := press(m, "enter")
	if d, ok := got.(nav.DeleteConnectionMsg); !ok || d.Conn.ID != 7 {
		t.Errorf("got %#v", got)
	}
}

func TestShortcuts(t *testing.T) {
	if got := press(newModel(), "y"); got == nil {
		t.Error("y should confirm")
	} else if _, ok := got.(nav.DeleteConnectionMsg); !ok {
		t.Errorf("y: got %#v", got)
	}
	if got := press(newModel(), "n"); got != (nav.OpenMenuMsg{}) {
		t.Errorf("n: got %#v", got)
	}
	if got := press(newModel(), "esc"); got != (nav.OpenMenuMsg{}) {
		t.Errorf("esc: got %#v", got)
	}
}
