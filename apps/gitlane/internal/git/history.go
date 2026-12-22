package git

import (
	"bytes"
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// ReflogEntry is one line of the reflog of HEAD.
type ReflogEntry struct {
	Hash     string
	Selector string // for example HEAD@{3}
	Date     time.Time
	Message  string
}

const reflogFormat = "%H%x1f%gd%x1f%ct%x1f%gs"

func parseReflog(data []byte) []ReflogEntry {
	var out []ReflogEntry
	for _, l := range strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n") {
		f := strings.Split(l, fieldSep)
		if len(f) < 4 {
			continue
		}
		ts, _ := strconv.ParseInt(f[2], 10, 64)
		out = append(out, ReflogEntry{Hash: f[0], Selector: f[1], Date: time.Unix(ts, 0), Message: f[3]})
	}
	return out
}

// Reflog returns the newest entries of the reflog of HEAD.
func (r *Repo) Reflog(ctx context.Context, limit int) ([]ReflogEntry, error) {
	out, err := r.runner.Run(ctx, "reflog", "show", "--no-color", "--format="+reflogFormat,
		fmt.Sprintf("--max-count=%d", limit), "HEAD", "--")
	if err != nil {
		return nil, err
	}
	return parseReflog(out), nil
}

// FileLog returns the commits that changed path, newest first. It follows renames.
func (r *Repo) FileLog(ctx context.Context, path string, limit int) ([]Commit, error) {
	out, err := r.runner.Run(ctx, "log", "--follow", "-z", "--no-color", "--format="+logFormat,
		"--decorate=short", fmt.Sprintf("--max-count=%d", limit), "--", path)
	if err != nil {
		return nil, err
	}
	return parseCommits(out)
}

// BlameLine is one line of a file with the commit that wrote it.
type BlameLine struct {
	Hash    string
	Author  string
	Date    time.Time
	Summary string
	Line    int // line number in the file, from 1
	Text    string
}

// parseBlame parses git blame --porcelain.
func parseBlame(data []byte) ([]BlameLine, error) {
	type meta struct {
		author, summary string
		date            time.Time
	}
	metas := map[string]*meta{}
	var lines []BlameLine
	var cur string
	var curLine int
	for _, l := range strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n") {
		if strings.HasPrefix(l, "\t") {
			m := metas[cur]
			if m == nil {
				m = &meta{}
			}
			lines = append(lines, BlameLine{Hash: cur, Author: m.author, Date: m.date, Summary: m.summary, Line: curLine, Text: l[1:]})
			continue
		}
		f := strings.SplitN(l, " ", 2)
		if len(f[0]) == 40 && len(f) == 2 {
			parts := strings.Fields(f[1])
			if len(parts) < 2 {
				return nil, fmt.Errorf("parse blame header %q", l)
			}
			n, err := strconv.Atoi(parts[1])
			if err != nil {
				return nil, fmt.Errorf("parse blame header %q: %w", l, err)
			}
			cur, curLine = f[0], n
			if metas[cur] == nil {
				metas[cur] = &meta{}
			}
			continue
		}
		m := metas[cur]
		if m == nil || len(f) < 2 {
			continue
		}
		switch f[0] {
		case "author":
			m.author = f[1]
		case "summary":
			m.summary = f[1]
		case "author-time":
			ts, _ := strconv.ParseInt(f[1], 10, 64)
			m.date = time.Unix(ts, 0)
		}
	}
	return lines, nil
}

// Blame returns the lines of path at rev (HEAD if empty) with their commits.
func (r *Repo) Blame(ctx context.Context, rev, path string) ([]BlameLine, error) {
	args := []string{"blame", "--porcelain"}
	if rev != "" {
		args = append(args, rev)
	}
	out, err := r.runner.Run(ctx, append(args, "--", path)...)
	if err != nil {
		return nil, err
	}
	return parseBlame(out)
}

// SearchKind selects the field that a search looks at.
type SearchKind int

const (
	SearchMessage SearchKind = iota // commit message
	SearchAuthor                    // author name or email
	SearchContent                   // added or removed text in the diff
)

// SearchArgs returns the git log arguments for a search.
func SearchArgs(kind SearchKind, text string) []string {
	switch kind {
	case SearchAuthor:
		return []string{"--regexp-ignore-case", "--fixed-strings", "--author=" + text}
	case SearchContent:
		return []string{"-S" + text}
	}
	return []string{"--regexp-ignore-case", "--fixed-strings", "--grep=" + text}
}

// Search returns the commits that match, newest first. A content search can be slow: cancel it with ctx.
func (r *Repo) Search(ctx context.Context, kind SearchKind, text string, limit int) ([]Commit, error) {
	if strings.TrimSpace(text) == "" {
		return nil, nil
	}
	args := []string{"log", "--exclude=refs/stash", "--all", "-z", "--no-color", "--format=" + logFormat,
		"--decorate=short", fmt.Sprintf("--max-count=%d", limit)}
	args = append(args, SearchArgs(kind, text)...)
	out, err := r.runner.Run(ctx, args...)
	if err != nil {
		return nil, err
	}
	return parseCommits(out)
}

// Submodule is one submodule of the repository.
type Submodule struct {
	Path     string
	Hash     string
	Describe string
	State    string // "ok", "not initialized", "modified" or "conflict"
}

func parseSubmodules(data []byte) []Submodule {
	var out []Submodule
	for _, l := range strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n") {
		if len(l) < 43 {
			continue
		}
		s := Submodule{State: "ok", Hash: l[1:41]}
		switch l[0] {
		case '-':
			s.State = "not initialized"
		case '+':
			s.State = "modified"
		case 'U':
			s.State = "conflict"
		}
		rest := strings.TrimSpace(l[41:])
		if i := strings.LastIndex(rest, " ("); i >= 0 && strings.HasSuffix(rest, ")") {
			s.Describe = rest[i+2 : len(rest)-1]
			rest = rest[:i]
		}
		s.Path = rest
		out = append(out, s)
	}
	return out
}

// Submodules returns the state of all submodules, also the nested ones.
func (r *Repo) Submodules(ctx context.Context) ([]Submodule, error) {
	out, err := r.runner.Run(ctx, "submodule", "status", "--recursive")
	if err != nil {
		return nil, err
	}
	return parseSubmodules(bytes.TrimSpace(out)), nil
}
