package engine

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"handler-one/apps/postcli/internal/core"
)

func send(t *testing.T, req core.Request) (*core.Response, error) {
	t.Helper()
	return Send(context.Background(), req, DefaultSettings())
}

func TestMethodHeadersParamsAndResponse(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "PUT" || r.URL.Query().Get("a") != "1" || r.URL.Query().Get("pre") != "x" || r.URL.Query().Get("off") != "" {
			t.Errorf("bad request: %s %s", r.Method, r.URL)
		}
		if r.Header.Get("X-Test") != "yes" || r.Header.Get("X-Off") != "" || r.Header.Get("User-Agent") != "postcli/0" {
			t.Errorf("bad headers: %v", r.Header)
		}
		http.SetCookie(w, &http.Cookie{Name: "sid", Value: "42", Path: "/", HttpOnly: true})
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(201)
		fmt.Fprint(w, `{"ok":true}`)
	}))
	defer srv.Close()

	resp, err := send(t, core.Request{
		Method: "put", URL: srv.URL + "?pre=x",
		Params:  []core.KV{{Key: "a", Value: "1"}, {Key: "off", Value: "1", Disabled: true}},
		Headers: []core.KV{{Key: "X-Test", Value: "yes"}, {Key: "X-Off", Value: "1", Disabled: true}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if resp.Status != 201 || resp.StatusText != "201 Created" || string(resp.Body) != `{"ok":true}` || resp.Size != 11 {
		t.Errorf("response: %+v", resp)
	}
	if resp.ContentType != "application/json" {
		t.Errorf("content type = %q", resp.ContentType)
	}
	if len(resp.Cookies) != 1 || resp.Cookies[0].Name != "sid" || !resp.Cookies[0].HTTPOnly {
		t.Errorf("cookies: %+v", resp.Cookies)
	}
	if resp.Timing.Total <= 0 {
		t.Errorf("timing: %+v", resp.Timing)
	}
	found := false
	for _, h := range resp.Headers {
		found = found || (h.Key == "Content-Type")
	}
	if !found {
		t.Error("headers missing Content-Type")
	}
}

func TestBodies(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "f.bin")
	if err := os.WriteFile(file, []byte("BIN"), 0o600); err != nil {
		t.Fatal(err)
	}
	type seen struct{ ct, body string }
	var got seen
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		got = seen{r.Header.Get("Content-Type"), string(b)}
	}))
	defer srv.Close()

	tests := []struct {
		name       string
		body       core.Body
		hdr        []core.KV
		wantCT     string
		wantBodyIn []string
	}{
		{"json", core.Body{Kind: core.BodyJSON, Raw: `{"a":1}`}, nil, "application/json", []string{`{"a":1}`}},
		{"xml", core.Body{Kind: core.BodyXML, Raw: `<a/>`}, nil, "application/xml", []string{`<a/>`}},
		{"text", core.Body{Kind: core.BodyText, Raw: `hi`}, nil, "text/plain", []string{`hi`}},
		{"html", core.Body{Kind: core.BodyHTML, Raw: `<p>`}, nil, "text/html", []string{`<p>`}},
		{"user content type wins", core.Body{Kind: core.BodyJSON, Raw: `{}`}, []core.KV{{Key: "Content-Type", Value: "application/vnd.x+json"}}, "application/vnd.x+json", []string{`{}`}},
		{"form", core.Body{Kind: core.BodyForm, Form: []core.KV{{Key: "a", Value: "b c"}, {Key: "x", Value: "1", Disabled: true}}}, nil, "application/x-www-form-urlencoded", []string{"a=b+c"}},
		{"binary", core.Body{Kind: core.BodyBinary, File: file}, nil, "application/octet-stream", []string{"BIN"}},
		{"multipart", core.Body{Kind: core.BodyMultipart, Form: []core.KV{{Key: "f", Value: "v"}, {Key: "up", Value: "@" + file}}}, nil, "multipart/form-data; boundary=", []string{`name="f"`, "v", `filename="f.bin"`, "BIN"}},
		{"graphql", core.Body{Kind: core.BodyGraphQL, Query: "{ me }", Vars: `{"id":1}`, OpName: "Q"}, nil, "application/json", []string{`"query":"{ me }"`, `"variables":{"id":1}`, `"operationName":"Q"`}},
		{"none", core.Body{Kind: core.BodyNone}, nil, "", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got = seen{}
			if _, err := send(t, core.Request{Method: "POST", URL: srv.URL, Body: tt.body, Headers: tt.hdr}); err != nil {
				t.Fatal(err)
			}
			if !strings.HasPrefix(got.ct, tt.wantCT) {
				t.Errorf("content type = %q, want prefix %q", got.ct, tt.wantCT)
			}
			for _, s := range tt.wantBodyIn {
				if !strings.Contains(got.body, s) {
					t.Errorf("body %q does not contain %q", got.body, s)
				}
			}
		})
	}
}

