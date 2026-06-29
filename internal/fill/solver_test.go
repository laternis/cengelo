package fill

import (
	"math/rand"
	"reflect"
	"testing"

	"github.com/cengelo/generator/internal/corpus"
	"github.com/cengelo/generator/internal/grid"
)

func TestMRVSelection(t *testing.T) {
	c := corpus.New(map[int][]corpus.Word{
		2: makeWords(2, 3),
		3: makeWords(3, 9),
	})
	tpl, err := grid.Parse("mrv", []string{
		"..#",
		"...",
		"..#",
	})
	if err != nil {
		t.Fatal(err)
	}
	s := New(c, rand.New(rand.NewSource(1)))
	if !s.init(tpl) {
		t.Fatal("init failed")
	}
	slot := s.SelectMRV()
	if slot < 0 || tpl.Slots[slot].Length != 2 {
		t.Fatalf("selected slot=%d length=%d, want a length-2 slot", slot, tpl.Slots[slot].Length)
	}
}

func TestUndoRestoresDomainsExactly(t *testing.T) {
	c := corpus.New(map[int][]corpus.Word{
		2: {
			{ID: 1, Answer: "AB", Runes: []rune("AB"), Length: 2, Score: 5, Clue: "x"},
			{ID: 2, Answer: "BA", Runes: []rune("BA"), Length: 2, Score: 4, Clue: "x"},
			{ID: 3, Answer: "AA", Runes: []rune("AA"), Length: 2, Score: 3, Clue: "x"},
		},
	})
	tpl, err := grid.Parse("undo", []string{"..", ".."})
	if err != nil {
		t.Fatal(err)
	}
	s := New(c, rand.New(rand.NewSource(1)))
	if !s.init(tpl) {
		t.Fatal("init failed")
	}
	before := cloneDomains(s.domains)
	mark := len(s.trail)
	if !s.assign(0, 0) {
		t.Fatal("assign failed")
	}
	s.undo(mark)
	if !reflect.DeepEqual(before, s.domains) {
		t.Fatalf("domains not restored\nbefore=%v\nafter=%v", before, s.domains)
	}
}

func cloneDomains(in [][]uint64) [][]uint64 {
	out := make([][]uint64, len(in))
	for i := range in {
		out[i] = append([]uint64(nil), in[i]...)
	}
	return out
}

func makeWords(length, n int) []corpus.Word {
	letters := []rune("ABCDE")
	out := make([]corpus.Word, 0, n)
	var rec func([]rune)
	rec = func(prefix []rune) {
		if len(out) >= n {
			return
		}
		if len(prefix) == length {
			ans := string(prefix)
			id := int64(len(out) + 1)
			out = append(out, corpus.Word{ID: id, Answer: ans, Runes: []rune(ans), Length: length, Score: int(100 - id), Clue: "clue " + ans})
			return
		}
		for _, ch := range letters {
			rec(append(prefix, ch))
		}
	}
	rec(nil)
	return out
}
