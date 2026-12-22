package app

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"handler-one/apps/postcli/internal/core"
	"handler-one/apps/postcli/internal/store"
)

type seen struct {
	mu   sync.Mutex
	last *http.Request
	body string
}

func (s *seen) get() (*http.Request, string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.last, s.body
}

func echoServer(t *testing.T) (*httptest.Server, *seen) {
	t.Helper()
	s := &seen{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		s.mu.Lock()
		s.last, s.body = r, string(b)
		s.mu.Unlock()
		http.SetCookie(w, &http.Cookie{Name: "sid", Value: "abc"})
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"ok": true, "path": r.URL.Path})
	}))
	t.Cleanup(srv.Close)
	return srv, s
}

func TestSendShowsResponse(t *testing.T) {
	srv, s := echoServer(t)
	h := newHarness(t)
	d := h.open("API", "health")
	h.setURL(srv.URL + "/hello")
	h.m.setFocus(fReqTabs)
	h.clickText("Params")
	h.key("enter")
	h.typeText("page")
	h.key("enter")
	h.typeText("2")
	h.clickText("Headers")
	h.key("enter")
	h.typeText("X-Token")
	h.key("enter")
	h.typeText("abc")
	h.send()
	if d.resp == nil {
		t.Fatalf("no response: %q", d.respErr)
	}
	r, _ := s.get()
	if r.URL.Query().Get("page") != "2" || r.Header.Get("X-Token") != "abc" {
		t.Errorf("request = %s %v", r.URL, r.Header)
	}
	h.mustContain("200", "\"ok\"", "true")
	// Response tabs with the mouse.
	h.clickIn("resptabs", "Headers")
	h.mustContain("Content-Type")
	h.clickIn("resptabs", "Cookies")
	h.mustContain("sid", "abc")
	h.clickIn("resptabs", "Timing")
	h.mustContain("Total")
	h.clickIn("resptabs", "Raw")
	h.mustContain("HTTP/")
	h.clickIn("resptabs", "Body")
	h.mustContain("\"path\"")
}

func TestSendBodyAndAuth(t *testing.T) {
	srv, s := echoServer(t)
	h := newHarness(t)
	d := h.open("API", "Users", "create")
	d.req.Method = "POST"
	h.setURL(srv.URL + "/items")
	d.req.Body.Kind = core.BodyJSON
	d.raw.SetText(`{"a":1}`)
	d.setAuthKind(core.AuthBearer, "")
	d.auth.Fields[0].Ed.SetText("tok")
	h.send()
	r, body := s.get()
	if r == nil {
		t.Fatalf("no request: %q", d.respErr)
	}
	if r.Method != "POST" || body != `{"a":1}` || r.Header.Get("Authorization") != "Bearer tok" {
		t.Errorf("method=%s body=%q auth=%q", r.Method, body, r.Header.Get("Authorization"))
	}
}

