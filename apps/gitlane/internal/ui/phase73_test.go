package ui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"handler-one/apps/gitlane/internal/config"
	"handler-one/apps/gitlane/internal/git"
	"handler-one/apps/gitlane/internal/git/gittest"
)

// ---- syntax highlighting ----

func kindsOf(l *language, line string) string {
	var out []string
	names := map[tokKind]string{tkKeyword: "kw", tkString: "str", tkComment: "com", tkNumber: "num"}
	for _, s := range l.tokens(line) {
		out = append(out, names[s.kind]+":"+line[s.start:s.end])
	}
	return strings.Join(out, " | ")
}

func TestLanguageFor(t *testing.T) {
	for file, want := range map[string]bool{
		"main.go": true, "a/b/App.TSX": true, "x.py": true, "run.sh": true, "Makefile": true, "q.SQL": true,
		"data.json": true, "ci.yml": true, "README.md": false, "image.png": false, "noext": false, "": false,
	} {
		if got := languageFor(file) != nil; got != want {
			t.Errorf("languageFor(%q) known = %v, want %v", file, got, want)
		}
	}
}

func TestTokens(t *testing.T) {
	goL, py, sh, cc, rs, sql, js := languageFor("a.go"), languageFor("a.py"), languageFor("a.sh"), languageFor("a.c"),
		languageFor("a.rs"), languageFor("a.sql"), languageFor("a.js")
	tests := []struct {
		name string
		l    *language
		line string
		want string
	}{
		{"go keyword and comment", goL, `func main() { // start`, `kw:func | com:// start`},
		{"go string with escape", goL, `x := "a \" b" + 42`, `str:"a \" b" | num:42`},
		{"go raw string", goL, "s := `a\\b` // c", "str:`a\\b` | com:// c"},
		{"keyword inside a word", goL, `format := funcs`, ``},
		{"number with dot and suffix", cc, `x = 3.14f + 0xFF;`, `num:3.14f | num:0xFF`},
		{"identifier with digits", goL, `a1 := b2`, ``},
		{"python comment and string", py, `x = "#not" # real`, `str:"#not" | com:# real`},
		{"python keywords", py, `if x is None: return True`, `kw:if | kw:is | kw:None | kw:return | kw:True`},
		{"shell dollar hash is no comment", sh, `echo ${#arr[@]} $#`, `kw:echo`},
		{"shell comment", sh, `cd /tmp # go`, `kw:cd | com:# go`},
		{"c include", cc, `#include <stdio.h>`, `kw:#include`},
		{"c block comment", cc, `int a; /* note */ int b;`, `kw:int | com:/* note */ | kw:int`},
		{"unclosed block comment", cc, `x = 1; /* open`, `num:1 | com:/* open`},
		{"star continuation line", cc, `   * more text here`, `com:   * more text here`},
		{"rust lifetime is no string", rs, `fn f<'a>(x: &'a str)`, `kw:fn`},
		{"rust char literal", rs, `let c = 'x';`, `kw:let | str:'x'`},
		{"sql keywords in any case", sql, `SELECT a FROM t -- all`, `kw:SELECT | kw:FROM | com:-- all`},
		{"js template string", js, "const s = `a${b}`;", "kw:const | str:`a${b}`"},
		{"unterminated string runs to the end", goL, `x := "abc`, `str:"abc`},
		{"empty line", goL, ``, ``},
		{"non-ascii text", goL, `s := "héllo" // ünï`, `str:"héllo" | com:// ünï`},
	}
	for _, tc := range tests {
		if got := kindsOf(tc.l, tc.line); got != tc.want {
			t.Errorf("%s: %q\n got  %s\n want %s", tc.name, tc.line, got, tc.want)
		}
	}
	if (*language)(nil).tokens("func") != nil {
		t.Error("a nil language has no tokens")
	}
	if got := goL.tokens(strings.Repeat("a", maxHighlightLine+1)); got != nil {
		t.Error("a very long line must stay plain")
	}
}

