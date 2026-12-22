package ui

import (
	"fmt"
	"sort"
	"strconv"
	"strings"

	"charm.land/lipgloss/v2"

	"handler-one/apps/gitlane/internal/config"
)

// colorTarget describes how a configured color changes one style.
type colorTarget struct {
	style      func(*Theme) *lipgloss.Style
	background bool // the color is the background, not the foreground
}

func colorTargets() map[string]colorTarget {
	fg := func(f func(*Theme) *lipgloss.Style) colorTarget { return colorTarget{style: f} }
	t := map[string]colorTarget{
		"title":        {style: func(t *Theme) *lipgloss.Style { return &t.Title }, background: true},
		"selected":     {style: func(t *Theme) *lipgloss.Style { return &t.Selected }, background: true},
		"status":       fg(func(t *Theme) *lipgloss.Style { return &t.Status }),
		"muted":        fg(func(t *Theme) *lipgloss.Style { return &t.Muted }),
		"error":        fg(func(t *Theme) *lipgloss.Style { return &t.Error }),
		"border":       fg(func(t *Theme) *lipgloss.Style { return &t.Border }),
		"border_focus": fg(func(t *Theme) *lipgloss.Style { return &t.BorderOn }),
		"hash":         fg(func(t *Theme) *lipgloss.Style { return &t.Hash }),
		"author":       fg(func(t *Theme) *lipgloss.Style { return &t.Author }),
		"date":         fg(func(t *Theme) *lipgloss.Style { return &t.Date }),
		"added":        fg(func(t *Theme) *lipgloss.Style { return &t.Added }),
		"removed":      fg(func(t *Theme) *lipgloss.Style { return &t.Removed }),
		"hunk":         fg(func(t *Theme) *lipgloss.Style { return &t.Hunk }),
		"head":         fg(func(t *Theme) *lipgloss.Style { return &t.Head }),
		"branch":       fg(func(t *Theme) *lipgloss.Style { return &t.Branch }),
		"remote":       fg(func(t *Theme) *lipgloss.Style { return &t.Remote }),
		"tag":          fg(func(t *Theme) *lipgloss.Style { return &t.Tag }),

		"syntax_keyword": fg(func(t *Theme) *lipgloss.Style { return &t.SynKeyword }),
		"syntax_string":  fg(func(t *Theme) *lipgloss.Style { return &t.SynString }),
		"syntax_comment": fg(func(t *Theme) *lipgloss.Style { return &t.SynComment }),
		"syntax_number":  fg(func(t *Theme) *lipgloss.Style { return &t.SynNumber }),
	}
	for i := 0; i < 8; i++ {
		i := i
		t["lane_"+strconv.Itoa(i+1)] = fg(func(t *Theme) *lipgloss.Style { return &t.Lanes[i] })
	}
	return t
}

// ColorNames returns the names that the "colors" section of the configuration accepts.
func ColorNames() []string {
	var names []string
	for n := range colorTargets() {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}

// CheckColors reports unknown color names.
func CheckColors(colors map[string]config.ColorValue) error {
	targets := colorTargets()
	var names []string
	for n := range colors {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		if _, ok := targets[n]; !ok {
			return fmt.Errorf("colors: unknown name %q (valid names: %s)", n, strings.Join(ColorNames(), ", "))
		}
	}
	return nil
}

// withColors returns a copy of the theme with the configured colors.
func (t Theme) withColors(colors map[string]config.ColorValue, isDark bool) Theme {
	t.Lanes = append([]lipgloss.Style(nil), t.Lanes...)
	targets := colorTargets()
	for name, v := range colors {
		tg, ok := targets[name]
		if !ok {
			continue
		}
		c := v.Light
		if isDark {
			c = v.Dark
		}
		st := tg.style(&t)
		if tg.background {
			*st = st.Background(lipgloss.Color(ansiOrHex(c)))
		} else {
			*st = st.Foreground(lipgloss.Color(ansiOrHex(c)))
		}
	}
	return t
}

func ansiOrHex(s string) string { return s }
