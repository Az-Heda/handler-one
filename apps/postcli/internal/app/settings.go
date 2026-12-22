package app

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"handler-one/apps/postcli/internal/config"
	"handler-one/apps/postcli/internal/engine"
	"handler-one/apps/postcli/internal/ui/components"
	"handler-one/apps/postcli/internal/ui/keymap"
	"handler-one/apps/postcli/internal/ui/theme"
)

// Runtime holds the objects that the app builds from a configuration.
type Runtime struct {
	Cfg      config.Config
	Keys     *keymap.Map
	Theme    theme.Theme
	Defaults engine.Defaults
	ThemeDir string
}

// ThemeDir returns the folder with user themes.
func ThemeDir(cfg config.Config, userFile string) string {
	if cfg.UI.ThemeDir != "" {
		return cfg.UI.ThemeDir
	}
	if userFile == "" {
		return ""
	}
	return filepath.Join(filepath.Dir(userFile), "themes")
}

// BuildRuntime builds the key map, the theme and the request defaults.
// It checks everything that the schema cannot check: the theme, the actions and keys, the proxy, the files.
// userFile is the path of the user config file. It gives the default theme folder.
func BuildRuntime(cfg config.Config, userFile string) (*Runtime, error) {
	rt := &Runtime{Cfg: cfg, ThemeDir: ThemeDir(cfg, userFile)}
	var problems []string

	keys, err := keymap.New(cfg.UI.Keymap, cfg.Keys)
	if err != nil {
		problems = append(problems, "keys: "+err.Error())
	}
	rt.Keys = keys

	th, err := theme.Load(cfg.UI.Theme, rt.ThemeDir, true)
	if err != nil {
		problems = append(problems, "ui.theme: "+err.Error())
	}
	rt.Theme = th

	d := engine.DefaultSettings()
	timeout, err := time.ParseDuration(cfg.Request.Timeout)
	if err != nil {
		problems = append(problems, fmt.Sprintf("request.timeout: invalid duration %q", cfg.Request.Timeout))
	}
	d.Timeout = timeout
	d.FollowRedirects = cfg.Request.FollowRedirects
	d.MaxRedirects = cfg.Request.MaxRedirects
	d.VerifyTLS = cfg.Request.VerifyTLS
	d.UserAgent = cfg.Request.UserAgent
	d.MaxBodyBytes = int64(cfg.Response.MaxBodyMB) << 20
	d.Headers = cfg.Request.Headers
	d.Network = engine.Network{
		Proxy: cfg.Network.Proxy, NoProxy: cfg.Network.NoProxy, ClientCert: cfg.Network.ClientCert,
		ClientKey: cfg.Network.ClientKey, CAFile: cfg.Network.CAFile, HTTPVersion: cfg.Network.HTTPVersion,
	}
	if err := d.Network.Validate(); err != nil {
		problems = append(problems, "network: "+err.Error())
	}
	for _, f := range []struct{ key, path string }{
		{"network.client_cert", cfg.Network.ClientCert}, {"network.client_key", cfg.Network.ClientKey}, {"network.ca_file", cfg.Network.CAFile},
	} {
		if f.path == "" {
			continue
		}
		if _, err := os.Stat(f.path); err != nil {
			problems = append(problems, fmt.Sprintf("%s: cannot read %s", f.key, f.path))
		}
	}
	rt.Defaults = d

	for _, ex := range cfg.History.Exclude {
		if _, err := regexp.Compile(ex); err != nil {
			problems = append(problems, fmt.Sprintf("history.exclude: invalid regular expression %q", ex))
		}
	}
	if len(problems) > 0 {
		return nil, fmt.Errorf("%s", strings.Join(problems, "\n"))
	}
	return rt, nil
}

