package git

import (
	"context"
	"strings"
	"testing"

	"handler-one/apps/gitlane/internal/git/gittest"
)

func commitSubjects(t *testing.T, cs []Commit) string {
	t.Helper()
	var s []string
	for _, c := range cs {
		s = append(s, c.Subject)
	}
	return strings.Join(s, ",")
}

// filterRepo: main (m1, m2), feature (f1), old (o1), a commit "t1" that only a tag holds,
// and a remote branch origin/rem (r1). HEAD is on main.
func filterRepo(t *testing.T) (*gittest.Repo, *Repo) {
	g := gittest.New(t)
	g.Write("a.txt", "a\n")
	g.Commit("m1")
	g.Git("switch", "-q", "-c", "feature")
	g.Write("f.txt", "f\n")
	g.Commit("f1")
	g.Git("switch", "-q", "main")
	g.Git("switch", "-q", "-c", "old")
	g.Write("o.txt", "o\n")
	g.Commit("o1")
	g.Git("switch", "-q", "main")
	g.Git("switch", "-q", "--detach")
	g.Write("t.txt", "t\n")
	g.Commit("t1")
	g.Git("tag", "v-only")
	g.Git("switch", "-q", "main")
	g.Write("m.txt", "m\n")
	g.Commit("m2")
	remote := gittest.NewBare(t)
	g.Git("remote", "add", "origin", remote)
	g.Git("push", "-q", "origin", "main:rem")
	g.Git("fetch", "-q", "origin")
	g.Git("switch", "-q", "-c", "rem-work", "origin/rem")
	g.Write("r.txt", "r\n")
	g.Commit("r1")
	g.Git("push", "-q", "origin", "rem-work:rem")
	g.Git("fetch", "-q", "origin")
	g.Git("switch", "-q", "main")
	g.Git("branch", "-q", "-D", "rem-work")
	return g, open(t, g)
}

func TestRefFilter(t *testing.T) {
	_, r := filterRepo(t)
	ctx := context.Background()
	has := func(f RefFilter, subject string) bool {
		t.Helper()
		cs, err := r.FilteredCommits(ctx, f, 0, 100)
		if err != nil {
			t.Fatalf("%+v: %v", f, err)
		}
		return strings.Contains(","+commitSubjects(t, cs)+",", ","+subject+",")
	}
	tests := []struct {
		name string
		f    RefFilter
		want map[string]bool
	}{
		{"no filter", RefFilter{}, map[string]bool{"m1": true, "m2": true, "f1": true, "o1": true, "t1": true, "r1": true}},
		{"hide local", RefFilter{HideLocal: true}, map[string]bool{"m1": true, "m2": true, "f1": false, "o1": false, "t1": true, "r1": true}},
		{"hide remote", RefFilter{HideRemote: true}, map[string]bool{"m2": true, "f1": true, "r1": false, "t1": true}},
		{"hide tags", RefFilter{HideTags: true}, map[string]bool{"m2": true, "f1": true, "t1": false}},
		{"hide one branch", RefFilter{Hidden: []string{"refs/heads/old"}}, map[string]bool{"f1": true, "o1": false, "t1": true}},
		{"hide one remote branch", RefFilter{Hidden: []string{"refs/remotes/origin/rem"}}, map[string]bool{"r1": false, "m2": true}},
		{"hide one tag", RefFilter{Hidden: []string{"refs/tags/v-only"}}, map[string]bool{"t1": false, "f1": true}},
		{"hidden ref of a hidden kind", RefFilter{HideTags: true, Hidden: []string{"refs/tags/v-only"}}, map[string]bool{"t1": false, "f1": true}},
		{"only a branch", RefFilter{Only: "refs/heads/old"}, map[string]bool{"o1": true, "m1": true, "m2": false, "f1": false}},
		{"only a tag", RefFilter{Only: "refs/tags/v-only"}, map[string]bool{"t1": true, "m2": false}},
	}
	for _, tc := range tests {
		for subject, want := range tc.want {
			if got := has(tc.f, subject); got != want {
				t.Errorf("%s: commit %s shown = %v, want %v", tc.name, subject, got, want)
			}
		}
	}
}

func TestRefFilterPagesAndHead(t *testing.T) {
	_, r := filterRepo(t)
	ctx := context.Background()
	f := RefFilter{HideLocal: true, HideRemote: true, HideTags: true}
	all, err := r.FilteredCommits(ctx, f, 0, 100)
	if err != nil {
		t.Fatal(err)
	}
	// Only HEAD (main) is left: m2 and m1.
	if got := commitSubjects(t, all); got != "m2,m1" {
		t.Fatalf("only HEAD = %q", got)
	}
	p1, _ := r.FilteredCommits(ctx, RefFilter{HideTags: true}, 0, 2)
	p2, _ := r.FilteredCommits(ctx, RefFilter{HideTags: true}, 2, 100)
	whole, _ := r.FilteredCommits(ctx, RefFilter{HideTags: true}, 0, 100)
	if commitSubjects(t, append(p1, p2...)) != commitSubjects(t, whole) {
		t.Fatal("pages of a filtered list must add up to the whole list")
	}
}

func TestRefFilterEmptyRepository(t *testing.T) {
	g := gittest.New(t)
	r := open(t, g)
	cs, err := r.FilteredCommits(context.Background(), RefFilter{HideTags: true}, 0, 10)
	if err != nil || len(cs) != 0 {
		t.Fatalf("commits = %v, err = %v", cs, err)
	}
	cs, err = r.FilteredCommits(context.Background(), RefFilter{HideLocal: true, HideRemote: true, HideTags: true}, 0, 10)
	if err != nil || len(cs) != 0 {
		t.Fatalf("commits = %v, err = %v", cs, err)
	}
}

