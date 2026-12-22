package config

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"sort"
	"strings"
	"unicode"

	shared "handler-one/shared/config"
)

// AppName is the name of the configuration folder of the application.
const AppName = "gitlane"

// ColorValue is a color for light and dark terminals. In JSON it is a string or {"light": "...", "dark": "..."}.
type ColorValue struct {
	Light string `json:"light"`
	Dark  string `json:"dark"`
}

var colorRe = regexp.MustCompile(`^(#[0-9a-fA-F]{6}|[0-9]{1,3})$`)

// ValidColor reports whether s is "#rrggbb" or a number from 0 to 255.
func ValidColor(s string) bool {
	if !colorRe.MatchString(s) {
		return false
	}
	if s[0] != '#' {
		n := 0
		fmt.Sscanf(s, "%d", &n)
		return n <= 255
	}
	return true
}

// UnmarshalJSON accepts one color for both backgrounds, or an object with light and dark.
func (c *ColorValue) UnmarshalJSON(data []byte) error {
	var one string
	if err := json.Unmarshal(data, &one); err == nil {
		c.Light, c.Dark = one, one
	} else {
		type plain ColorValue
		dec := json.NewDecoder(bytes.NewReader(data))
		dec.DisallowUnknownFields()
		var p plain
		if err := dec.Decode(&p); err != nil {
			return fmt.Errorf("a color is a string or an object with light and dark: %w", err)
		}
		*c = ColorValue(p)
	}
	for _, s := range []string{c.Light, c.Dark} {
		if !ValidColor(s) {
			return fmt.Errorf("invalid color %q: use #rrggbb or a number from 0 to 255", s)
		}
	}
	return nil
}

// Layout holds the sizes of the panes and view options.
type Layout struct {
	TopHeightPercent int  `json:"top_height_percent"` // height of the commit list in the history view
	RefsWidth        int  `json:"refs_width"`         // width of the branch pane, 0 = automatic
	HideRefsBelow    int  `json:"hide_refs_below"`    // hide the branch pane when the terminal is narrower
	ASCIIGraph       bool `json:"ascii_graph"`
	SideBySide       bool `json:"side_by_side"`
	PollMS           int  `json:"poll_ms"` // status refresh in the changes view, 0 = off
}

// DateFormats are the formats that the settings view offers (Go reference layouts).
var DateFormats = []string{"2006-01-02", "02/01/2006", "01/02/2006", "02 Jan 06"}

// View holds options for the content of the lists and diffs.
type View struct {
	ShowGraph  bool   `json:"show_graph"`
	ShowAuthor bool   `json:"show_author"`
	DateFormat string `json:"date_format"`
	TabWidth   int    `json:"tab_width"`
	// Diff options.
	Syntax           bool `json:"syntax"`            // color code in diffs by file type
	WordDiff         bool `json:"word_diff"`         // mark the changed words of a changed line
	IgnoreWhitespace bool `json:"ignore_whitespace"` // start with "ignore white space" on
}

// Git holds options for Git operations.
type Git struct {
	// PullMode is "ff-only" (default), "merge" or "rebase".
	PullMode string `json:"pull_mode"`
}

// ProjectSorts are the valid values of Config.ProjectSort.
var ProjectSorts = []string{"name", "added", "recent"}

// PullModes are the valid values of Git.PullMode. They match the modes of internal/git.
var PullModes = []string{"ff-only", "merge", "rebase"}

// StatusBar selects the items of the title bar.
type StatusBar struct {
	AheadBehind bool `json:"ahead_behind"` // commits ahead of and behind the upstream
	Stash       bool `json:"stash"`        // number of stashes
	Operation   bool `json:"operation"`    // merge, rebase, cherry-pick or revert in progress
}

// Command is a custom command of the command palette. The program runs it with the shell, in the
// root folder of the repository. The environment has GITLANE_ROOT, GITLANE_HASH, GITLANE_BRANCH and GITLANE_FILE.
type Command struct {
	Name    string `json:"name"`
	Command string `json:"command"`
}

