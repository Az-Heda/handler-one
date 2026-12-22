package ui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

const samplePatch = `diff --git a/f.txt b/f.txt
index 111..222 100644
--- a/f.txt
+++ b/f.txt
@@ -1,4 +1,5 @@
 keep
-old one
-old two
+new one
+new two
+new three
 tail
`

func TestSideBySideRows(t *testing.T) {
	rows := sideBySideRows(samplePatch, "    ", false)
	var got []string
	for _, r := range rows {
		got = append(got, string(r.kind)+"|"+r.left+"|"+r.right)
	}
	want := []string{
		"h|diff --git a/f.txt b/f.txt|", "h|index 111..222 100644|", "h|--- a/f.txt|", "h|+++ b/f.txt|",
		"@|@@ -1,4 +1,5 @@|",
		" |keep|keep",
		"~|old one|new one",
		"~|old two|new two",
		"+||new three",
		" |tail|tail",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("rows:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	if rows[5].lnum != 1 || rows[5].rnum != 1 || rows[6].lnum != 2 || rows[6].rnum != 2 || rows[8].rnum != 4 || rows[9].lnum != 4 || rows[9].rnum != 5 {
		t.Fatalf("line numbers: %+v", rows[5:])
	}
}

func TestStyleSideBySideWidth(t *testing.T) {
	th := NewTheme(true)
	for _, width := range []int{40, 80, 121} {
		out := ansi.Strip(styleSideBySide(th, samplePatch, width))
		for _, l := range strings.Split(out, "\n") {
			if w := ansi.StringWidth(l); w > width {
				t.Fatalf("width %d: line %q has %d cells", width, l, w)
			}
		}
		if !strings.Contains(out, " │ ") || !strings.Contains(out, "new three") {
			t.Fatalf("width %d: unexpected output:\n%s", width, out)
		}
	}
	// Too narrow: falls back to the unified view.
	if out := ansi.Strip(styleSideBySide(th, samplePatch, 20)); strings.Contains(out, " │ ") {
		t.Fatalf("narrow output has columns:\n%s", out)
	}
	if out := ansi.Strip(styleSideBySide(th, "", 80)); !strings.Contains(out, "no textual changes") {
		t.Fatalf("empty = %q", out)
	}
}

func TestParseHunkStart(t *testing.T) {
	tests := []struct {
		in   string
		l, r int
	}{
		{"@@ -1,4 +1,5 @@", 1, 1},
		{"@@ -10 +12,3 @@ func x", 10, 12},
		{"@@ -0,0 +1 @@", 0, 1},
		{"bad", 1, 1},
	}
	for _, tt := range tests {
		if l, r := parseHunkStart(tt.in); l != tt.l || r != tt.r {
			t.Errorf("%q: got %d,%d", tt.in, l, r)
		}
	}
}
