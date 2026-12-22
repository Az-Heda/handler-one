package ui

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"handler-one/apps/gitlane/internal/config"
	"handler-one/apps/gitlane/internal/git"
	"handler-one/apps/gitlane/internal/git/gittest"
)

func shownSubjects(a *App) string { return strings.Join(commitSubjects(a), "|") }

// tagOnlyRepo: main (m1, m2), old (o1), and a commit t1 that only the tag v-only holds.
func tagOnlyRepo(t *testing.T) *gittest.Repo {
	g := gittest.New(t)
	g.Write("a.txt", "a\n")
	g.Commit("m1")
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
	return g
}

// ---- graph filter ----

func TestFilterKindsFromDialog(t *testing.T) {
	a := newHistApp(t, tagOnlyRepo(t))
	if got := shownSubjects(a); !strings.Contains(got, "t1") || !strings.Contains(got, "o1") {
		t.Fatalf("all commits expected: %q", got)
	}
	press(a, "V")
	if a.modal == nil || a.modal.kind != modalChoice || !strings.Contains(a.modal.text, "all branches, remotes and tags are shown") {
		t.Fatalf("filter dialog expected: %+v", a.modal)
	}
	press(a, "t") // hide tags
	if got := shownSubjects(a); strings.Contains(got, "t1") || !strings.Contains(got, "o1") {
		t.Fatalf("tags hidden: %q", got)
	}
	if out := view(a); !strings.Contains(out, "Branches (filtered)") || !strings.Contains(out, "Commits (3) filtered") {
		t.Fatalf("the panes must show the filter\n%s", out)
	}
	press(a, "V")
	if !strings.Contains(a.modal.text, "tags hidden") || !strings.Contains(a.modal.choices[2].label, "hidden") {
		t.Fatalf("dialog must show the state: %+v", a.modal)
	}
	press(a, "l") // also hide local branches: only HEAD is left
	if got := shownSubjects(a); got != "m2|m1" {
		t.Fatalf("only HEAD expected: %q", got)
	}
	press(a, "V")
	press(a, "a")
	if got := shownSubjects(a); !strings.Contains(got, "t1") || !strings.Contains(got, "o1") || a.filter.Active() {
		t.Fatalf("everything expected: %q, filter %+v", got, a.filter)
	}
	if out := view(a); strings.Contains(out, "filtered") {
		t.Fatalf("no filter mark expected\n%s", out)
	}
}

func TestFilterHideAndOnlyForSelectedRef(t *testing.T) {
	a := newHistApp(t, tagOnlyRepo(t))
	selectRef(t, a, "old")
	press(a, "V")
	press(a, "h")
	if got := shownSubjects(a); strings.Contains(got, "o1") || !strings.Contains(got, "t1") {
		t.Fatalf("old hidden: %q", got)
	}
	if !a.filter.IsHidden(a.refs[slices.IndexFunc(a.refs, func(r git.Ref) bool { return r.Name == "old" })]) {
		t.Fatal("the ref must count as hidden")
	}
	selectRef(t, a, "old")
	press(a, "V")
	press(a, "h") // second time shows it again
	if got := shownSubjects(a); !strings.Contains(got, "o1") || a.filter.Active() {
		t.Fatalf("old shown again: %q, filter %+v", got, a.filter)
	}

	selectRef(t, a, "main")
	press(a, "V")
	press(a, "h")
	if a.filter.Active() || !strings.Contains(a.status, "always shown") {
		t.Fatalf("the current branch cannot be hidden: status %q, filter %+v", a.status, a.filter)
	}

	selectRef(t, a, "old")
	press(a, "V")
	press(a, "s")
	if got := shownSubjects(a); got != "o1|m1" {
		t.Fatalf("only old: %q", got)
	}
	press(a, "V")
	press(a, "t") // kind toggles do not mix with "only"
	if a.filter.Only == "" || !strings.Contains(a.status, "Only one reference") {
		t.Fatalf("status = %q, filter %+v", a.status, a.filter)
	}
	press(a, "V")
	press(a, "a")
	if a.filter.Active() {
		t.Fatal("reset expected")
	}
}

