package git

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// parseStatus parses git status --porcelain=v2 -z --branch.
func parseStatus(data []byte) Status {
	var st Status
	parts := strings.Split(string(data), "\x00")
	for i := 0; i < len(parts); i++ {
		rec := parts[i]
		if rec == "" {
			continue
		}
		switch rec[0] {
		case '#':
			parseStatusHeader(&st, rec)
		case '1':
			f := strings.SplitN(rec, " ", 9)
			if len(f) == 9 {
				st.Entries = append(st.Entries, StatusEntry{Path: f[8], X: f[1][0], Y: f[1][1]})
			}
		case '2':
			f := strings.SplitN(rec, " ", 10)
			if len(f) == 10 {
				e := StatusEntry{Path: f[9], X: f[1][0], Y: f[1][1]}
				if i+1 < len(parts) {
					e.OrigPath = parts[i+1]
					i++
				}
				st.Entries = append(st.Entries, e)
			}
		case 'u':
			f := strings.SplitN(rec, " ", 11)
			if len(f) == 11 {
				st.Entries = append(st.Entries, StatusEntry{Path: f[10], X: f[1][0], Y: f[1][1], Conflict: true})
			}
		case '?':
			if len(rec) > 2 {
				st.Entries = append(st.Entries, StatusEntry{Path: rec[2:], X: '.', Y: '.', Untracked: true})
			}
		}
	}
	return st
}

func parseStatusHeader(st *Status, rec string) {
	f := strings.Fields(rec)
	if len(f) < 3 {
		return
	}
	switch f[1] {
	case "branch.head":
		if f[2] == "(detached)" {
			st.Detached = true
		} else {
			st.Branch = strings.TrimPrefix(rec, "# branch.head ")
		}
	case "branch.upstream":
		st.Upstream = f[2]
	case "branch.ab":
		if len(f) >= 4 {
			st.Ahead, _ = strconv.Atoi(strings.TrimPrefix(f[2], "+"))
			st.Behind, _ = strconv.Atoi(strings.TrimPrefix(f[3], "-"))
		}
	}
}

// Status returns the state of the working tree. Untracked files are listed one by one.
func (r *Repo) Status(ctx context.Context) (Status, error) {
	out, err := r.runner.Run(ctx, "status", "--porcelain=v2", "-z", "--branch", "--untracked-files=all")
	if err != nil {
		return Status{}, err
	}
	st := parseStatus(out)
	st.InProgress = r.InProgress()
	return st, nil
}

// WorkDiff returns the patch of one entry. With staged, it compares the index with HEAD.
// Otherwise it compares the working tree with the index.
// The patch keeps line endings as they are, so that it can go to git apply.
func (r *Repo) WorkDiff(ctx context.Context, e StatusEntry, staged bool, o DiffOptions) (string, error) {
	if e.Untracked && !staged {
		return r.untrackedPatch(e.Path)
	}
	args := append([]string{"diff", "--no-color"}, o.args()...)
	paths := []string{e.Path}
	if staged {
		args = append(args, "--cached", "-M")
		if e.OrigPath != "" {
			paths = append(paths, e.OrigPath)
		}
	}
	args = append(args, "--")
	out, err := r.runner.Run(ctx, append(args, paths...)...)
	if err != nil {
		return "", err
	}
	return string(out), nil
}

// untrackedPatch builds a patch for a new file.
func (r *Repo) untrackedPatch(path string) (string, error) {
	data, err := os.ReadFile(filepath.Join(r.root, filepath.FromSlash(path)))
	if err != nil {
		return "", err
	}
	head := fmt.Sprintf("diff --git a/%s b/%s\nnew file mode 100644\n", path, path)
	if bytes.IndexByte(data, 0) >= 0 {
		return head + "Binary file not shown\n", nil
	}
	if len(data) == 0 {
		return head, nil
	}
	text := strings.TrimSuffix(string(data), "\n")
	lines := strings.Split(text, "\n")
	var b strings.Builder
	b.WriteString(head)
	fmt.Fprintf(&b, "--- /dev/null\n+++ b/%s\n@@ -0,0 +1,%d @@\n", path, len(lines))
	for _, l := range lines {
		b.WriteString("+" + l + "\n")
	}
	if !strings.HasSuffix(string(data), "\n") {
		b.WriteString("\\ No newline at end of file\n")
	}
	return b.String(), nil
}

// Stage adds the paths to the index. It also stages deletions.
func (r *Repo) Stage(ctx context.Context, paths ...string) error {
	_, err := r.runner.Run(ctx, append([]string{"add", "-A", "--"}, paths...)...)
	return err
}

// hasHead reports whether HEAD points to a commit.
func (r *Repo) hasHead(ctx context.Context) bool {
	_, err := r.runner.Run(ctx, "rev-parse", "--verify", "-q", "HEAD")
	return err == nil
}

