package ui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func TestListMove(t *testing.T) {
	var l listState
	l.move(1, 10, 3)
	l.move(5, 10, 3)
	if l.cursor != 6 || l.offset != 4 {
		t.Fatalf("cursor=%d offset=%d", l.cursor, l.offset)
	}
	l.move(-100, 10, 3)
	if l.cursor != 0 || l.offset != 0 {
		t.Fatalf("cursor=%d offset=%d", l.cursor, l.offset)
	}
	l.move(100, 10, 3)
	if l.cursor != 9 || l.offset != 7 {
		t.Fatalf("cursor=%d offset=%d", l.cursor, l.offset)
	}
	l.move(1, 0, 3)
	if l.cursor != 0 {
		t.Fatal("empty list")
	}
}

func TestFitAndBox(t *testing.T) {
	if got := ansi.StringWidth(fit("héllo wörld", 5)); got != 5 {
		t.Errorf("width %d", got)
	}
	if got := fit("ab", 4); got != "ab  " {
		t.Errorf("%q", got)
	}
	b := box(NewTheme(true), "Title", []string{"x", strings.Repeat("y", 50)}, 20, 5, true)
	lines := strings.Split(b, "\n")
	if len(lines) != 5 {
		t.Fatalf("%d lines", len(lines))
	}
	for _, ln := range lines {
		if ansi.StringWidth(ln) != 20 {
			t.Errorf("width %d: %q", ansi.StringWidth(ln), ansi.Strip(ln))
		}
	}
}

func TestStyleDiff(t *testing.T) {
	out := ansi.Strip(styleDiff(NewTheme(true), "diff --git a/x b/x\n--- a/x\n+++ b/x\n@@ -1 +1 @@\n-a\t\n+b\n"))
	if !strings.Contains(out, "+b") || strings.Contains(out, "\t") {
		t.Errorf("%q", out)
	}
	if !strings.Contains(ansi.Strip(styleDiff(NewTheme(true), "")), "no textual changes") {
		t.Error("empty diff text")
	}
	big := strings.Repeat("+x\n", maxDiffLines+10)
	if !strings.Contains(ansi.Strip(styleDiff(NewTheme(true), big)), "10 more lines") {
		t.Error("cut note missing")
	}
}
