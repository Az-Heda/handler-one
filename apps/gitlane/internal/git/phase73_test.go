package git

import (
	"context"
	"strings"
	"testing"

	"handler-one/apps/gitlane/internal/git/gittest"
)

// lineIdx returns the patch indexes of the changed lines that have this exact text (with + or - prefix).
func lineIdx(t *testing.T, patch string, texts ...string) map[int]bool {
	t.Helper()
	lines := strings.Split(strings.TrimSuffix(patch, "\n"), "\n")
	sel := map[int]bool{}
	for _, want := range texts {
		found := false
		for i, l := range lines {
			if l == want && i > 0 && !strings.HasPrefix(l, "+++") && !strings.HasPrefix(l, "---") {
				sel[i], found = true, true
			}
		}
		if !found {
			t.Fatalf("line %q not in the patch:\n%s", want, patch)
		}
	}
	return sel
}

func indexLines(g *gittest.Repo, path string) []string {
	return strings.Split(strings.TrimSuffix(g.Git("show", ":"+path), "\n"), "\n")
}

// lineRepo: file f.txt with lines l1..l10 is committed, then changed in three places:
// l2 -> L2 (replace), a new line after l5, and l8 is deleted.
func lineRepo(t *testing.T) (*gittest.Repo, *Repo, string, FilePatch) {
	g := gittest.New(t)
	g.Write("f.txt", "l1\nl2\nl3\nl4\nl5\nl6\nl7\nl8\nl9\nl10\n")
	g.Commit("init")
	g.Write("f.txt", "l1\nL2\nl3\nl4\nl5\nNEW\nl6\nl7\nl9\nl10\n")
	r := open(t, g)
	st, _ := r.Status(context.Background())
	e, _ := find(st, "f.txt")
	patch, err := r.WorkDiff(context.Background(), e, false, DiffOptions{})
	if err != nil {
		t.Fatal(err)
	}
	return g, r, patch, ParsePatch(patch)
}

func TestChangedLines(t *testing.T) {
	_, _, patch, p := lineRepo(t)
	lines := strings.Split(strings.TrimSuffix(patch, "\n"), "\n")
	var got []string
	for _, i := range p.ChangedLines() {
		got = append(got, lines[i])
	}
	if strings.Join(got, ",") != "-l2,+L2,+NEW,-l8" {
		t.Fatalf("changed lines = %v\n%s", got, patch)
	}
}

func TestStageSelectedLines(t *testing.T) {
	ctx := context.Background()
	tests := []struct {
		name string
		pick []string
		want string // index content after staging
	}{
		{"only the added half of a replacement", []string{"+L2"}, "l1,l2,L2,l3,l4,l5,l6,l7,l8,l9,l10"},
		{"only the removed half of a replacement", []string{"-l2"}, "l1,l3,l4,l5,l6,l7,l8,l9,l10"},
		{"a whole replacement", []string{"-l2", "+L2"}, "l1,L2,l3,l4,l5,l6,l7,l8,l9,l10"},
		{"an inserted line", []string{"+NEW"}, "l1,l2,l3,l4,l5,NEW,l6,l7,l8,l9,l10"},
		{"a deleted line", []string{"-l8"}, "l1,l2,l3,l4,l5,l6,l7,l9,l10"},
		{"lines of two hunks", []string{"+NEW", "-l8", "+L2"}, "l1,l2,L2,l3,l4,l5,NEW,l6,l7,l9,l10"},
		{"everything", []string{"-l2", "+L2", "+NEW", "-l8"}, "l1,L2,l3,l4,l5,NEW,l6,l7,l9,l10"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			g, r, patch, p := lineRepo(t)
			lp, err := p.LinePatch(lineIdx(t, patch, tc.pick...), false)
			if err != nil {
				t.Fatal(err)
			}
			if err := r.ApplyPatch(ctx, lp, false); err != nil {
				t.Fatalf("apply: %v\n%s", err, lp)
			}
			if got := strings.Join(indexLines(g, "f.txt"), ","); got != tc.want {
				t.Fatalf("index = %s\nwant    %s\npatch:\n%s", got, tc.want, lp)
			}
			// The working tree must not change.
			if got := g.Git("show", "HEAD:f.txt"); !strings.Contains(got, "l8") {
				t.Fatal("HEAD must not change")
			}
		})
	}
}

