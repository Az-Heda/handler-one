package ui

import (
	"strings"

	"handler-one/apps/gitlane/internal/git"
	"handler-one/apps/gitlane/internal/graph"
)

const (
	maxGraphW    = 24 // cells
	minGraphPane = 50
)

// graphState keeps the graph rows of the loaded commits.
type graphState struct {
	layout *graph.Layout
	rows   []graph.Row
	width  int // widest row, capped
	ascii  bool
}

func (g *graphState) reset() {
	g.layout = graph.New()
	g.rows = nil
	g.width = 0
}

// add computes rows for new commits.
func (g *graphState) add(commits []git.Commit) {
	if g.layout == nil {
		g.layout = graph.New()
	}
	for _, c := range commits {
		r := g.layout.Add(c.Hash, c.Parents)
		g.width = max(g.width, min(r.Width(), maxGraphW))
		g.rows = append(g.rows, r)
	}
}

// render returns the plain and the styled text of row i, padded to width cells.
func (a *App) graphCells(i int) (plain, styled string) {
	g := &a.graph
	if i >= len(g.rows) || g.width == 0 {
		return "", ""
	}
	row := g.rows[i]
	var p, s strings.Builder
	n := 0
	for _, c := range row.Cells {
		if n >= g.width {
			break
		}
		r := c.R
		if g.ascii {
			r = graph.ASCII(r)
		}
		p.WriteRune(r)
		if r == ' ' {
			s.WriteRune(r)
		} else {
			s.WriteString(a.theme.Lanes[int(c.Color)%len(a.theme.Lanes)].Render(string(r)))
		}
		n++
	}
	pad := strings.Repeat(" ", g.width-n)
	return p.String() + pad, s.String() + pad
}
