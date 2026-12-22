// Package mouse holds the click zones and the click tracking for the UI.
// It does not depend on Bubble Tea. The app converts mouse messages to calls here.
package mouse

import "time"

// Rect is a rectangle in terminal cells. X and Y are zero-based.
type Rect struct{ X, Y, W, H int }

// Contains reports whether the cell (x, y) is inside the rectangle.
func (r Rect) Contains(x, y int) bool {
	return x >= r.X && x < r.X+r.W && y >= r.Y && y < r.Y+r.H
}

// Empty reports whether the rectangle has no cells.
func (r Rect) Empty() bool { return r.W <= 0 || r.H <= 0 }

// Zone is a named clickable area.
type Zone struct {
	ID   string
	Rect Rect
}

// Registry stores zones. A zone added later is on top of an earlier zone.
type Registry struct{ zones []Zone }

// Reset removes all zones.
func (r *Registry) Reset() { r.zones = r.zones[:0] }

// Add registers a zone. An empty rectangle is ignored.
func (r *Registry) Add(id string, rect Rect) {
	if rect.Empty() {
		return
	}
	r.zones = append(r.zones, Zone{ID: id, Rect: rect})
}

// Hit returns the ID of the top zone at the cell (x, y).
func (r *Registry) Hit(x, y int) (string, bool) {
	for i := len(r.zones) - 1; i >= 0; i-- {
		if r.zones[i].Rect.Contains(x, y) {
			return r.zones[i].ID, true
		}
	}
	return "", false
}

// DoubleClickTime is the default maximum time between two clicks of a double click.
const DoubleClickTime = 400 * time.Millisecond

// ClickTracker detects double clicks.
type ClickTracker struct {
	Threshold time.Duration // zero means DoubleClickTime
	lastID    string
	lastTime  time.Time
}

// Register records a click on a zone. It returns true for the second click of a double click.
func (c *ClickTracker) Register(id string, now time.Time) bool {
	limit := c.Threshold
	if limit == 0 {
		limit = DoubleClickTime
	}
	double := id != "" && id == c.lastID && now.Sub(c.lastTime) <= limit
	if double {
		// Reset, so a third click does not count as a second double click.
		c.lastID, c.lastTime = "", time.Time{}
		return true
	}
	c.lastID, c.lastTime = id, now
	return false
}

// Find returns the rectangle of the last zone with an ID. It is for tests and diagnostics.
func (r *Registry) Find(id string) (Rect, bool) {
	for i := len(r.zones) - 1; i >= 0; i-- {
		if r.zones[i].ID == id {
			return r.zones[i].Rect, true
		}
	}
	return Rect{}, false
}