func TestUnstageSelectedLines(t *testing.T) {
	ctx := context.Background()
	g, r, _, _ := lineRepo(t)
	g.Git("add", "f.txt") // index = working tree: L2, NEW, no l8
	st, _ := r.Status(ctx)
	e, _ := find(st, "f.txt")
	patch, err := r.WorkDiff(ctx, e, true, DiffOptions{})
	if err != nil {
		t.Fatal(err)
	}
	p := ParsePatch(patch)

	// Unstage only the inserted line and the deleted line.
	lp, err := p.LinePatch(lineIdx(t, patch, "+NEW", "-l8"), true)
	if err != nil {
		t.Fatal(err)
	}
	if err := r.ApplyPatch(ctx, lp, true); err != nil {
		t.Fatalf("apply: %v\n%s", err, lp)
	}
	if got := strings.Join(indexLines(g, "f.txt"), ","); got != "l1,L2,l3,l4,l5,l6,l7,l8,l9,l10" {
		t.Fatalf("index = %s\npatch:\n%s", got, lp)
	}
	// Unstage the rest, line by line pairs.
	st, _ = r.Status(ctx)
	e, _ = find(st, "f.txt")
	patch, _ = r.WorkDiff(ctx, e, true, DiffOptions{})
	p = ParsePatch(patch)
	lp, err = p.LinePatch(lineIdx(t, patch, "+L2"), true)
	if err != nil {
		t.Fatal(err)
	}
	if err := r.ApplyPatch(ctx, lp, true); err != nil {
		t.Fatalf("apply: %v\n%s", err, lp)
	}
	if got := strings.Join(indexLines(g, "f.txt"), ","); got != "l1,l2,l3,l4,l5,l6,l7,l8,l9,l10" && got != "l1,l3,l4,l5,l6,l7,l8,l9,l10" {
		t.Fatalf("index = %s", got)
	}
}

func TestLinePatchErrors(t *testing.T) {
	_, _, patch, p := lineRepo(t)
	if _, err := p.LinePatch(nil, false); err == nil || !strings.Contains(err.Error(), "no changed line") {
		t.Fatalf("empty selection: %v", err)
	}
	// A selected context line is not a change.
	lines := strings.Split(patch, "\n")
	ctxIdx := -1
	for i, l := range lines {
		if strings.HasPrefix(l, " l1") {
			ctxIdx = i
		}
	}
	if _, err := p.LinePatch(map[int]bool{ctxIdx: true}, false); err == nil {
		t.Fatal("a context line alone must not make a patch")
	}
	bad := FilePatch{Hunks: []Hunk{{Start: 0, Lines: []string{"@@@ -1 -1 +1 @@@", "+x"}}}}
	if _, err := bad.LinePatch(map[int]bool{1: true}, false); err == nil {
		t.Fatal("a combined diff header must fail")
	}
}

func TestLinePatchKeepsHeaderAndLineEndings(t *testing.T) {
	p := ParsePatch("diff --git a/f b/f\nindex 1..2 100644\n--- a/f\n+++ b/f\n@@ -1,2 +1,2 @@ func x()\n a\r\n-b\r\n+c\r\n")
	lp, err := p.LinePatch(map[int]bool{6: true, 7: true}, false)
	if err != nil {
		t.Fatal(err)
	}
	want := "diff --git a/f b/f\nindex 1..2 100644\n--- a/f\n+++ b/f\n@@ -1,2 +1,2 @@ func x()\n a\r\n-b\r\n+c\r\n"
	if lp != want {
		t.Fatalf("patch = %q\nwant    %q", lp, want)
	}
}

func TestLinePatchNoNewlineMarkerFollowsItsLine(t *testing.T) {
	p := ParsePatch("--- a/f\n+++ b/f\n@@ -1,2 +1,2 @@\n a\n-b\n\\ No newline at end of file\n+c\n\\ No newline at end of file\n")
	lp, err := p.LinePatch(map[int]bool{4: true, 6: true}, false)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(lp, "No newline") != 2 {
		t.Fatalf("both markers must stay:\n%s", lp)
	}
	// Only the added line: the removed line becomes context and keeps its marker.
	lp, err = p.LinePatch(map[int]bool{6: true}, false)
	if err != nil || strings.Count(lp, "No newline") != 2 || !strings.Contains(lp, "\n b\n") {
		t.Fatalf("err %v, patch:\n%s", err, lp)
	}
	// Only the removed line, forward: the added line and its marker go away.
	lp, err = p.LinePatch(map[int]bool{4: true}, false)
	if err != nil || strings.Count(lp, "No newline") != 1 || strings.Contains(lp, "+c") {
		t.Fatalf("err %v, patch:\n%s", err, lp)
	}
}