// Unstage removes the paths from the index. The working tree stays unchanged.
func (r *Repo) Unstage(ctx context.Context, paths ...string) error {
	var args []string
	if r.hasHead(ctx) {
		args = append([]string{"restore", "--staged", "--"}, paths...)
	} else {
		args = append([]string{"rm", "--cached", "-r", "-q", "--"}, paths...)
	}
	_, err := r.runner.Run(ctx, args...)
	return err
}

// StageAll stages every change.
func (r *Repo) StageAll(ctx context.Context) error {
	_, err := r.runner.Run(ctx, "add", "-A")
	return err
}

// UnstageAll removes every change from the index.
func (r *Repo) UnstageAll(ctx context.Context) error {
	if r.hasHead(ctx) {
		_, err := r.runner.Run(ctx, "restore", "--staged", ".")
		return err
	}
	_, err := r.runner.Run(ctx, "rm", "--cached", "-r", "-q", ".")
	return err
}

// Discard removes the unstaged changes of one entry. This cannot be undone.
// For an untracked file, it deletes the file.
func (r *Repo) Discard(ctx context.Context, e StatusEntry) error {
	var err error
	if e.Untracked {
		_, err = r.runner.Run(ctx, "clean", "-f", "--", e.Path)
	} else {
		_, err = r.runner.Run(ctx, "restore", "--worktree", "--", e.Path)
	}
	return err
}

// ApplyPatch applies a patch to the index. With reverse, it removes the patch from the index.
func (r *Repo) ApplyPatch(ctx context.Context, patch string, reverse bool) error {
	args := []string{"apply", "--cached", "--recount"}
	if reverse {
		args = append(args, "--reverse")
	}
	_, err := r.runner.RunInput(ctx, patch, append(args, "-")...)
	return err
}

// Commit creates a commit from the index. With amend, it replaces the last commit.
func (r *Repo) Commit(ctx context.Context, message string, amend bool) error {
	if strings.TrimSpace(message) == "" {
		return fmt.Errorf("commit message is empty")
	}
	args := []string{"commit", "-F", "-"}
	if amend {
		args = append(args, "--amend")
	}
	_, err := r.runner.RunInput(ctx, message, args...)
	return err
}

// HeadMessage returns the message of the last commit. It returns "" if there is no commit.
func (r *Repo) HeadMessage(ctx context.Context) (string, error) {
	if !r.hasHead(ctx) {
		return "", nil
	}
	out, err := r.runner.Run(ctx, "log", "-1", "--format=%B")
	if err != nil {
		return "", err
	}
	return strings.TrimRight(strings.ReplaceAll(string(out), "\r\n", "\n"), "\n"), nil
}

// Stashes returns the stash list.
func (r *Repo) Stashes(ctx context.Context) ([]Stash, error) {
	out, err := r.runner.Run(ctx, "stash", "list", "--format=%gd%x1f%H%x1f%cI%x1f%gs")
	if err != nil {
		return nil, err
	}
	var list []Stash
	for _, line := range strings.Split(string(out), "\n") {
		line = strings.TrimRight(line, "\r")
		if line == "" {
			continue
		}
		f := strings.Split(line, fieldSep)
		if len(f) < 4 {
			continue
		}
		d, _ := time.Parse(time.RFC3339, f[2])
		list = append(list, Stash{Ref: f[0], Hash: f[1], Date: d, Message: f[3]})
	}
	return list, nil
}

// StashPush saves local changes, including untracked files, and cleans the working tree.
func (r *Repo) StashPush(ctx context.Context, message string) error {
	args := []string{"stash", "push", "--include-untracked"}
	if strings.TrimSpace(message) != "" {
		args = append(args, "-m", message)
	}
	_, err := r.runner.Run(ctx, args...)
	return err
}

// StashApply applies a stash and keeps it in the list.
func (r *Repo) StashApply(ctx context.Context, ref string) error {
	_, err := r.runner.Run(ctx, "stash", "apply", ref)
	return err
}

// StashPop applies a stash and removes it from the list.
func (r *Repo) StashPop(ctx context.Context, ref string) error {
	_, err := r.runner.Run(ctx, "stash", "pop", ref)
	return err
}

// StashDrop removes a stash. This cannot be undone easily.
func (r *Repo) StashDrop(ctx context.Context, ref string) error {
	_, err := r.runner.Run(ctx, "stash", "drop", ref)
	return err
}

// StashShow returns the patch of a stash.
func (r *Repo) StashShow(ctx context.Context, ref string) (string, error) {
	out, err := r.runner.Run(ctx, "stash", "show", "-p", "--no-color", "--include-untracked", ref)
	if err != nil {
		return "", err
	}
	return strings.ReplaceAll(string(out), "\r\n", "\n"), nil
}
