package git

import (
	"bytes"
	"fmt"
	"strconv"
	"strings"
	"time"
)

const (
	fieldSep = "\x1f"
	// logFormat ends each record with NUL when used with -z.
	logFormat    = "%H%x1f%P%x1f%an%x1f%ae%x1f%aI%x1f%s%x1f%D"
	detailFormat = logFormat + "%x1f%B"
)

// parseCommits parses the output of git log -z with logFormat or detailFormat.
func parseCommits(data []byte) ([]Commit, error) {
	var commits []Commit
	for _, rec := range bytes.Split(data, []byte{0}) {
		s := strings.TrimLeft(string(rec), "\r\n")
		if s == "" {
			continue
		}
		f := strings.Split(s, fieldSep)
		if len(f) < 7 {
			return nil, fmt.Errorf("parse commit: expected 7 fields, got %d", len(f))
		}
		d, err := time.Parse(time.RFC3339, f[4])
		if err != nil {
			return nil, fmt.Errorf("parse commit date %q: %w", f[4], err)
		}
		c := Commit{
			Hash:    f[0],
			Parents: strings.Fields(f[1]),
			Author:  f[2],
			Email:   f[3],
			Date:    d,
			Subject: f[5],
			Refs:    parseDecorations(f[6]),
		}
		if len(f) > 7 {
			c.Body = strings.TrimRight(strings.ReplaceAll(f[7], "\r\n", "\n"), "\n")
		}
		commits = append(commits, c)
	}
	return commits, nil
}

func parseDecorations(s string) []string {
	if s == "" {
		return nil
	}
	parts := strings.Split(s, ", ")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

// parseRefs parses the output of git for-each-ref with refsFormat.
func parseRefs(data []byte) []Ref {
	var refs []Ref
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimRight(line, "\r")
		if line == "" {
			continue
		}
		f := strings.Split(line, fieldSep)
		if len(f) < 4 {
			continue
		}
		full, hash, head, peeled := f[0], f[1], f[2], f[3]
		if peeled != "" {
			hash = peeled // annotated tag: use the commit
		}
		r := Ref{Hash: hash, IsHead: head == "*"}
		if len(f) >= 6 {
			r.Upstream = f[4]
			r.Ahead, r.Behind = parseTrack(f[5])
		}
		switch {
		case strings.HasPrefix(full, "refs/heads/"):
			r.Kind, r.Name = RefLocal, strings.TrimPrefix(full, "refs/heads/")
		case strings.HasPrefix(full, "refs/remotes/"):
			r.Kind, r.Name = RefRemote, strings.TrimPrefix(full, "refs/remotes/")
			if strings.HasSuffix(r.Name, "/HEAD") {
				continue
			}
		case strings.HasPrefix(full, "refs/tags/"):
			r.Kind, r.Name = RefTag, strings.TrimPrefix(full, "refs/tags/")
		default:
			continue
		}
		refs = append(refs, r)
	}
	return refs
}

// parseNameStatus parses the output of git diff-tree --name-status -z.
func parseNameStatus(data []byte) []FileChange {
	parts := strings.Split(string(data), "\x00")
	var files []FileChange
	for i := 0; i < len(parts); i++ {
		st := parts[i]
		if st == "" {
			continue
		}
		code := st[:1]
		if (code == "R" || code == "C") && i+2 < len(parts) {
			files = append(files, FileChange{Status: code, OldPath: parts[i+1], Path: parts[i+2]})
			i += 2
			continue
		}
		if i+1 >= len(parts) {
			break
		}
		files = append(files, FileChange{Status: code, Path: parts[i+1]})
		i++
	}
	return files
}

// parseTrack parses "[ahead 1, behind 2]".
func parseTrack(s string) (ahead, behind int) {
	s = strings.Trim(s, "[]")
	for _, part := range strings.Split(s, ",") {
		f := strings.Fields(part)
		if len(f) != 2 {
			continue
		}
		n, err := strconv.Atoi(f[1])
		if err != nil {
			continue
		}
		switch f[0] {
		case "ahead":
			ahead = n
		case "behind":
			behind = n
		}
	}
	return ahead, behind
}