func TestParseHunkHeader(t *testing.T) {
	tests := []struct {
		in       string
		o, n     int
		suffix   string
		wantFail bool
	}{
		{"@@ -1,2 +3,4 @@", 1, 3, "", false},
		{"@@ -10 +12 @@ func main() {", 10, 12, " func main() {", false},
		{"@@ -0,0 +1,3 @@", 0, 1, "", false},
		{"@@@ -1 -1 +1 @@@", 0, 0, "", true},
		{"diff", 0, 0, "", true},
		{"@@ -a +1 @@", 0, 0, "", true},
	}
	for _, tc := range tests {
		o, n, s, err := parseHunkHeader(tc.in)
		if (err != nil) != tc.wantFail || (err == nil && (o != tc.o || n != tc.n || s != tc.suffix)) {
			t.Errorf("%q = %d %d %q %v", tc.in, o, n, s, err)
		}
	}
}

func TestResolveConflictsCustom(t *testing.T) {
	text := "a\n<<<<<<< HEAD\nours\n=======\ntheirs\n>>>>>>> other\nz\n"
	segs := ParseConflicts(text)
	got, err := ResolveConflictsCustom(segs, []Choice{ChooseCustom}, map[int]string{0: "mine\nmore\n"})
	if err != nil || got != "a\nmine\nmore\nz\n" {
		t.Fatalf("got %q, %v", got, err)
	}
	if _, err := ResolveConflictsCustom(segs, []Choice{ChooseCustom}, nil); err == nil {
		t.Fatal("a custom choice without text must fail")
	}
	if _, err := ResolveConflicts(segs, []Choice{ChooseCustom}); err == nil {
		t.Fatal("ResolveConflicts has no custom text")
	}
	// An empty custom text deletes the conflict.
	got, err = ResolveConflictsCustom(segs, []Choice{ChooseCustom}, map[int]string{0: ""})
	if err != nil || got != "a\nz\n" {
		t.Fatalf("got %q, %v", got, err)
	}
}

func TestLineEndingAndNormalizeLines(t *testing.T) {
	crlf := ParseConflicts("<<<<<<< a\r\nx\r\n=======\r\ny\r\n>>>>>>> b\r\n")[0].Conflict
	lf := ParseConflicts("<<<<<<< a\nx\n=======\ny\n>>>>>>> b\n")[0].Conflict
	if crlf.LineEnding() != "\r\n" || lf.LineEnding() != "\n" {
		t.Fatalf("endings: %q %q", crlf.LineEnding(), lf.LineEnding())
	}
	tests := []struct{ in, eol, want string }{
		{"a\nb", "\n", "a\nb\n"},
		{"a\r\nb\n", "\n", "a\nb\n"},
		{"a\nb", "\r\n", "a\r\nb\r\n"},
		{"a\r\nb\r\n", "\r\n", "a\r\nb\r\n"},
		{"", "\r\n", ""},
		{"\n", "\n", "\n"},
	}
	for _, tc := range tests {
		if got := NormalizeLines(tc.in, tc.eol); got != tc.want {
			t.Errorf("NormalizeLines(%q, %q) = %q, want %q", tc.in, tc.eol, got, tc.want)
		}
	}
}

func TestIgnoreWhitespaceDiff(t *testing.T) {
	g := gittest.New(t)
	g.Write("a.txt", "one\n  two\nthree\n")
	g.Commit("init")
	g.Write("a.txt", "one\n\ttwo \nthree changed\n")
	r := open(t, g)
	ctx := context.Background()
	st, _ := r.Status(ctx)
	e, _ := find(st, "a.txt")

	plain, err := r.WorkDiff(ctx, e, false, DiffOptions{})
	if err != nil || !strings.Contains(plain, "+\ttwo ") {
		t.Fatalf("plain diff must show the whitespace change: %v\n%s", err, plain)
	}
	ws, err := r.WorkDiff(ctx, e, false, DiffOptions{IgnoreSpace: true})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(ws, "two") && (strings.Contains(ws, "+\ttwo") || strings.Contains(ws, "-  two")) {
		t.Fatalf("-w must hide the whitespace change:\n%s", ws)
	}
	if !strings.Contains(ws, "+three changed") {
		t.Fatalf("-w must keep real changes:\n%s", ws)
	}

	g.Git("add", "-A")
	g.Commit("second")
	h, _ := r.Diff(ctx, "HEAD", DiffOptions{IgnoreSpace: true}, "a.txt")
	if strings.Contains(h, "two") && strings.Contains(h, "+\ttwo") {
		t.Fatalf("history diff must ignore whitespace:\n%s", h)
	}
	rng, err := r.DiffRange(ctx, "HEAD~1", "HEAD", DiffOptions{IgnoreSpace: true})
	if err != nil || strings.Contains(rng, "+\ttwo") {
		t.Fatalf("range diff must ignore whitespace: %v\n%s", err, rng)
	}
	rng, _ = r.DiffRange(ctx, "HEAD~1", "HEAD", DiffOptions{})
	if !strings.Contains(rng, "+\ttwo") {
		t.Fatalf("range diff without -w must show it:\n%s", rng)
	}
}