func TestTokenSpansAreOnRuneBoundaries(t *testing.T) {
	for _, line := range []string{`s := "héllo wörld" // ünï 日本語`, `x = 'é' + "日本" # ß`, "é1 func ñ"} {
		for _, name := range []string{"a.go", "a.py", "a.c", "a.sql"} {
			for _, s := range languageFor(name).tokens(line) {
				if s.start < 0 || s.end > len(line) || s.start >= s.end {
					t.Fatalf("%s %q: bad span %+v", name, line, s)
				}
				if !isRuneBoundary(line, s.start) || !isRuneBoundary(line, s.end) {
					t.Errorf("%s %q: span %+v cuts a character", name, line, s)
				}
			}
		}
	}
}

func isRuneBoundary(s string, i int) bool { return i == len(s) || s[i]&0xC0 != 0x80 }

// ---- word diff ----

func spanTexts(s string, spans []span) string {
	var out []string
	for _, sp := range spans {
		out = append(out, s[sp.start:sp.end])
	}
	return strings.Join(out, "|")
}

func TestWordSpans(t *testing.T) {
	tests := []struct {
		name, a, b string
		wantA      string
		wantB      string
	}{
		{"one word", "foo bar baz", "foo qux baz", "bar", "qux"},
		{"added word", "a b", "a x b", "", "x "},
		{"changed number", "count = 10;", "count = 25;", "10", "25"},
		{"punctuation", "f(a, b)", "f(a; b)", ",", ";"},
		{"whitespace only", "a  b", "a b", "  ", " "},
		{"two separate words", "one two three four", "one TWO three FOUR", "two|four", "TWO|FOUR"},
		{"unicode", "héllo wörld", "héllo wÖrld", "wörld", "wÖrld"},
		{"full replacement is not marked", "alpha beta", "gamma delta", "", ""},
		{"identical lines", "same", "same", "", ""},
		{"empty old", "", "x", "", ""},
	}
	for _, tc := range tests {
		oa, ob := wordSpans(tc.a, tc.b)
		if got := spanTexts(tc.a, oa); got != tc.wantA {
			t.Errorf("%s: old spans = %q, want %q", tc.name, got, tc.wantA)
		}
		if got := spanTexts(tc.b, ob); got != tc.wantB {
			t.Errorf("%s: new spans = %q, want %q", tc.name, got, tc.wantB)
		}
	}
}

func TestWordSpansLimits(t *testing.T) {
	long := strings.Repeat("a ", maxWordTokens)
	if oa, ob := wordSpans(long+"x", long+"y"); oa != nil || ob != nil {
		t.Error("a line with too many tokens must skip the word diff")
	}
	a, b := strings.Repeat("w ", 90), strings.Repeat("w ", 89)+"z "
	if len(splitWords(a))*len(splitWords(b)) <= maxWordCells {
		t.Fatal("the test line must exceed the cell limit")
	}
	if oa, ob := wordSpans(a, b); oa != nil || ob != nil {
		t.Error("the cell limit must skip the word diff")
	}
}

// ---- rendering ----

const goPatch = "diff --git a/main.go b/main.go\n" +
	"index 1..2 100644\n" +
	"--- a/main.go\n" +
	"+++ b/main.go\n" +
	"@@ -1,5 +1,5 @@ func main()\n" +
	" package main\n" +
	" \n" +
	"-\tx := compute(10, \"a\") // old\n" +
	"-\ty := 1\n" +
	"+\tx := compute(25, \"a\") // new\n" +
	"+\ty := 2\n" +
	" func main() {}\n" +
	"\\ No newline at end of file\n" +
	"diff --git a/README.md b/README.md\n" +
	"--- a/README.md\n" +
	"+++ b/README.md\n" +
	"@@ -1 +1 @@\n" +
	"-func old\n" +
	"+func new\n"

func themeWith(syntax, word bool) Theme {
	th := NewTheme(true)
	th.Syntax, th.WordDiff = syntax, word
	return th
}

