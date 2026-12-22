package engine

import (
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
)

// Network holds the transport settings of the HTTP client.
type Network struct {
	Proxy       string   // URL: http://, https:// or socks5://. Empty uses the proxy variables of the environment.
	NoProxy     []string // hosts without proxy: exact name, ".suffix" or "*"
	ClientCert  string   // PEM file
	ClientKey   string   // PEM file
	CAFile      string   // PEM file with extra root certificates
	HTTPVersion string   // auto, 1.1 or 2
}

// Validate checks the values without any network access.
func (n Network) Validate() error {
	if n.Proxy != "" {
		u, err := url.Parse(n.Proxy)
		if err != nil || u.Host == "" {
			return fmt.Errorf("invalid proxy %q", n.Proxy)
		}
		switch u.Scheme {
		case "http", "https", "socks5", "socks5h":
		default:
			return fmt.Errorf("invalid proxy scheme %q (use http, https or socks5)", u.Scheme)
		}
	}
	if (n.ClientCert == "") != (n.ClientKey == "") {
		return fmt.Errorf("client_cert and client_key must be set together")
	}
	switch n.HTTPVersion {
	case "", "auto", "1.1", "2":
	default:
		return fmt.Errorf("invalid http_version %q (use auto, 1.1 or 2)", n.HTTPVersion)
	}
	return nil
}

// tlsConfig builds the TLS settings. It reads the certificate files.
func (n Network) tlsConfig(verify bool) (*tls.Config, error) {
	cfg := &tls.Config{InsecureSkipVerify: !verify} //nolint:gosec // user setting
	if n.CAFile != "" {
		pem, err := os.ReadFile(n.CAFile)
		if err != nil {
			return nil, fmt.Errorf("custom CA: %w", err)
		}
		pool, err := x509.SystemCertPool()
		if err != nil || pool == nil {
			pool = x509.NewCertPool()
		}
		if !pool.AppendCertsFromPEM(pem) {
			return nil, fmt.Errorf("custom CA %s: no certificate found", n.CAFile)
		}
		cfg.RootCAs = pool
	}
	if n.ClientCert != "" {
		cert, err := tls.LoadX509KeyPair(n.ClientCert, n.ClientKey)
		if err != nil {
			return nil, fmt.Errorf("client certificate: %w", err)
		}
		cfg.Certificates = []tls.Certificate{cert}
	}
	return cfg, nil
}

// proxyFunc returns the proxy selection function.
func (n Network) proxyFunc() (func(*http.Request) (*url.URL, error), error) {
	if n.Proxy == "" {
		return http.ProxyFromEnvironment, nil
	}
	u, err := url.Parse(n.Proxy)
	if err != nil {
		return nil, fmt.Errorf("invalid proxy %q", n.Proxy)
	}
	return func(r *http.Request) (*url.URL, error) {
		if hostMatches(r.URL.Hostname(), n.NoProxy) {
			return nil, nil
		}
		return u, nil
	}, nil
}

// hostMatches reports whether host is in the no-proxy list.
func hostMatches(host string, list []string) bool {
	host = strings.ToLower(host)
	for _, e := range list {
		e = strings.ToLower(strings.TrimSpace(e))
		switch {
		case e == "":
		case e == "*":
			return true
		case strings.HasPrefix(e, "."):
			if strings.HasSuffix(host, e) || host == e[1:] {
				return true
			}
		case host == e:
			return true
		case strings.HasSuffix(host, "."+e):
			return true
		default:
			if _, cidr, err := net.ParseCIDR(e); err == nil {
				if ip := net.ParseIP(host); ip != nil && cidr.Contains(ip) {
					return true
				}
			}
		}
	}
	return false
}

// applyProtocols sets the HTTP versions of a transport.
func (n Network) applyProtocols(tr *http.Transport) {
	var p http.Protocols
	switch n.HTTPVersion {
	case "1.1":
		p.SetHTTP1(true)
	case "2":
		p.SetHTTP2(true)
		p.SetUnencryptedHTTP2(true)
	default:
		p.SetHTTP1(true)
		p.SetHTTP2(true)
	}
	tr.Protocols = &p
}
