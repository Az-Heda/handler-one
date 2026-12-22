package ui

import (
	"slices"
	"strings"
	"testing"

	"handler-one/apps/gitlane/internal/config"
	"handler-one/apps/gitlane/internal/git"
	"handler-one/apps/gitlane/internal/git/gittest"
)

func logSubjects(g *gittest.Repo) string {
	return strings.ReplaceAll(strings.TrimSpace(g.Git("log", "--format=%s")), "\n", "|")
}

func threeCommits(t *testing.T) *gittest.Repo {
	g := gittest.New(t)
	for _, n := range []string{"one", "two", "three"} {
		g.Write(n+".txt", n+"\n")
		g.Commit(n)
	}
	return g
}

// ---- undo ----

func TestUndoCommitFromHistoryView(t *testing.T) {
	g := threeCommits(t)
	a := newHistApp(t, g)
	press(a, "Z")
	if a.modal == nil || a.modal.kind != modalConfirm || a.modal.title != "Undo" {
		t.Fatalf("confirm dialog expected: %+v", a.modal)
	}
	for _, want := range []string{"commit: three", "git reset --soft", "staged"} {
		if !strings.Contains(a.modal.text, want) {
			t.Errorf("dialog text misses %q:\n%s", want, a.modal.text)
		}
	}
	press(a, "n") // any other key cancels
	if a.modal != nil || logSubjects(g) != "three|two|one" {
		t.Fatalf("cancel must change nothing: %q", logSubjects(g))
	}
	press(a, "Z")
	press(a, "y")
	if a.modal != nil {
		t.Fatalf("unexpected dialog: %s", a.modal.text)
	}
	if got := logSubjects(g); got != "two|one" {
		t.Fatalf("log = %q", got)
	}
	if got := strings.TrimSpace(g.Git("diff", "--cached", "--name-only")); got != "three.txt" {
		t.Fatalf("the undone commit must stay staged, index = %q", got)
	}
	if len(a.commits) != 2 {
		t.Fatalf("the history view must reload: %d commits", len(a.commits))
	}
}

func TestUndoWorksInChangesView(t *testing.T) {
	g := threeCommits(t)
	a := newWorkApp(t, g)
	press(a, "Z")
	if a.modal == nil || a.modal.title != "Undo" {
		t.Fatalf("confirm dialog expected: %+v", a.modal)
	}
	press(a, "y")
	if got := logSubjects(g); got != "two|one" {
		t.Fatalf("log = %q", got)
	}
}

func TestUndoNothingToUndo(t *testing.T) {
	g := gittest.New(t)
	g.Write("a.txt", "a\n")
	g.Commit("only")
	a := newHistApp(t, g)
	press(a, "Z")
	if a.modal == nil || a.modal.kind != modalMessage || a.modal.title != "Cannot undo" {
		t.Fatalf("message expected: %+v", a.modal)
	}
}

func TestUndoCheckoutFromHistoryView(t *testing.T) {
	g := twoBranchRepo(t) // main is checked out
	g.Git("switch", "-q", "feature")
	a := newHistApp(t, g)
	press(a, "Z")
	if !strings.Contains(a.modal.text, "git checkout main") {
		t.Fatalf("dialog text:\n%s", a.modal.text)
	}
	press(a, "y")
	if current(g) != "main" {
		t.Fatalf("branch = %q", current(g))
	}
}

// ---- reword ----

func TestRewordOlderCommitFromHistoryView(t *testing.T) {
	g := gittest.New(t)
	g.Write("one.txt", "1\n")
	g.Commit("one")
	g.Write("two.txt", "2\n")
	g.Git("add", "-A")
	g.Git("commit", "-q", "-m", "two", "-m", "body of two")
	g.Write("three.txt", "3\n")
	g.Commit("three")
	a := newHistApp(t, g)
	press(a, "down") // select "two"
	press(a, "W")
	if a.modal == nil || a.modal.kind != modalCommit || a.modal.reword == "" || !strings.HasPrefix(a.modal.title, "Reword ") {
		t.Fatalf("reword dialog expected: %+v", a.modal)
	}
	if got := a.modal.area.Value(); got != "two\n\nbody of two" {
		t.Fatalf("the dialog must show the full message, got %q", got)
	}
	press(a, "ctrl+t") // amend toggle does not apply to reword
	if a.modal.amend {
		t.Fatal("reword must ignore ctrl+t")
	}
	if out := view(a); !strings.Contains(out, "ctrl+s: reword") {
		t.Fatalf("footer misses the reword hint\n%s", out)
	}
	a.modal.area.SetValue("two reworded\n\nnew body")
	press(a, "ctrl+s")
	if a.modal != nil {
		t.Fatalf("unexpected dialog: %s", a.modal.text)
	}
	if got := logSubjects(g); got != "three|two reworded|one" {
		t.Fatalf("log = %q", got)
	}
	if got := strings.TrimSpace(g.Git("log", "-1", "--format=%b", "HEAD~1")); got != "new body" {
		t.Fatalf("body = %q", got)
	}
	if !strings.Contains(strings.Join(commitSubjects(a), "|"), "two reworded") {
		t.Fatalf("the history view must reload: %v", commitSubjects(a))
	}
}

