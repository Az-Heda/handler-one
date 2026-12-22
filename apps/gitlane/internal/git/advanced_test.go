package git

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"handler-one/apps/gitlane/internal/git/gittest"
)

func subjects(t *testing.T, g *gittest.Repo) []string {
	t.Helper()
	return strings.Fields(strings.ReplaceAll(g.Git("log", "--format=%s"), "\n", " "))
}

// featureRepo has main with m1 and feature with f1, f2, f3 on top of it.
func featureRepo(t *testing.T) (*gittest.Repo, *Repo) {
	g := gittest.New(t)
	g.Write("base.txt", "base\n")
	g.Commit("m1")
	g.Git("switch", "-q", "-c", "feature")
	for _, n := range []string{"f1", "f2", "f3"} {
		g.Write(n+".txt", n+"\n")
		g.Commit(n)
	}
	return g, open(t, g)
}

func TestRebaseOntoBranch(t *testing.T) {
	g, r := featureRepo(t)
	g.Git("switch", "-q", "main")
	g.Write("m2.txt", "m2\n")
	g.Commit("m2")
	g.Git("switch", "-q", "feature")
	if err := r.Rebase(context.Background(), "main"); err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(subjects(t, g), " "); got != "f3 f2 f1 m2 m1" {
		t.Fatalf("log = %q", got)
	}
}

func TestRebaseConflictContinueAndAbort(t *testing.T) {
	g := gittest.New(t)
	g.Write("a.txt", "one\n")
	g.Commit("base")
	g.Git("switch", "-q", "-c", "feature")
	g.Write("a.txt", "feature\n")
	g.Commit("feature change")
	g.Git("switch", "-q", "main")
	g.Write("a.txt", "main\n")
	g.Commit("main change")
	g.Git("switch", "-q", "feature")
	r := open(t, g)
	ctx := context.Background()

	err := r.Rebase(ctx, "main")
	var ce *ConflictError
	if !errors.As(err, &ce) || ce.Op != "rebase" {
		t.Fatalf("err = %v, want rebase ConflictError", err)
	}
	if r.InProgress() != "rebase" {
		t.Fatalf("InProgress = %q", r.InProgress())
	}
	if err := r.Abort(ctx); err != nil {
		t.Fatal(err)
	}
	if r.InProgress() != "" {
		t.Fatal("rebase still in progress after abort")
	}

	if err := r.Rebase(ctx, "main"); err == nil {
		t.Fatal("want conflict")
	}
	segs, err := r.ReadConflicts("a.txt")
	if err != nil || CountConflicts(segs) != 1 {
		t.Fatalf("segs = %v, err = %v", segs, err)
	}
	text, err := ResolveConflicts(segs, []Choice{ChooseBoth})
	if err != nil {
		t.Fatal(err)
	}
	if err := r.ResolveFile(ctx, "a.txt", text); err != nil {
		t.Fatal(err)
	}
	if err := r.Continue(ctx); err != nil {
		t.Fatal(err)
	}
	if r.InProgress() != "" {
		t.Fatal("rebase still in progress after continue")
	}
	data, _ := os.ReadFile(filepath.Join(g.Dir, "a.txt"))
	if strings.ReplaceAll(string(data), "\r\n", "\n") != "main\nfeature\n" {
		t.Fatalf("a.txt = %q", data)
	}
}

func TestInteractiveRebase(t *testing.T) {
	g, r := featureRepo(t)
	ctx := context.Background()
	items, err := r.RebaseTodo(ctx, "main")
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 3 || items[0].Subject != "f1" || items[2].Subject != "f3" {
		t.Fatalf("items = %+v", items)
	}
	// Order: f3, f1 (squash into f3), f2 dropped.
	items = []TodoItem{
		{ActionPick, items[2].Hash, "f3"},
		{ActionSquash, items[0].Hash, "f1"},
		{ActionDrop, items[1].Hash, "f2"},
	}
	if err := r.InteractiveRebase(ctx, "main", items); err != nil {
		t.Fatal(err)
	}
	if got := subjects(t, g); len(got) != 2 || got[1] != "m1" {
		t.Fatalf("log = %q", got)
	}
	if _, err := os.Stat(filepath.Join(g.Dir, "f2.txt")); err == nil {
		t.Fatal("f2.txt exists: the commit was not dropped")
	}
	for _, f := range []string{"f1.txt", "f3.txt"} {
		if _, err := os.Stat(filepath.Join(g.Dir, f)); err != nil {
			t.Fatalf("%s is missing", f)
		}
	}
}

