package git

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// ConflictBlock is one conflict of a file. Each line keeps its line ending.
type ConflictBlock struct {
	Ours, Theirs, Base     []string
	OursLabel, TheirsLabel string
}

// Segment is a part of a file with conflicts: common text or one conflict.
type Segment struct {
	Text     []string // common lines, when Conflict is nil
	Conflict *ConflictBlock
}

// Choice tells how to resolve one conflict.
type Choice int

const (
	ChooseNone Choice = iota
	ChooseOurs
	ChooseTheirs
	ChooseBoth // ours, then theirs
	// ChooseCustom uses text that the user wrote. ResolveConflictsCustom takes the text.
	ChooseCustom
)

// LineEnding returns "\r\n" if the lines of the conflict use it, else "\n".
func (b *ConflictBlock) LineEnding() string {
	for _, side := range [][]string{b.Ours, b.Theirs, b.Base} {
		for _, l := range side {
			if strings.HasSuffix(l, "\r\n") {
				return "\r\n"
			}
		}
	}
	return "\n"
}

// NormalizeLines changes the line endings of text to eol and makes sure that a text that is not
// empty ends with a line ending.
func NormalizeLines(text, eol string) string {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	if text != "" && !strings.HasSuffix(text, "\n") {
		text += "\n"
	}
	if eol == "\r\n" {
		text = strings.ReplaceAll(text, "\n", "\r\n")
	}
	return text
}

func markerLabel(line, marker string) (string, bool) {
	t := strings.TrimRight(line, "\r\n")
	if t == marker || strings.HasPrefix(t, marker+" ") {
		return strings.TrimSpace(strings.TrimPrefix(t, marker)), true
	}
	return "", false
}

// ParseConflicts splits the text of a file at its conflict markers.
// It keeps every line ending, so joining all segments gives back the text.
func ParseConflicts(text string) []Segment {
	var segs []Segment
	var common []string
	flush := func() {
		if len(common) > 0 {
			segs = append(segs, Segment{Text: common})
			common = nil
		}
	}
	lines := strings.SplitAfter(text, "\n")
	for i := 0; i < len(lines); i++ {
		label, ok := markerLabel(lines[i], "<<<<<<<")
		if !ok {
			common = append(common, lines[i])
			continue
		}
		blk := &ConflictBlock{OursLabel: label}
		side := &blk.Ours
		j := i + 1
		closed := false
		for ; j < len(lines); j++ {
			if _, ok := markerLabel(lines[j], "|||||||"); ok {
				side = &blk.Base
				continue
			}
			if _, ok := markerLabel(lines[j], "======="); ok {
				side = &blk.Theirs
				continue
			}
			if l, ok := markerLabel(lines[j], ">>>>>>>"); ok {
				blk.TheirsLabel = l
				closed = true
				break
			}
			*side = append(*side, lines[j])
		}
		if !closed { // broken markers: keep the text as it is
			common = append(common, lines[i:]...)
			break
		}
		flush()
		segs = append(segs, Segment{Conflict: blk})
		i = j
	}
	flush()
	return segs
}

// CountConflicts returns the number of conflicts.
func CountConflicts(segs []Segment) int {
	n := 0
	for _, s := range segs {
		if s.Conflict != nil {
			n++
		}
	}
	return n
}

// ResolveConflicts builds the file text. choices has one entry for each conflict.
// It returns an error if a conflict has no choice.
func ResolveConflicts(segs []Segment, choices []Choice) (string, error) {
	return ResolveConflictsCustom(segs, choices, nil)
}

// ResolveConflictsCustom is like ResolveConflicts. custom holds the text of the conflicts with
// the choice ChooseCustom. The key is the number of the conflict, from 0. The text is used as it is.
func ResolveConflictsCustom(segs []Segment, choices []Choice, custom map[int]string) (string, error) {
	var b strings.Builder
	n := 0
	for _, s := range segs {
		if s.Conflict == nil {
			b.WriteString(strings.Join(s.Text, ""))
			continue
		}
		c := ChooseNone
		if n < len(choices) {
			c = choices[n]
		}
		n++
		switch c {
		case ChooseOurs:
			b.WriteString(strings.Join(s.Conflict.Ours, ""))
		case ChooseTheirs:
			b.WriteString(strings.Join(s.Conflict.Theirs, ""))
		case ChooseBoth:
			b.WriteString(strings.Join(s.Conflict.Ours, ""))
			b.WriteString(strings.Join(s.Conflict.Theirs, ""))
		case ChooseCustom:
			text, ok := custom[n-1]
			if !ok {
				return "", fmt.Errorf("conflict %d has no custom text", n)
			}
			b.WriteString(text)
		default:
			return "", fmt.Errorf("conflict %d has no choice", n)
		}
	}
	return b.String(), nil
}

// ReadConflicts reads a file of the working tree and parses its conflicts.
func (r *Repo) ReadConflicts(path string) ([]Segment, error) {
	data, err := os.ReadFile(filepath.Join(r.root, filepath.FromSlash(path)))
	if err != nil {
		return nil, err
	}
	return ParseConflicts(string(data)), nil
}

// ResolveFile writes the resolved text of a file and stages it.
func (r *Repo) ResolveFile(ctx context.Context, path, content string) error {
	full := filepath.Join(r.root, filepath.FromSlash(path))
	if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
		return err
	}
	_, err := r.runner.Run(ctx, "add", "--", path)
	return err
}

// ResolveWhole takes the whole file from one side ("ours" or "theirs") and stages it.
func (r *Repo) ResolveWhole(ctx context.Context, path, side string) error {
	if side != "ours" && side != "theirs" {
		return fmt.Errorf("unknown side %q", side)
	}
	if _, err := r.runner.Run(ctx, "checkout", "--"+side, "--", path); err != nil {
		return err
	}
	_, err := r.runner.Run(ctx, "add", "--", path)
	return err
}
