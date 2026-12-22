// Package scroll computes the visible window of a long list.
package scroll

// Offset returns the index of the first visible row. It keeps cursor inside
// a window of visible rows and keeps the previous offset when possible.
func Offset(prev, cursor, total, visible int) int {
	if visible < 1 {
		visible = 1
	}
	if total <= visible {
		return 0
	}
	off := prev
	if cursor < off {
		off = cursor
	}
	if cursor >= off+visible {
		off = cursor - visible + 1
	}
	if maxOff := total - visible; off > maxOff {
		off = maxOff
	}
	if off < 0 {
		off = 0
	}
	return off
}
