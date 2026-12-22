package git

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Todo actions of an interactive rebase.
const (
	ActionPick   = "pick"
	ActionSquash = "squash"
	ActionFixup  = "fixup"
	ActionEdit   = "edit"
	ActionDrop   = "drop"
	// ActionReword is used by Reword only. The rebase editor does not offer it.
	ActionReword = "reword"
)

// TodoItem is one line of the todo list of an interactive rebase.
type TodoItem struct {
	Action  string
	Hash    string
	Subject string
}

// noEditor stops git from opening an editor. The default message is used.
const noEditor = "GIT_EDITOR=true"

// Rebase replays the current branch on top of onto.
func (r *Repo) Rebase(ctx context.Context, onto string) error {
	rr := *r.runner
	rr.Env = []string{noEditor}
	_, err := rr.Run(ctx, "rebase", onto)
	return r.conflictOr("rebase", err)
}

// RebaseTodo returns the commits from base (excluded) to HEAD, oldest first, all with the action pick.
// It refuses a range with merge commits, because the todo list cannot show them.
func (r *Repo) RebaseTodo(ctx context.Context, base string) ([]TodoItem, error) {
	out, err := r.runner.Run(ctx, "rev-list", "--reverse", "--parents", "--format=%s", base+"..HEAD")
	if err != nil {
		return nil, err
	}
	var items []TodoItem
	lines := strings.Split(strings.ReplaceAll(string(out), "\r\n", "\n"), "\n")
	for i := 0; i+1 < len(lines); i += 2 {
		f := strings.Fields(strings.TrimPrefix(lines[i], "commit "))
		if len(f) > 2 {
			return nil, fmt.Errorf("the range contains the merge commit %s: interactive rebase cannot show merge commits", f[0][:7])
		}
		if len(f) == 0 {
			continue
		}
		items = append(items, TodoItem{Action: ActionPick, Hash: f[0], Subject: lines[i+1]})
	}
	if len(items) == 0 {
		return nil, errors.New("there are no commits after the selected commit")
	}
	return items, nil
}

// FormatTodo renders the todo list in the format of git.
func FormatTodo(items []TodoItem) string {
	var b strings.Builder
	for _, it := range items {
		fmt.Fprintf(&b, "%s %s %s\n", it.Action, it.Hash, it.Subject)
	}
	return b.String()
}

// ValidateTodo checks the list before git starts.
func ValidateTodo(items []TodoItem) error {
	first := true
	for _, it := range items {
		switch it.Action {
		case ActionPick, ActionEdit, ActionReword:
			first = false
		case ActionDrop:
		case ActionSquash, ActionFixup:
			if first {
				return fmt.Errorf("%s needs an earlier commit to join: change the first commit to pick", it.Action)
			}
		default:
			return fmt.Errorf("unknown action %q", it.Action)
		}
	}
	return nil
}

// InteractiveRebase rebases the commits after base with the given todo list.
// Git reads the list from a temporary file through GIT_SEQUENCE_EDITOR.
func (r *Repo) InteractiveRebase(ctx context.Context, base string, items []TodoItem) error {
	return r.interactive(ctx, base, items, "", "")
}

// copyEditor returns the value of an editor variable that copies a file over the file of git.
// Git for Windows runs the value with its own sh, so the path uses forward slashes.
func copyEditor(file string) (string, error) {
	slashed := filepath.ToSlash(file)
	if strings.ContainsAny(slashed, "'\"") {
		return "", fmt.Errorf("the temporary path %q has a quote character", slashed)
	}
	return "cp '" + slashed + "'", nil
}

// interactive runs rebase -i with the todo list. If message is not empty, git uses it for the
// commits that the list marks with reword. extra holds one more argument for git, or "".
func (r *Repo) interactive(ctx context.Context, base string, items []TodoItem, message, extra string) error {
	if err := ValidateTodo(items); err != nil {
		return err
	}
	dir, err := os.MkdirTemp("", "gitlane-todo-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	todo := filepath.Join(dir, "todo.txt")
	if err := os.WriteFile(todo, []byte(FormatTodo(items)), 0o600); err != nil {
		return err
	}
	seqEditor, err := copyEditor(todo)
	if err != nil {
		return err
	}
	editor := noEditor
	if message != "" {
		msgFile := filepath.Join(dir, "message.txt")
		if err := os.WriteFile(msgFile, []byte(strings.TrimRight(message, "\r\n")+"\n"), 0o600); err != nil {
			return err
		}
		ed, err := copyEditor(msgFile)
		if err != nil {
			return err
		}
		editor = "GIT_EDITOR=" + ed
	}
	rr := *r.runner
	rr.Env = []string{editor, "GIT_SEQUENCE_EDITOR=" + seqEditor}
	args := []string{"rebase", "-i"}
	if extra != "" {
		args = append(args, extra)
	}
	_, err = rr.Run(ctx, append(args, base)...)
	return r.conflictOr("rebase", err)
}

// Continue continues the operation that waits for the user, after the conflicts are resolved.
func (r *Repo) Continue(ctx context.Context) error {
	op := r.InProgress()
	if op == "" {
		return errors.New("nothing to continue")
	}
	rr := *r.runner
	rr.Env = []string{noEditor}
	_, err := rr.Run(ctx, op, "--continue")
	return r.conflictOr(op, err)
}

// Skip skips the current commit of a rebase, cherry-pick or revert.
func (r *Repo) Skip(ctx context.Context) error {
	op := r.InProgress()
	if op != "rebase" && op != "cherry-pick" && op != "revert" {
		return errors.New("nothing to skip")
	}
	rr := *r.runner
	rr.Env = []string{noEditor}
	_, err := rr.Run(ctx, op, "--skip")
	return r.conflictOr(op, err)
}

// Reset moves HEAD to target. mode is "soft", "mixed" or "hard".
func (r *Repo) Reset(ctx context.Context, target, mode string) error {
	args, err := ResetArgs(target, mode)
	if err != nil {
		return err
	}
	_, err = r.runner.Run(ctx, args...)
	return err
}

// ResetArgs returns the git arguments of a reset.
func ResetArgs(target, mode string) ([]string, error) {
	switch mode {
	case "soft", "mixed", "hard":
		return []string{"reset", "--" + mode, target}, nil
	}
	return nil, fmt.Errorf("unknown reset mode %q", mode)
}
