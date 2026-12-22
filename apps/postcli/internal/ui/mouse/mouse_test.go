package mouse

import (
	"testing"
	"time"
)

func TestRectContains(t *testing.T) {
	r := Rect{X: 2, Y: 3, W: 4, H: 2}
	tests := []struct {
		x, y int
		want bool
	}{
		{2, 3, true}, {5, 4, true}, {6, 4, false}, {5, 5, false}, {1, 3, false}, {2, 2, false},
	}
	for _, tt := range tests {
		if got := r.Contains(tt.x, tt.y); got != tt.want {
			t.Errorf("Contains(%d,%d) = %v, want %v", tt.x, tt.y, got, tt.want)
		}
	}
}

func TestRegistryTopZoneWins(t *testing.T) {
	var reg Registry
	reg.Add("pane", Rect{0, 0, 10, 10})
	reg.Add("handle", Rect{9, 0, 1, 10})
	reg.Add("empty", Rect{})
	if id, ok := reg.Hit(9, 5); !ok || id != "handle" {
		t.Errorf("got %q, %v; want handle", id, ok)
	}
	if id, ok := reg.Hit(3, 5); !ok || id != "pane" {
		t.Errorf("got %q, %v; want pane", id, ok)
	}
	if _, ok := reg.Hit(10, 5); ok {
		t.Error("outside cell must not hit")
	}
	reg.Reset()
	if _, ok := reg.Hit(3, 5); ok {
		t.Error("Reset must remove zones")
	}
}

func TestClickTracker(t *testing.T) {
	var c ClickTracker
	t0 := time.Unix(100, 0)
	if c.Register("a", t0) {
		t.Error("first click is not double")
	}
	if !c.Register("a", t0.Add(200*time.Millisecond)) {
		t.Error("fast second click must be double")
	}
	if c.Register("a", t0.Add(300*time.Millisecond)) {
		t.Error("third click must not be double")
	}
	if c.Register("b", t0.Add(400*time.Millisecond)) {
		t.Error("other zone is not double")
	}
	if c.Register("b", t0.Add(400*time.Millisecond+DoubleClickTime+1)) {
		t.Error("slow second click is not double")
	}
}