func TestBodyErrors(t *testing.T) {
	tests := []struct {
		name string
		body core.Body
		want string
	}{
		{"binary no file", core.Body{Kind: core.BodyBinary}, "no file"},
		{"binary missing file", core.Body{Kind: core.BodyBinary, File: "/nope/x"}, "binary body"},
		{"graphql bad vars", core.Body{Kind: core.BodyGraphQL, Query: "{a}", Vars: "{"}, "not valid JSON"},
		{"multipart missing file", core.Body{Kind: core.BodyMultipart, Form: []core.KV{{Key: "f", Value: "@/nope/x"}}}, "multipart field"},
	}
	for _, tt := range tests {
		_, err := send(t, core.Request{Method: "POST", URL: "http://127.0.0.1:1", Body: tt.body})
		if err == nil || !strings.Contains(err.Error(), tt.want) {
			t.Errorf("%s: error = %v, want %q", tt.name, err, tt.want)
		}
	}
	for _, u := range []string{"", "http://"} {
		if _, err := send(t, core.Request{Method: "GET", URL: u}); err == nil {
			t.Errorf("URL %q: expected an error", u)
		}
	}
}

func TestAuth(t *testing.T) {
	var hdr http.Header
	var query string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hdr, query = r.Header, r.URL.RawQuery
	}))
	defer srv.Close()
	tests := []struct {
		name  string
		auth  core.Auth
		check func() bool
	}{
		{"basic", core.Auth{Kind: core.AuthBasic, Username: "u", Password: "p"}, func() bool { return hdr.Get("Authorization") == BasicAuthHeader("u", "p") }},
		{"bearer", core.Auth{Kind: core.AuthBearer, Token: "tok"}, func() bool { return hdr.Get("Authorization") == "Bearer tok" }},
		{"apikey header", core.Auth{Kind: core.AuthAPIKey, Key: "X-Key", Value: "v"}, func() bool { return hdr.Get("X-Key") == "v" }},
		{"apikey query", core.Auth{Kind: core.AuthAPIKey, Key: "k", Value: "v w", In: "query"}, func() bool { return query == "k=v+w" && hdr.Get("K") == "" }},
		{"none", core.Auth{Kind: core.AuthNone}, func() bool { return hdr.Get("Authorization") == "" }},
	}
	for _, tt := range tests {
		hdr, query = nil, ""
		if _, err := send(t, core.Request{Method: "GET", URL: srv.URL, Auth: tt.auth}); err != nil {
			t.Fatalf("%s: %v", tt.name, err)
		}
		if !tt.check() {
			t.Errorf("%s: header=%v query=%q", tt.name, hdr, query)
		}
	}
}

