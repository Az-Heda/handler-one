package theme

import (
	"reflect"
	"regexp"
	"testing"
)

func TestEveryThemeHasAllColors(t *testing.T) {
	if len(palettes) != len(names) || names[0] != Default {
		t.Fatalf("%d palettes for %d names, first %q", len(palettes), len(names), names[0])
	}
	re := regexp.MustCompile(`^#[0-9a-f]{6}$`)
	for _, name := range Names() {
		for _, dark := range []bool{false, true} {
			p, ok := Get(name, dark)
			if !ok || !Valid(name) {
				t.Fatalf("%s is missing", name)
			}
			v := reflect.ValueOf(p)
			for i := 0; i < v.NumField(); i++ {
				if !re.MatchString(v.Field(i).String()) {
					t.Errorf("%s dark=%v: slot %d is %q", name, dark, i, v.Field(i).String())
				}
			}
		}
	}
	if _, ok := Get("nope", true); ok || Valid("nope") {
		t.Error("unknown name")
	}
}