// Config is the content of the configuration file.
type Config struct {
	Keys   map[string][]string   `json:"keys,omitempty"`
	Colors map[string]ColorValue `json:"colors,omitempty"`
	Layout Layout                `json:"layout"`
	View   View                  `json:"view"`
	Mouse  bool                  `json:"mouse"`
	Git    Git                   `json:"git"`
	// Theme is a color preset (see ThemePresets). Colors changes single colors of the preset.
	Theme string `json:"theme"`
	// CommandOnly turns off the action keys of the history and changes views: only movement
	// keys and the command line work.
	CommandOnly bool `json:"command_only"`
	// KeyMap is a key preset (see KeyPresets). Keys changes single bindings of the preset.
	KeyMap    string            `json:"keymap"`
	StatusBar StatusBar         `json:"status_bar"`
	Layouts   map[string]Layout `json:"layouts,omitempty"` // named layouts
	Commands  []Command         `json:"commands,omitempty"`
	// ProjectSort is the order of the projects view: "name", "added" or "recent" (last use first).
	ProjectSort string `json:"project_sort"`
	// ProjectNames maps a project folder to its name. Without an entry the name is the folder name.
	ProjectNames map[string]string `json:"project_names,omitempty"`
	// ProjectGroups maps a project folder to the name of its group.
	ProjectGroups map[string]string `json:"project_groups,omitempty"`
	// ProjectUsed maps a project folder to the time of its last use (Unix seconds).
	ProjectUsed map[string]int64 `json:"project_used,omitempty"`
	Projects    []string         `json:"projects,omitempty"` // folders of Git repositories for quick switching
	// Pinned lists the pinned references of each project: the key is the root folder of the
	// repository, the values are full reference names such as refs/heads/main.
	Pinned map[string][]string `json:"pinned,omitempty"`

	// inherited holds the theme and the mouse setting without the own file. ownTheme and
	// ownMouse report that the file has the setting. Save uses them.
	inherited          *inherited
	ownTheme, ownMouse bool
}

type inherited struct {
	theme string
	mouse bool
}

// ProjectName returns the name of a project folder: the own name, else the name of the folder.
func (c Config) ProjectName(path string) string {
	if n := c.ProjectNames[path]; n != "" {
		return n
	}
	return filepath.Base(filepath.Clean(path))
}

// Default returns the configuration without a file.
func Default() Config {
	return Config{
		Layout: Layout{TopHeightPercent: 55, HideRefsBelow: 90, PollMS: 2000},
		View:   View{ShowGraph: true, ShowAuthor: true, DateFormat: DateFormats[0], TabWidth: 4, Syntax: true, WordDiff: true},
		Git:    Git{PullMode: PullModes[0]},
		Theme:  ThemePresets[0], KeyMap: KeyPresets[0], ProjectSort: ProjectSorts[0],
		StatusBar: StatusBar{AheadBehind: true, Stash: true, Operation: true},
	}
}

// DefaultPath returns the place of the configuration file: config.json, config.yaml, config.yml
// or config.toml. Without a file it returns the path of config.yaml.
func DefaultPath() (string, error) {
	dir, err := shared.AppDir(AppName)
	if err != nil {
		return "", err
	}
	return shared.Find(dir, "config")
}

// Load reads a configuration file. A missing file is an error only if required is true.
func Load(path string, required bool) (Config, error) {
	return LoadWith(path, required, shared.Common{})
}

// LoadWith is Load with the common settings of all applications. The file overrides them.
func LoadWith(path string, required bool, common shared.Common) (Config, error) {
	base := Default()
	if common.Theme != "" {
		base.Theme = common.Theme
	}
	if common.Mouse != nil {
		base.Mouse = *common.Mouse
	}
	base.inherited = &inherited{theme: base.Theme, mouse: base.Mouse}

	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) && !required {
			return base, nil
		}
		return base, err
	}
	if data, err = shared.ToJSON(data, shared.FormatOf(path)); err != nil {
		return base, fmt.Errorf("configuration: %w", err)
	}
	cfg, err := parse(data, base)
	if err != nil {
		return base, err
	}
	var own struct {
		Theme *string `json:"theme"`
		Mouse *bool   `json:"mouse"`
	}
	if err := json.Unmarshal(data, &own); err != nil {
		return base, fmt.Errorf("configuration: %w", err)
	}
	cfg.ownTheme, cfg.ownMouse = own.Theme != nil, own.Mouse != nil
	return cfg, nil
}

// Parse reads a configuration from JSON. Unknown fields are errors, so a typo does not go unnoticed.
func Parse(data []byte) (Config, error) {
	return parse(data, Default())
}