func TestDigestAuth(t *testing.T) {
	const realm, nonce, user, pass = "r", "abc123", "bob", "secret"
	hits := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		auth := r.Header.Get("Authorization")
		if auth == "" {
			w.Header().Set("WWW-Authenticate", fmt.Sprintf(`Digest realm="%s", nonce="%s", qop="auth", algorithm=MD5, opaque="op"`, realm, nonce))
			w.WriteHeader(401)
			return
		}
		p := parseChallenge(auth)
		md := func(s string) string { h := md5.Sum([]byte(s)); return hex.EncodeToString(h[:]) }
		ha1 := md(user + ":" + realm + ":" + pass)
		ha2 := md(r.Method + ":" + r.URL.RequestURI())
		want := md(ha1 + ":" + nonce + ":" + p["nc"] + ":" + p["cnonce"] + ":auth:" + ha2)
		if p["response"] != want || p["opaque"] != "op" || p["username"] != user {
			w.WriteHeader(403)
			return
		}
		fmt.Fprint(w, "ok")
	}))
	defer srv.Close()
	resp, err := send(t, core.Request{Method: "GET", URL: srv.URL + "/p?x=1", Auth: core.Auth{Kind: core.AuthDigest, Username: user, Password: pass}})
	if err != nil {
		t.Fatal(err)
	}
	if resp.Status != 200 || string(resp.Body) != "ok" || hits != 2 {
		t.Errorf("status=%d body=%q hits=%d", resp.Status, resp.Body, hits)
	}
}

func TestRedirects(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/loop":
			http.Redirect(w, r, "/loop", 302)
		case "/end":
			fmt.Fprint(w, "end")
		default:
			http.Redirect(w, r, "/end", 302)
		}
	}))
	defer srv.Close()

	resp, err := send(t, core.Request{Method: "GET", URL: srv.URL})
	if err != nil || string(resp.Body) != "end" || !strings.HasSuffix(resp.FinalURL, "/end") {
		t.Errorf("follow: %v %+v", err, resp)
	}
	no := false
	resp, err = send(t, core.Request{Method: "GET", URL: srv.URL, Settings: core.Settings{FollowRedirects: &no}})
	if err != nil || resp.Status != 302 {
		t.Errorf("no follow: %v %+v", err, resp)
	}
	_, err = send(t, core.Request{Method: "GET", URL: srv.URL + "/loop", Settings: core.Settings{MaxRedirects: 3}})
	if err == nil || !strings.Contains(err.Error(), "3 redirects") {
		t.Errorf("loop: %v", err)
	}
}

func TestTimeoutAndCancel(t *testing.T) {
	release := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-release:
		case <-r.Context().Done():
		}
	}))
	defer srv.Close()
	defer close(release)

	_, err := send(t, core.Request{Method: "GET", URL: srv.URL, Settings: core.Settings{Timeout: "50ms"}})
	if err == nil {
		t.Error("expected a timeout error")
	}
	if _, err := send(t, core.Request{Method: "GET", URL: srv.URL, Settings: core.Settings{Timeout: "abc"}}); err == nil || !strings.Contains(err.Error(), "invalid timeout") {
		t.Errorf("bad timeout: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	go func() { time.Sleep(50 * time.Millisecond); cancel() }()
	_, err = Send(ctx, core.Request{Method: "GET", URL: srv.URL}, DefaultSettings())
	if err != context.Canceled {
		t.Errorf("cancel: error = %v, want context.Canceled", err)
	}
}

func TestBodyLimit(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, strings.Repeat("x", 100))
	}))
	defer srv.Close()
	d := DefaultSettings()
	d.MaxBodyBytes = 10
	resp, err := Send(context.Background(), core.Request{Method: "GET", URL: srv.URL}, d)
	if err != nil || len(resp.Body) != 10 || !resp.Truncated {
		t.Errorf("err=%v len=%d truncated=%v", err, len(resp.Body), resp.Truncated)
	}
}

func TestGraphQLPayloadIsJSON(t *testing.T) {
	r, _, err := buildBody(core.Body{Kind: core.BodyGraphQL, Query: "{a}"})
	if err != nil {
		t.Fatal(err)
	}
	b, _ := io.ReadAll(r)
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil || m["query"] != "{a}" {
		t.Errorf("payload %s: %v", b, err)
	}
}
