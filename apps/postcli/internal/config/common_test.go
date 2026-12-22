package config

import (
	"testing"

	shared "handler-one/shared/config"
)

func TestCommonLayer(t *testing.T) {
	off := false
	l := Loader{CommonFile: "common.yaml", Common: shared.Common{Theme: "nord", Mouse: &off}, Env: envOf(nil)}
	res, err := l.Load()
	if err != nil {
		t.Fatal(err)
	}
	if v, src, _ := res.Value("ui.theme"); v != "nord" || src != SourceCommon || res.Config.UI.Mouse {
		t.Errorf("common: theme %q from %q, mouse %v", v, src, res.Config.UI.Mouse)
	}
	// The user file overrides the common file.
	l.UserFile = write(t, t.TempDir(), "config.yaml", "ui:\n  theme: dracula\n")
	if res, err = l.Load(); err != nil {
		t.Fatal(err)
	}
	if v, src, _ := res.Value("ui.theme"); v != "dracula" || src != SourceUser || res.Config.UI.Mouse {
		t.Errorf("user: theme %q from %q, mouse %v", v, src, res.Config.UI.Mouse)
	}
}
