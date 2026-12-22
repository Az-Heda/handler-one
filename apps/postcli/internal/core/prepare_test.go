package core

import (
	"reflect"
	"testing"
)

func TestEffectiveHeaders(t *testing.T) {
	coll := Meta{Headers: []KV{{Key: "X-A", Value: "coll"}, {Key: "X-B", Value: "coll"}, {Key: "X-C", Value: "coll"}}}
	folder := Meta{Headers: []KV{{Key: "x-a", Value: "folder"}}}
	req := Request{Headers: []KV{{Key: "X-C", Value: "req", Disabled: true}, {Key: "X-D", Value: "req"}}}
	got := Effective(req, []Meta{folder, coll}).Headers
	want := []KV{{Key: "x-a", Value: "folder"}, {Key: "X-B", Value: "coll"}, {Key: "X-D", Value: "req"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v\nwant %+v", got, want)
	}
}

func TestEffectiveAuth(t *testing.T) {
	bearer := Auth{Kind: AuthBearer, Token: "t"}
	basic := Auth{Kind: AuthBasic, Username: "u"}
	tests := []struct {
		name    string
		req     Auth
		parents []Meta
		want    Auth
	}{
		{"own auth wins", basic, []Meta{{Auth: bearer}}, basic},
		{"inherit from nearest", Auth{Kind: AuthInherit}, []Meta{{Auth: basic}, {Auth: bearer}}, basic},
		{"skip inherit parent", Auth{}, []Meta{{Auth: Auth{Kind: AuthInherit}}, {Auth: bearer}}, bearer},
		{"none at the top", Auth{Kind: AuthInherit}, nil, Auth{Kind: AuthNone}},
		{"explicit none stops inheritance", Auth{Kind: AuthNone}, []Meta{{Auth: bearer}}, Auth{Kind: AuthNone}},
	}
	for _, tt := range tests {
		if got := Effective(Request{Auth: tt.req}, tt.parents).Auth; got != tt.want {
			t.Errorf("%s: got %+v, want %+v", tt.name, got, tt.want)
		}
	}
}

func TestResolveRequest(t *testing.T) {
	r := Resolver{Scopes: []Scope{{"host": "h", "tok": "T"}}}
	req := Request{
		URL:     "https://{{host}}/{{missing}}",
		Params:  []KV{{Key: "q", Value: "{{host}}"}},
		Headers: []KV{{Key: "X", Value: "{{missing}}"}},
		Auth:    Auth{Kind: AuthBearer, Token: "{{tok}}"},
		Body:    Body{Kind: BodyJSON, Raw: `{"a":"{{host}}"}`},
	}
	got, missing := ResolveRequest(req, r)
	if got.URL != "https://h/{{missing}}" || got.Params[0].Value != "h" || got.Auth.Token != "T" || got.Body.Raw != `{"a":"h"}` {
		t.Errorf("got %+v", got)
	}
	if !reflect.DeepEqual(missing, []string{"missing"}) {
		t.Errorf("missing = %v", missing)
	}
	if req.URL != "https://{{host}}/{{missing}}" {
		t.Error("input request changed")
	}
}