func TestInteractiveRebaseEdit(t *testing.T) {
	g, r := featureRepo(t)
	ctx := context.Background()
	items, _ := r.RebaseTodo(ctx, "main")
	items[1].Action = ActionEdit
	if err := r.InteractiveRebase(ctx, "main", items); err != nil {
		t.Fatal(err)
	}
	if r.InProgress() != "rebase" {
		t.Fatalf("InProgress = %q, want rebase (stopped at edit)", r.InProgress())
	}
	g.Write("extra.txt", "x\n")
	g.Git("add", "-A")
	g.Git("commit", "-q", "--amend", "--no-edit")
	if err := r.Continue(ctx); err != nil {
		t.Fatal(err)
	}
	if r.InProgress() != "" {
		t.Fatal("rebase not finished")
	}
	if _, err := os.Stat(filepath.Join(g.Dir, "extra.txt")); err != nil {
		t.Fatal("extra.txt is missing")
	}
}

func TestRebaseTodoRefusesMerge(t *testing.T) {
	g := gittest.New(t)
	g.Write("a", "1\n")
	g.Commit("base")
	g.Git("switch", "-q", "-c", "side")
	g.Write("b", "1\n")
	g.Commit("side")
	g.Git("switch", "-q", "main")
	g.Write("c", "1\n")
	g.Commit("main2")
	g.Git("merge", "-q", "--no-ff", "-m", "merge side", "side")
	r := open(t, g)
	base := strings.TrimSpace(g.Git("rev-list", "--max-parents=0", "HEAD"))
	if _, err := r.RebaseTodo(context.Background(), base); err == nil || !strings.Contains(err.Error(), "merge") {
		t.Fatalf("err = %v", err)
	}
}

func TestValidateTodo(t *testing.T) {
	tests := []struct {
		name  string
		items []TodoItem
		ok    bool
	}{
		{"pick", []TodoItem{{Action: "pick"}}, true},
		{"squash first", []TodoItem{{Action: "squash"}, {Action: "pick"}}, false},
		{"drop then squash", []TodoItem{{Action: "drop"}, {Action: "fixup"}}, false},
		{"pick fixup", []TodoItem{{Action: "pick"}, {Action: "fixup"}}, true},
		{"unknown", []TodoItem{{Action: "x"}}, false},
	}
	for _, tt := range tests {
		if err := ValidateTodo(tt.items); (err == nil) != tt.ok {
			t.Errorf("%s: err = %v", tt.name, err)
		}
	}
}

func TestReset(t *testing.T) {
	g := gittest.New(t)
	g.Write("a.txt", "1\n")
	g.Commit("c1")
	first := strings.TrimSpace(g.Git("rev-parse", "HEAD"))
	g.Write("a.txt", "2\n")
	g.Commit("c2")
	r := open(t, g)
	ctx := context.Background()

	if err := r.Reset(ctx, first, "soft"); err != nil {
		t.Fatal(err)
	}
	if got := strings.TrimSpace(g.Git("status", "--porcelain")); !strings.HasPrefix(got, "M ") {
		t.Fatalf("soft: status = %q", got)
	}
	g.Commit("c2 again")
	if err := r.Reset(ctx, first, "mixed"); err != nil {
		t.Fatal(err)
	}
	if got := strings.TrimRight(g.Git("status", "--porcelain"), "\r\n"); !strings.HasPrefix(got, " M") {
		t.Fatalf("mixed: status = %q", got)
	}
	g.Git("add", "-A")
	g.Commit("c2 third")
	if err := r.Reset(ctx, first, "hard"); err != nil {
		t.Fatal(err)
	}
	if got := strings.TrimSpace(g.Git("status", "--porcelain")); got != "" {
		t.Fatalf("hard: status = %q", got)
	}
	if err := r.Reset(ctx, first, "bogus"); err == nil {
		t.Fatal("want error for unknown mode")
	}
}