func TestFilterNeedsSelectedRef(t *testing.T) {
	a := newHistApp(t, tagOnlyRepo(t))
	a.focus = paneCommits
	press(a, "V")
	press(a, "h")
	if a.filter.Active() || !strings.Contains(a.status, "Select a branch or tag") {
		t.Fatalf("status = %q", a.status)
	}
	press(a, "V")
	press(a, "s")
	if a.filter.Active() {
		t.Fatal("no filter without a selected ref")
	}
	press(a, "V")
	press(a, "x") // any other key cancels
	if a.modal != nil || a.filter.Active() {
		t.Fatal("cancel expected")
	}
}

func TestFilterSurvivesReload(t *testing.T) {
	a := newHistApp(t, tagOnlyRepo(t))
	press(a, "V")
	press(a, "t")
	press(a, "r")
	if got := shownSubjects(a); strings.Contains(got, "t1") {
		t.Fatalf("the filter must stay after a reload: %q", got)
	}
}

// ---- jump ----

func TestJumpToHeadUpstreamAndPrevious(t *testing.T) {
	g, remote := remoteRepo(t)
	g.Git("push", "-q", "-u", "origin", "main")
	other := gittest.Clone(t, remote)
	_ = other
	g.Git("switch", "-q", "-c", "side")
	g.Write("s.txt", "s\n")
	g.Commit("side commit")
	g.Git("switch", "-q", "main")
	g.Write("l.txt", "l\n")
	g.Commit("local ahead")
	a := newHistApp(t, g)
	cursorSubject := func() string { return a.commits[a.commitsList.cursor].Subject }

	press(a, "J")
	if a.modal == nil || a.modal.kind != modalChoice {
		t.Fatalf("jump dialog expected: %+v", a.modal)
	}
	press(a, "u")
	if got := cursorSubject(); got != "one" {
		t.Fatalf("upstream commit expected, cursor on %q", got)
	}
	press(a, "J")
	press(a, "h")
	if got := cursorSubject(); got != "local ahead" {
		t.Fatalf("HEAD expected, cursor on %q", got)
	}
	press(a, "J")
	press(a, "p") // previous branch: side
	if got := cursorSubject(); got != "side commit" {
		t.Fatalf("previous branch expected, cursor on %q", got)
	}
}

func TestJumpByNameAndErrors(t *testing.T) {
	g := tagOnlyRepo(t)
	a := newHistApp(t, g)
	press(a, "J")
	press(a, "n")
	if a.modal == nil || a.modal.kind != modalInput {
		t.Fatalf("input dialog expected: %+v", a.modal)
	}
	typeText(a, "v-only")
	press(a, "enter")
	if got := a.commits[a.commitsList.cursor].Subject; got != "t1" {
		t.Fatalf("tag commit expected, cursor on %q", got)
	}

	press(a, "J")
	press(a, "n")
	typeText(a, "no-such-thing")
	press(a, "enter")
	if a.modal == nil || a.modal.kind != modalMessage || !strings.Contains(a.modal.text, "no-such-thing") {
		t.Fatalf("error dialog expected: %+v", a.modal)
	}
	press(a, "x")

	// No upstream: a status message, no dialog.
	press(a, "J")
	press(a, "u")
	if a.modal != nil || !strings.Contains(a.status, "no upstream") {
		t.Fatalf("status = %q, modal = %+v", a.status, a.modal)
	}
}

func TestJumpLoadsMorePages(t *testing.T) {
	g := gittest.New(t)
	g.ImportLinear(520)
	target := strings.TrimSpace(g.Git("rev-parse", "HEAD~450"))
	a := newHistApp(t, g)
	if len(a.commits) >= 450 {
		t.Fatalf("the first page must be smaller: %d", len(a.commits))
	}
	press(a, "J")
	press(a, "n")
	typeText(a, target[:12])
	press(a, "enter")
	if a.jumpTarget != "" {
		t.Fatal("the jump must finish")
	}
	if got := a.commits[a.commitsList.cursor].Hash; got != target {
		t.Fatalf("cursor on %s, want %s (loaded %d commits)", got, target, len(a.commits))
	}
	if len(a.commits) < 451 {
		t.Fatalf("more pages must load: %d", len(a.commits))
	}
}

