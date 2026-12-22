// Package engine sends HTTP requests. It does not depend on the UI.
package engine

import (
	"bytes"
	"context"
	"crypto/md5"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"hash"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptrace"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"handler-one/apps/postcli/internal/core"
)

// Defaults are the settings used when a request does not set them.
type Defaults struct {
	Timeout         time.Duration
	FollowRedirects bool
	MaxRedirects    int
	VerifyTLS       bool
	UserAgent       string
	MaxBodyBytes    int64
	Headers         map[string]string // sent with each request. The headers of the request have priority.
	Network         Network
}

// DefaultSettings returns the built-in defaults.
func DefaultSettings() Defaults {
	return Defaults{
		Timeout:         30 * time.Second,
		FollowRedirects: true,
		MaxRedirects:    10,
		VerifyTLS:       true,
		UserAgent:       "postcli/0",
		MaxBodyBytes:    50 << 20,
	}
}

// Send sends a request. The request must be resolved: it must not contain variables.
// The context cancels the request.
func Send(ctx context.Context, req core.Request, d Defaults) (*core.Response, error) {
	opts, err := effectiveOptions(req.Settings, d)
	if err != nil {
		return nil, err
	}
	client, err := newClient(opts)
	if err != nil {
		return nil, err
	}

	start := time.Now()
	resp, tm, err := do(ctx, client, req, opts, "")
	if err != nil {
		return nil, err
	}
	// Digest authentication needs a second request with the answer to the challenge.
	if resp.StatusCode == http.StatusUnauthorized && req.Auth.Kind == core.AuthDigest {
		if ch := resp.Header.Get("WWW-Authenticate"); strings.HasPrefix(strings.ToLower(ch), "digest ") {
			_ = resp.Body.Close()
			header, derr := digestHeader(req, ch)
			if derr != nil {
				return nil, derr
			}
			resp, tm, err = do(ctx, client, req, opts, header)
			if err != nil {
				return nil, err
			}
		}
	}
	defer resp.Body.Close()

	bodyStart := time.Now()
	body, err := io.ReadAll(io.LimitReader(resp.Body, opts.MaxBodyBytes+1))
	if err != nil {
		return nil, fmt.Errorf("read body: %w", err)
	}
	truncated := int64(len(body)) > opts.MaxBodyBytes
	if truncated {
		body = body[:opts.MaxBodyBytes]
	}
	tm.Download = time.Since(bodyStart)
	tm.Total = time.Since(start)
	return buildResponse(resp, body, truncated, tm), nil
}

type options struct {
	Defaults
}

func effectiveOptions(s core.Settings, d Defaults) (options, error) {
	o := options{d}
	if o.MaxBodyBytes <= 0 {
		o.MaxBodyBytes = 50 << 20
	}
	if s.Timeout != "" {
		t, err := time.ParseDuration(s.Timeout)
		if err != nil || t < 0 {
			return o, fmt.Errorf("invalid timeout %q", s.Timeout)
		}
		o.Timeout = t
	}
	if s.FollowRedirects != nil {
		o.FollowRedirects = *s.FollowRedirects
	}
	if s.MaxRedirects > 0 {
		o.MaxRedirects = s.MaxRedirects
	}
	if s.VerifyTLS != nil {
		o.VerifyTLS = *s.VerifyTLS
	}
	return o, nil
}

func newClient(o options) (*http.Client, error) {
	tlsCfg, err := o.Network.tlsConfig(o.VerifyTLS)
	if err != nil {
		return nil, err
	}
	proxy, err := o.Network.proxyFunc()
	if err != nil {
		return nil, err
	}
	tr := &http.Transport{Proxy: proxy, TLSClientConfig: tlsCfg}
	o.Network.applyProtocols(tr)
	c := &http.Client{Transport: tr, Timeout: o.Timeout}
	c.CheckRedirect = func(_ *http.Request, via []*http.Request) error {
		if !o.FollowRedirects {
			return http.ErrUseLastResponse
		}
		if len(via) >= o.MaxRedirects {
			return fmt.Errorf("stopped after %d redirects", o.MaxRedirects)
		}
		return nil
	}
	return c, nil
}