func TestRenderDiffKeepsTextWhatEverTheOptions(t *testing.T) {
	plain := ansi.Strip(renderDiff(themeWith(false, false), goPatch, diffView{hl: -1}))
	for _, o := range [][2]bool{{true, false}, {false, true}, {true, true}} {
		got := ansi.Strip(renderDiff(themeWith(o[0], o[1]), goPatch, diffView{hl: -1}))
		if got != plain {
			t.Errorf("syntax=%v word=%v changed the text:\n%s\nwant\n%s", o[0], o[1], got, plain)
		}
	}
	for _, want := range []string{"-    x := compute(10", "+    x := compute(25", " package main", "diff --git a/README.md"} {
		if !strings.Contains(plain, want) {
			t.Errorf("rendered diff misses %q\n%s", want, plain)
		}
	}
}

func TestRenderDiffOptionsChangeTheColors(t *testing.T) {
	off := renderDiff(themeWith(false, false), goPatch, diffView{hl: -1})
	syn := renderDiff(themeWith(true, false), goPatch, diffView{hl: -1})
	word := renderDiff(themeWith(false, true), goPatch, diffView{hl: -1})
	if syn == off {
		t.Error("syntax colors must change the output")
	}
	if word == off {
		t.Error("word marks must change the output")
	}
	if renderDiff(themeWith(true, true), goPatch, diffView{hl: -1}) == syn {
		t.Error("word marks must add to syntax colors")
	}
	marked := renderDiff(themeWith(false, false), goPatch, diffView{hl: -1, marks: map[int]bool{8: true}})
	if marked == off {
		t.Error("a marked line must look different")
	}
	cursor := renderDiff(themeWith(false, false), goPatch, diffView{hl: 9})
	if cursor == off || ansi.Strip(cursor) != ansi.Strip(off) {
		t.Error("the cursor line must change the style only")
	}
}

func TestSyntaxFollowsTheFileOfEachSection(t *testing.T) {
	// The Markdown section has the same words, but no language: it must stay plain.
	th := themeWith(true, false)
	out := renderDiff(th, goPatch, diffView{hl: -1})
	lines := strings.Split(out, "\n")
	var goLine, mdLine string
	for _, l := range lines {
		s := ansi.Strip(l)
		if strings.HasPrefix(s, "-func old") {
			mdLine = l
		}
		if strings.HasPrefix(s, " func main()") {
			goLine = l
		}
	}
	if goLine == "" || mdLine == "" {
		t.Fatalf("lines not found:\n%s", ansi.Strip(out))
	}
	plainMD := renderDiff(themeWith(false, false), "diff --git a/README.md b/README.md\n+++ b/README.md\n@@ -1 +1 @@\n-func old\n", diffView{hl: -1})
	if !strings.Contains(plainMD, strings.Split(mdLine, "func")[0]) {
		t.Log("markdown line:", mdLine)
	}
	if strings.Count(mdLine, "\x1b[") > strings.Count(plainMD, "\x1b[") {
		t.Errorf("a Markdown file must not get syntax colors: %q", mdLine)
	}
	if strings.Count(goLine, "\x1b[") < 2 {
		t.Errorf("a Go context line must get syntax colors: %q", goLine)
	}
}

func TestSideBySideKeepsTextWhatEverTheOptions(t *testing.T) {
	for _, w := range []int{60, 100, 160} {
		plain := ansi.Strip(styleSideBySide(themeWith(false, false), goPatch, w))
		for _, o := range [][2]bool{{true, false}, {false, true}, {true, true}} {
			out := styleSideBySide(themeWith(o[0], o[1]), goPatch, w)
			if got := ansi.Strip(out); got != plain {
				t.Errorf("width %d syntax=%v word=%v changed the text:\n%s\nwant\n%s", w, o[0], o[1], got, plain)
			}
			for _, l := range strings.Split(out, "\n") {
				if ansi.StringWidth(l) > w {
					t.Errorf("width %d: line is %d cells wide: %q", w, ansi.StringWidth(l), ansi.Strip(l))
				}
			}
		}
	}
	rows := sideBySideRows(goPatch, "    ", true)
	marked := 0
	for _, r := range rows {
		if len(r.lspans) > 0 && len(r.rspans) > 0 {
			marked++
		}
	}
	if marked < 2 {
		t.Errorf("the changed rows must carry word spans, got %d", marked)
	}
	for _, r := range sideBySideRows(goPatch, "    ", false) {
		if r.lspans != nil || r.rspans != nil {
			t.Fatal("no word spans without the option")
		}
	}
}

