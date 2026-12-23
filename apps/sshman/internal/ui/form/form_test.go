package form

import (
	"strings"
	"testing"

	"handler-one/apps/sshman/internal/model"
	"handler-one/apps/sshman/internal/theme"
	"handler-one/apps/sshman/internal/ui/nav"
	"handler-one/apps/sshman/internal/ui/uitest"
)

func newForm(c *model.Connection) *Model { return New(theme.New("default", true), c) }

func press(m *Model, keys ...string) any {
	var last any
	for _, k := range keys {
		_, cmd := m.Update(uitest.Press(k))
		last = uitest.Msg(cmd)
	}
	return last
}

func typeText(m *Model, s string) {
	for _, r := range s {
		m.Update(uitest.Press(string(r)))
	}
}

// fill types a value in each of Name, Host, Port and User. The focus moves
// with tab. It ends on the Authentication field.
func fill(m *Model, name, host, port, user string) {
	typeText(m, name)
	press(m, "tab")
	typeText(m, host)
	press(m, "tab")
	typeText(m, port)
	press(m, "tab")
	typeText(m, user)
	press(m, "tab")
}

func TestNewConnection(t *testing.T) {
	m := newForm(nil)
	fill(m, "web", "example.test", "", "root")
	got := press(m, "ctrl+s")
	save, ok := got.(nav.SaveConnectionMsg)
	if !ok {
		t.Fatalf("got %#v (error: %q)", got, m.err)
	}
	c := save.Conn
	if c.ID != 0 || c.Name != "web" || c.Host != "example.test" || c.User != "root" {
		t.Errorf("unexpected connection: %+v", c)
	}
	if c.Port != model.DefaultPort || c.AuthMethod != model.AuthPassword {
		t.Errorf("defaults not applied: %+v", c)
	}
}

func TestValidationErrorsStayOnForm(t *testing.T) {
	m := newForm(nil)
	if got := press(m, "ctrl+s"); got != nil {
		t.Errorf("empty form: got %#v", got)
	}
	if m.err == "" {
		t.Error("expected an error message")
	}
	m = newForm(nil)
	fill(m, "web", "h", "abc", "u")
	if got := press(m, "ctrl+s"); got != nil || m.err != "port must be a number" {
		t.Errorf("bad port: got %#v, err %q", got, m.err)
	}
}

func TestKeyAuthShowsKeyPath(t *testing.T) {
	m := newForm(nil)
	fill(m, "web", "h", "", "u") // Focus is now on Authentication.
	if m.focus != fAuth {
		t.Fatalf("focus = %d, want auth", m.focus)
	}
	press(m, "right")
	if m.auth != model.AuthKey || !m.visible(fKeyPath) {
		t.Fatalf("auth = %q", m.auth)
	}
	// An empty key path is valid: the client uses the default keys.
	if save, ok := press(m, "ctrl+s").(nav.SaveConnectionMsg); !ok || save.Conn.KeyPath != "" {
		t.Errorf("empty key path: got %#v, err %q", save, m.err)
	}
	press(m, "tab")
	if m.focus != fKeyPath {
		t.Fatalf("focus = %d, want key path", m.focus)
	}
	typeText(m, "k")
	got := press(m, "ctrl+s")
	save, ok := got.(nav.SaveConnectionMsg)
	if !ok || save.Conn.KeyPath != "k" || save.Conn.AuthMethod != model.AuthKey {
		t.Errorf("got %#v (error: %q)", got, m.err)
	}
}

func TestKeyPathHiddenForPassword(t *testing.T) {
	m := newForm(nil)
	if m.visible(fKeyPath) {
		t.Error("key path should be hidden for password authentication")
	}
	m.focus = fAuth
	press(m, "tab")
	if m.focus != fPassword {
		t.Errorf("focus = %d, want password", m.focus)
	}
}

func TestUpdateKeepsIdentity(t *testing.T) {
	orig := model.Connection{ID: 5, Name: "web", Host: "h", Port: 2222, User: "u",
		AuthMethod: model.AuthPassword, Tags: "a,b"}
	m := newForm(&orig)
	if m.inputs[fPort].Value() != "2222" || m.inputs[fTags].Value() != "a,b" {
		t.Error("form is not pre-filled")
	}
	typeText(m, "2") // Name becomes "web2".
	save, ok := press(m, "ctrl+s").(nav.SaveConnectionMsg)
	if !ok || save.Conn.ID != 5 || save.Conn.Name != "web2" || save.Conn.Port != 2222 {
		t.Errorf("got %#v", save)
	}
}

func TestEnterAdvancesAndSavesOnLastField(t *testing.T) {
	m := newForm(nil)
	press(m, "enter")
	if m.focus != fHost {
		t.Errorf("focus = %d, want host", m.focus)
	}
	m.focus = fNotes
	press(m, "enter") // Invalid form: stays, shows an error.
	if m.err == "" {
		t.Error("expected a validation error on save")
	}
}

func TestCancel(t *testing.T) {
	if got := press(newForm(nil), "esc"); got != (nav.OpenMenuMsg{}) {
		t.Errorf("got %#v", got)
	}
}

func TestSetError(t *testing.T) {
	m := newForm(nil)
	m.SetError("boom")
	if m.err != "boom" {
		t.Error("SetError did not set the message")
	}
}

func TestPasswordIsSentAndHidden(t *testing.T) {
	m := newForm(nil)
	fill(m, "web", "h", "", "u") // Focus is on Authentication.
	press(m, "tab")              // Password.
	if m.focus != fPassword {
		t.Fatalf("focus = %d, want password", m.focus)
	}
	typeText(m, "hunter2")
	if v := m.View(); strings.Contains(v, "hunter2") {
		t.Error("the password is visible on screen")
	}
	save, ok := press(m, "ctrl+s").(nav.SaveConnectionMsg)
	if !ok || save.Password != "hunter2" {
		t.Errorf("got %#v", save)
	}
	if strings.Contains(save.Conn.Notes+save.Conn.Description+save.Conn.Tags, "hunter2") {
		t.Error("the password is in another field")
	}
}

func TestPasswordNotSentForKeyAuth(t *testing.T) {
	m := newForm(nil)
	fill(m, "web", "h", "", "u")
	press(m, "tab")
	typeText(m, "hunter2")
	m.focus = fAuth
	press(m, "right") // Key authentication.
	press(m, "tab")
	typeText(m, "/k")
	save, ok := press(m, "ctrl+s").(nav.SaveConnectionMsg)
	if !ok || save.Password != "" {
		t.Errorf("got %#v", save)
	}
}

func TestUpdateWithoutPasswordSendsEmpty(t *testing.T) {
	orig := model.Connection{ID: 5, Name: "web", Host: "h", Port: 22, User: "u",
		AuthMethod: model.AuthPassword}
	m := newForm(&orig)
	save, ok := press(m, "ctrl+s").(nav.SaveConnectionMsg)
	if !ok || save.Password != "" || save.Conn.ID != 5 {
		t.Errorf("got %#v", save)
	}
}
