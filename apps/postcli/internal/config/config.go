// Package config loads the configuration of postcli.
//
// Layers, from low to high priority: built-in defaults, user file, project file,
// the selected profile, environment variables (POSTCLI_*), flags.
// The JSON Schema in schema.json is the source of truth for all settings.
package config

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"

	shared "handler-one/shared/config"
)

// Config holds the effective settings.
type Config struct {
	Profile   string              `yaml:"profile"`
	Workspace string              `yaml:"workspace"`
	UI        UI                  `yaml:"ui"`
	Keys      map[string][]string `yaml:"keys"`
	Request   Request             `yaml:"request"`
	Network   Network             `yaml:"network"`
	Editor    Editor              `yaml:"editor"`
	Response  Response            `yaml:"response"`
	History   History             `yaml:"history"`
	Mouse     Mouse               `yaml:"mouse"`
}

// UI holds the interface settings.
type UI struct {
	Theme        string  `yaml:"theme"`
	ThemeDir     string  `yaml:"theme_dir"`
	ColorProfile string  `yaml:"color_profile"`
	Mouse        bool    `yaml:"mouse"`
	Keymap       string  `yaml:"keymap"`
	Layout       string  `yaml:"layout"`
	Sidebar      Sidebar `yaml:"sidebar"`
	ShowResponse bool    `yaml:"show_response"`
	ShowStatus   bool    `yaml:"show_status_bar"`
	ShowHelp     bool    `yaml:"show_help_bar"`
	Zen          bool    `yaml:"zen"`
	RequestShare float64 `yaml:"request_share"`
	ResizeStep   int     `yaml:"resize_step"`
	MessageSecs  int     `yaml:"message_seconds"`
	WatchMS      int     `yaml:"watch_interval_ms"`
}

// Sidebar holds the sidebar settings.
type Sidebar struct {
	Visible  bool   `yaml:"visible"`
	Width    int    `yaml:"width"`
	Position string `yaml:"position"`
}

// Request holds the request defaults.
type Request struct {
	Timeout         string            `yaml:"timeout"`
	FollowRedirects bool              `yaml:"follow_redirects"`
	MaxRedirects    int               `yaml:"max_redirects"`
	VerifyTLS       bool              `yaml:"verify_tls"`
	UserAgent       string            `yaml:"user_agent"`
	Headers         map[string]string `yaml:"headers"`
}

// Network holds the transport settings.
type Network struct {
	Proxy       string   `yaml:"proxy"`
	NoProxy     []string `yaml:"no_proxy"`
	ClientCert  string   `yaml:"client_cert"`
	ClientKey   string   `yaml:"client_key"`
	CAFile      string   `yaml:"ca_file"`
	HTTPVersion string   `yaml:"http_version"`
}

// Editor holds the text editor settings.
type Editor struct {
	TabWidth    int    `yaml:"tab_width"`
	LineNumbers bool   `yaml:"line_numbers"`
	WordWrap    bool   `yaml:"word_wrap"`
	External    string `yaml:"external"`
}

// Response holds the response viewer settings.
type Response struct {
	MaxBodyMB      int    `yaml:"max_body_mb"`
	AutoFormat     bool   `yaml:"auto_format"`
	Pager          string `yaml:"pager"`
	AutoPagerLines int    `yaml:"auto_pager_lines"`
	Binary         string `yaml:"binary"`
}

// History holds the history settings.
type History struct {
	MaxEntries    int      `yaml:"max_entries"`
	RetentionDays int      `yaml:"retention_days"`
	Exclude       []string `yaml:"exclude"`
}

// Mouse holds the mouse settings.
type Mouse struct {
	ScrollSpeed    int  `yaml:"scroll_speed"`
	DoubleClickMS  int  `yaml:"double_click_ms"`
	RightClickMenu bool `yaml:"right_click_menu"`
}

// Names of the layers, used in error messages and in "config list".
const (
	SourceDefault = "default"
	SourceCommon  = "common file"
	SourceUser    = "user file"
	SourceProject = "project file"
	SourceProfile = "profile"
	SourceEnv     = "environment"
	SourceFlag    = "flag"
)