func do(ctx context.Context, client *http.Client, req core.Request, o options, authorization string) (*http.Response, core.Timing, error) {
	hr, err := buildHTTPRequest(ctx, req, o, authorization)
	if err != nil {
		return nil, core.Timing{}, err
	}
	var (
		tm                                 core.Timing
		dnsStart, connStart, tlsStart, got time.Time
		sent                               time.Time
	)
	trace := &httptrace.ClientTrace{
		DNSStart:             func(httptrace.DNSStartInfo) { dnsStart = time.Now() },
		DNSDone:              func(httptrace.DNSDoneInfo) { tm.DNS = time.Since(dnsStart) },
		ConnectStart:         func(_, _ string) { connStart = time.Now() },
		ConnectDone:          func(_, _ string, _ error) { tm.Connect = time.Since(connStart) },
		TLSHandshakeStart:    func() { tlsStart = time.Now() },
		TLSHandshakeDone:     func(tls.ConnectionState, error) { tm.TLS = time.Since(tlsStart) },
		WroteRequest:         func(httptrace.WroteRequestInfo) { sent = time.Now() },
		GotFirstResponseByte: func() { got = time.Now() },
	}
	hr = hr.WithContext(httptrace.WithClientTrace(hr.Context(), trace))
	resp, err := client.Do(hr)
	if err != nil {
		if errors.Is(err, context.Canceled) {
			return nil, tm, context.Canceled
		}
		return nil, tm, err
	}
	if !sent.IsZero() && !got.IsZero() && got.After(sent) {
		tm.Wait = got.Sub(sent)
	}
	return resp, tm, nil
}

func buildHTTPRequest(ctx context.Context, req core.Request, o options, authorization string) (*http.Request, error) {
	method := strings.ToUpper(strings.TrimSpace(req.Method))
	if method == "" {
		method = http.MethodGet
	}
	rawURL := strings.TrimSpace(req.URL)
	if rawURL == "" {
		return nil, errors.New("the URL is empty")
	}
	if !strings.Contains(rawURL, "://") {
		rawURL = "http://" + rawURL
	}
	u, err := url.Parse(rawURL)
	if err != nil || u.Host == "" {
		return nil, fmt.Errorf("invalid URL %q", req.URL)
	}
	q := u.Query()
	for _, p := range req.Params {
		if p.Enabled() && p.Key != "" {
			q.Add(p.Key, p.Value)
		}
	}
	if req.Auth.Kind == core.AuthAPIKey && req.Auth.In == "query" && req.Auth.Key != "" {
		q.Set(req.Auth.Key, req.Auth.Value)
	}
	u.RawQuery = q.Encode()

	body, contentType, err := buildBody(req.Body)
	if err != nil {
		return nil, err
	}
	hr, err := http.NewRequestWithContext(ctx, method, u.String(), body)
	if err != nil {
		return nil, err
	}
	hr.Header.Set("User-Agent", o.UserAgent)
	for k, v := range o.Headers {
		hr.Header.Set(k, v)
	}
	if contentType != "" {
		hr.Header.Set("Content-Type", contentType)
	}
	for _, h := range req.Headers {
		if h.Enabled() && h.Key != "" {
			hr.Header.Set(h.Key, h.Value)
		}
	}
	switch req.Auth.Kind {
	case core.AuthBasic:
		hr.SetBasicAuth(req.Auth.Username, req.Auth.Password)
	case core.AuthBearer:
		hr.Header.Set("Authorization", "Bearer "+req.Auth.Token)
	case core.AuthAPIKey:
		if req.Auth.In != "query" && req.Auth.Key != "" {
			hr.Header.Set(req.Auth.Key, req.Auth.Value)
		}
	}
	if authorization != "" {
		hr.Header.Set("Authorization", authorization)
	}
	return hr, nil
}

