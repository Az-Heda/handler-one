package ui

import (
	"errors"
	"io"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"handler-one/apps/sshman/internal/model"
	"handler-one/apps/sshman/internal/secret"
	"handler-one/apps/sshman/internal/sshclient"
	"handler-one/apps/sshman/internal/ui/confirm"
	"handler-one/apps/sshman/internal/ui/form"
	"handler-one/apps/sshman/internal/ui/menu"
	"handler-one/apps/sshman/internal/ui/nav"
	"handler-one/apps/sshman/internal/ui/picker"
	"handler-one/apps/sshman/internal/ui/settings"
	"handler-one/apps/sshman/internal/ui/uitest"
)

// fakeStore is an in-memory Store. It does not use the network or the disk.
type fakeStore struct {
	conns    []model.Connection
	nextID   int64
	theme    string
	touched  []int64
	failList error
	failSave error
}

func (f *fakeStore) List() ([]model.Connection, error) { return f.conns, f.failList }

func (f *fakeStore) Create(c *model.Connection) error {
	if f.failSave != nil {
		return f.failSave
	}
	for _, o := range f.conns {
		if o.Name == c.Name {
			return model.ErrDuplicateName
		}
	}
	f.nextID++
	c.ID = f.nextID
	f.conns = append(f.conns, *c)
	return nil
}

func (f *fakeStore) Update(c *model.Connection) error {
	for i, o := range f.conns {
		if o.ID == c.ID {
			f.conns[i] = *c
			return nil
		}
	}
	return model.ErrNotFound
}

func (f *fakeStore) Delete(id int64) error {
	for i, o := range f.conns {
		if o.ID == id {
			f.conns = append(f.conns[:i], f.conns[i+1:]...)
			return nil
		}
	}
	return model.ErrNotFound
}

func (f *fakeStore) TouchLastConnected(id int64, _ time.Time) error {
	f.touched = append(f.touched, id)
	return nil
}

func (f *fakeStore) SaveSettings(s model.Settings) error {
	f.theme = s.Theme
	return nil
}

func newApp(f *fakeStore) *Model {
	return newAppWith(f, newSecrets())
}

// do sends msg to the root model. It runs the returned command and feeds the
// result back, once. It is only for action messages, whose command is a store
// call. Do not use it for messages that open a form: the command of a form
// is a cursor timer that blocks.
func do(t *testing.T, m *Model, msg tea.Msg) {
	t.Helper()
	_, cmd := m.Update(msg)
	if res := uitest.Msg(cmd); res != nil {
		m.Update(res)
	}
}

func TestStartsOnMenu(t *testing.T) {
	m := newApp(&fakeStore{})
	if _, ok := m.screen.(*menu.Model); !ok {
		t.Errorf("screen is %T", m.screen)
	}
}

func TestCtrlCQuits(t *testing.T) {
	_, cmd := newApp(&fakeStore{}).Update(uitest.Press("ctrl+c"))
	if _, ok := uitest.Msg(cmd).(tea.QuitMsg); !ok {
		t.Error("ctrl+c should quit")
	}
	_, cmd = newApp(&fakeStore{}).Update(nav.QuitMsg{})
	if _, ok := uitest.Msg(cmd).(tea.QuitMsg); !ok {
		t.Error("nav.QuitMsg should quit")
	}
}

func TestCreateConnection(t *testing.T) {
	f := &fakeStore{}
	m := newApp(f)
	do(t, m, nav.SaveConnectionMsg{Conn: model.Connection{
		Name: "web", Host: "h", User: "u", Port: 22, AuthMethod: model.AuthPassword}})
	if len(f.conns) != 1 {
		t.Fatalf("store has %d connections", len(f.conns))
	}
	if _, ok := m.screen.(*menu.Model); !ok {
		t.Errorf("screen is %T, want the menu", m.screen)
	}
	if !strings.Contains(m.status, "created") || m.statusErr {
		t.Errorf("status = %q (error %v)", m.status, m.statusErr)
	}
}

func TestDuplicateNameStaysOnForm(t *testing.T) {
	f := &fakeStore{conns: []model.Connection{{ID: 1, Name: "web"}}}
	m := newApp(f)
	m.screen = form.New(m.theme, nil)
	do(t, m, nav.SaveConnectionMsg{Conn: model.Connection{Name: "web", Host: "h", User: "u"}})
	if _, ok := m.screen.(*form.Model); !ok {
		t.Fatalf("screen is %T, want the form", m.screen)
	}
	if !strings.Contains(m.screen.View(), "already exists") {
		t.Error("the form does not show the error")
	}
}