func commitSubjects(a *App) []string {
	var out []string
	for _, c := range a.commits {
		out = append(out, c.Subject)
	}
	return out
}

func TestRewordLastCommitKeepsStagedChanges(t *testing.T) {
	g := threeCommits(t)
	g.Write("staged.txt", "s\n")
	g.Git("add", "staged.txt")
	a := newHistApp(t, g)
	press(a, "W")
	a.modal.area.SetValue("three renamed")
	press(a, "ctrl+s")
	if got := logSubjects(g); got != "three renamed|two|one" {
		t.Fatalf("log = %q", got)
	}
	if got := strings.TrimSpace(g.Git("diff", "--cached", "--name-only")); got != "staged.txt" {
		t.Fatalf("index = %q", got)
	}
}

func TestRewordEmptyMessageAndFocus(t *testing.T) {
	g := threeCommits(t)
	a := newHistApp(t, g)
	press(a, "W")
	a.modal.area.SetValue("  ")
	press(a, "ctrl+s")
	if a.modal == nil || a.modal.errMsg == "" {
		t.Fatal("an empty message must stay in the dialog with an error")
	}
	press(a, "esc")
	if a.modal != nil || logSubjects(g) != "three|two|one" {
		t.Fatal("esc must cancel")
	}
	a.focus = paneRefs
	press(a, "W")
	if a.modal != nil || !strings.Contains(a.status, "Select a commit") {
		t.Fatalf("status = %q, modal = %+v", a.status, a.modal)
	}
}

func TestRewordErrorShowsDialog(t *testing.T) {
	g := threeCommits(t)
	a := newHistApp(t, g)
	press(a, "G") // last commit = the root commit
	press(a, "W")
	a.modal.area.SetValue("x")
	press(a, "ctrl+s")
	if a.modal == nil || a.modal.kind != modalMessage || !strings.Contains(a.modal.text, "first commit") {
		t.Fatalf("error dialog expected: %+v", a.modal)
	}
}

// ---- amend in the history view ----

func TestAmendFromHistoryView(t *testing.T) {
	g := threeCommits(t)
	g.Write("extra.txt", "e\n")
	g.Git("add", "extra.txt")
	a := newHistApp(t, g)
	press(a, "C")
	if a.modal == nil || a.modal.kind != modalCommit || !a.modal.amend || a.modal.reword != "" {
		t.Fatalf("amend dialog expected: %+v", a.modal)
	}
	if got := a.modal.area.Value(); got != "three" {
		t.Fatalf("the dialog must show the message of HEAD, got %q", got)
	}
	if out := view(a); !strings.Contains(out, "1 staged file(s) go into the amended commit") {
		t.Fatalf("the dialog must tell about the staged files\n%s", out)
	}
	a.modal.area.SetValue("three amended")
	press(a, "ctrl+s")
	if got := logSubjects(g); got != "three amended|two|one" {
		t.Fatalf("log = %q", got)
	}
	files := g.Git("show", "--name-only", "--format=", "HEAD")
	if !strings.Contains(files, "extra.txt") || !strings.Contains(files, "three.txt") {
		t.Fatalf("the amended commit must hold both files:\n%s", files)
	}
}

// ---- pull modes ----

func divergedApp(t *testing.T, mode string) (*App, *gittest.Repo) {
	t.Helper()
	g, remote := remoteRepo(t)
	g.Git("push", "-q", "-u", "origin", "main")
	other := gittest.Clone(t, remote)
	other.Write("remote.txt", "r\n")
	other.Commit("remote change")
	other.Git("push", "-q")
	g.Write("local.txt", "l\n")
	g.Commit("local change")
	a := newHistApp(t, g)
	cfg := config.Default()
	cfg.Git.PullMode = mode
	if err := a.ApplyConfig(cfg); err != nil {
		t.Fatal(err)
	}
	return a, g
}

func TestPullFFOnlyFailsWhenDiverged(t *testing.T) {
	a, _ := divergedApp(t, "ff-only")
	press(a, "F")
	if a.modal == nil || a.modal.kind != modalMessage || !strings.Contains(a.modal.title, "pull") {
		t.Fatalf("error dialog expected: %+v", a.modal)
	}
}