func TestSyntaxAndWordSettingsReachTheTheme(t *testing.T) {
	a := newHistApp(t, twoBranchRepo(t))
	cfg := config.Default()
	cfg.View.Syntax, cfg.View.WordDiff = false, false
	if err := a.ApplyConfig(cfg); err != nil {
		t.Fatal(err)
	}
	if a.theme.Syntax || a.theme.WordDiff {
		t.Fatal("the theme must follow the configuration")
	}
	names := strings.Join(ColorNames(), " ")
	for _, n := range []string{"syntax_keyword", "syntax_string", "syntax_comment", "syntax_number"} {
		if !strings.Contains(names, n) {
			t.Errorf("color name %q is missing", n)
		}
	}
	cfg.Colors = map[string]config.ColorValue{"syntax_keyword": {Light: "#112233", Dark: "#445566"}}
	cfg.View.Syntax = true
	if err := a.ApplyConfig(cfg); err != nil || !a.theme.Syntax {
		t.Fatalf("ApplyConfig: %v", err)
	}
	labels := ""
	for _, s := range settingItems() {
		labels += s.label + "|"
	}
	for _, want := range []string{"Syntax colors in diffs", "Mark changed words in diffs", "Ignore white space in diffs at start"} {
		if !strings.Contains(labels, want) {
			t.Errorf("the settings view misses %q", want)
		}
	}
}

// ---- ignore white space ----

func wsRepo(t *testing.T) *gittest.Repo {
	g := gittest.New(t)
	g.Write("a.txt", "one\n  two\nthree\n")
	g.Commit("init")
	g.Write("a.txt", "one\n\ttwo \nthree changed\n")
	g.Commit("whitespace and a real change")
	return g
}

func TestIgnoreWhitespaceInHistoryView(t *testing.T) {
	a := newHistApp(t, wsRepo(t))
	if !strings.Contains(a.diffRaw, "+\ttwo ") {
		t.Fatalf("the diff must show the white space change:\n%s", a.diffRaw)
	}
	press(a, "i")
	if !a.ignoreWS || !strings.Contains(a.status, "Ignore white space: on") {
		t.Fatalf("ignoreWS %v, status %q", a.ignoreWS, a.status)
	}
	if strings.Contains(a.diffRaw, "+\ttwo") || !strings.Contains(a.diffRaw, "+three changed") {
		t.Fatalf("the diff must hide the white space change only:\n%s", a.diffRaw)
	}
	press(a, "i")
	if a.ignoreWS || !strings.Contains(a.diffRaw, "+\ttwo ") {
		t.Fatalf("off again: ignoreWS %v\n%s", a.ignoreWS, a.diffRaw)
	}
}

func TestIgnoreWhitespaceInScreensAndCompare(t *testing.T) {
	g := wsRepo(t)
	a := newHistApp(t, g)
	// Compare view: row 0 is the whole diff.
	a.focus = paneCommits
	press(a, "=")
	press(a, "down")
	press(a, "=")
	if a.screen == nil || a.screen.kind != screenCompare {
		t.Fatalf("compare screen expected: %+v", a.screen)
	}
	if out := view(a); !strings.Contains(out, "two") {
		t.Fatalf("the preview must show the change\n%s", out)
	}
	press(a, "i")
	if !a.ignoreWS || a.screen == nil {
		t.Fatalf("the toggle must work inside a screen: ignoreWS %v", a.ignoreWS)
	}
	drain(a, a.schedulePreview())
	if out := view(a); strings.Contains(out, "+\ttwo") || !strings.Contains(out, "three changed") {
		t.Fatalf("the preview must ignore white space\n%s", out)
	}
}