// parse reads JSON on top of base.
func parse(data []byte, base Config) (Config, error) {
	cfg := base
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&cfg); err != nil {
		return Default(), fmt.Errorf("configuration: %w", err)
	}
	if err := cfg.Validate(); err != nil {
		return Default(), fmt.Errorf("configuration: %w", err)
	}
	return cfg, nil
}

// Validate checks the values.
func (c Config) Validate() error {
	l := c.Layout
	if err := l.validate("layout"); err != nil {
		return err
	}
	switch {
	case c.View.TabWidth < 1 || c.View.TabWidth > 8:
		return fmt.Errorf("view.tab_width must be from 1 to 8, not %d", c.View.TabWidth)
	case strings.TrimSpace(c.View.DateFormat) == "":
		return fmt.Errorf("view.date_format is empty")
	case !slices.Contains(PullModes, c.Git.PullMode):
		return fmt.Errorf("git.pull_mode must be one of %s, not %q", strings.Join(PullModes, ", "), c.Git.PullMode)
	case !slices.Contains(ThemePresets, c.Theme):
		return fmt.Errorf("theme must be one of %s, not %q", strings.Join(ThemePresets, ", "), c.Theme)
	case !slices.Contains(ProjectSorts, c.ProjectSort):
		return fmt.Errorf("project_sort must be one of %s, not %q", strings.Join(ProjectSorts, ", "), c.ProjectSort)
	case !slices.Contains(KeyPresets, c.KeyMap):
		return fmt.Errorf("keymap must be one of %s, not %q", strings.Join(KeyPresets, ", "), c.KeyMap)
	}
	if err := c.validateLists(); err != nil {
		return err
	}
	return nil
}

// validate checks the sizes of a layout. where names the section in the error text.
func (l Layout) validate(where string) error {
	switch {
	case l.TopHeightPercent < 25 || l.TopHeightPercent > 80:
		return fmt.Errorf("%s.top_height_percent must be from 25 to 80, not %d", where, l.TopHeightPercent)
	case l.RefsWidth != 0 && (l.RefsWidth < 12 || l.RefsWidth > 60):
		return fmt.Errorf("%s.refs_width must be 0 or from 12 to 60, not %d", where, l.RefsWidth)
	case l.HideRefsBelow < 0:
		return fmt.Errorf("%s.hide_refs_below must not be negative", where)
	case l.PollMS != 0 && l.PollMS < 200:
		return fmt.Errorf("%s.poll_ms must be 0 or at least 200, not %d", where, l.PollMS)
	}
	return nil
}

// validateLists checks projects, pinned refs, layouts and commands.
func (c Config) validateLists() error {
	for name, l := range c.Layouts {
		if strings.TrimSpace(name) == "" {
			return fmt.Errorf("layouts: a name is empty")
		}
		if err := l.validate("layouts." + name); err != nil {
			return err
		}
	}
	seen := map[string]bool{}
	for i, cmd := range c.Commands {
		switch {
		case strings.TrimSpace(cmd.Name) == "":
			return fmt.Errorf("commands[%d]: the name is empty", i)
		case strings.TrimSpace(cmd.Command) == "":
			return fmt.Errorf("commands[%d] (%s): the command is empty", i, cmd.Name)
		case seen[cmd.Name]:
			return fmt.Errorf("commands: the name %q is used twice", cmd.Name)
		}
		seen[cmd.Name] = true
	}
	for p, n := range c.ProjectNames {
		if strings.TrimSpace(p) == "" || strings.TrimSpace(n) == "" {
			return fmt.Errorf("project_names: a project path and a name must not be empty")
		}
	}
	for p, g := range c.ProjectGroups {
		if strings.TrimSpace(p) == "" || strings.TrimSpace(g) == "" {
			return fmt.Errorf("project_groups: a project path and a group name must not be empty")
		}
	}
	for p, ts := range c.ProjectUsed {
		if strings.TrimSpace(p) == "" || ts < 0 {
			return fmt.Errorf("project_used: invalid entry %q: %d", p, ts)
		}
	}
	for _, p := range c.Projects {
		if strings.TrimSpace(p) == "" {
			return fmt.Errorf("projects: a path is empty")
		}
	}
	for root, names := range c.Pinned {
		if strings.TrimSpace(root) == "" {
			return fmt.Errorf("pinned: a project path is empty")
		}
		for _, n := range names {
			if !strings.HasPrefix(n, "refs/heads/") && !strings.HasPrefix(n, "refs/remotes/") && !strings.HasPrefix(n, "refs/tags/") {
				return fmt.Errorf("pinned: %q is not a full reference name (refs/heads/..., refs/remotes/... or refs/tags/...)", n)
			}
		}
	}
	return nil
}

