package git

import (
	"context"
	"testing"

	"handler-one/apps/gitlane/internal/git/gittest"
)

const perfCommits = 50000

func perfRepo(b *testing.B) *Repo {
	g := gittest.New(b)
	g.ImportLinear(perfCommits)
	r, err := Open(context.Background(), g.Dir)
	if err != nil {
		b.Fatal(err)
	}
	return r
}

// BenchmarkCommitsPage measures one page of the commit list at several offsets.
func BenchmarkCommitsPage(b *testing.B) {
	r := perfRepo(b)
	for _, skip := range []int{0, 10000, 49000} {
		b.Run(itoa(skip), func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				cs, err := r.Commits(context.Background(), skip, 200)
				if err != nil || len(cs) != 200 {
					b.Fatalf("len %d err %v", len(cs), err)
				}
			}
		})
	}
}

func BenchmarkStatusAndRefs(b *testing.B) {
	r := perfRepo(b)
	b.Run("status", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			if _, err := r.Status(context.Background()); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("refs", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			if _, err := r.Refs(context.Background()); err != nil {
				b.Fatal(err)
			}
		}
	})
}

func itoa(n int) string {
	s := ""
	if n == 0 {
		return "0"
	}
	for n > 0 {
		s = string(rune('0'+n%10)) + s
		n /= 10
	}
	return "skip" + s
}