func TestIgnoreWhitespaceStopsHunkStaging(t *testing.T) {
	g := gittest.New(t)
	g.Write("a.txt", "one\ntwo\n")
	g.Commit("init")
	g.Write("a.txt", "one\n  two \n")
	a := newWorkApp(t, g)
	if len(a.work.patch.Hunks) != 1 {
		t.Fatalf("hunks = %d", len(a.work.patch.Hunks))
	}
	press(a, "i")
	if !strings.Contains(a.status, "Hunk and line staging need it off") {
		t.Fatalf("status = %q", a.status)
	}
	if a.work.hunkOps() {
		t.Fatal("hunk operations must be off")
	}
	if out := view(a); !strings.Contains(out, "ignore space") {
		t.Fatalf("the diff title must tell\n%s", out)
	}
	press(a, "tab")
	press(a, "tab")
	press(a, "tab") // focus the diff pane
	press(a, "S")
	if !strings.Contains(a.status, "ignore white space") || strings.TrimSpace(g.Git("diff", "--cached", "--name-only")) != "" {
		t.Fatalf("status %q: nothing may be staged", a.status)
	}
	press(a, "ctrl+l")
	if a.work.lineMode || !strings.Contains(a.status, "ignore white space") {
		t.Fatalf("line mode must refuse: status %q", a.status)
	}
	press(a, "i")
	if !a.work.hunkOps() {
		t.Fatal("hunk operations must come back")
	}
}

func TestIgnoreWhitespaceConfigStart(t *testing.T) {
	a := newHistApp(t, wsRepo(t))
	cfg := config.Default()
	cfg.View.IgnoreWhitespace = true
	if err := a.ApplyConfig(cfg); err != nil || !a.ignoreWS {
		t.Fatalf("the setting must turn it on: %v %v", err, a.ignoreWS)
	}
	press(a, "i") // runtime toggle: off
	cfg.Pinned = map[string][]string{"/x": {"refs/heads/main"}}
	if err := a.ApplyConfig(cfg); err != nil || a.ignoreWS {
		t.Fatalf("an unrelated change must keep the toggle: %v %v", err, a.ignoreWS)
	}
	cfg.View.IgnoreWhitespace = false
	if err := a.ApplyConfig(cfg); err != nil || a.ignoreWS {
		t.Fatalf("setting off: %v %v", err, a.ignoreWS)
	}
}

// ---- line staging ----

func lineApp(t *testing.T) (*gittest.Repo, *App) {
	g := gittest.New(t)
	g.Write("f.txt", "l1\nl2\nl3\nl4\nl5\nl6\nl7\nl8\nl9\nl10\nl11\nl12\nl13\nl14\nl15\nl16\nl17\nl18\nl19\nl20\n")
	g.Commit("init")
	// l2 -> L2, new line after l5, l8 deleted (first hunk); l18 -> L18 (second hunk, far away).
	g.Write("f.txt", "l1\nL2\nl3\nl4\nl5\nNEW\nl6\nl7\nl9\nl10\nl11\nl12\nl13\nl14\nl15\nl16\nl17\nL18\nl19\nl20\n")
	return g, newWorkApp(t, g)
}

func indexOf(g *gittest.Repo) string {
	return strings.Join(strings.Fields(g.Git("show", ":f.txt")), ",")
}

func TestLineModeStagesSelectedLines(t *testing.T) {
	g, a := lineApp(t)
	if len(a.work.patch.Hunks) != 2 || len(a.work.changed) != 6 {
		t.Fatalf("hunks %d, changed lines %d", len(a.work.patch.Hunks), len(a.work.changed))
	}
	press(a, "ctrl+l")
	w := &a.work
	if !w.lineMode || w.focus != wDiff || !strings.Contains(a.status, "Line mode") {
		t.Fatalf("line mode expected: mode %v focus %v status %q", w.lineMode, w.focus, a.status)
	}
	if out := view(a); !strings.Contains(out, "LINE MODE") {
		t.Fatalf("the diff title must tell\n%s", out)
	}
	press(a, "down") // -l2 -> +L2
	press(a, "space")
	if len(w.lineSel) != 1 || !strings.Contains(view(a), "1 selected") {
		t.Fatalf("one line must be selected: %v", w.lineSel)
	}
	press(a, "enter")
	if w.lineMode {
		t.Fatal("line mode must end after staging")
	}
	if got := indexOf(g); !strings.HasPrefix(got, "l1,l2,L2,l3") {
		t.Fatalf("index = %s", got)
	}
	if !strings.Contains(g.Git("diff", "--name-only"), "f.txt") {
		t.Fatal("the rest of the change must stay unstaged")
	}
	if len(w.patch.Hunks) == 0 || len(w.changed) != 5 {
		t.Fatalf("the diff must refresh: hunks %d, changed %d", len(w.patch.Hunks), len(w.changed))
	}
}