func TestUpdateConnection(t *testing.T) {
	f := &fakeStore{conns: []model.Connection{{ID: 3, Name: "web", Host: "old"}}}
	m := newApp(f)
	do(t, m, nav.SaveConnectionMsg{Conn: model.Connection{ID: 3, Name: "web", Host: "new"}})
	if f.conns[0].Host != "new" || !strings.Contains(m.status, "updated") {
		t.Errorf("host %q, status %q", f.conns[0].Host, m.status)
	}
}

func TestDeleteConnection(t *testing.T) {
	f := &fakeStore{conns: []model.Connection{{ID: 3, Name: "web"}}}
	m := newApp(f)
	do(t, m, nav.DeleteConnectionMsg{Conn: f.conns[0]})
	if len(f.conns) != 0 || !strings.Contains(m.status, "deleted") {
		t.Errorf("conns %d, status %q", len(f.conns), m.status)
	}
}

func TestOpenPickerLoadsList(t *testing.T) {
	f := &fakeStore{conns: []model.Connection{{ID: 1, Name: "web", Host: "h", User: "u", Port: 22}}}
	m := newApp(f)
	do(t, m, nav.OpenPickerMsg{Mode: nav.ModeUpdate})
	if _, ok := m.screen.(*picker.Model); !ok {
		t.Errorf("screen is %T, want the picker", m.screen)
	}
}

func TestListErrorShowsStatus(t *testing.T) {
	m := newApp(&fakeStore{failList: errors.New("disk failure")})
	do(t, m, nav.OpenPickerMsg{Mode: nav.ModeConnect})
	if _, ok := m.screen.(*menu.Model); !ok {
		t.Errorf("screen is %T, want the menu", m.screen)
	}
	if !m.statusErr || !strings.Contains(m.status, "disk failure") {
		t.Errorf("status = %q", m.status)
	}
}

func TestNavigation(t *testing.T) {
	m := newApp(&fakeStore{})
	m.Update(nav.OpenConfirmMsg{Conn: model.Connection{Name: "x"}})
	if _, ok := m.screen.(*confirm.Model); !ok {
		t.Errorf("screen is %T, want confirm", m.screen)
	}
	m.Update(nav.OpenSettingsMsg{})
	if _, ok := m.screen.(*settings.Model); !ok {
		t.Errorf("screen is %T, want settings", m.screen)
	}
	m.Update(nav.OpenMenuMsg{})
	if _, ok := m.screen.(*menu.Model); !ok {
		t.Errorf("screen is %T, want menu", m.screen)
	}
}

func TestThemeIsAppliedAndSaved(t *testing.T) {
	f := &fakeStore{}
	m := newApp(f)
	do(t, m, nav.SaveThemeMsg{Name: "dracula"})
	if m.theme.Name != "dracula" || f.theme != "dracula" {
		t.Errorf("app theme %q, saved %q", m.theme.Name, f.theme)
	}
}

func TestStatusClearsOnKey(t *testing.T) {
	m := newApp(&fakeStore{})
	m.setStatus("hello", false)
	m.Update(uitest.Press("down"))
	if m.status != "" {
		t.Errorf("status = %q", m.status)
	}
}

func TestViewHasAltScreen(t *testing.T) {
	m := newApp(&fakeStore{})
	m.Update(tea.WindowSizeMsg{Width: 100, Height: 40})
	if v := m.View(); !v.AltScreen {
		t.Error("the view should use the alternate screen")
	}
}

// fakeSecrets is an in-memory Secrets.
type fakeSecrets struct {
	data map[int64]string
	fail error
}

func newSecrets() *fakeSecrets { return &fakeSecrets{data: map[int64]string{}} }

func (s *fakeSecrets) Get(id int64) (string, error) {
	if s.fail != nil {
		return "", s.fail
	}
	v, ok := s.data[id]
	if !ok {
		return "", secret.ErrNotFound
	}
	return v, nil
}

func (s *fakeSecrets) Set(id int64, v string) error {
	if s.fail != nil {
		return s.fail
	}
	s.data[id] = v
	return nil
}

func (s *fakeSecrets) Delete(id int64) error {
	if s.fail != nil {
		return s.fail
	}
	if _, ok := s.data[id]; !ok {
		return secret.ErrNotFound
	}
	delete(s.data, id)
	return nil
}

func newAppWith(f *fakeStore, s *fakeSecrets) *Model {
	return New(f, s, &fakeConnector{}, model.DefaultSettings())
}

