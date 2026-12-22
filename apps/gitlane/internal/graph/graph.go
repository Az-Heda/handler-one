// Package graph computes the lane layout of a commit graph.
//
// Commits must arrive in topological order: a commit before its parents.
// Each commit gives one Row. A row uses two cells for each lane:
// one cell for the lane and one cell for the space to the next lane.
package graph

// PaletteSize is the number of lane colors.
const PaletteSize = 8

// Glyphs of the graph.
const (
	Node    = '●'
	Pipe    = '│'
	Dash    = '─'
	DownL   = '╮' // a lane starts below, line comes from the left
	DownR   = '╭' // a lane starts below, line comes from the right
	UpL     = '╯' // a lane ends above, line goes to the left
	UpR     = '╰' // a lane ends above, line goes to the right
	TeeL    = '┤' // existing lane, line goes to the left
	TeeR    = '├' // existing lane, line goes to the right
	TeeDown = '┬'
	TeeUp   = '┴'
	Cross   = '┼'
)

// Cell is one character of a row with its lane color.
type Cell struct {
	R     rune
	Color uint8
}

// Row is the graph part of one commit.
type Row struct {
	Cells []Cell
	Col   int // lane of the commit node
}

// Width returns the number of cells.
func (r Row) Width() int { return len(r.Cells) }

// String returns the row as text. With ascii, it uses only ASCII characters.
func (r Row) String(ascii bool) string {
	out := make([]rune, len(r.Cells))
	for i, c := range r.Cells {
		out[i] = c.R
		if ascii {
			out[i] = ASCII(c.R)
		}
	}
	return string(out)
}

// ASCII converts a graph glyph to an ASCII character.
func ASCII(r rune) rune {
	switch r {
	case Node:
		return '*'
	case Pipe, TeeL, TeeR:
		return '|'
	case Dash:
		return '-'
	case DownL, DownR, TeeDown:
		return '.'
	case UpL, UpR, TeeUp:
		return '\''
	case Cross:
		return '+'
	}
	return r
}

// Layout holds the lanes between rows. Use one Layout for one list of commits.
type Layout struct {
	lanes  []string // hash that each lane waits for; "" is a free lane
	colors []uint8
	next   uint8
}

// New creates an empty Layout.
func New() *Layout { return &Layout{} }

// Lanes returns the number of lanes in use after the last row.
func (l *Layout) Lanes() int { return len(l.lanes) }

func (l *Layout) newColor() uint8 {
	c := l.next
	l.next = (l.next + 1) % PaletteSize
	return c
}

// freeLane returns a free lane that is not in busy. It adds a lane if needed.
func (l *Layout) freeLane(busy map[int]bool) int {
	for i, h := range l.lanes {
		if h == "" && !busy[i] {
			return i
		}
	}
	l.lanes = append(l.lanes, "")
	l.colors = append(l.colors, 0)
	return len(l.lanes) - 1
}

type connector struct {
	lane  int
	glyph rune
}

// Add places the next commit and returns its row.
func (l *Layout) Add(hash string, parents []string) Row {
	var incoming []int
	for i, h := range l.lanes {
		if h == hash {
			incoming = append(incoming, i)
		}
	}
	busy := map[int]bool{}
	var col int
	if len(incoming) > 0 {
		col = incoming[0]
	} else {
		col = l.freeLane(busy)
		l.colors[col] = l.newColor()
	}
	for _, i := range incoming {
		busy[i] = true
	}
	busy[col] = true

	active := make([]bool, len(l.lanes)) // lanes that pass through this row
	for i, h := range l.lanes {
		active[i] = h != "" && h != hash
	}

	var conns []connector
	for _, i := range incoming[min(1, len(incoming)):] {
		g := UpL
		if i < col {
			g = UpR
		}
		conns = append(conns, connector{i, g})
	}

	if len(parents) > 0 {
		l.lanes[col] = parents[0]
	} else {
		l.lanes[col] = ""
	}
	for _, p := range parents[min(1, len(parents)):] {
		j := -1
		for i, h := range l.lanes {
			if h == p && i != col && !busy[i] {
				j = i
				break
			}
		}
		if j >= 0 {
			g := TeeL
			if j < col {
				g = TeeR
			}
			conns = append(conns, connector{j, g})
			continue
		}
		j = l.freeLane(busy)
		busy[j] = true
		l.lanes[j] = p
		l.colors[j] = l.newColor()
		for len(active) < len(l.lanes) {
			active = append(active, false)
		}
		g := DownL
		if j < col {
			g = DownR
		}
		conns = append(conns, connector{j, g})
	}
	row := l.draw(col, active, conns)
	for _, i := range incoming[min(1, len(incoming)):] {
		l.lanes[i] = ""
	}
	l.trim()
	return row
}

func (l *Layout) trim() {
	n := len(l.lanes)
	for n > 0 && l.lanes[n-1] == "" {
		n--
	}
	l.lanes, l.colors = l.lanes[:n], l.colors[:n]
}

func (l *Layout) draw(col int, active []bool, conns []connector) Row {
	n := max(len(l.lanes), len(active))
	cells := make([]Cell, 2*n-1)
	for i := range cells {
		cells[i] = Cell{R: ' '}
	}
	for i := 0; i < n && i < len(active); i++ {
		if active[i] {
			cells[2*i] = Cell{R: Pipe, Color: l.colors[i]}
		}
	}
	cells[2*col] = Cell{R: Node, Color: l.colors[col]}
	for _, c := range conns {
		cells[2*c.lane] = Cell{R: c.glyph, Color: l.colors[c.lane]}
	}
	for _, c := range conns {
		lo, hi := 2*col, 2*c.lane
		if lo > hi {
			lo, hi = hi, lo
		}
		for p := lo + 1; p < hi; p++ {
			cells[p] = crossed(cells[p], l.colors[c.lane])
		}
	}
	return Row{Cells: cells, Col: col}
}

// crossed adds a horizontal line to a cell.
func crossed(c Cell, color uint8) Cell {
	switch c.R {
	case ' ':
		return Cell{R: Dash, Color: color}
	case Pipe, TeeL, TeeR:
		return Cell{R: Cross, Color: c.Color}
	case DownL, DownR:
		return Cell{R: TeeDown, Color: c.Color}
	case UpL, UpR:
		return Cell{R: TeeUp, Color: c.Color}
	}
	return c
}