// buildBody returns the body reader and the default content type.
// The function is called again for each send, because digest authentication sends the request twice.
func buildBody(b core.Body) (io.Reader, string, error) {
	switch b.Kind {
	case "", core.BodyNone:
		return nil, "", nil
	case core.BodyJSON:
		return strings.NewReader(b.Raw), "application/json", nil
	case core.BodyXML:
		return strings.NewReader(b.Raw), "application/xml", nil
	case core.BodyText:
		return strings.NewReader(b.Raw), "text/plain", nil
	case core.BodyHTML:
		return strings.NewReader(b.Raw), "text/html", nil
	case core.BodyForm:
		v := url.Values{}
		for _, kv := range b.Form {
			if kv.Enabled() && kv.Key != "" {
				v.Add(kv.Key, kv.Value)
			}
		}
		return strings.NewReader(v.Encode()), "application/x-www-form-urlencoded", nil
	case core.BodyMultipart:
		return buildMultipart(b.Form)
	case core.BodyBinary:
		if b.File == "" {
			return nil, "", errors.New("binary body: no file selected")
		}
		data, err := os.ReadFile(b.File)
		if err != nil {
			return nil, "", fmt.Errorf("binary body: %w", err)
		}
		return bytes.NewReader(data), "application/octet-stream", nil
	case core.BodyGraphQL:
		payload := map[string]any{"query": b.Query}
		if b.OpName != "" {
			payload["operationName"] = b.OpName
		}
		if strings.TrimSpace(b.Vars) != "" {
			var vars any
			if err := json.Unmarshal([]byte(b.Vars), &vars); err != nil {
				return nil, "", fmt.Errorf("graphql variables are not valid JSON: %w", err)
			}
			payload["variables"] = vars
		}
		data, err := json.Marshal(payload)
		if err != nil {
			return nil, "", err
		}
		return bytes.NewReader(data), "application/json", nil
	}
	return nil, "", fmt.Errorf("unknown body kind %q", b.Kind)
}

func buildMultipart(rows []core.KV) (io.Reader, string, error) {
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	for _, kv := range rows {
		if !kv.Enabled() || kv.Key == "" {
			continue
		}
		if path, ok := strings.CutPrefix(kv.Value, "@"); ok {
			data, err := os.ReadFile(path)
			if err != nil {
				return nil, "", fmt.Errorf("multipart field %q: %w", kv.Key, err)
			}
			fw, err := w.CreateFormFile(kv.Key, filepath.Base(path))
			if err != nil {
				return nil, "", err
			}
			if _, err := fw.Write(data); err != nil {
				return nil, "", err
			}
			continue
		}
		if err := w.WriteField(kv.Key, kv.Value); err != nil {
			return nil, "", err
		}
	}
	if err := w.Close(); err != nil {
		return nil, "", err
	}
	return &buf, w.FormDataContentType(), nil
}

func buildResponse(resp *http.Response, body []byte, truncated bool, tm core.Timing) *core.Response {
	out := &core.Response{
		Status:      resp.StatusCode,
		StatusText:  resp.Status,
		Proto:       resp.Proto,
		Body:        body,
		ContentType: resp.Header.Get("Content-Type"),
		Size:        len(body),
		Timing:      tm,
		Truncated:   truncated,
	}
	if resp.Request != nil && resp.Request.URL != nil {
		out.FinalURL = resp.Request.URL.String()
	}
	names := make([]string, 0, len(resp.Header))
	for k := range resp.Header {
		names = append(names, k)
	}
	sortStrings(names)
	for _, k := range names {
		for _, v := range resp.Header[k] {
			out.Headers = append(out.Headers, core.KV{Key: k, Value: v})
		}
	}
	for _, c := range resp.Cookies() {
		ck := core.Cookie{Name: c.Name, Value: c.Value, Domain: c.Domain, Path: c.Path, Secure: c.Secure, HTTPOnly: c.HttpOnly}
		if !c.Expires.IsZero() {
			ck.Expires = c.Expires.UTC().Format(time.RFC1123)
		}
		out.Cookies = append(out.Cookies, ck)
	}
	return out
}

