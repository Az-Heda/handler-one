package layout

import (
	"testing"

	"handler-one/apps/postcli/internal/ui/mouse"
)

func TestTooSmall(t *testing.T) {
	for _, p := range []Params{{Width: 49, Height: 20}, {Width: 80, Height: 13}} {
		if Compute(p).OK {
			t.Errorf("%+v must not be OK", p)
		}
	}
}

// Panes, status bar and help bar must cover the terminal with no gap and no overlap.
func TestAreasCoverTerminal(t *testing.T) {
	sizes := [][2]int{{50, 14}, {80, 24}, {120, 40}, {200, 60}}
	for _, sz := range sizes {
		for _, visible := range []bool{true, false} {
			for _, frac := range []float64{0, 0.1, 0.45, 0.9} {
				p := Params{Width: sz[0], Height: sz[1], SidebarW: 30, SidebarVisible: visible, RequestFrac: frac}
				r := Compute(p)
				if !r.OK {
					t.Fatalf("%+v not OK", p)
				}
				cells := map[[2]int]string{}
				add := func(name string, rc mouse.Rect) {
					for y := rc.Y; y < rc.Y+rc.H; y++ {
						for x := rc.X; x < rc.X+rc.W; x++ {
							if o, dup := cells[[2]int{x, y}]; dup {
								t.Fatalf("%+v: cell %d,%d in %s and %s", p, x, y, o, name)
							}
							cells[[2]int{x, y}] = name
						}
					}
				}
				add("sidebar", r.Sidebar)
				add("doctabs", r.DocTabs)
				add("request", r.Request)
				add("response", r.Response)
				add("status", r.Status)
				add("help", r.Help)
				if len(cells) != p.Width*p.Height {
					t.Errorf("%+v: covered %d cells, want %d", p, len(cells), p.Width*p.Height)
				}
				if r.RequestH < MinPaneH || r.MainH-r.RequestH < MinPaneH {
					t.Errorf("%+v: pane too small: request %d of %d", p, r.RequestH, r.MainH)
				}
			}
		}
	}
}

func TestSidebarLimits(t *testing.T) {
	r := Compute(Params{Width: 100, Height: 30, SidebarW: 2, SidebarVisible: true})
	if r.SidebarW != MinSidebar {
		t.Errorf("min: got %d, want %d", r.SidebarW, MinSidebar)
	}
	r = Compute(Params{Width: 100, Height: 30, SidebarW: 99, SidebarVisible: true})
	if r.SidebarW != 100-MinMain {
		t.Errorf("max: got %d, want %d", r.SidebarW, 100-MinMain)
	}
	r = Compute(Params{Width: 100, Height: 30, SidebarW: 30})
	if r.SidebarW != 0 || !r.Sidebar.Empty() || !r.VHandle.Empty() {
		t.Errorf("hidden sidebar must have no area: %+v", r)
	}
	if r.Request.X != 0 || r.Request.W != 100 {
		t.Errorf("main area must use the full width: %+v", r.Request)
	}
}

func TestHandlesAreOnBorders(t *testing.T) {
	r := Compute(Params{Width: 100, Height: 30, SidebarW: 30, SidebarVisible: true})
	if r.VHandle.X != r.Sidebar.X+r.Sidebar.W-1 || r.VHandle.H != r.BodyH {
		t.Errorf("VHandle: %+v", r.VHandle)
	}
	if r.HHandle.Y != r.Request.Y+r.Request.H-1 || r.HHandle.X != r.Request.X || r.HHandle.W != r.Request.W {
		t.Errorf("HHandle: %+v", r.HHandle)
	}
}

func TestVerticalSplitRightSidebarAndHidden(t *testing.T) {
	r := Compute(Params{Width: 120, Height: 30, SidebarW: 30, SidebarVisible: true, SidebarRight: true, SplitVertical: true, RequestFrac: 0.5})
	if !r.OK || !r.Vertical {
		t.Fatalf("result = %+v", r)
	}
	if r.Sidebar.X != 90 || r.VHandle.X != 90 || r.Request.X != 0 {
		t.Errorf("sidebar x=%d handle x=%d request x=%d", r.Sidebar.X, r.VHandle.X, r.Request.X)
	}
	if r.Request.W+r.Response.W != 90 || r.Response.X != r.Request.W || r.Request.H != r.Response.H {
		t.Errorf("request %+v response %+v", r.Request, r.Response)
	}
	if r.HHandle.W != 1 || r.HHandle.H != r.MainH || r.HHandle.X != r.Request.W-1 {
		t.Errorf("split handle = %+v", r.HHandle)
	}
	if f := r.SplitFrac(); f < 0.49 || f > 0.51 {
		t.Errorf("frac = %v", f)
	}

	h := Compute(Params{Width: 100, Height: 30, HideResponse: true, HideStatus: true, HideHelp: true})
	if h.Response.W != 0 || h.Request.H != 29 || h.BodyH != 30 || h.Status.W != 0 || h.Help.W != 0 {
		t.Errorf("hidden = %+v", h)
	}
	n := Compute(Params{Width: 100, Height: 30, HideHelp: true})
	if n.Status.Y != 29 || n.Help.W != 0 || n.BodyH != 29 {
		t.Errorf("no help = %+v", n)
	}
}