// Loader describes where the settings come from.
type Loader struct {
	UserFile    string              // path of the user file. Empty means no user file.
	CommonFile  string              // path of the common file of all applications. Empty means none.
	Common      shared.Common       // the settings of the common file
	ProjectFile string              // path of the project file. Empty means no project file.
	Profile     string              // profile selected by a flag. It has priority over the environment and the files.
	Env         func(string) string // reads an environment variable. nil means os.Getenv.
	Set         map[string]string   // values from flags, by setting path
	KeysFile    string              // file with a "keys" section, from a flag
}

// Result is the outcome of Load.
type Result struct {
	Config  Config
	Sources map[string]string // setting path -> layer that gave the value
	Files   []string          // files that were read or could be read. Use it to watch for changes.
	Profile string            // name of the applied profile
	Tree    map[string]any    // effective values, by section
}

// DefaultUserFile returns the path of the user file: config.json, config.yaml, config.yml or
// config.toml in the folder of the application. Without a file it returns the path of config.yaml.
func DefaultUserFile() (string, error) {
	dir, err := shared.AppDir("postcli")
	if err != nil {
		return "", err
	}
	return shared.Find(dir, "config")
}

// FindProjectFile searches .postcli/config.* in dir and in its parent folders. It returns ""
// if there is no file.
func FindProjectFile(dir string) (string, error) {
	for {
		sub := filepath.Join(dir, ".postcli")
		if st, err := os.Stat(sub); err == nil && st.IsDir() {
			p, err := shared.Find(sub, "config")
			if err != nil {
				return "", err
			}
			if _, err := os.Stat(p); err == nil {
				return p, nil
			}
		}
		up := filepath.Dir(dir)
		if up == dir {
			return "", nil
		}
		dir = up
	}
}

// EnvName returns the name of the environment variable of a setting.
func EnvName(path string) string {
	return "POSTCLI_" + strings.ToUpper(strings.NewReplacer(".", "_", "-", "_").Replace(path))
}

type layer struct {
	name string
	tree map[string]any
}

// Load reads all layers, validates them and builds the effective configuration.
func (l Loader) Load() (*Result, error) {
	schema := mustSchema()
	env := l.Env
	if env == nil {
		env = os.Getenv
	}
	res := &Result{Sources: map[string]string{}}
	var errs Errors

	layers := []layer{{SourceDefault, schema.Defaults()}}
	if l.CommonFile != "" {
		res.Files = append(res.Files, l.CommonFile)
		ui := map[string]any{}
		if l.Common.Theme != "" {
			ui["theme"] = l.Common.Theme
		}
		if l.Common.Mouse != nil {
			ui["mouse"] = *l.Common.Mouse
		}
		layers = append(layers, layer{SourceCommon, map[string]any{"ui": ui}})
	}
	for _, f := range []struct{ name, path string }{{SourceUser, l.UserFile}, {SourceProject, l.ProjectFile}} {
		if f.path == "" {
			continue
		}
		res.Files = append(res.Files, f.path)
		tree, e := readFile(schema, f.path)
		errs = append(errs, e...)
		if tree != nil {
			layers = append(layers, layer{f.name, tree})
		}
	}
	if len(errs) > 0 {
		return nil, errs
	}

	base := map[string]any{}
	for _, ly := range layers {
		merge(base, ly.tree)
	}
	profiles, _ := base["profiles"].(map[string]any)
	delete(base, "profiles")

	name := l.Profile
	if name == "" {
		name = env("POSTCLI_PROFILE")
	}
	if name == "" {
		name, _ = base["profile"].(string)
	}
	if name != "" {
		p, ok := profiles[name].(map[string]any)
		if !ok {
			known := make([]string, 0, len(profiles))
			for k := range profiles {
				known = append(known, k)
			}
			sort.Strings(known)
			if len(known) == 0 {
				return nil, fmt.Errorf("profile %q not found (no profiles are defined)", name)
			}
			return nil, fmt.Errorf("profile %q not found (known profiles: %s)", name, strings.Join(known, ", "))
		}
		layers = append(layers, layer{SourceProfile, p})
	}
	res.Profile = name

	envTree, e := envLayer(schema, env)
	errs = append(errs, e...)
	if len(envTree) > 0 {
		layers = append(layers, layer{SourceEnv, envTree})
	}
	flagTree, e := l.flagLayer(schema)
	errs = append(errs, e...)
	if len(flagTree) > 0 {
		layers = append(layers, layer{SourceFlag, flagTree})
	}
	if len(errs) > 0 {
		return nil, errs
	}

	eff := map[string]any{}
	for _, ly := range layers {
		merge(eff, ly.tree)
		for _, lf := range flatten(schema, ly.tree) {
			res.Sources[lf] = ly.name
		}
	}
	delete(eff, "profiles")
	eff["profile"] = name
	res.Tree = eff

	data, err := yaml.Marshal(eff)
	if err != nil {
		return nil, err
	}
	dec := yaml.NewDecoder(strings.NewReader(string(data)))
	dec.KnownFields(true)
	if err := dec.Decode(&res.Config); err != nil {
		return nil, fmt.Errorf("internal error: the configuration does not match the schema: %w", err)
	}
	if res.Config.Keys == nil {
		res.Config.Keys = map[string][]string{}
	}
	return res, nil
}

