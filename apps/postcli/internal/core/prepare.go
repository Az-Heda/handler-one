package core

import "strings"

// Effective returns a copy of req with the inherited headers and auth applied.
// parents are the folders and the collection of the request, from the nearest to the farthest.
// A header of a nearer level replaces a header of the same name (case-insensitive) of a farther level.
func Effective(req Request, parents []Meta) Request {
	out := req
	out.Params = append([]KV(nil), req.Params...)

	// Headers: start from the farthest parent, so nearer levels override.
	var headers []KV
	for i := len(parents) - 1; i >= 0; i-- {
		headers = mergeHeaders(headers, parents[i].Headers)
	}
	out.Headers = mergeHeaders(headers, req.Headers)

	if req.Auth.Kind == "" || req.Auth.Kind == AuthInherit {
		out.Auth = Auth{Kind: AuthNone}
		for _, p := range parents { // nearest first
			if p.Auth.Kind != "" && p.Auth.Kind != AuthInherit {
				out.Auth = p.Auth
				break
			}
		}
	}
	return out
}

// mergeHeaders adds the enabled rows of over to base. A row with the same name replaces the old row.
// A disabled row in over removes the inherited header of the same name.
func mergeHeaders(base, over []KV) []KV {
	out := append([]KV(nil), base...)
	for _, h := range over {
		if h.Key == "" {
			continue
		}
		idx := -1
		for i, b := range out {
			if strings.EqualFold(b.Key, h.Key) {
				idx = i
				break
			}
		}
		switch {
		case h.Disabled && idx >= 0:
			out = append(out[:idx], out[idx+1:]...)
		case h.Disabled:
		case idx >= 0:
			out[idx] = h
		default:
			out = append(out, h)
		}
	}
	return out
}

// ResolveRequest replaces the variables in all text fields of req.
// It returns the names of the variables that it could not resolve.
func ResolveRequest(req Request, r Resolver) (Request, []string) {
	var missing []string
	seen := map[string]bool{}
	res := func(s string) string {
		out, m := r.Resolve(s)
		for _, name := range m {
			if !seen[name] {
				seen[name] = true
				missing = append(missing, name)
			}
		}
		return out
	}
	resKV := func(in []KV) []KV {
		out := make([]KV, len(in))
		for i, kv := range in {
			kv.Key, kv.Value = res(kv.Key), res(kv.Value)
			out[i] = kv
		}
		return out
	}

	out := req
	out.URL = res(req.URL)
	out.Params = resKV(req.Params)
	out.Headers = resKV(req.Headers)
	out.Body.Raw = res(req.Body.Raw)
	out.Body.Form = resKV(req.Body.Form)
	out.Body.File = res(req.Body.File)
	out.Body.Query = res(req.Body.Query)
	out.Body.Vars = res(req.Body.Vars)
	out.Body.OpName = res(req.Body.OpName)
	out.Auth.Username = res(req.Auth.Username)
	out.Auth.Password = res(req.Auth.Password)
	out.Auth.Token = res(req.Auth.Token)
	out.Auth.Key = res(req.Auth.Key)
	out.Auth.Value = res(req.Auth.Value)
	return out, missing
}
