package picker

import (
	"testing"

	"handler-one/apps/sshman/internal/model"
	"handler-one/apps/sshman/internal/theme"
	"handler-one/apps/sshman/internal/ui/nav"
	"handler-one/apps/sshman/internal/ui/uitest"
)

func conns() []model.Connection {
	return []model.Connection{
		{ID: 1, Name: "a", Host: "h1", User: "u", Port: 22},
		{ID: 2, Name: "b", Host: "h2", User: "u", Port: 22},
		{ID: 3, Name: "c", Host: "h3", User: "u", Port: 22},
	}
}

func choose(m *Model, keys ...string) any {
	var last any
	for _, k := range keys {
		_, cmd := m.Update(uitest.Press(k))
		last = uitest.Msg(cmd)
	}
	return last
}

func TestModes(t *testing.T) {
	th := theme.New("default", true)
	got := choose(New(th, nav.ModeConnect, conns()), "down", "enter")
	if m, ok := got.(nav.ConnectMsg); !ok || m.Conn.ID != 2 {
		t.Errorf("connect: got %#v", got)
	}
	got = choose(New(th, nav.ModeUpdate, conns()), "enter")
	if m, ok := got.(nav.OpenFormMsg); !ok || m.Conn == nil || m.Conn.ID != 1 {
		t.Errorf("update: got %#v", got)
	}
	got = choose(New(th, nav.ModeDelete, conns()), "up", "enter") // Wraps to the last.
	if m, ok := got.(nav.OpenConfirmMsg); !ok || m.Conn.ID != 3 {
		t.Errorf("delete: got %#v", got)
	}
}

func TestBack(t *testing.T) {
	m := New(theme.New("default", true), nav.ModeConnect, conns())
	if got := choose(m, "esc"); got != (nav.OpenMenuMsg{}) {
		t.Errorf("got %#v", got)
	}
}

func TestEmptyList(t *testing.T) {
	m := New(theme.New("default", true), nav.ModeConnect, nil)
	if got := choose(m, "enter"); got != nil {
		t.Errorf("enter on an empty list: got %#v", got)
	}
	if got := choose(m, "down", "up"); got != nil {
		t.Errorf("move on an empty list: got %#v", got)
	}
	if got := choose(m, "esc"); got != (nav.OpenMenuMsg{}) {
		t.Errorf("esc: got %#v", got)
	}
	_ = m.View()
}

func TestLongListScrolls(t *testing.T) {
	var list []model.Connection
	for i := 0; i < 50; i++ {
		list = append(list, model.Connection{ID: int64(i + 1), Name: "n", Host: "h", User: "u", Port: 22})
	}
	m := New(theme.New("default", true), nav.ModeConnect, list)
	for i := 0; i < 30; i++ {
		choose(m, "down")
	}
	if m.cursor != 30 {
		t.Fatalf("cursor = %d", m.cursor)
	}
	if m.cursor < m.offset || m.cursor >= m.offset+m.visibleRows() {
		t.Errorf("cursor %d outside window [%d, %d)", m.cursor, m.offset, m.offset+m.visibleRows())
	}
}