func TestJumpToUnknownHashEndsWithStatus(t *testing.T) {
	g := gittest.New(t)
	g.ImportLinear(300)
	a := newHistApp(t, g)
	drain(a, a.startJump(strings.Repeat("a", 40)))
	if a.jumpTarget != "" || !a.commitsDone || !strings.Contains(a.status, "not in the shown history") {
		t.Fatalf("jumpTarget %q, done %v, status %q", a.jumpTarget, a.commitsDone, a.status)
	}
}

func TestKeyCancelsJump(t *testing.T) {
	g := gittest.New(t)
	g.ImportLinear(300)
	a := newHistApp(t, g)
	cmd := a.startJump(strings.Repeat("b", 40))
	if a.jumpTarget == "" || cmd == nil || !strings.Contains(a.status, "any key cancels") {
		t.Fatalf("jump must run: %q, %q", a.jumpTarget, a.status)
	}
	press(a, "down")
	if a.jumpTarget != "" {
		t.Fatal("a key must cancel the jump")
	}
	drain(a, cmd) // the page that was already requested arrives: the jump is over
	if a.jumpTarget != "" || strings.Contains(a.status, "not in the shown history") {
		t.Fatalf("a canceled jump must stay silent: target %q, status %q", a.jumpTarget, a.status)
	}
}

func TestEnterOnRefLoadsMissingPage(t *testing.T) {
	g := gittest.New(t)
	g.ImportLinear(450)
	g.Git("branch", "deep", "HEAD~400")
	a := newHistApp(t, g)
	selectRef(t, a, "deep")
	press(a, "enter")
	if a.focus != paneCommits || a.commits[a.commitsList.cursor].Subject != "commit 50" {
		t.Fatalf("cursor on %q", a.commits[a.commitsList.cursor].Subject)
	}
}

// ---- pinned references ----

func TestPinMovesRefToTopAndSaves(t *testing.T) {
	g := twoBranchRepo(t)
	a := newHistApp(t, g)
	path := filepath.Join(t.TempDir(), "config.json")
	a.SetConfigPath(path)
	if a.refs[0].Name != "main" {
		t.Fatalf("the current branch comes first: %v", a.refs[0].Name)
	}
	selectRef(t, a, "feature")
	press(a, "*")
	if a.refs[0].Name != "feature" || a.refsList.cursor != 0 {
		t.Fatalf("pinned ref on top with the cursor on it: %q, cursor %d", a.refs[0].Name, a.refsList.cursor)
	}
	if !strings.Contains(a.status, "Pinned feature") {
		t.Fatalf("status = %q", a.status)
	}
	if out := view(a); !strings.Contains(out, "feature ★") {
		t.Fatalf("the pin mark is missing\n%s", out)
	}
	saved, err := config.Load(path, true)
	if err != nil {
		t.Fatal(err)
	}
	if got := saved.Pinned[a.repo.Root()]; !slices.Equal(got, []string{"refs/heads/feature"}) {
		t.Fatalf("saved pins = %v", saved.Pinned)
	}

	drain(a, a.reload()) // pins stay after a reload
	if a.refs[0].Name != "feature" {
		t.Fatalf("pins must survive a reload: %q", a.refs[0].Name)
	}

	selectRef(t, a, "feature")
	press(a, "*")
	if a.refs[0].Name != "main" || !strings.Contains(a.status, "Unpinned") {
		t.Fatalf("unpin: first %q, status %q", a.refs[0].Name, a.status)
	}
	saved, _ = config.Load(path, true)
	if len(saved.Pinned) != 0 {
		t.Fatalf("an empty pin list must leave the file: %v", saved.Pinned)
	}
}