// snake converts CamelCase to snake_case.
func snake(s string) string {
	var b strings.Builder
	for i, r := range s {
		if unicode.IsUpper(r) && i > 0 {
			b.WriteByte('_')
		}
		b.WriteRune(unicode.ToLower(r))
	}
	return b.String()
}

// bindingFields maps a key name (for example "stage_all") to its binding in the KeyMap.
func bindingFields(k *KeyMap) map[string]*Binding {
	out := map[string]*Binding{}
	v := reflect.ValueOf(k).Elem()
	for i := 0; i < v.NumField(); i++ {
		if b, ok := v.Field(i).Addr().Interface().(*Binding); ok {
			out[snake(v.Type().Field(i).Name)] = b
		}
	}
	return out
}

// KeyNames returns the names of all bindings that the configuration can change.
func KeyNames() []string {
	k := DefaultKeys()
	var names []string
	for n := range bindingFields(&k) {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}

// Name returns the name of a binding, for example "new_branch". It is empty for a binding
// that is not in the key map.
func (k KeyMap) Name(b Binding) string {
	for name, other := range bindingFields(&k) {
		if other.Help == b.Help {
			return name
		}
	}
	return ""
}

// ApplyKeys replaces the keys of the named bindings. It rejects unknown names and keys that two
// bindings of the same kind (global or screen) share.
func (c Config) ApplyKeys(k *KeyMap) error {
	fields := bindingFields(k)
	preset := keyPreset(c.KeyMap)
	for n, p := range preset {
		if b, ok := fields[n]; ok {
			setKeys(b, p.keys, p.label)
		}
	}
	var names []string
	for n := range c.Keys {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		b, ok := fields[n]
		if !ok {
			return fmt.Errorf("keys: unknown binding %q (see --list-keys)", n)
		}
		keys := c.Keys[n]
		if len(keys) == 0 {
			return fmt.Errorf("keys.%s: the list is empty", n)
		}
		for _, key := range keys {
			if strings.TrimSpace(key) == "" || key != strings.TrimSpace(key) {
				return fmt.Errorf("keys.%s: invalid key %q", n, key)
			}
		}
		setKeys(b, keys, "")
	}
	return k.CheckDuplicates()
}

// CheckDuplicates reports a key that two bindings of the same kind use.
// Screen keys have their own group, because each full-screen view handles them first.
func (k KeyMap) CheckDuplicates() error {
	seen := map[string]string{}
	fields := bindingFields(&k)
	var names []string
	for n := range fields {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		b := fields[n]
		for _, key := range b.Keys {
			id := fmt.Sprintf("%v/%s", b.Screen, key)
			if other, dup := seen[id]; dup {
				return fmt.Errorf("keys: %q is used by %s and %s", key, other, n)
			}
			seen[id] = n
		}
	}
	return nil
}

// ExampleJSON returns a configuration file with the default values, as a starting point.
func ExampleJSON() string {
	d := Default()
	d.Keys = map[string][]string{"quit": {"q", "ctrl+c"}}
	d.Colors = map[string]ColorValue{"branch": {Light: "#008700", Dark: "#87d787"}}
	data, _ := json.MarshalIndent(d, "", "  ")
	return string(data) + "\n"
}

// fileContent returns what Save writes. The theme and the mouse setting are left out while
// they come from the defaults or from the common file, so that they can still change there.
func (c Config) fileContent() any {
	base := c.inherited
	if base == nil {
		d := Default()
		base = &inherited{theme: d.Theme, mouse: d.Mouse}
	}
	out := struct {
		Config
		// These fields hide the fields of Config with the same names.
		Theme *string `json:"theme,omitempty"`
		Mouse *bool   `json:"mouse,omitempty"`
	}{Config: c}
	if c.ownTheme || c.Theme != base.theme {
		out.Theme = &c.Theme
	}
	if c.ownMouse || c.Mouse != base.mouse {
		out.Mouse = &c.Mouse
	}
	return out
}

// Save writes the configuration to path. It creates the folder if needed and replaces the file in one step.
func Save(path string, c Config) error {
	if err := c.Validate(); err != nil {
		return err
	}
	data, err := shared.Marshal(c.fileContent(), shared.FormatOf(path))
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
