// Package layout computes the position of each pane from the terminal size.
// It is pure: the same input gives the same output.
//
//	+---------+---------------------------+
//	| Sidebar | open request tabs         |  DocTabs
//	|         +---------------------------+
//	|         | Request                   |
//	|         +---------------------------+
//	|         | Response                  |
//	+---------+---------------------------+
//	status bar
//	help bar
package layout

import "handler-one/apps/postcli/internal/ui/mouse"

// Minimum sizes in cells.
const (
	MinWidth   = 50
	MinHeight  = 14
	MinSidebar = 14
	MinMain    = 30
	MinPaneH   = 5
	MinPaneW   = 20

	DefaultSidebarW    = 30
	DefaultRequestFrac = 0.45
)

// Params are the inputs of Compute.
type Params struct {
	Width, Height  int
	SidebarW       int
	SidebarVisible bool
	RequestFrac    float64 // share of the main area (below the tabs) used by the request pane

	SplitVertical bool // request and response side by side (default: request above response)
	SidebarRight  bool
	HideResponse  bool
	HideStatus    bool
	HideHelp      bool
}

// Result holds the rectangles of all areas.
// OK is false when the terminal is smaller than MinWidth x MinHeight.
type Result struct {
	OK bool

	Sidebar, DocTabs, Request, Response mouse.Rect
	Status, Help                        mouse.Rect

	// Handles are the areas used to resize the panes with the mouse.
	// VHandle is the right border of the sidebar. HHandle is the bottom border of the request pane.
	VHandle, HHandle mouse.Rect

	// Effective values after the limits are applied.
	SidebarW int
	RequestH int
	RequestW int
	MainH    int // height of the request and response panes together
	MainW    int
	BodyH    int // height of the sidebar

	// Vertical is true when the request and the response are side by side.
	// HHandle is then the right border of the request pane.
	Vertical bool
}

// SplitFrac returns the share of the main area used by the request pane.
func (r Result) SplitFrac() float64 {
	if r.Vertical && r.MainW > 0 {
		return float64(r.RequestW) / float64(r.MainW)
	}
	if r.MainH > 0 {
		return float64(r.RequestH) / float64(r.MainH)
	}
	return DefaultRequestFrac
}

// Compute calculates the layout.
func Compute(p Params) Result {
	if p.Width < MinWidth || p.Height < MinHeight {
		return Result{}
	}
	r := Result{OK: true}
	r.BodyH = p.Height
	if !p.HideStatus {
		r.BodyH--
	}
	if !p.HideHelp {
		r.BodyH--
	}
	r.MainH = r.BodyH - 1 // the row with the tabs

	if p.SidebarVisible {
		r.SidebarW = clamp(p.SidebarW, MinSidebar, p.Width-MinMain)
	}
	mainX := r.SidebarW
	sideX := 0
	if p.SidebarRight {
		mainX, sideX = 0, p.Width-r.SidebarW
	}
	mainW := p.Width - r.SidebarW
	r.MainW = mainW

	frac := p.RequestFrac
	if frac <= 0 {
		frac = DefaultRequestFrac
	}
	r.Vertical = p.SplitVertical && !p.HideResponse

	if r.SidebarW > 0 {
		r.Sidebar = mouse.Rect{X: sideX, Y: 0, W: r.SidebarW, H: r.BodyH}
		r.VHandle = mouse.Rect{X: r.SidebarW - 1, Y: 0, W: 1, H: r.BodyH}
		if p.SidebarRight {
			r.VHandle.X = sideX
		}
	}
	r.DocTabs = mouse.Rect{X: mainX, Y: 0, W: mainW, H: 1}
	switch {
	case p.HideResponse:
		r.RequestH, r.RequestW = r.MainH, mainW
		r.Request = mouse.Rect{X: mainX, Y: 1, W: mainW, H: r.MainH}
	case r.Vertical:
		r.RequestH = r.MainH
		r.RequestW = clamp(int(float64(mainW)*frac+0.5), MinPaneW, mainW-MinPaneW)
		r.Request = mouse.Rect{X: mainX, Y: 1, W: r.RequestW, H: r.MainH}
		r.Response = mouse.Rect{X: mainX + r.RequestW, Y: 1, W: mainW - r.RequestW, H: r.MainH}
		r.HHandle = mouse.Rect{X: mainX + r.RequestW - 1, Y: 1, W: 1, H: r.MainH}
	default:
		r.RequestW = mainW
		r.RequestH = clamp(int(float64(r.MainH)*frac+0.5), MinPaneH, r.MainH-MinPaneH)
		r.Request = mouse.Rect{X: mainX, Y: 1, W: mainW, H: r.RequestH}
		r.Response = mouse.Rect{X: mainX, Y: 1 + r.RequestH, W: mainW, H: r.MainH - r.RequestH}
		r.HHandle = mouse.Rect{X: mainX, Y: r.RequestH, W: mainW, H: 1} // bottom border row of the request pane
	}
	y := r.BodyH
	if !p.HideStatus {
		r.Status = mouse.Rect{X: 0, Y: y, W: p.Width, H: 1}
		y++
	}
	if !p.HideHelp {
		r.Help = mouse.Rect{X: 0, Y: y, W: p.Width, H: 1}
	}
	return r
}

// clamp limits v to [lo, hi]. When lo is greater than hi, it returns lo.
func clamp(v, lo, hi int) int {
	if hi < lo {
		return lo
	}
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