// readFile reads and validates one file. A missing file is not an error.
func readFile(schema *Schema, path string) (map[string]any, Errors) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, Errors{{Source: path, Msg: err.Error()}}
	}
	doc, err := parseDocument(path, data)
	if err != nil {
		return nil, Errors{{Source: path, Msg: err.Error()}}
	}
	if doc.Kind == 0 {
		return map[string]any{}, nil // an empty file
	}
	if errs := schema.Validate(path, &doc); len(errs) > 0 {
		return nil, errs
	}
	var tree map[string]any
	if err := doc.Decode(&tree); err != nil {
		return nil, Errors{{Source: path, Msg: yamlMessage(err)}}
	}
	if tree == nil {
		tree = map[string]any{}
	}
	return tree, nil
}

func yamlMessage(err error) string {
	return strings.TrimPrefix(err.Error(), "yaml: ")
}

// merge copies src into dst. Maps are merged. Other values replace the old value.
func merge(dst, src map[string]any) {
	for k, v := range src {
		if sm, ok := v.(map[string]any); ok {
			if dm, ok := dst[k].(map[string]any); ok {
				merge(dm, sm)
				continue
			}
			dst[k] = cloneValue(sm)
			continue
		}
		dst[k] = cloneValue(v)
	}
}

// flatten lists the setting paths that a tree sets.
func flatten(schema *Schema, tree map[string]any) []string {
	var out []string
	var walk func(prefix string, n *Schema, v any)
	walk = func(prefix string, n *Schema, v any) {
		m, isMap := v.(map[string]any)
		if isMap && n != nil && n.Type == "object" && len(n.Properties) > 0 {
			for k, x := range m {
				p := k
				if prefix != "" {
					p = prefix + "." + k
				}
				walk(p, n.Properties[k], x)
			}
			return
		}
		if isMap && n != nil && n.IsMap() {
			for k := range m {
				out = append(out, prefix+"."+k)
			}
			out = append(out, prefix)
			return
		}
		out = append(out, prefix)
	}
	walk("", schema, tree)
	return out
}

// envLayer reads the POSTCLI_* variables.
func envLayer(schema *Schema, env func(string) string) (map[string]any, Errors) {
	tree := map[string]any{}
	var errs Errors
	paths := append(schema.Leaves(), Leaf{Path: "profile", Schema: schema.Properties["profile"]})
	seen := map[string]bool{}
	for _, lf := range paths {
		if seen[lf.Path] {
			continue
		}
		seen[lf.Path] = true
		name := EnvName(lf.Path)
		val := env(name)
		if val == "" {
			continue
		}
		v, err := parseValue(lf.Schema, val)
		if err != nil {
			errs = append(errs, &Error{Source: "environment variable " + name, Key: lf.Path, Msg: err.Error()})
			continue
		}
		setPath(tree, strings.Split(lf.Path, "."), v)
	}
	return tree, errs
}