func TestSendInheritanceAndEnv(t *testing.T) {
	srv, s := echoServer(t)
	h := newHarness(t)
	coll := h.node("API")
	coll.Meta.Headers = []core.KV{{Key: "X-Coll", Value: "{{team}}"}}
	coll.Meta.Variables = []core.KV{{Key: "team", Value: "blue"}}
	if err := h.ws.SaveMeta(coll); err != nil {
		t.Fatal(err)
	}
	env := core.Environment{Name: "dev", Variables: []core.KV{{Key: "base", Value: srv.URL}, {Key: "pw", Value: "s3cret", Secret: true}}}
	if err := h.ws.SaveEnv(coll.Path, env); err != nil {
		t.Fatal(err)
	}
	if err := h.ws.SaveLocal(coll.Path, store.Local{ActiveEnv: "dev"}); err != nil {
		t.Fatal(err)
	}
	d := h.open("API", "health")
	h.setURL("{{base}}/v1")
	h.send()
	r, _ := s.get()
	if r == nil {
		t.Fatalf("no request: %q", d.respErr)
	}
	if r.URL.Path != "/v1" || r.Header.Get("X-Coll") != "blue" {
		t.Errorf("path=%q header=%q", r.URL.Path, r.Header.Get("X-Coll"))
	}
	// The secret value is not in the plain env file.
	raw, err := os.ReadFile(filepath.Join(coll.Path, "environments", "dev.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), "s3cret") {
		t.Error("secret in the plain environment file")
	}
}

func TestUnresolvedVariableWarning(t *testing.T) {
	srv, _ := echoServer(t)
	h := newHarness(t)
	d := h.open("API", "health")
	h.setURL(srv.URL + "/{{nope}}")
	h.send()
	if len(d.missing) != 1 || d.missing[0] != "nope" {
		t.Errorf("missing = %v", d.missing)
	}
	h.mustContain("Unresolved variables: nope")
}

func TestCancelWithEsc(t *testing.T) {
	block := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-block:
		case <-r.Context().Done():
		}
	}))
	defer srv.Close()
	defer close(block)
	h := newHarness(t)
	d := h.open("API", "health")
	h.setURL(srv.URL)
	cmd := h.key("ctrl+r")
	if !d.sending {
		t.Fatal("not sending")
	}
	h.mustContain("Sending")
	h.key("esc")
	h.run(cmd)
	if d.sending || d.respErr != "Request cancelled." {
		t.Errorf("sending=%v err=%q", d.sending, d.respErr)
	}
	h.mustContain("Request cancelled.")
}

func TestSaveResponseToFile(t *testing.T) {
	srv, _ := echoServer(t)
	h := newHarness(t)
	h.open("API", "health")
	h.setURL(srv.URL)
	h.send()
	out := filepath.Join(t.TempDir(), "out.json")
	h.m.setFocus(fRespBody)
	h.key("alt+o")
	h.mustContain("Save the response body")
	h.m.modal.Ed.SetText(out)
	h.key("enter")
	b, err := os.ReadFile(out)
	if err != nil || !strings.Contains(string(b), `"ok"`) {
		t.Fatalf("file = %q, %v", b, err)
	}
	// A second save asks before it replaces the file.
	h.key("alt+o")
	h.m.modal.Ed.SetText(out)
	h.key("enter")
	h.mustContain("the file exists")
	h.key("esc")
}

func TestCopyResponse(t *testing.T) {
	srv, _ := echoServer(t)
	var copied string
	old := writeClipboard
	writeClipboard = func(s string) error { copied = s; return nil }
	defer func() { writeClipboard = old }()
	h := newHarness(t)
	h.open("API", "health")
	h.setURL(srv.URL)
	h.send()
	h.m.setFocus(fRespBody)
	h.run(h.key("alt+c"))
	if !strings.Contains(copied, `"ok"`) {
		t.Errorf("copied = %q", copied)
	}
}

func TestResponseScrollKeyboardAndMouse(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var sb strings.Builder
		for i := 0; i < 200; i++ {
			sb.WriteString("line\n")
		}
		_, _ = w.Write([]byte(sb.String()))
	}))
	defer srv.Close()
	h := newHarness(t)
	d := h.open("API", "health")
	h.setURL(srv.URL)
	h.send()
	h.m.setFocus(fRespBody)
	v := &d.viewers[d.respTabs.Active]
	before := v.Top()
	h.key("pgdown")
	if v.Top() <= before {
		t.Error("pgdown did not scroll")
	}
	mid := v.Top()
	r := h.zone("respbody")
	h.m.Update(wheelDown(r.X+2, r.Y+2))
	h.view()
	if v.Top() <= mid {
		t.Error("wheel did not scroll")
	}
}

func newBinaryServer(t *testing.T) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/octet-stream")
		_, _ = w.Write([]byte{0, 1, 2, 0xff})
	}))
	t.Cleanup(srv.Close)
	return srv
}