func TestPinNeedsRef(t *testing.T) {
	a := newHistApp(t, twoBranchRepo(t))
	a.focus = paneCommits
	press(a, "*")
	if !strings.Contains(a.status, "Select a branch or tag") || len(a.cfg.Pinned) != 0 {
		t.Fatalf("status = %q, pins = %v", a.status, a.cfg.Pinned)
	}
}

func TestPinnedWithIsPure(t *testing.T) {
	var base map[string][]string
	p1, on := pinnedWith(base, "/r", "refs/heads/a")
	if !on || !slices.Equal(p1["/r"], []string{"refs/heads/a"}) || base != nil {
		t.Fatalf("p1 = %v, on = %v", p1, on)
	}
	p2, _ := pinnedWith(p1, "/r", "refs/tags/v1")
	p3, _ := pinnedWith(p2, "/other", "refs/heads/z")
	if len(p1["/r"]) != 1 || len(p2["/r"]) != 2 || len(p3) != 2 {
		t.Fatalf("the maps must be copies: p1 %v p2 %v p3 %v", p1, p2, p3)
	}
	p4, on := pinnedWith(p3, "/r", "refs/heads/a")
	if on || !slices.Equal(p4["/r"], []string{"refs/tags/v1"}) {
		t.Fatalf("p4 = %v, on = %v", p4, on)
	}
	p5, _ := pinnedWith(map[string][]string{"/r": {"refs/heads/a"}}, "/r", "refs/heads/a")
	if p5 != nil {
		t.Fatalf("an empty map must become nil: %v", p5)
	}
}

func TestPinsAreKeptPerProject(t *testing.T) {
	a := newHistApp(t, twoBranchRepo(t))
	cfg := config.Default()
	cfg.Pinned = map[string][]string{"/some/other/project": {"refs/heads/feature"}}
	if err := a.ApplyConfig(cfg); err != nil {
		t.Fatal(err)
	}
	drain(a, a.reload())
	if a.refs[0].Name != "main" {
		t.Fatalf("pins of another project must not apply: %q", a.refs[0].Name)
	}
}

// ---- compare ----

func compareRepo(t *testing.T) *gittest.Repo {
	g := twoBranchRepo(t) // main: init. feature: init, "on feature" (b.txt)
	g.Write("m2.txt", "m2\n")
	g.Commit("on main")
	return g
}

func TestCompareBranches(t *testing.T) {
	a := newHistApp(t, compareRepo(t))
	selectRef(t, a, "feature")
	press(a, "=")
	if a.cmpBase == nil || !strings.Contains(a.status, "Compare base: feature") {
		t.Fatalf("base expected: %+v, status %q", a.cmpBase, a.status)
	}
	if out := view(a); !strings.Contains(out, "compare base: feature") {
		t.Fatalf("the title bar must show the base\n%s", out)
	}
	selectRef(t, a, "main")
	press(a, "=")
	s := a.screen
	if s == nil || s.kind != screenCompare || a.cmpBase != nil {
		t.Fatalf("compare screen expected: %+v", s)
	}
	if s.cmp == nil || len(s.cmp.Ahead) != 1 || len(s.cmp.Behind) != 1 || s.cmp.Ahead[0].Subject != "on main" || s.cmp.Behind[0].Subject != "on feature" {
		t.Fatalf("comparison = %+v", s.cmp)
	}
	out := view(a)
	for _, want := range []string{"Compare feature → main", "1 only in main, 1 only in feature", "Diff feature → main", "+ ", "on main", "- ", "on feature", "diff --git", "esc close"} {
		if !strings.Contains(out, want) {
			t.Errorf("view misses %q\n%s", want, out)
		}
	}
	if n := len(strings.Split(out, "\n")); n != 36 {
		t.Errorf("the view has %d lines, want 36", n)
	}

	press(a, "down")
	if out := view(a); !strings.Contains(out, "m2.txt") {
		t.Fatalf("the preview must show the commit on main\n%s", out)
	}
	press(a, "enter")
	if a.screen != nil || a.commits[a.commitsList.cursor].Subject != "on main" {
		t.Fatalf("enter must show the commit in the history: screen %v, cursor on %q", a.screen, a.commits[a.commitsList.cursor].Subject)
	}
}

