package git

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
)

// CommitMessage returns the full message of a commit.
func (r *Repo) CommitMessage(ctx context.Context, hash string) (string, error) {
	out, err := r.runner.Run(ctx, "log", "-1", "--format=%B", hash, "--")
	if err != nil {
		return "", err
	}
	return strings.TrimRight(strings.ReplaceAll(string(out), "\r\n", "\n"), "\n"), nil
}

// Reword changes the message of a commit on the current branch. The file changes stay the same.
// For the last commit it amends the message and ignores the index. For an older commit it runs
// an interactive rebase that marks the commit with reword. The rebase stashes local changes
// first (--autostash). The commits after the target get new hashes.
func (r *Repo) Reword(ctx context.Context, hash, message string) error {
	if strings.TrimSpace(message) == "" {
		return errors.New("commit message is empty")
	}
	if op := r.InProgress(); op != "" {
		return fmt.Errorf("a %s is in progress: finish or abort it first", op)
	}
	full, err := r.revParse(ctx, hash+"^{commit}")
	if err != nil {
		return err
	}
	head, err := r.revParse(ctx, "HEAD")
	if err != nil {
		return err
	}
	if full == head {
		_, err = r.runner.RunInput(ctx, message, "commit", "--amend", "--only", "-F", "-")
		return err
	}
	out, err := r.runner.Run(ctx, "rev-list", "--parents", "-n", "1", full)
	if err != nil {
		return err
	}
	if len(strings.Fields(string(out))) < 2 {
		return errors.New("cannot reword the first commit of the repository")
	}
	base := full + "^"
	items, err := r.RebaseTodo(ctx, base)
	if err != nil {
		return err
	}
	if items[0].Hash != full {
		return errors.New("the commit is not on the current branch")
	}
	items[0].Action = ActionReword
	return r.interactive(ctx, base, items, message, "--autostash")
}

func (r *Repo) revParse(ctx context.Context, rev string) (string, error) {
	out, err := r.runner.Run(ctx, "rev-parse", "--verify", "-q", rev)
	if err != nil {
		return "", fmt.Errorf("unknown revision %s: %w", rev, err)
	}
	return strings.TrimSpace(string(out)), nil
}

// UndoPlan describes the undo of the newest reflog entry.
type UndoPlan struct {
	Entry   ReflogEntry // the entry that the plan undoes
	Args    []string    // arguments of git
	Summary string      // what the plan does, in one sentence
}

// Command returns the command line that the plan runs.
func (p UndoPlan) Command() string { return "git " + strings.Join(p.Args, " ") }

const undoScan = 300

func shortHash(h string) string {
	if len(h) > 7 {
		return h[:7]
	}
	return h
}

// PlanUndo reads the reflog of HEAD and finds how to go back one step.
//
//   - checkout: go back to the previous branch or commit.
//   - commit: move the branch back and keep the changes staged (reset --soft).
//   - rebase: move the branch back to the state before the whole rebase (reset --keep).
//   - everything else (merge, pull, reset, cherry-pick, revert): reset --keep to the previous
//     position. This keeps local changes and fails if they would be lost.
func (r *Repo) PlanUndo(ctx context.Context) (UndoPlan, error) {
	if op := r.InProgress(); op != "" {
		return UndoPlan{}, fmt.Errorf("a %s is in progress: finish or abort it first", op)
	}
	entries, err := r.Reflog(ctx, undoScan)
	if err != nil {
		return UndoPlan{}, err
	}
	return planUndo(entries)
}

// planUndo is the pure part of PlanUndo. Entries are newest first.
func planUndo(entries []ReflogEntry) (UndoPlan, error) {
	if len(entries) < 2 {
		return UndoPlan{}, errors.New("nothing to undo: the reflog has no earlier position")
	}
	e := entries[0]
	msg := e.Message
	plan := UndoPlan{Entry: e}
	switch {
	case strings.HasPrefix(msg, "checkout: moving from "):
		rest := strings.TrimPrefix(msg, "checkout: moving from ")
		from, _, ok := strings.Cut(rest, " to ")
		if !ok || from == "" {
			return UndoPlan{}, fmt.Errorf("cannot read the reflog entry %q", msg)
		}
		plan.Args = []string{"checkout", from}
		plan.Summary = "Go back to " + shortHash(from) + "."
	case strings.HasPrefix(msg, "rebase"):
		i := slices.IndexFunc(entries, func(x ReflogEntry) bool { return !strings.HasPrefix(x.Message, "rebase") })
		if i < 0 {
			return UndoPlan{}, errors.New("cannot find the start of the rebase in the reflog")
		}
		plan.Args = []string{"reset", "--keep", entries[i].Hash}
		plan.Summary = "Move the branch back to " + shortHash(entries[i].Hash) + ", before the rebase."
	case strings.HasPrefix(msg, "commit (initial)"):
		return UndoPlan{}, errors.New("cannot undo the first commit of the repository")
	case strings.HasPrefix(msg, "commit") && !strings.HasPrefix(msg, "commit (merge)"):
		if entries[1].Hash == e.Hash {
			return UndoPlan{}, errors.New("nothing to undo")
		}
		plan.Args = []string{"reset", "--soft", entries[1].Hash}
		plan.Summary = "Move the branch back to " + shortHash(entries[1].Hash) + ". The changes of the commit stay staged."
	default:
		if entries[1].Hash == e.Hash {
			return UndoPlan{}, errors.New("nothing to undo: the last reflog entry did not move HEAD")
		}
		plan.Args = []string{"reset", "--keep", entries[1].Hash}
		plan.Summary = "Move the branch back to " + shortHash(entries[1].Hash) + ". Local changes stay."
	}
	return plan, nil
}

// Undo runs a plan. It plans again first and fails if the reflog changed since the plan.
func (r *Repo) Undo(ctx context.Context, plan UndoPlan) error {
	now, err := r.PlanUndo(ctx)
	if err != nil {
		return err
	}
	if now.Entry.Hash != plan.Entry.Hash || now.Entry.Message != plan.Entry.Message || !slices.Equal(now.Args, plan.Args) {
		return errors.New("the repository changed since the plan was made: try again")
	}
	_, err = r.runner.Run(ctx, plan.Args...)
	return err
}