func sortStrings(s []string) {
	for i := 1; i < len(s); i++ {
		for j := i; j > 0 && s[j] < s[j-1]; j-- {
			s[j], s[j-1] = s[j-1], s[j]
		}
	}
}

// --- digest authentication (RFC 7616, MD5 and SHA-256, qop=auth) ---

func digestHeader(req core.Request, challenge string) (string, error) {
	params := parseChallenge(challenge)
	realm, nonce := params["realm"], params["nonce"]
	if nonce == "" {
		return "", errors.New("digest: the challenge has no nonce")
	}
	algo := strings.ToUpper(params["algorithm"])
	var newHash func() hash.Hash
	switch algo {
	case "", "MD5":
		newHash, algo = md5.New, "MD5"
	case "SHA-256":
		newHash = sha256.New
	default:
		return "", fmt.Errorf("digest: unsupported algorithm %q", algo)
	}
	h := func(s string) string {
		x := newHash()
		x.Write([]byte(s))
		return hex.EncodeToString(x.Sum(nil))
	}
	u, err := url.Parse(req.URL)
	if err != nil {
		return "", err
	}
	uri := u.RequestURI()
	method := strings.ToUpper(req.Method)
	if method == "" {
		method = http.MethodGet
	}
	ha1 := h(req.Auth.Username + ":" + realm + ":" + req.Auth.Password)
	ha2 := h(method + ":" + uri)

	var response, extra string
	qop := ""
	for _, q := range strings.Split(params["qop"], ",") {
		if strings.TrimSpace(q) == "auth" {
			qop = "auth"
		}
	}
	if qop == "auth" {
		cn := make([]byte, 8)
		_, _ = rand.Read(cn)
		cnonce := hex.EncodeToString(cn)
		const nc = "00000001"
		response = h(ha1 + ":" + nonce + ":" + nc + ":" + cnonce + ":auth:" + ha2)
		extra = fmt.Sprintf(`, qop=auth, nc=%s, cnonce="%s"`, nc, cnonce)
	} else {
		response = h(ha1 + ":" + nonce + ":" + ha2)
	}
	out := fmt.Sprintf(`Digest username="%s", realm="%s", nonce="%s", uri="%s", algorithm=%s, response="%s"%s`,
		req.Auth.Username, realm, nonce, uri, algo, response, extra)
	if op := params["opaque"]; op != "" {
		out += fmt.Sprintf(`, opaque="%s"`, op)
	}
	return out, nil
}

func parseChallenge(c string) map[string]string {
	c = strings.TrimSpace(c[strings.Index(c, " ")+1:])
	out := map[string]string{}
	for len(c) > 0 {
		eq := strings.Index(c, "=")
		if eq < 0 {
			break
		}
		key := strings.ToLower(strings.TrimSpace(strings.TrimLeft(c[:eq], ", ")))
		c = c[eq+1:]
		var val string
		if strings.HasPrefix(c, `"`) {
			end := strings.Index(c[1:], `"`)
			if end < 0 {
				break
			}
			val, c = c[1:1+end], c[end+2:]
		} else {
			end := strings.Index(c, ",")
			if end < 0 {
				end = len(c)
			}
			val, c = strings.TrimSpace(c[:end]), c[end:]
		}
		out[key] = val
	}
	return out
}

// BasicAuthHeader is a helper for tests and code generation.
func BasicAuthHeader(user, pass string) string {
	return "Basic " + base64.StdEncoding.EncodeToString([]byte(user+":"+pass))
}
