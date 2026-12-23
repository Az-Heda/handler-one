package menu

import (
	"strings"
	"testing"

	"handler-one/apps/sshman/internal/theme"
	"handler-one/apps/sshman/internal/ui/nav"
	"handler-one/apps/sshman/internal/ui/uitest"
)

func send(m *Model, keys ...string) any {
	var last any
	for _, k := range keys {
		_, cmd := m.Update(uitest.Press(k))
		last = uitest.Msg(cmd)
	}
	return last
}

// The menu order is: Connect, New, Delete, Update, Settings, Quit.
func TestSelectItems(t *testing.T) {
	tests := []struct {
		name string
		keys []string
		want any
	}{
		{"connect", []string{"enter"}, nav.OpenPickerMsg{Mode: nav.ModeConnect}},
		{"new", []string{"down", "enter"}, nav.OpenFormMsg{}},
		{"delete", []string{"j", "j", "enter"}, nav.OpenPickerMsg{Mode: nav.ModeDelete}},
		{"update", []string{"down", "down", "down", "enter"}, nav.OpenPickerMsg{Mode: nav.ModeUpdate}},
		{"settings wraps up", []string{"up", "up", "enter"}, nav.OpenSettingsMsg{}},
		{"quit wraps up", []string{"up", "enter"}, nav.QuitMsg{}},
	}
	for _, tt := range tests {
		m := New(theme.New("default", true))
		if got := send(m, tt.keys...); got != tt.want {
			t.Errorf("%s: got %#v, want %#v", tt.name, got, tt.want)
		}
	}
}

func TestQuitKey(t *testing.T) {
	m := New(theme.New("default", true))
	if got := send(m, "q"); got != (nav.QuitMsg{}) {
		t.Errorf("got %#v", got)
	}
}

func TestViewListsAllItems(t *testing.T) {
	v := New(theme.New("default", true)).View()
	for _, it := range items {
		if !strings.Contains(v, it.label) {
			t.Errorf("view does not show %q", it.label)
		}
	}
}
