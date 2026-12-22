// Package core holds the domain types. It does not depend on the UI.
package core

import "time"

// KV is a key-value row (query parameter, header, form field, variable).
type KV struct {
	Key      string `yaml:"key"`
	Value    string `yaml:"value"`
	Disabled bool   `yaml:"disabled,omitempty"`
	Secret   bool   `yaml:"secret,omitempty"` // variables only: the value is masked and stored in a secrets file
}

// Enabled reports whether the row is used.
func (k KV) Enabled() bool { return !k.Disabled }

// BodyKind is the type of a request body.
type BodyKind string

// Body kinds.
const (
	BodyNone      BodyKind = "none"
	BodyJSON      BodyKind = "json"
	BodyXML       BodyKind = "xml"
	BodyText      BodyKind = "text"
	BodyHTML      BodyKind = "html"
	BodyForm      BodyKind = "form"      // application/x-www-form-urlencoded
	BodyMultipart BodyKind = "multipart" // a value that starts with "@" is a file path
	BodyBinary    BodyKind = "binary"
	BodyGraphQL   BodyKind = "graphql"
)

// BodyKinds lists all body kinds in display order.
var BodyKinds = []BodyKind{BodyNone, BodyJSON, BodyXML, BodyText, BodyHTML, BodyForm, BodyMultipart, BodyBinary, BodyGraphQL}

// Body is the body of a request.
type Body struct {
	Kind   BodyKind `yaml:"kind,omitempty"`
	Raw    string   `yaml:"raw,omitempty"`     // json, xml, text, html
	Form   []KV     `yaml:"form,omitempty"`    // form, multipart
	File   string   `yaml:"file,omitempty"`    // binary
	Query  string   `yaml:"query,omitempty"`   // graphql
	Vars   string   `yaml:"vars,omitempty"`    // graphql variables (JSON)
	OpName string   `yaml:"op_name,omitempty"` // graphql operation name
}

// AuthKind is the type of authentication.
type AuthKind string

// Auth kinds. AuthInherit (or an empty value) uses the auth of the parent folder or collection.
const (
	AuthInherit AuthKind = "inherit"
	AuthNone    AuthKind = "none"
	AuthBasic   AuthKind = "basic"
	AuthBearer  AuthKind = "bearer"
	AuthAPIKey  AuthKind = "apikey"
	AuthDigest  AuthKind = "digest"
)

// AuthKinds lists all auth kinds in display order.
var AuthKinds = []AuthKind{AuthInherit, AuthNone, AuthBasic, AuthBearer, AuthAPIKey, AuthDigest}

// Auth is the authentication of a request.
type Auth struct {
	Kind     AuthKind `yaml:"kind,omitempty"`
	Username string   `yaml:"username,omitempty"`
	Password string   `yaml:"password,omitempty"`
	Token    string   `yaml:"token,omitempty"`
	Key      string   `yaml:"key,omitempty"`   // api key name
	Value    string   `yaml:"value,omitempty"` // api key value
	In       string   `yaml:"in,omitempty"`    // api key place: "header" (default) or "query"
}

// Settings are per-request options. A nil pointer or an empty value uses the default.
type Settings struct {
	Timeout         string `yaml:"timeout,omitempty"` // Go duration, for example "30s"
	FollowRedirects *bool  `yaml:"follow_redirects,omitempty"`
	MaxRedirects    int    `yaml:"max_redirects,omitempty"`
	VerifyTLS       *bool  `yaml:"verify_tls,omitempty"`
}

// Request is one saved request. It is one YAML file.
type Request struct {
	Name     string   `yaml:"name"`
	Order    int      `yaml:"order,omitempty"`
	Method   string   `yaml:"method"`
	URL      string   `yaml:"url"`
	Params   []KV     `yaml:"params,omitempty"`
	Headers  []KV     `yaml:"headers,omitempty"`
	Body     Body     `yaml:"body,omitempty"`
	Auth     Auth     `yaml:"auth,omitempty"`
	Settings Settings `yaml:"settings,omitempty"`
}

// Meta is the data of a collection or a folder (collection.yaml, folder.yaml).
// Headers, Auth and Variables are inherited by all requests below.
type Meta struct {
	Name      string `yaml:"name"`
	Order     int    `yaml:"order,omitempty"`
	Headers   []KV   `yaml:"headers,omitempty"`
	Auth      Auth   `yaml:"auth,omitempty"`
	Variables []KV   `yaml:"variables,omitempty"`
}

// Environment is a named set of variables.
type Environment struct {
	Name      string `yaml:"name"`
	Variables []KV   `yaml:"variables,omitempty"`
}

// Cookie is a cookie from a response.
type Cookie struct {
	Name, Value, Domain, Path string
	Expires                   string
	Secure, HTTPOnly          bool
}

// Timing holds the time of each step of a request.
type Timing struct {
	DNS, Connect, TLS, Wait, Download, Total time.Duration
}

// Response is the result of a request.
type Response struct {
	Status      int
	StatusText  string // for example "200 OK"
	Proto       string
	Headers     []KV
	Cookies     []Cookie
	Body        []byte
	ContentType string
	Size        int
	Timing      Timing
	FinalURL    string
	Truncated   bool // the body was cut at the size limit
}

// MethodList lists the standard methods in display order.
var MethodList = []string{"GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS"}

// NewRequest returns a request with defaults.
func NewRequest(name string) Request {
	return Request{Name: name, Method: "GET", Auth: Auth{Kind: AuthInherit}, Body: Body{Kind: BodyNone}}
}