func TestNewConnectionSavesPassword(t *testing.T) {
	f, s := &fakeStore{}, newSecrets()
	m := newAppWith(f, s)
	do(t, m, nav.SaveConnectionMsg{Password: "pw1", Conn: model.Connection{
		Name: "web", Host: "h", User: "u", Port: 22, AuthMethod: model.AuthPassword}})
	if len(f.conns) != 1 || s.data[f.conns[0].ID] != "pw1" {
		t.Errorf("secrets = %v, conns = %+v", s.data, f.conns)
	}
	if m.statusErr {
		t.Errorf("status = %q", m.status)
	}
}

func TestEmptyPasswordKeepsSavedPassword(t *testing.T) {
	f := &fakeStore{conns: []model.Connection{{ID: 3, Name: "web", Host: "h"}}}
	s := newSecrets()
	s.data[3] = "old"
	m := newAppWith(f, s)
	do(t, m, nav.SaveConnectionMsg{Conn: model.Connection{
		ID: 3, Name: "web", Host: "h2", AuthMethod: model.AuthPassword}})
	if s.data[3] != "old" {
		t.Errorf("password = %q, want old", s.data[3])
	}
	do(t, m, nav.SaveConnectionMsg{Password: "new", Conn: model.Connection{
		ID: 3, Name: "web", Host: "h2", AuthMethod: model.AuthPassword}})
	if s.data[3] != "new" {
		t.Errorf("password = %q, want new", s.data[3])
	}
}

func TestSwitchToKeyRemovesPassword(t *testing.T) {
	f := &fakeStore{conns: []model.Connection{{ID: 3, Name: "web", Host: "h"}}}
	s := newSecrets()
	s.data[3] = "old"
	m := newAppWith(f, s)
	do(t, m, nav.SaveConnectionMsg{Conn: model.Connection{
		ID: 3, Name: "web", Host: "h", AuthMethod: model.AuthKey, KeyPath: "/k"}})
	if _, ok := s.data[3]; ok {
		t.Error("the password was not removed")
	}
	if m.statusErr {
		t.Errorf("status = %q", m.status)
	}
}

func TestDeleteRemovesPassword(t *testing.T) {
	f := &fakeStore{conns: []model.Connection{{ID: 3, Name: "web"}}}
	s := newSecrets()
	s.data[3] = "old"
	m := newAppWith(f, s)
	do(t, m, nav.DeleteConnectionMsg{Conn: f.conns[0]})
	if len(s.data) != 0 || len(f.conns) != 0 {
		t.Errorf("secrets %v, conns %v", s.data, f.conns)
	}
}

func TestDeleteWithoutPasswordIsNotAnError(t *testing.T) {
	f := &fakeStore{conns: []model.Connection{{ID: 3, Name: "web"}}}
	m := newAppWith(f, newSecrets())
	do(t, m, nav.DeleteConnectionMsg{Conn: f.conns[0]})
	if m.statusErr {
		t.Errorf("status = %q", m.status)
	}
}

func TestSecretFailureIsReportedAndKeepsConnection(t *testing.T) {
	f, s := &fakeStore{}, newSecrets()
	s.fail = errors.New("keyring locked")
	m := newAppWith(f, s)
	do(t, m, nav.SaveConnectionMsg{Password: "pw-should-not-leak", Conn: model.Connection{
		Name: "web", Host: "h", User: "u", AuthMethod: model.AuthPassword}})
	if len(f.conns) != 1 {
		t.Error("the connection should stay saved")
	}
	if !m.statusErr || !strings.Contains(m.status, "keyring locked") {
		t.Errorf("status = %q", m.status)
	}
	if strings.Contains(m.status, "pw-should-not-leak") {
		t.Error("the password is in the status message")
	}

	f.conns = []model.Connection{{ID: 9, Name: "x"}}
	do(t, m, nav.DeleteConnectionMsg{Conn: f.conns[0]})
	if !m.statusErr || !strings.Contains(m.status, "not removed") {
		t.Errorf("status = %q", m.status)
	}
}

// fakeConnector records the sessions it creates. It never uses the network.
type fakeConnector struct {
	conns     []model.Connection
	passwords []string
}

type fakeSession struct{}

func (fakeSession) Run() error          { return nil }
func (fakeSession) SetStdin(io.Reader)  {}
func (fakeSession) SetStdout(io.Writer) {}
func (fakeSession) SetStderr(io.Writer) {}
func (fakeSession) Connected() bool     { return true }

