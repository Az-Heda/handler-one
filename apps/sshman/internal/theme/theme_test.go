package theme

import (
	"strings"
	"testing"

	"handler-one/apps/sshman/internal/model"
)

func TestDefaultThemeExists(t *testing.T) {
	if !Valid(model.DefaultTheme) {
		t.Errorf("default theme %q does not exist", model.DefaultTheme)
	}
}

func TestNormalize(t *testing.T) {
	if got := Normalize("dracula"); got != "dracula" {
		t.Errorf("Normalize(dracula) = %q", got)
	}
	if got := Normalize("bad"); got != model.DefaultTheme {
		t.Errorf("Normalize(bad) = %q", got)
	}
}

func TestNextPrevWrap(t *testing.T) {
	names := Names()
	first, last := names[0], names[len(names)-1]
	if got := Next(last); got != first {
		t.Errorf("Next(last) = %q, want %q", got, first)
	}
	if got := Prev(first); got != last {
		t.Errorf("Prev(first) = %q, want %q", got, last)
	}
	for _, n := range names {
		if Prev(Next(n)) != n {
			t.Errorf("Prev(Next(%s)) mismatch", n)
		}
	}
}

func TestNewBuildsStyles(t *testing.T) {
	for _, name := range Names() {
		for _, dark := range []bool{false, true} {
			th := New(name, dark)
			if th.Name != name || th.Dark != dark || th.Accent == nil || !strings.Contains(th.Title.Render("x"), "x") {
				t.Errorf("unexpected theme: %+v", th)
			}
		}
	}
	if New("bad", true).Name != model.DefaultTheme {
		t.Error("unknown name should give the default theme")
	}
}
