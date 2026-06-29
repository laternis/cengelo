package generator

import (
	"context"
	"fmt"
	"reflect"
	"sort"
	"testing"
	"time"

	"github.com/cengelo/generator/internal/corpus"
)

func TestGenerateSizesUnderThreeSeconds(t *testing.T) {
	gen := NewGeneratorFromCorpus(testCorpus())
	for _, size := range []int{11, 13, 15} {
		t.Run(fmt.Sprint(size), func(t *testing.T) {
			var durations []time.Duration
			for i := 0; i < 20; i++ {
				ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
				start := time.Now()
				p, err := gen.Generate(ctx, size, int64(1000+i))
				d := time.Since(start)
				cancel()
				if err != nil {
					t.Fatalf("generate size %d run %d: %v", size, i, err)
				}
				assertValidPuzzle(t, p)
				if d >= 3*time.Second {
					t.Fatalf("generate size %d took %s", size, d)
				}
				durations = append(durations, d)
			}
			sort.Slice(durations, func(i, j int) bool { return durations[i] < durations[j] })
			t.Logf("size=%d p50=%s p95=%s", size, durations[len(durations)/2], durations[int(float64(len(durations))*0.95)-1])
		})
	}
}

func TestGenerateSeedZeroVariety(t *testing.T) {
	gen := NewGeneratorFromCorpus(testCorpus())
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	a, err := gen.Generate(ctx, 11, 0)
	if err != nil {
		t.Fatal(err)
	}
	b, err := gen.Generate(ctx, 11, 0)
	if err != nil {
		t.Fatal(err)
	}
	if reflect.DeepEqual(entryAnswers(a), entryAnswers(b)) {
		t.Fatalf("two seed=0 generations produced identical answers")
	}
}

func BenchmarkGenerate(b *testing.B) {
	gen := NewGeneratorFromCorpus(testCorpus())
	for _, size := range []int{11, 13, 15} {
		b.Run(fmt.Sprint(size), func(b *testing.B) {
			var durations []time.Duration
			for i := 0; i < b.N; i++ {
				ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
				start := time.Now()
				p, err := gen.Generate(ctx, size, int64(i+1))
				d := time.Since(start)
				cancel()
				if err != nil {
					b.Fatal(err)
				}
				if p == nil || len(p.Entries) == 0 {
					b.Fatal("empty puzzle")
				}
				durations = append(durations, d)
			}
			sort.Slice(durations, func(i, j int) bool { return durations[i] < durations[j] })
			if len(durations) > 0 {
				b.ReportMetric(float64(durations[len(durations)/2].Microseconds()), "p50_us")
				b.ReportMetric(float64(durations[int(float64(len(durations))*0.95)].Microseconds()), "p95_us")
			}
		})
	}
}

func assertValidPuzzle(t *testing.T, p *Puzzle) {
	t.Helper()
	if p.Rows == 0 || p.Cols == 0 || len(p.Grid) != p.Rows || len(p.Entries) == 0 {
		t.Fatalf("invalid puzzle shape: %+v", p)
	}
	seen := map[string]struct{}{}
	for _, e := range p.Entries {
		if e.Answer == "" || e.Clue == "" || e.Length != len([]rune(e.Answer)) {
			t.Fatalf("bad entry: %+v", e)
		}
		if _, ok := seen[e.Answer]; ok {
			t.Fatalf("duplicate answer %q", e.Answer)
		}
		seen[e.Answer] = struct{}{}
		rs := []rune(e.Answer)
		for i, ch := range rs {
			r, c := e.Row, e.Col
			if e.Dir == "across" {
				c += i
			} else {
				r += i
			}
			if r < 0 || r >= p.Rows || c < 0 || c >= p.Cols || p.Grid[r][c] != ch {
				t.Fatalf("entry %+v does not match grid at %d,%d", e, r, c)
			}
		}
	}
}

func entryAnswers(p *Puzzle) []string {
	out := make([]string, len(p.Entries))
	for i, e := range p.Entries {
		out[i] = e.Answer
	}
	return out
}

func testCorpus() *corpus.Corpus {
	byLen := map[int][]corpus.Word{}
	for length := 2; length <= 5; length++ {
		byLen[length] = cartesianWords(length)
	}
	return corpus.New(byLen)
}

func cartesianWords(length int) []corpus.Word {
	letters := []rune("ABCDE")
	limit := 1
	for i := 0; i < length; i++ {
		limit *= len(letters)
	}
	out := make([]corpus.Word, 0, limit)
	var rec func([]rune)
	rec = func(prefix []rune) {
		if len(prefix) == length {
			ans := string(prefix)
			id := int64(length*1_000_000 + len(out) + 1)
			out = append(out, corpus.Word{
				ID:     id,
				Answer: ans,
				Runes:  []rune(ans),
				Length: length,
				Score:  1 + (len(out) % 100),
				Clue:   "clue " + ans,
			})
			return
		}
		for _, ch := range letters {
			rec(append(prefix, ch))
		}
	}
	rec(nil)
	return out
}
