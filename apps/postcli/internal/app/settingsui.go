package app

import (
	"fmt"
	"slices"
	"sort"
	"strings"

	"handler-one/apps/postcli/internal/config"
	"handler-one/apps/postcli/internal/core"
	"handler-one/apps/postcli/internal/ui/components"
	"handler-one/apps/postcli/internal/ui/theme"
)

// settingsField connects a form field with a setting.
type settingsField struct {
	path    string
	sc      *config.Schema
	initial string
	form    *components.Form
	index   int
}

// text returns the text of the field, in the format of the config package.
func (f settingsField) text() string {
	v := f.form.Value(f.index)
	if f.sc.Type == "boolean" {
		if v == "yes" {
			return "true"
		}
		return "false"
	}
	return strings.TrimSpace(v)
}

func displayValue(sc *config.Schema, text string) string {
	if sc.Type == "boolean" {
		if text == "true" {
			return "yes"
		}
		return "no"
	}
	return text
}

// settingsSection is a page of the settings screen.
type settingsSection struct {
	label  string
	prefix string   // setting path prefix
	paths  []string // exact paths, when there is no prefix
}

var settingsSections = []settingsSection{
	{label: "General", paths: []string{"profile", "workspace"}},
	{label: "Interface", prefix: "ui."},
	{label: "Request", prefix: "request."},
	{label: "Network", prefix: "network."},
	{label: "Editor", prefix: "editor."},
	{label: "Response", prefix: "response."},
	{label: "History", prefix: "history."},
	{label: "Mouse", prefix: "mouse."},
}

// sourceNote tells when another layer overrides the user file.
func sourceNote(src string) string {
	switch src {
	case config.SourceEnv, config.SourceFlag, config.SourceProject, config.SourceProfile:
		return " Now set by: " + src + ". A change in the user file may not apply."
	}
	return ""
}

// openSettings opens the settings screen.
func (m *Model) openSettings() {
	if m.cfgRes == nil {
		return
	}
	schema, err := config.LoadSchema()
	if err != nil {
		m.fail("%v", err)
		return
	}
	var (
		labels []string
		pages  []overlayPage
		fields []settingsField
	)
	byPath := map[string]*config.Schema{}
	for _, lf := range schema.Leaves() {
		byPath[lf.Path] = lf.Schema
	}
	byPath["profile"] = schema.Properties["profile"]

	for _, sec := range settingsSections {
		var paths []string
		if sec.prefix == "" {
			paths = sec.paths
		} else {
			for p, sc := range byPath {
				if strings.HasPrefix(p, sec.prefix) && !sc.IsMap() {
					paths = append(paths, p)
				}
			}
			sort.Strings(paths)
		}
		form := components.NewForm()
		first := len(fields)
		for i, p := range paths {
			sc := byPath[p]
			val, _, _ := m.cfgRes.Value(p)
			val = displayValue(sc, val)
			label := strings.TrimPrefix(p, sec.prefix)
			switch {
			case p == "ui.theme":
				// Left and right change the theme. A theme that is not in the list (for example from a file that was removed) stays selectable.
				names := theme.Names(m.themeDir)
				if !slices.Contains(names, val) {
					names = append(names, val)
				}
				form.AddChoice(label, names, val)
			case sc.Type == "boolean":
				form.AddChoice(label, []string{"yes", "no"}, val)
			case len(sc.Enum) > 0:
				choices := make([]string, len(sc.Enum))
				for j, e := range sc.Enum {
					choices[j] = fmt.Sprint(e)
				}
				form.AddChoice(label, choices, val)
			default:
				form.AddText(label, val, "", false)
			}
			fields = append(fields, settingsField{path: p, sc: sc, initial: val, form: form, index: i})
		}
		secFields := fields[first:]
		pages = append(pages, overlayPage{form: form, noteFn: func() string {
			if len(secFields) == 0 {
				return ""
			}
			f := secFields[form.Selected()]
			_, src, _ := m.cfgRes.Value(f.path)
			return f.path + ": " + f.sc.Description + sourceNote(src)
		}})
		labels = append(labels, sec.label)
	}

	// Maps: request headers and key bindings.
	headers := components.NewKVTable()
	headers.SetRows(mapRows(m.cfg.Request.Headers))
	pages = append(pages, overlayPage{table: headers, note: "Headers sent with each request. A header of the request has priority."})
	labels = append(labels, "Headers")

	keyRows := make([]core.KV, 0, len(m.cfg.Keys))
	names := make([]string, 0, len(m.cfg.Keys))
	for a := range m.cfg.Keys {
		names = append(names, a)
	}
	sort.Strings(names)
	for _, a := range names {
		keyRows = append(keyRows, core.KV{Key: a, Value: strings.Join(m.cfg.Keys[a], ", ")})
	}
	keys := components.NewKVTable()
	keys.SetRows(keyRows)
	pages = append(pages, overlayPage{table: keys, note: "Key changes. Key: the action name. Value: keys separated by commas, for example ctrl+j, sidebar:n or ctrl+x ctrl+s. See docs/keys.md."})
	labels = append(labels, "Keys")

	oldHeaders, oldKeys := tableMap(headers.Clean()), tableMap(keys.Clean())
	m.overlay = m.newOverlay("Settings", labels, pages, func() error {
		return m.saveSettings(fields, headers, keys, oldHeaders, oldKeys)
	})
	m.overlay.hint = "Settings are saved in the user file."
}

func mapRows(m map[string]string) []core.KV {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	rows := make([]core.KV, len(keys))
	for i, k := range keys {
		rows[i] = core.KV{Key: k, Value: m[k]}
	}
	return rows
}

func tableMap(rows []core.KV) map[string]string {
	out := map[string]string{}
	for _, r := range rows {
		if r.Key != "" && r.Enabled() {
			out[r.Key] = r.Value
		}
	}
	return out
}

// saveSettings writes the changed settings into the user file and applies them.
func (m *Model) saveSettings(fields []settingsField, headers, keys *components.KVTable, oldHeaders, oldKeys map[string]string) error {
	if m.loader == nil || m.loader.UserFile == "" {
		return fmt.Errorf("there is no user configuration file")
	}
	set := map[string]string{}
	for _, f := range fields {
		if text := f.text(); displayValue(f.sc, text) != f.initial {
			set[f.path] = text
		}
	}
	var unset []string
	diff := func(prefix string, old, cur map[string]string) {
		for k, v := range cur {
			if ov, ok := old[k]; !ok || ov != v {
				set[prefix+"."+k] = v
			}
		}
		for k := range old {
			if _, ok := cur[k]; !ok {
				unset = append(unset, prefix+"."+k)
			}
		}
	}
	diff("request.headers", oldHeaders, tableMap(headers.Clean()))
	diff("keys", oldKeys, tableMap(keys.Clean()))
	if len(set) == 0 && len(unset) == 0 {
		return nil
	}
	// A candidate configuration is built first. A wrong value must not reach the file.
	if err := config.Update(m.loader.UserFile, set, unset); err != nil {
		return err
	}
	res, err := m.loader.Load()
	if err != nil {
		return err
	}
	if _, err := BuildRuntime(res.Config, m.loader.UserFile); err != nil {
		return err
	}
	m.reloadConfig(true)
	// The saved values are the new baseline.
	for i := range fields {
		fields[i].initial = displayValue(fields[i].sc, fields[i].text())
	}
	return nil
}