func TestLineModeStagesCurrentLineWithoutSelection(t *testing.T) {
	g, a := lineApp(t)
	press(a, "ctrl+l")
	press(a, "down")
	press(a, "down") // +NEW
	press(a, "enter")
	if got := indexOf(g); got != "l1,l2,l3,l4,l5,NEW,l6,l7,l8,l9,l10,l11,l12,l13,l14,l15,l16,l17,l18,l19,l20" {
		t.Fatalf("index = %s", got)
	}
	if !strings.Contains(a.status, "stage 1 line(s): done") {
		t.Fatalf("status = %q", a.status)
	}
}

func TestLineModeHunkSelectionAndNavigation(t *testing.T) {
	g, a := lineApp(t)
	w := &a.work
	press(a, "ctrl+l")
	press(a, "S") // select every line of the first hunk
	if len(w.lineSel) != 4 {
		t.Fatalf("selected = %d, want the 4 lines of hunk 1", len(w.lineSel))
	}
	press(a, "S") // toggles off
	if len(w.lineSel) != 0 {
		t.Fatalf("selected = %d", len(w.lineSel))
	}
	press(a, "n") // next hunk
	if w.hunkOfLine(w.curLine()) != 1 {
		t.Fatalf("cursor must be in hunk 2, line %d", w.curLine())
	}
	press(a, "S")
	press(a, "N")
	if w.hunkOfLine(w.curLine()) != 0 || len(w.lineSel) != 2 {
		t.Fatalf("cursor in hunk %d, selected %d", w.hunkOfLine(w.curLine()), len(w.lineSel))
	}
	press(a, "enter") // stages only the lines of hunk 2
	if got := indexOf(g); !strings.Contains(got, "L18") || strings.Contains(got, "L2,") || strings.Contains(got, "NEW") {
		t.Fatalf("index = %s", got)
	}
}

func TestLineModeEscStaysInChanges(t *testing.T) {
	_, a := lineApp(t)
	press(a, "ctrl+l")
	press(a, "esc")
	if a.work.lineMode || a.mode != modeChanges {
		t.Fatalf("esc must leave only the line mode: lineMode %v, mode %v", a.work.lineMode, a.mode)
	}
	press(a, "ctrl+l")
	press(a, "ctrl+l") // the key toggles
	if a.work.lineMode {
		t.Fatal("ctrl+l must leave the line mode")
	}
	press(a, "ctrl+l")
	press(a, "tab") // another pane
	if a.work.lineMode {
		t.Fatal("changing the pane must end the line mode")
	}
	press(a, "ctrl+l")
	if !a.work.lineMode {
		t.Fatal("line mode must start again")
	}
}

func TestLineModeUnstagesLinesOfStagedDiff(t *testing.T) {
	g, a := lineApp(t)
	press(a, "A") // stage all
	if len(a.work.staged) != 1 {
		t.Fatalf("staged = %+v", a.work.staged)
	}
	press(a, "tab") // staged list
	if a.work.focus != wStaged {
		t.Fatalf("focus = %v", a.work.focus)
	}
	drain(a, a.syncWorkDiff())
	press(a, "ctrl+l")
	if !a.work.lineMode || !strings.Contains(a.status, "enter unstage") {
		t.Fatalf("line mode on the staged diff expected: %q", a.status)
	}
	press(a, "n") // second hunk: -l18 +L18
	press(a, "S")
	press(a, "enter")
	if got := indexOf(g); strings.Contains(got, "L18") || !strings.Contains(got, "L2") || !strings.Contains(got, "NEW") {
		t.Fatalf("index = %s", got)
	}
	if !strings.Contains(a.status, "unstage 2 line(s)") {
		t.Fatalf("status = %q", a.status)
	}
}

