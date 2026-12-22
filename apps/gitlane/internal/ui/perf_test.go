package ui

import (
	"fmt"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

func bigPatch(lines int) string {
	var b strings.Builder
	b.WriteString("diff --git a/big.txt b/big.txt\n--- a/big.txt\n+++ b/big.txt\n")
	for i := 0; i < lines/10; i++ {
		fmt.Fprintf(&b, "@@ -%d,5 +%d,5 @@ func x()\n context line number %d\n-old line %d\n+new line %d\n context\n context\n", i*10+1, i*10+1, i, i, i)
	}
	return b.String()
}

func BenchmarkView(b *testing.B) {
	a := New(makeRepo(5000))
	a.Update(tea.WindowSizeMsg{Width: 160, Height: 50})
	drain(a, a.reload())
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = a.View()
	}
}

func BenchmarkStyleDiff(b *testing.B) {
	th := NewTheme(true)
	p := bigPatch(10000)
	b.Run("unified", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			styleDiff(th, p)
		}
	})
	b.Run("side-by-side", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			styleSideBySide(th, p, 160)
		}
	})
}

func BenchmarkMoveCursorLargeList(b *testing.B) {
	a := New(makeRepo(5000))
	a.Update(tea.WindowSizeMsg{Width: 160, Height: 50})
	drain(a, a.reload())
	a.focus = paneCommits
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		a.navigate(1)
		_ = a.View()
	}
}