func TestPullMergeMode(t *testing.T) {
	a, g := divergedApp(t, "merge")
	press(a, "F")
	if a.modal != nil {
		t.Fatalf("unexpected dialog: %s", a.modal.text)
	}
	if parents := strings.Fields(g.Git("log", "-1", "--format=%P")); len(parents) != 2 {
		t.Fatalf("HEAD must be a merge commit, parents = %v", parents)
	}
	if a.status != "pull (merge): done" {
		t.Fatalf("status = %q", a.status)
	}
}

func TestPullRebaseModeAsksFirst(t *testing.T) {
	a, g := divergedApp(t, "rebase")
	press(a, "F")
	if a.modal == nil || a.modal.kind != modalConfirm || !strings.Contains(a.modal.text, "git pull --rebase") || !strings.Contains(a.modal.text, "1 local commit") {
		t.Fatalf("confirm dialog expected: %+v", a.modal)
	}
	press(a, "n")
	if got := logSubjects(g); got != "local change|one" {
		t.Fatalf("cancel must change nothing: %q", got)
	}
	press(a, "F")
	press(a, "y")
	if got := logSubjects(g); got != "local change|remote change|one" {
		t.Fatalf("log = %q", got)
	}
	if parents := strings.Fields(g.Git("log", "-1", "--format=%P")); len(parents) != 1 {
		t.Fatalf("history must be linear, parents = %v", parents)
	}
}

func TestPullRebaseWithoutLocalCommitsDoesNotAsk(t *testing.T) {
	g, remote := remoteRepo(t)
	g.Git("push", "-q", "-u", "origin", "main")
	other := gittest.Clone(t, remote)
	other.Write("remote.txt", "r\n")
	other.Commit("remote change")
	other.Git("push", "-q")
	a := newHistApp(t, g)
	cfg := config.Default()
	cfg.Git.PullMode = "rebase"
	if err := a.ApplyConfig(cfg); err != nil {
		t.Fatal(err)
	}
	press(a, "F")
	if a.modal != nil {
		t.Fatalf("no dialog expected: %s", a.modal.text)
	}
	if got := logSubjects(g); got != "remote change|one" {
		t.Fatalf("log = %q", got)
	}
}

func TestPullRebaseConflictShowsConflictDialog(t *testing.T) {
	g, remote := remoteRepo(t)
	g.Git("push", "-q", "-u", "origin", "main")
	other := gittest.Clone(t, remote)
	other.Write("a.txt", "remote side\n")
	other.Commit("remote edit")
	other.Git("push", "-q")
	g.Write("a.txt", "local side\n")
	g.Commit("local edit")
	a := newHistApp(t, g)
	cfg := config.Default()
	cfg.Git.PullMode = "rebase"
	if err := a.ApplyConfig(cfg); err != nil {
		t.Fatal(err)
	}
	press(a, "F")
	press(a, "y")
	if a.modal == nil || !strings.Contains(a.modal.title, "Conflicts: rebase") {
		t.Fatalf("conflict dialog expected: %+v", a.modal)
	}
	if a.repo.InProgress() != "rebase" {
		t.Fatalf("InProgress = %q", a.repo.InProgress())
	}
}

// ---- settings and keys ----

func TestPullModeSetting(t *testing.T) {
	var row setting
	for _, s := range settingItems() {
		if strings.HasPrefix(s.label, "Pull mode") {
			row = s
		}
	}
	if row.change == nil {
		t.Fatal("the settings view has no pull mode row")
	}
	c := config.Default()
	var seen []string
	for i := 0; i < 4; i++ {
		seen = append(seen, row.value(c))
		row.change(&c, 1)
	}
	if got := strings.Join(seen, ","); got != "ff-only,merge,rebase,ff-only" {
		t.Fatalf("cycle = %s", got)
	}
	row.change(&c, -1) // after four steps the mode is "merge"
	if c.Git.PullMode != "ff-only" {
		t.Fatalf("mode after back = %q", c.Git.PullMode)
	}
}

func TestNewBindingsAreInHelpAndPalette(t *testing.T) {
	keys := config.DefaultKeys()
	for _, b := range []config.Binding{keys.Reword, keys.Undo} {
		if !slices.ContainsFunc(keys.FullHelp(), func(x config.Binding) bool { return x.Help == b.Help }) {
			t.Errorf("%q is not in the help view", b.Help)
		}
		if !slices.ContainsFunc(keys.PaletteItems(), func(x config.Binding) bool { return x.Help == b.Help }) {
			t.Errorf("%q is not in the palette", b.Help)
		}
	}
	if _, err := git.PullArgs(config.PullModes[len(config.PullModes)-1]); err != nil {
		t.Fatalf("config and git pull modes differ: %v", err)
	}
	for _, m := range config.PullModes {
		if !slices.Contains(git.PullModes, m) {
			t.Errorf("mode %q is not known to internal/git", m)
		}
	}
}