func TestLineModeNotForStashOrUntracked(t *testing.T) {
	g := gittest.New(t)
	g.Write("a.txt", "a\n")
	g.Commit("init")
	g.Write("new.txt", "x\ny\n")
	a := newWorkApp(t, g)
	press(a, "ctrl+l")
	if a.work.lineMode || !strings.Contains(a.status, "New file") {
		t.Fatalf("untracked: lineMode %v, status %q", a.work.lineMode, a.status)
	}
	clean := gittest.New(t)
	clean.Write("a.txt", "a\n")
	clean.Commit("init")
	b := newWorkApp(t, clean)
	press(b, "ctrl+l")
	if b.work.lineMode || !strings.Contains(b.status, "No changed lines") {
		t.Fatalf("clean tree: status %q", b.status)
	}
}

func TestLineModeDropsWhenTheFileChanges(t *testing.T) {
	g, a := lineApp(t)
	press(a, "ctrl+l")
	press(a, "space")
	g.Write("f.txt", "l1\nX\nl3\n")
	drain(a, a.refreshWork())
	if a.work.lineMode || len(a.work.lineSel) != 0 {
		t.Fatalf("a changed patch must end the line mode: %v %v", a.work.lineMode, a.work.lineSel)
	}
}

func TestLineStagingBindingsInHelpAndPalette(t *testing.T) {
	keys := config.DefaultKeys()
	help := keys.FullHelp()
	palette := keys.PaletteItems()
	for _, b := range []config.Binding{keys.IgnoreSpace, keys.StageLines, keys.EditResult} {
		found := false
		for _, h := range help {
			found = found || h.Help == b.Help
		}
		if !found {
			t.Errorf("%q is not in the help view", b.Help)
		}
	}
	for _, b := range []config.Binding{keys.IgnoreSpace, keys.StageLines} {
		found := false
		for _, p := range palette {
			found = found || p.Help == b.Help
		}
		if !found {
			t.Errorf("%q is not in the palette", b.Help)
		}
		if km, ok := keyMsg(b.Keys[0]); !ok || km.String() != b.Keys[0] {
			t.Errorf("the palette cannot send %q", b.Keys[0])
		}
	}
	for _, p := range palette {
		if p.Help == keys.EditResult.Help {
			t.Error("a screen key must not be in the palette")
		}
	}
}

// ---- inline merge tool ----

func conflictApp(t *testing.T) (*gittest.Repo, *App) {
	g := gittest.New(t)
	g.Write("a.txt", "top\nmiddle\nb1\nb2\nb3\nb4\nb5\nb6\nlast\n")
	g.Commit("base")
	g.Git("switch", "-q", "-c", "other")
	g.Write("a.txt", "top\nOTHER\nb1\nb2\nb3\nb4\nb5\nb6\nOTHER LAST\n")
	g.Commit("other change")
	g.Git("switch", "-q", "main")
	g.Write("a.txt", "top\nMAIN\nb1\nb2\nb3\nb4\nb5\nb6\nMAIN LAST\n")
	g.Commit("main change")
	a := newHistApp(t, g)
	selectRef(t, a, "other")
	press(a, "m")
	press(a, "y")
	if a.modal == nil || !strings.Contains(a.modal.title, "Conflicts") {
		t.Fatalf("conflict dialog expected: %+v", a.modal)
	}
	press(a, "x")
	drain(a, a.openConflict("a.txt"))
	if a.screen == nil || a.screen.kind != screenConflict || len(a.screen.blocks) != 2 {
		t.Fatalf("conflict screen with two conflicts expected")
	}
	return g, a
}

