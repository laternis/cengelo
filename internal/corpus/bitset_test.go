package corpus

import "testing"

func TestBitsetIntersectionByPositionChar(t *testing.T) {
	c := New(map[int][]Word{
		3: {
			{ID: 1, Answer: "ARA", Runes: []rune("ARA"), Length: 3, Score: 1, Clue: "x"},
			{ID: 2, Answer: "ARI", Runes: []rune("ARI"), Length: 3, Score: 1, Clue: "x"},
			{ID: 3, Answer: "ODA", Runes: []rune("ODA"), Length: 3, Score: 1, Clue: "x"},
		},
	})
	b, ok := c.Bucket(3)
	if !ok {
		t.Fatal("missing bucket")
	}
	d := b.FullDomain()
	mask := b.Mask(2, 'A')
	for i := range d {
		d[i] &= mask[i]
	}
	if Count(d) != 2 {
		t.Fatalf("count=%d want 2", Count(d))
	}
	if !HasBit(d, 0) || HasBit(d, 1) || !HasBit(d, 2) {
		t.Fatalf("unexpected bits: %064b", d[0])
	}
}