func TestRefFilterIsHiddenAndFullName(t *testing.T) {
	local := Ref{Name: "main", Kind: RefLocal}
	remote := Ref{Name: "origin/main", Kind: RefRemote}
	tag := Ref{Name: "v1", Kind: RefTag}
	for r, want := range map[Ref]string{local: "refs/heads/main", remote: "refs/remotes/origin/main", tag: "refs/tags/v1"} {
		if r.FullName() != want {
			t.Errorf("FullName = %q, want %q", r.FullName(), want)
		}
	}
	tests := []struct {
		f    RefFilter
		ref  Ref
		want bool
	}{
		{RefFilter{}, local, false},
		{RefFilter{HideLocal: true}, local, true},
		{RefFilter{HideLocal: true}, tag, false},
		{RefFilter{HideRemote: true}, remote, true},
		{RefFilter{HideTags: true}, tag, true},
		{RefFilter{Hidden: []string{"refs/tags/v1"}}, tag, true},
		{RefFilter{Hidden: []string{"refs/tags/v1"}}, Ref{Name: "v1", Kind: RefLocal}, false},
		{RefFilter{Only: "refs/heads/main"}, local, false},
		{RefFilter{Only: "refs/heads/main"}, remote, true},
	}
	for i, tc := range tests {
		if got := tc.f.IsHidden(tc.ref); got != tc.want {
			t.Errorf("case %d: IsHidden = %v, want %v", i, got, tc.want)
		}
	}
	if (RefFilter{}).Active() || !(RefFilter{Only: "x"}).Active() || !(RefFilter{Hidden: []string{"x"}}).Active() {
		t.Error("Active is wrong")
	}
}

func TestCompare(t *testing.T) {
	g, r := featureRepo(t) // main: m1. feature: m1 f1 f2 f3
	g.Git("switch", "-q", "main")
	g.Write("m2.txt", "m2\n")
	g.Commit("m2")
	ctx := context.Background()

	c, err := r.Compare(ctx, "main", "feature", 50)
	if err != nil {
		t.Fatal(err)
	}
	if got := commitSubjects(t, c.Ahead); got != "f3,f2,f1" {
		t.Errorf("ahead = %q", got)
	}
	if got := commitSubjects(t, c.Behind); got != "m2" {
		t.Errorf("behind = %q", got)
	}
	if want := strings.TrimSpace(g.Git("rev-parse", "main~1")); c.MergeBase != want {
		t.Errorf("merge base = %q, want %q", c.MergeBase, want)
	}
	if !strings.Contains(c.Stat, "4 files changed") || c.Truncated {
		t.Errorf("stat = %q, truncated = %v", c.Stat, c.Truncated)
	}

	c, err = r.Compare(ctx, "feature", "feature", 50)
	if err != nil || len(c.Ahead)+len(c.Behind) != 0 || c.Stat != "" {
		t.Errorf("same revision: %+v, %v", c, err)
	}

	c, err = r.Compare(ctx, "main", "feature", 2)
	if err != nil || len(c.Ahead) != 2 || !c.Truncated {
		t.Errorf("limit: ahead = %d, truncated = %v, err = %v", len(c.Ahead), c.Truncated, err)
	}

	if _, err := r.Compare(ctx, "main", "no-such-branch", 10); err == nil {
		t.Error("an unknown revision must fail")
	}
}

func TestCompareUnrelatedHistories(t *testing.T) {
	g, r := featureRepo(t)
	g.Git("switch", "-q", "--orphan", "island")
	g.Write("i.txt", "i\n")
	g.Commit("island 1")
	c, err := r.Compare(context.Background(), "main", "island", 10)
	if err != nil {
		t.Fatal(err)
	}
	if c.MergeBase != "" || len(c.Ahead) != 1 || len(c.Behind) != 1 {
		t.Fatalf("comparison = %+v", c)
	}
}

func TestDiffRangeAndResolveCommit(t *testing.T) {
	g, r := featureRepo(t)
	ctx := context.Background()
	d, err := r.DiffRange(ctx, "main", "feature", DiffOptions{})
	if err != nil || !strings.Contains(d, "+++ b/f1.txt") || !strings.Contains(d, "+++ b/f3.txt") {
		t.Fatalf("diff = %q, err = %v", d, err)
	}
	g.Git("tag", "v1", "HEAD~1")
	head := strings.TrimSpace(g.Git("rev-parse", "HEAD"))
	for rev, want := range map[string]string{
		"HEAD":         head,
		"feature":      head,
		head[:8]:       head,
		"v1":           strings.TrimSpace(g.Git("rev-parse", "HEAD~1")),
		"main":         strings.TrimSpace(g.Git("rev-parse", "main")),
		"feature~2":    strings.TrimSpace(g.Git("rev-parse", "HEAD~2")),
		"refs/tags/v1": strings.TrimSpace(g.Git("rev-parse", "HEAD~1")),
	} {
		got, err := r.ResolveCommit(ctx, rev)
		if err != nil || got != want {
			t.Errorf("ResolveCommit(%q) = %q, %v, want %q", rev, got, err, want)
		}
	}
	for _, bad := range []string{"", "  ", "nope", "--all", "@{u}"} {
		if _, err := r.ResolveCommit(ctx, bad); err == nil {
			t.Errorf("ResolveCommit(%q) must fail", bad)
		}
	}
}