func TestEditConflictResultByHand(t *testing.T) {
	g, a := conflictApp(t)
	press(a, "m")
	if a.modal == nil || a.modal.kind != modalEdit || !strings.Contains(a.modal.title, "Edit conflict 1 of 2") {
		t.Fatalf("edit dialog expected: %+v", a.modal)
	}
	if got := a.modal.area.Value(); got != "MAIN\nOTHER\n" {
		t.Fatalf("the editor must start with both sides, got %q", got)
	}
	if out := view(a); !strings.Contains(out, "ctrl+s: use this text") {
		t.Fatalf("the dialog must show its keys\n%s", out)
	}
	a.modal.area.SetValue("MAIN and OTHER merged\nsecond line")
	press(a, "ctrl+s")
	s := a.screen
	if a.modal != nil || s == nil || s.choices[0] != git.ChooseCustom || s.list.cursor != 1 {
		t.Fatalf("the text must be kept and the cursor must move on: modal %+v, choices %v, cursor %d", a.modal, s.choices, s.list.cursor)
	}
	if got := strings.ReplaceAll(s.custom[0], "\r\n", "\n"); got != "MAIN and OTHER merged\nsecond line\n" {
		t.Fatalf("custom text = %q", got)
	}
	press(a, "up") // back to conflict 1
	out := view(a)
	for _, want := range []string{"result: edited by hand", "MAIN and OTHER merged", "second line"} {
		if !strings.Contains(out, want) {
			t.Errorf("view misses %q\n%s", want, out)
		}
	}
	press(a, "enter") // conflict 2 still has no choice
	if a.screen == nil || !strings.Contains(a.status, "no choice") {
		t.Fatalf("status = %q", a.status)
	}
	press(a, "down")
	press(a, "t")
	press(a, "enter")
	if a.screen != nil {
		t.Fatalf("the screen must close, status %q", a.status)
	}
	data, _ := os.ReadFile(filepath.Join(g.Dir, "a.txt"))
	got := strings.ReplaceAll(string(data), "\r\n", "\n")
	if got != "top\nMAIN and OTHER merged\nsecond line\nb1\nb2\nb3\nb4\nb5\nb6\nOTHER LAST\n" {
		t.Fatalf("a.txt = %q", got)
	}
	if out := g.Git("diff", "--name-only", "--diff-filter=U"); strings.TrimSpace(out) != "" {
		t.Fatalf("the file must be staged: %q", out)
	}
}

func TestEditConflictStartsFromTheChosenSideAndCanBeEmpty(t *testing.T) {
	g, a := conflictApp(t)
	press(a, "t") // theirs for conflict 1 (moves to conflict 2)
	press(a, "up")
	press(a, "m")
	if got := a.modal.area.Value(); got != "OTHER\n" {
		t.Fatalf("the editor must start with the chosen side, got %q", got)
	}
	a.modal.area.SetValue("")
	press(a, "ctrl+s")
	if got := a.screen.custom[0]; got != "" || a.screen.choices[0] != git.ChooseCustom {
		t.Fatalf("an empty text must be kept: %q %v", got, a.screen.choices[0])
	}
	press(a, "up")
	if out := view(a); !strings.Contains(out, "the conflict is removed") {
		t.Fatalf("the view must explain an empty result\n%s", out)
	}
	press(a, "down")
	press(a, "o")
	press(a, "enter")
	data, _ := os.ReadFile(filepath.Join(g.Dir, "a.txt"))
	if got := strings.ReplaceAll(string(data), "\r\n", "\n"); got != "top\nb1\nb2\nb3\nb4\nb5\nb6\nMAIN LAST\n" {
		t.Fatalf("a.txt = %q", got)
	}
}

func TestEditConflictCancelKeepsChoice(t *testing.T) {
	_, a := conflictApp(t)
	press(a, "b")
	press(a, "up")
	press(a, "m")
	a.modal.area.SetValue("something else")
	press(a, "esc")
	if a.modal != nil || a.screen == nil || a.screen.choices[0] != git.ChooseBoth {
		t.Fatalf("esc must keep the earlier choice: %+v", a.screen.choices)
	}
}

func TestEditConflictTypingGoesToTheEditor(t *testing.T) {
	_, a := conflictApp(t)
	press(a, "m")
	a.modal.area.SetValue("")
	typeText(a, "ab m")
	if got := a.modal.area.Value(); got != "ab m" {
		t.Fatalf("the editor must take all keys, got %q", got)
	}
	press(a, "esc")
}
