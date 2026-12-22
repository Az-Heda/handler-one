package theme

import (
	"strings"
	"testing"

	"handler-one/apps/ssh/internal/model"
)

func TestPaletteHasSeventeenColors(t *testing.T) {
	if n := len(Names()); n != 17 {
		t.Fatalf("palette size = %d, want 17", n)
	}
	seen := map[string]bool{}
	for _, c := range palette {
		if seen[c.name] {
			t.Errorf("duplicate color %q", c.name)
		}
		seen[c.name] = true
		if len(c.hex) != 7 || c.hex[0] != '#' {
			t.Errorf("%s: bad hex %q", c.name, c.hex)
		}
	}
}

func TestHex(t *testing.T) {
	if h, ok := Hex("indigo"); !ok || h != "#6366f1" {
		t.Errorf("Hex(indigo) = %q, %v", h, ok)
	}
	if _, ok := Hex("nope"); ok {
		t.Error("Hex(nope) should fail")
	}
}

func TestDefaultThemeIsInPalette(t *testing.T) {
	if !Valid(model.DefaultTheme) {
		t.Errorf("default theme %q is not in the palette", model.DefaultTheme)
	}
}

func TestNormalize(t *testing.T) {
	if got := Normalize("rose"); got != "rose" {
		t.Errorf("Normalize(rose) = %q", got)
	}
	if got := Normalize("bad"); got != model.DefaultTheme {
		t.Errorf("Normalize(bad) = %q", got)
	}
}

func TestDisplayName(t *testing.T) {
	if got := DisplayName("rose"); got != "rose-500" {
		t.Errorf("DisplayName = %q", got)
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
	th := New("rose")
	if th.Name != "rose" || th.Accent == nil {
		t.Fatalf("unexpected theme: %+v", th)
	}
	if !strings.Contains(th.Title.Render("x"), "x") {
		t.Error("Title style lost the text")
	}
	if New("bad").Name != model.DefaultTheme {
		t.Error("unknown name should give the default theme")
	}
}
