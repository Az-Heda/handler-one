package scroll

import "testing"

func TestOffset(t *testing.T) {
	tests := []struct {
		name                         string
		prev, cursor, total, visible int
		want                         int
	}{
		{"fits", 0, 2, 3, 5, 0},
		{"cursor inside", 2, 4, 20, 5, 2},
		{"cursor below", 0, 7, 20, 5, 3},
		{"cursor above", 10, 4, 20, 5, 4},
		{"end", 0, 19, 20, 5, 15},
		{"bad visible", 0, 3, 10, 0, 3},
	}
	for _, tt := range tests {
		if got := Offset(tt.prev, tt.cursor, tt.total, tt.visible); got != tt.want {
			t.Errorf("%s: got %d, want %d", tt.name, got, tt.want)
		}
	}
}