func TestReflogRecovery(t *testing.T) {
	g := gittest.New(t)
	g.Write("a.txt", "1\n")
	g.Commit("c1")
	g.Write("a.txt", "2\n")
	g.Commit("c2")
	lost := strings.TrimSpace(g.Git("rev-parse", "HEAD"))
	g.Git("reset", "-q", "--hard", "HEAD~1")
	r := open(t, g)
	entries, err := r.Reflog(context.Background(), 20)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) < 3 || entries[0].Selector != "HEAD@{0}" || !strings.Contains(entries[0].Message, "reset") {
		t.Fatalf("entries = %+v", entries)
	}
	found := false
	for _, e := range entries {
		if e.Hash == lost {
			found = true
		}
	}
	if !found {
		t.Fatal("the lost commit is not in the reflog")
	}
}

func TestParseBlame(t *testing.T) {
	h1 := strings.Repeat("a", 40)
	h2 := strings.Repeat("b", 40)
	in := h1 + " 1 1 2\nauthor Ann\nauthor-mail <a@x>\nauthor-time 1700000000\nsummary first\nfilename f\n\tline one\n" +
		h1 + " 2 2\n\tline two\r\n" +
		h2 + " 1 3 1\nauthor Bob\nauthor-time 1700000100\nsummary second\nfilename f\n\tline three\n"
	lines, err := parseBlame([]byte(in))
	if err != nil {
		t.Fatal(err)
	}
	if len(lines) != 3 {
		t.Fatalf("lines = %+v", lines)
	}
	if lines[1].Author != "Ann" || lines[1].Summary != "first" || lines[1].Text != "line two" || lines[1].Line != 2 {
		t.Fatalf("line 2 = %+v", lines[1])
	}
	if lines[2].Author != "Bob" || lines[2].Line != 3 || lines[2].Hash != h2 {
		t.Fatalf("line 3 = %+v", lines[2])
	}
}

func TestFileLogAndBlame(t *testing.T) {
	g := gittest.New(t)
	g.Write("a.txt", "one\n")
	g.Commit("add a")
	g.Write("b.txt", "other\n")
	g.Commit("add b")
	g.Git("mv", "a.txt", "c.txt")
	g.Git("commit", "-q", "-m", "rename a to c")
	g.Write("c.txt", "one\ntwo\n")
	g.Commit("edit c")
	r := open(t, g)
	ctx := context.Background()
	cs, err := r.FileLog(ctx, "c.txt", 50)
	if err != nil {
		t.Fatal(err)
	}
	var subj []string
	for _, c := range cs {
		subj = append(subj, c.Subject)
	}
	if got := strings.Join(subj, "|"); got != "edit c|rename a to c|add a" {
		t.Fatalf("file log = %q", got)
	}
	bl, err := r.Blame(ctx, "", "c.txt")
	if err != nil {
		t.Fatal(err)
	}
	if len(bl) != 2 || bl[0].Summary != "add a" || bl[1].Summary != "edit c" || bl[1].Text != "two" {
		t.Fatalf("blame = %+v", bl)
	}
}

func TestSearch(t *testing.T) {
	g := gittest.New(t)
	g.Write("a.txt", "alpha\n")
	g.Commit("Fix the Parser bug")
	g.Write("a.txt", "alpha\nneedle_token\n")
	g.Git("add", "-A")
	g.Git("commit", "-q", "-m", "tweak", "--author=Zed Writer <zed@example.com>")
	r := open(t, g)
	ctx := context.Background()
	tests := []struct {
		kind SearchKind
		text string
		want string
	}{
		{SearchMessage, "parser", "Fix the Parser bug"},
		{SearchAuthor, "zed", "tweak"},
		{SearchAuthor, "zed@example", "tweak"},
		{SearchContent, "needle_token", "tweak"},
		{SearchMessage, "no such text", ""},
		{SearchMessage, "a.*b[", ""}, // regex characters are literal
	}
	for _, tt := range tests {
		cs, err := r.Search(ctx, tt.kind, tt.text, 50)
		if err != nil {
			t.Fatalf("%v %q: %v", tt.kind, tt.text, err)
		}
		got := ""
		if len(cs) > 0 {
			got = cs[0].Subject
		}
		if want := tt.want; got != want || (want != "" && len(cs) != 1) {
			t.Errorf("%v %q: got %+v", tt.kind, tt.text, cs)
		}
	}
}