func TestCompareEnterOnSummaryDoesNothingAndEscCloses(t *testing.T) {
	a := newHistApp(t, compareRepo(t))
	selectRef(t, a, "feature")
	press(a, "=")
	selectRef(t, a, "main")
	press(a, "=")
	press(a, "enter")
	if a.screen == nil {
		t.Fatal("enter on the summary row must keep the screen")
	}
	press(a, "esc")
	if a.screen != nil || a.mode != modeHistory {
		t.Fatal("esc must close the compare screen")
	}
}

func TestCompareCommits(t *testing.T) {
	a := newHistApp(t, compareRepo(t))
	a.focus = paneCommits
	first := a.commits[0]
	press(a, "=")
	press(a, "down")
	press(a, "down") // a commit further down
	second := a.commits[a.commitsList.cursor]
	press(a, "=")
	s := a.screen
	if s == nil || s.kind != screenCompare || s.cmpFrom.rev != first.Hash || s.cmpTo.rev != second.Hash {
		t.Fatalf("compare of two commits expected: %+v", s)
	}
}

func TestCompareCancelAndSameTarget(t *testing.T) {
	a := newHistApp(t, compareRepo(t))
	selectRef(t, a, "feature")
	press(a, "=")
	press(a, "=") // same ref again
	if a.screen != nil || a.cmpBase == nil || !strings.Contains(a.status, "different") {
		t.Fatalf("same target: screen %v, base %+v, status %q", a.screen, a.cmpBase, a.status)
	}
	press(a, "esc")
	if a.cmpBase != nil || !strings.Contains(a.status, "canceled") {
		t.Fatalf("esc must cancel: base %+v, status %q", a.cmpBase, a.status)
	}
	a.focus = paneFiles
	press(a, "=")
	if a.cmpBase != nil || !strings.Contains(a.status, "Select a branch, tag or commit") {
		t.Fatalf("status = %q", a.status)
	}
}

func TestCompareError(t *testing.T) {
	a := newHistApp(t, compareRepo(t))
	drain(a, a.openCompare(cmpTarget{rev: "refs/heads/nope", label: "nope"}, cmpTarget{rev: "refs/heads/main", label: "main"}))
	if a.screen == nil || a.screen.err == nil {
		t.Fatalf("error expected: %+v", a.screen)
	}
	if out := view(a); !strings.Contains(out, "nope") {
		t.Fatalf("the error must show\n%s", out)
	}
}

// ---- keys, config ----

func TestPhase72BindingsAreInHelpAndPalette(t *testing.T) {
	keys := config.DefaultKeys()
	for _, b := range []config.Binding{keys.Filter, keys.Jump, keys.Pin, keys.Compare} {
		if !slices.ContainsFunc(keys.FullHelp(), func(x config.Binding) bool { return x.Help == b.Help }) {
			t.Errorf("%q is not in the help view", b.Help)
		}
		if !slices.ContainsFunc(keys.PaletteItems(), func(x config.Binding) bool { return x.Help == b.Help }) {
			t.Errorf("%q is not in the palette", b.Help)
		}
		if km, ok := keyMsg(b.Keys[0]); !ok || km.String() != b.Keys[0] {
			t.Errorf("the palette cannot send %q", b.Keys[0])
		}
	}
}

func TestPaletteRunsFilter(t *testing.T) {
	a := newHistApp(t, tagOnlyRepo(t))
	press(a, "ctrl+p")
	typeText(a, "filter the graph")
	press(a, "enter")
	if a.modal == nil || a.modal.kind != modalChoice || a.modal.title != "Graph filter" {
		t.Fatalf("filter dialog expected: %+v", a.modal)
	}
}