// flagLayer reads the values of --set and --keymap.
func (l Loader) flagLayer(schema *Schema) (map[string]any, Errors) {
	tree := map[string]any{}
	var errs Errors
	if l.KeysFile != "" {
		t, e := readFile(schema, l.KeysFile)
		if e == nil && t == nil {
			e = Errors{{Source: l.KeysFile, Msg: "the file does not exist"}}
		}
		errs = append(errs, e...)
		if keys, ok := t["keys"]; ok {
			tree["keys"] = keys
		}
	}
	paths := make([]string, 0, len(l.Set))
	for p := range l.Set {
		paths = append(paths, p)
	}
	sort.Strings(paths)
	for _, p := range paths {
		sc, ok := schema.Field(p)
		if p == "profile" {
			sc, ok = schema.Properties["profile"], true
		}
		src := "flag --set " + p
		if !ok || (sc.Type == "object" && len(sc.Properties) > 0) {
			errs = append(errs, &Error{Source: src, Msg: unknownSetting(schema, p)})
			continue
		}
		v, err := parseValue(sc, l.Set[p])
		if err != nil {
			errs = append(errs, &Error{Source: src, Msg: err.Error()})
			continue
		}
		parts := strings.Split(p, ".")
		if parent := parentMap(schema, p); parent != "" {
			// A key of a map. The key can contain dots.
			parts = append(strings.Split(parent, "."), p[len(parent)+1:])
		}
		setPath(tree, parts, v)
	}
	return tree, errs
}

// parentMap returns the path of the map that contains the setting, or "".
func parentMap(schema *Schema, path string) string {
	parts := strings.Split(path, ".")
	cur := schema
	for i, p := range parts {
		next, ok := cur.Properties[p]
		if !ok {
			if cur.Additional != nil && i > 0 {
				return strings.Join(parts[:i], ".")
			}
			return ""
		}
		cur = next
	}
	return ""
}

func unknownSetting(schema *Schema, path string) string {
	msg := fmt.Sprintf("unknown setting %q", path)
	best, bestD := "", 4
	for _, lf := range schema.Leaves() {
		if d := distance(path, lf.Path); d < bestD {
			best, bestD = lf.Path, d
		}
	}
	if best != "" {
		msg += fmt.Sprintf(" (did you mean %q?)", best)
	}
	return msg
}

// parseValue converts the text of a value to the type of the schema.
// A list is a comma separated text. A map is a YAML flow mapping such as {A: b}.
func parseValue(s *Schema, text string) (any, error) {
	text = strings.TrimSpace(text)
	switch s.Type {
	case "boolean":
		switch strings.ToLower(text) {
		case "true", "yes", "on", "1":
			return true, nil
		case "false", "no", "off", "0":
			return false, nil
		}
		return nil, fmt.Errorf("must be true or false (got %q)", text)
	case "integer":
		n, err := strconv.Atoi(text)
		if err != nil {
			return nil, fmt.Errorf("must be an integer (got %q)", text)
		}
		return checkRange(s, float64(n), n)
	case "number":
		f, err := strconv.ParseFloat(text, 64)
		if err != nil {
			return nil, fmt.Errorf("must be a number (got %q)", text)
		}
		return checkRange(s, f, f)
	case "array":
		out := []any{}
		for _, p := range strings.Split(text, ",") {
			if p = strings.TrimSpace(p); p != "" {
				out = append(out, p)
			}
		}
		if text == "" || text == "[]" {
			out = []any{}
		}
		return out, nil
	case "object":
		var m map[string]any
		if err := yaml.Unmarshal([]byte(text), &m); err != nil {
			return nil, fmt.Errorf("must be a YAML mapping such as {Name: value} (%s)", yamlMessage(err))
		}
		if m == nil {
			m = map[string]any{}
		}
		return m, nil
	}
	var verr error
	s.checkString(text, func(f string, a ...any) { verr = fmt.Errorf(f, a...) })
	if verr != nil {
		return nil, verr
	}
	return text, nil
}

func checkRange(s *Schema, f float64, v any) (any, error) {
	if s.Min != nil && f < *s.Min {
		return nil, fmt.Errorf("must be at least %v (got %v)", *s.Min, f)
	}
	if s.Max != nil && f > *s.Max {
		return nil, fmt.Errorf("must be at most %v (got %v)", *s.Max, f)
	}
	return v, nil
}