func TestParseSubmodules(t *testing.T) {
	h := strings.Repeat("c", 40)
	in := " " + h + " libs/a (v1.0)\n-" + h + " libs/b c\n+" + h + " libs/with space (heads/main)\nU" + h + " x (z)\n"
	got := parseSubmodules([]byte(in))
	want := []Submodule{
		{"libs/a", h, "v1.0", "ok"},
		{"libs/b c", h, "", "not initialized"},
		{"libs/with space", h, "heads/main", "modified"},
		{"x", h, "z", "conflict"},
	}
	if len(got) != len(want) {
		t.Fatalf("got %+v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("%d: got %+v want %+v", i, got[i], want[i])
		}
	}
}

func TestParseConflicts(t *testing.T) {
	text := "top\r\n<<<<<<< HEAD\r\nours1\r\nours2\r\n=======\r\ntheirs1\r\n>>>>>>> feature\r\nmid\r\n" +
		"<<<<<<< HEAD\nA\n||||||| base\nB\n=======\nC\n>>>>>>> feature\nend"
	segs := ParseConflicts(text)
	if CountConflicts(segs) != 2 {
		t.Fatalf("segs = %+v", segs)
	}
	b := segs[1].Conflict
	if b.OursLabel != "HEAD" || b.TheirsLabel != "feature" || len(b.Ours) != 2 || len(b.Theirs) != 1 {
		t.Fatalf("block = %+v", b)
	}
	if got := segs[3].Conflict.Base; len(got) != 1 || got[0] != "B\n" {
		t.Fatalf("base = %q", got)
	}
	tests := []struct {
		choices []Choice
		want    string
	}{
		{[]Choice{ChooseOurs, ChooseTheirs}, "top\r\nours1\r\nours2\r\nmid\r\nC\nend"},
		{[]Choice{ChooseTheirs, ChooseBoth}, "top\r\ntheirs1\r\nmid\r\nA\nC\nend"},
	}
	for _, tt := range tests {
		got, err := ResolveConflicts(segs, tt.choices)
		if err != nil || got != tt.want {
			t.Errorf("choices %v: got %q, err %v", tt.choices, got, err)
		}
	}
	if _, err := ResolveConflicts(segs, []Choice{ChooseOurs}); err == nil {
		t.Error("want error for missing choice")
	}
}

func TestParseConflictsBrokenMarkers(t *testing.T) {
	text := "a\n<<<<<<< HEAD\nx\n"
	segs := ParseConflicts(text)
	if CountConflicts(segs) != 0 {
		t.Fatal("broken markers must not count as a conflict")
	}
	got, _ := ResolveConflicts(segs, nil)
	if got != text {
		t.Fatalf("text changed: %q", got)
	}
}

func TestResolveWhole(t *testing.T) {
	g := gittest.New(t)
	g.Write("a.txt", "one\n")
	g.Commit("base")
	g.Git("switch", "-q", "-c", "other")
	g.Write("a.txt", "other\n")
	g.Commit("other")
	g.Git("switch", "-q", "main")
	g.Write("a.txt", "main\n")
	g.Commit("main")
	r := open(t, g)
	ctx := context.Background()
	if err := r.Merge(ctx, "other"); err == nil {
		t.Fatal("want conflict")
	}
	if err := r.ResolveWhole(ctx, "a.txt", "theirs"); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(filepath.Join(g.Dir, "a.txt"))
	if strings.TrimSpace(string(data)) != "other" {
		t.Fatalf("a.txt = %q", data)
	}
	st, _ := r.Status(ctx)
	for _, e := range st.Entries {
		if e.Conflict {
			t.Fatal("still in conflict")
		}
	}
}
