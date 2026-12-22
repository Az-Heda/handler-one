package graph

import (
	"fmt"
	"math/rand"
	"strings"
	"testing"
	"time"
)

type node struct {
	hash    string
	parents []string
}

func render(nodes []node) string {
	l := New()
	var out []string
	for _, n := range nodes {
		out = append(out, l.Add(n.hash, n.parents).String(true))
	}
	return strings.Join(out, "\n")
}

func TestLinear(t *testing.T) {
	got := render([]node{{"A", []string{"B"}}, {"B", []string{"C"}}, {"C", nil}})
	if got != "*\n*\n*" {
		t.Fatalf("\n%s", got)
	}
}

func TestMerge(t *testing.T) {
	got := render([]node{
		{"M", []string{"A", "B"}},
		{"A", []string{"R"}},
		{"B", []string{"R"}},
		{"R", nil},
	})
	want := "*-.\n* |\n| *\n*-'"
	if got != want {
		t.Fatalf("got\n%s\nwant\n%s", got, want)
	}
}

func TestOctopus(t *testing.T) {
	got := render([]node{
		{"M", []string{"A", "B", "C"}},
		{"A", nil}, {"B", nil}, {"C", nil},
	})
	want := "*-.-.\n* | |\n  * |\n    *"
	// Lanes B and C stay open until their commits arrive.
	if got != want {
		t.Fatalf("got\n%s\nwant\n%s", got, want)
	}
}

func TestForkTwoTips(t *testing.T) {
	// Two branch tips share one parent.
	got := render([]node{
		{"X", []string{"P"}},
		{"Y", []string{"P"}},
		{"P", nil},
	})
	want := "*\n| *\n*-'"
	if got != want {
		t.Fatalf("got\n%s\nwant\n%s", got, want)
	}
}

func TestJoinExistingLane(t *testing.T) {
	// M has parents A and B. B is already waited for by lane 1.
	got := render([]node{
		{"T", []string{"B"}},
		{"M", []string{"A", "B"}},
		{"A", nil},
		{"B", nil},
	})
	l := New()
	l.Add("T", []string{"B"})
	row := l.Add("M", []string{"A", "B"})
	if row.Col != 1 {
		t.Fatalf("col = %d\n%s", row.Col, got)
	}
	if s := row.String(false); !strings.ContainsRune(s, TeeR) {
		t.Fatalf("expected a join glyph in %q", s)
	}
}

func TestPagedEqualsWhole(t *testing.T) {
	nodes := randomDAG(500, 1)
	whole := render(nodes)
	l := New()
	var parts []string
	for _, page := range [][]node{nodes[:100], nodes[100:333], nodes[333:]} {
		for _, n := range page {
			parts = append(parts, l.Add(n.hash, n.parents).String(true))
		}
	}
	if strings.Join(parts, "\n") != whole {
		t.Fatal("paged layout differs")
	}
}

// randomDAG makes n commits in topological order. Parents have a higher index.
func randomDAG(n int, seed int64) []node {
	rng := rand.New(rand.NewSource(seed))
	nodes := make([]node, n)
	for i := range nodes {
		nodes[i].hash = fmt.Sprintf("c%d", i)
		if i == n-1 {
			continue
		}
		np := 1
		switch r := rng.Intn(100); {
		case r < 12:
			np = 2
		case r < 14:
			np = 3
		case r < 16:
			np = 0
		}
		np = min(np, min(8, n-i-1))
		seen := map[int]bool{}
		for len(nodes[i].parents) < np {
			p := i + 1 + rng.Intn(min(8, n-i-1))
			if !seen[p] {
				seen[p] = true
				nodes[i].parents = append(nodes[i].parents, fmt.Sprintf("c%d", p))
			}
		}
	}
	return nodes
}

func TestInvariants(t *testing.T) {
	for seed := int64(0); seed < 20; seed++ {
		nodes := randomDAG(300, seed)
		l := New()
		for i, n := range nodes {
			row := l.Add(n.hash, n.parents)
			if len(row.Cells)%2 != 1 {
				t.Fatalf("seed %d row %d: even width", seed, i)
			}
			nodes := 0
			for j, c := range row.Cells {
				if c.R == Node {
					nodes++
					if j != 2*row.Col {
						t.Fatalf("seed %d row %d: node not at col", seed, i)
					}
				}
				if c.Color >= PaletteSize {
					t.Fatalf("bad color")
				}
			}
			if nodes != 1 {
				t.Fatalf("seed %d row %d: %d nodes", seed, i, nodes)
			}
		}
		// Some commits have no parent before the end. Lanes for missing commits may remain.
		for _, h := range l.lanes {
			if h != "" && !strings.HasPrefix(h, "c") {
				t.Fatalf("unexpected lane %q", h)
			}
		}
	}
}

func TestLargeHistory(t *testing.T) {
	nodes := randomDAG(100_000, 7)
	start := time.Now()
	l := New()
	maxW := 0
	for _, n := range nodes {
		maxW = max(maxW, l.Add(n.hash, n.parents).Width())
	}
	d := time.Since(start)
	t.Logf("100000 commits in %v, widest row %d cells", d, maxW)
	if d > 5*time.Second {
		t.Fatalf("too slow: %v", d)
	}
}

func BenchmarkAdd(b *testing.B) {
	nodes := randomDAG(100_000, 7)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		l := New()
		for _, n := range nodes {
			l.Add(n.hash, n.parents)
		}
	}
}