func (f *fakeConnector) NewSession(c model.Connection, password string) sshclient.Session {
	f.conns = append(f.conns, c)
	f.passwords = append(f.passwords, password)
	return fakeSession{}
}

// connect runs the prepare step of a connection and then the start step.
// It does not run the command of tea.Exec.
func connect(t *testing.T, m *Model, c model.Connection) tea.Cmd {
	t.Helper()
	_, cmd := m.Update(nav.ConnectMsg{Conn: c})
	prepared, ok := uitest.Msg(cmd).(preparedMsg)
	if !ok {
		t.Fatal("ConnectMsg did not give a preparedMsg")
	}
	_, start := m.Update(prepared)
	return start
}

func TestConnectUsesSavedPassword(t *testing.T) {
	s := newSecrets()
	s.data[4] = "saved"
	m := newAppWith(&fakeStore{}, s)
	fc := m.connector.(*fakeConnector)
	start := connect(t, m, model.Connection{ID: 4, Name: "web", AuthMethod: model.AuthPassword})
	if start == nil {
		t.Error("the session must start with tea.Exec")
	}
	if len(fc.passwords) != 1 || fc.passwords[0] != "saved" {
		t.Errorf("passwords = %v", fc.passwords)
	}
}

func TestConnectWithoutSavedPassword(t *testing.T) {
	m := newApp(&fakeStore{})
	fc := m.connector.(*fakeConnector)
	connect(t, m, model.Connection{ID: 4, AuthMethod: model.AuthPassword})
	if len(fc.passwords) != 1 || fc.passwords[0] != "" || m.statusErr {
		t.Errorf("passwords = %v, status %q", fc.passwords, m.status)
	}
}

func TestConnectWithKeyDoesNotReadPassword(t *testing.T) {
	s := newSecrets()
	s.data[4] = "old"
	m := newAppWith(&fakeStore{}, s)
	fc := m.connector.(*fakeConnector)
	connect(t, m, model.Connection{ID: 4, AuthMethod: model.AuthKey, KeyPath: "/k"})
	if len(fc.passwords) != 1 || fc.passwords[0] != "" {
		t.Errorf("passwords = %v", fc.passwords)
	}
}

func TestConnectPasswordReadErrorStopsSession(t *testing.T) {
	s := newSecrets()
	s.fail = errors.New("keyring locked")
	m := newAppWith(&fakeStore{}, s)
	fc := m.connector.(*fakeConnector)
	start := connect(t, m, model.Connection{ID: 4, AuthMethod: model.AuthPassword})
	if len(fc.conns) != 0 || !m.statusErr || !strings.Contains(m.status, "keyring locked") {
		t.Errorf("sessions %d, status %q", len(fc.conns), m.status)
	}
	if _, ok := m.screen.(*menu.Model); !ok {
		t.Errorf("screen is %T", m.screen)
	}
	_ = start
}

func TestSessionEnded(t *testing.T) {
	c := model.Connection{ID: 4, Name: "web"}
	tests := []struct {
		name        string
		msg         sessionEndedMsg
		wantErr     bool
		wantText    string
		wantTouched bool
	}{
		{"clean end", sessionEndedMsg{conn: c, connected: true}, false, "ended", true},
		{"error after connect", sessionEndedMsg{conn: c, connected: true, err: errors.New("boom")}, true, "ended with an error", true},
		{"cannot connect", sessionEndedMsg{conn: c, err: errors.New("refused")}, true, "Cannot connect", false},
	}
	for _, tt := range tests {
		f := &fakeStore{}
		m := newApp(f)
		_, cmd := m.Update(tt.msg)
		runBatch(t, m, cmd)
		if m.statusErr != tt.wantErr || !strings.Contains(m.status, tt.wantText) {
			t.Errorf("%s: status %q (error %v)", tt.name, m.status, m.statusErr)
		}
		if touched := len(f.touched) == 1 && f.touched[0] == 4; touched != tt.wantTouched {
			t.Errorf("%s: touched = %v", tt.name, f.touched)
		}
		if _, ok := m.screen.(*menu.Model); !ok {
			t.Errorf("%s: screen is %T", tt.name, m.screen)
		}
	}
}

// runBatch runs the commands of a batch that only touch the fake store.
func runBatch(t *testing.T, m *Model, cmd tea.Cmd) {
	t.Helper()
	if cmd == nil {
		return
	}
	switch msg := cmd().(type) {
	case tea.BatchMsg:
		for _, c := range msg {
			runBatch(t, m, c)
		}
	case touchedMsg:
		m.Update(msg)
	}
}
