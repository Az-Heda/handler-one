package engine

import (
	"context"
	"encoding/pem"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"handler-one/apps/postcli/internal/core"
)

func TestHostMatches(t *testing.T) {
	list := []string{"localhost", ".corp.example", "10.0.0.0/8"}
	cases := map[string]bool{
		"localhost": true, "a.corp.example": true, "corp.example": true, "x.localhost": true,
		"10.1.2.3": true, "example.com": false, "11.0.0.1": false,
	}
	for h, want := range cases {
		if got := hostMatches(h, list); got != want {
			t.Errorf("%s = %v, want %v", h, got, want)
		}
	}
	if !hostMatches("any", []string{"*"}) {
		t.Error("star")
	}
}

func TestNetworkValidate(t *testing.T) {
	bad := []Network{
		{Proxy: "ftp://x:1"}, {Proxy: "nonsense"}, {ClientCert: "a.pem"}, {HTTPVersion: "3"},
	}
	for _, n := range bad {
		if n.Validate() == nil {
			t.Errorf("%+v must fail", n)
		}
	}
	ok := Network{Proxy: "socks5://127.0.0.1:1080", HTTPVersion: "1.1"}
	if err := ok.Validate(); err != nil {
		t.Error(err)
	}
}

func TestDefaultHeadersAndPriority(t *testing.T) {
	var got http.Header
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { got = r.Header.Clone() }))
	defer srv.Close()
	d := DefaultSettings()
	d.Headers = map[string]string{"X-Env": "a", "X-Both": "default"}
	req := core.Request{Method: "GET", URL: srv.URL, Headers: []core.KV{{Key: "X-Both", Value: "request"}}}
	if _, err := Send(context.Background(), req, d); err != nil {
		t.Fatal(err)
	}
	if got.Get("X-Env") != "a" || got.Get("X-Both") != "request" {
		t.Errorf("headers = %v", got)
	}
}

func TestProxyAndNoProxy(t *testing.T) {
	var viaProxy bool
	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		viaProxy = true
		_, _ = w.Write([]byte("proxied"))
	}))
	defer proxy.Close()
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte("direct")) }))
	defer target.Close()

	d := DefaultSettings()
	d.Network.Proxy = proxy.URL
	req := core.Request{Method: "GET", URL: "http://example.invalid/x"}
	resp, err := Send(context.Background(), req, d)
	if err != nil || string(resp.Body) != "proxied" || !viaProxy {
		t.Fatalf("proxy: %v %v", resp, err)
	}
	d.Network.NoProxy = []string{"127.0.0.1"}
	resp, err = Send(context.Background(), core.Request{Method: "GET", URL: target.URL}, d)
	if err != nil || string(resp.Body) != "direct" {
		t.Fatalf("no_proxy: %v %v", resp, err)
	}
}

func TestCustomCA(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte("tls")) }))
	defer srv.Close()
	d := DefaultSettings()
	req := core.Request{Method: "GET", URL: srv.URL}
	if _, err := Send(context.Background(), req, d); err == nil {
		t.Fatal("an unknown CA must fail")
	}
	ca := filepath.Join(t.TempDir(), "ca.pem")
	pemBytes := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: srv.Certificate().Raw})
	if err := os.WriteFile(ca, pemBytes, 0o600); err != nil {
		t.Fatal(err)
	}
	d.Network.CAFile = ca
	resp, err := Send(context.Background(), req, d)
	if err != nil || string(resp.Body) != "tls" {
		t.Fatalf("custom CA: %v %v", resp, err)
	}
	d.Network.CAFile = filepath.Join(t.TempDir(), "missing.pem")
	if _, err := Send(context.Background(), req, d); err == nil {
		t.Error("a missing CA file must fail")
	}
}

func TestHTTPVersion(t *testing.T) {
	var proto string
	srv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { proto = r.Proto }))
	srv.EnableHTTP2 = true
	srv.StartTLS()
	defer srv.Close()
	d := DefaultSettings()
	d.VerifyTLS = false
	req := core.Request{Method: "GET", URL: srv.URL}
	for ver, want := range map[string]string{"1.1": "HTTP/1.1", "2": "HTTP/2.0", "auto": "HTTP/2.0"} {
		d.Network.HTTPVersion = ver
		if _, err := Send(context.Background(), req, d); err != nil {
			t.Fatalf("%s: %v", ver, err)
		}
		if proto != want {
			t.Errorf("version %s: proto = %s, want %s", ver, proto, want)
		}
	}
}
