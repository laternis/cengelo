package generator

import (
	"context"
	"reflect"
	"sort"
	"testing"
	"time"

	"github.com/cengelo/generator/internal/corpus"
)

func TestBestFittingClue(t *testing.T) {
	w := corpus.Word{
		Answer: "ABCD",
		Clues: []corpus.Clue{
			{Text: "çok uzun bir ipucu metni", Weight: 9},
			{Text: "kısa", Weight: 3},
			{Text: "orta ipucu", Weight: 2},
		},
	}
	got, fits := BestFittingClue(w, 8)
	if got != "kısa" || !fits {
		t.Fatalf("got %q fits=%v", got, fits)
	}
	got, fits = BestFittingClue(w, 2)
	if got != "kısa" || !fits {
		t.Fatalf("fallback got %q fits=%v", got, fits)
	}
}

func TestGenerateCengelTemplatesUnderThreeSeconds(t *testing.T) {
	gen := NewGeneratorFromCorpus(testCorpus())
	for _, name := range []string{"cengel-11", "cengel-13", "cengel-15", "cengel-15-image"} {
		t.Run(name, func(t *testing.T) {
			var durations []time.Duration
			for i := 0; i < 20; i++ {
				ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
				start := time.Now()
				p, err := gen.GenerateCengel(ctx, name, int64(5000+i))
				d := time.Since(start)
				cancel()
				if err != nil {
					t.Fatalf("generate %s: %v", name, err)
				}
				assertValidCengel(t, p)
				if d >= 3*time.Second {
					t.Fatalf("%s took %s", name, d)
				}
				durations = append(durations, d)
			}
			sort.Slice(durations, func(i, j int) bool { return durations[i] < durations[j] })
			t.Logf("%s p50=%s p95=%s", name, durations[len(durations)/2], durations[int(float64(len(durations))*0.95)-1])
		})
	}
}

func TestGenerateCengelSeedZeroVariety(t *testing.T) {
	gen := NewGeneratorFromCorpus(testCorpus())
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	a, err := gen.GenerateCengel(ctx, "cengel-11", 0)
	if err != nil {
		t.Fatal(err)
	}
	b, err := gen.GenerateCengel(ctx, "cengel-11", 0)
	if err != nil {
		t.Fatal(err)
	}
	if reflect.DeepEqual(cengelAnswers(a), cengelAnswers(b)) {
		t.Fatal("two seed=0 cengel generations produced identical answers")
	}
}

func assertValidCengel(t *testing.T, p *CengelPuzzle) {
	t.Helper()
	if p.Rows == 0 || p.Cols == 0 || len(p.Cells) != p.Rows || len(p.Slots) == 0 {
		t.Fatalf("bad cengel puzzle shape")
	}
	for r := range p.Cells {
		if len(p.Cells[r]) != p.Cols {
			t.Fatalf("row %d width mismatch", r)
		}
		for c, cell := range p.Cells[r] {
			if cell.Kind == "image" && cell.Letter != "" {
				t.Fatalf("image cell has letter at %d,%d", r, c)
			}
		}
	}
	seen := map[string]bool{}
	for _, s := range p.Slots {
		if s.Answer == "" || s.Clue == "" || s.Length < 2 {
			t.Fatalf("bad slot: %+v", s)
		}
		if seen[s.Answer] {
			t.Fatalf("duplicate answer %q", s.Answer)
		}
		seen[s.Answer] = true
	}
	for _, cc := range p.ClueCells {
		if len(cc.Clues) > 2 {
			t.Fatalf("too many clues in cell %+v", cc)
		}
		arrows := map[string]bool{}
		for _, cl := range cc.Clues {
			if cl.Text == "" {
				t.Fatalf("empty clue in %+v", cc)
			}
			if arrows[cl.Arrow] {
				t.Fatalf("duplicate arrow in %+v", cc)
			}
			arrows[cl.Arrow] = true
		}
	}
}

func cengelAnswers(p *CengelPuzzle) []string {
	out := make([]string, len(p.Slots))
	for i, s := range p.Slots {
		out[i] = s.Answer
	}
	return out
}