// applyRuntime puts a runtime into the model. prev is the previous configuration.
// A layout value changes only when the setting changed, so a live reload keeps the size
// that the user set with the mouse.
func (m *Model) applyRuntime(rt *Runtime, prev *config.Config) {
	c := rt.Cfg
	changed := func(get func(config.Config) any) bool {
		return prev == nil || get(*prev) != get(c)
	}
	m.cfg = c
	m.keys = rt.Keys
	m.th = rt.Theme // built for a dark background
	m.defaults = rt.Defaults
	m.themeDir = rt.ThemeDir
	if m.lightBG {
		m.useTheme()
	}
	m.mouseOn = c.UI.Mouse
	m.wheelStep = c.Mouse.ScrollSpeed
	m.clicks.Threshold = time.Duration(c.Mouse.DoubleClickMS) * time.Millisecond
	components.SetEditorOptions(components.EditorOptions{TabWidth: c.Editor.TabWidth, LineNumbers: c.Editor.LineNumbers, WordWrap: c.Editor.WordWrap})
	m.chord = ""

	if changed(func(c config.Config) any { return c.UI.Sidebar.Visible }) {
		m.sidebarVisible = c.UI.Sidebar.Visible
	}
	if changed(func(c config.Config) any { return c.UI.Sidebar.Width }) {
		m.sidebarW = c.UI.Sidebar.Width
	}
	if changed(func(c config.Config) any { return c.UI.RequestShare }) {
		m.reqFrac = c.UI.RequestShare
	}
	if changed(func(c config.Config) any { return c.UI.Zen }) {
		m.zen = c.UI.Zen
	}
	m.relayout()
	m.ensureFocus()
	for _, d := range m.docs {
		d.buildViewers(m.viewOpts())
	}
}

// useTheme builds the theme again for the background of the terminal. On an error, the old theme stays.
func (m *Model) useTheme() {
	if th, err := theme.Load(m.cfg.UI.Theme, m.themeDir, !m.lightBG); err == nil {
		m.th = th
	}
}

// viewOpts returns the options for the response body viewer.
func (m *Model) viewOpts() components.BodyOptions {
	return components.BodyOptions{AutoFormat: m.cfg.Response.AutoFormat, Hex: m.cfg.Response.Binary == "hex"}
}

func (m *Model) sidebarShown() bool  { return m.sidebarVisible && !m.zen }
func (m *Model) statusShown() bool   { return m.cfg.UI.ShowStatus && !m.zen }
func (m *Model) helpShown() bool     { return m.cfg.UI.ShowHelp && !m.zen }
func (m *Model) responseShown() bool { return m.cfg.UI.ShowResponse }

// reloadConfig reads the configuration again. On an error, the old settings stay.
func (m *Model) reloadConfig(quiet bool) {
	if m.loader == nil {
		return
	}
	res, err := m.loader.Load()
	if err != nil {
		m.fail("Configuration not changed: %s", shortError(err))
		return
	}
	rt, err := BuildRuntime(res.Config, m.loader.UserFile)
	if err != nil {
		m.fail("Configuration not changed: %s", shortError(err))
		return
	}
	prev := m.cfg
	m.cfgRes = res
	m.applyRuntime(rt, &prev)
	m.cfgFP = m.configFingerprint()
	if !quiet {
		m.say("Settings reloaded")
	}
}

// shortError returns the first problem of a configuration error. A file name has no folder.
func shortError(err error) string {
	if errs, ok := err.(config.Errors); ok && len(errs) > 0 {
		e := *errs[0]
		e.Source = filepath.Base(e.Source)
		return e.Error()
	}
	return firstLine(err.Error())
}

func firstLine(s string) string {
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		return s[:i]
	}
	return s
}

// configFiles lists the files that the configuration depends on.
func (m *Model) configFiles() []string {
	if m.loader == nil {
		return nil
	}
	files := []string{}
	if m.cfgRes != nil {
		files = append(files, m.cfgRes.Files...)
	} else {
		files = append(files, m.loader.UserFile, m.loader.ProjectFile)
	}
	if m.loader.KeysFile != "" {
		files = append(files, m.loader.KeysFile)
	}
	if m.themeDir != "" {
		for _, ext := range []string{".yaml", ".yml"} {
			files = append(files, filepath.Join(m.themeDir, m.cfg.UI.Theme+ext))
		}
	}
	return files
}

// configFingerprint describes the state of the configuration files.
func (m *Model) configFingerprint() string {
	return fingerprintFiles(m.configFiles())
}

func fingerprintFiles(files []string) string {
	var b strings.Builder
	for _, f := range files {
		if f == "" {
			continue
		}
		st, err := os.Stat(f)
		if err != nil {
			b.WriteString(f + ":-;")
			continue
		}
		fmt.Fprintf(&b, "%s:%d:%d;", f, st.Size(), st.ModTime().UnixNano())
	}
	return b.String()
}
