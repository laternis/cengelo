package fill

import (
	"context"
	"errors"
	"math"
	"math/bits"
	"math/rand"
	"sort"
	"time"

	"github.com/cengelo/generator/internal/corpus"
	"github.com/cengelo/generator/internal/grid"
)

var ErrNoFill = errors.New("no complete fill found")

type Placed struct {
	Slot   grid.Slot
	Word   corpus.Word
	Offset int
}

type Result struct {
	Template *grid.Template
	Placed   []Placed
}

type Solver struct {
	corpus *corpus.Corpus
	rng    *rand.Rand

	t          *grid.Template
	domains    [][]uint64
	buckets    []*corpus.Bucket
	assigned   []int
	used       map[int64]struct{}
	placements []Placed
	trail      []change
}

type change struct {
	slot int
	word int
	old  bool
}

func New(c *corpus.Corpus, rng *rand.Rand) *Solver {
	return &Solver{corpus: c, rng: rng}
}

func (s *Solver) Solve(ctx context.Context, templates []*grid.Template) (*Result, error) {
	if len(templates) == 0 {
		return nil, ErrNoFill
	}
	order := append([]*grid.Template(nil), templates...)
	s.rng.Shuffle(len(order), func(i, j int) { order[i], order[j] = order[j], order[i] })

	for ctx.Err() == nil {
		for _, t := range order {
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			if !s.init(t) {
				continue
			}
			if s.search(ctx) {
				out := make([]Placed, len(s.placements))
				copy(out, s.placements)
				sort.Slice(out, func(i, j int) bool { return out[i].Slot.ID < out[j].Slot.ID })
				return &Result{Template: t, Placed: out}, nil
			}
		}
		s.rng.Shuffle(len(order), func(i, j int) { order[i], order[j] = order[j], order[i] })
	}
	return nil, ctx.Err()
}

func (s *Solver) init(t *grid.Template) bool {
	s.t = t
	s.domains = make([][]uint64, len(t.Slots))
	s.buckets = make([]*corpus.Bucket, len(t.Slots))
	s.assigned = make([]int, len(t.Slots))
	for i := range s.assigned {
		s.assigned[i] = -1
	}
	s.used = make(map[int64]struct{}, len(t.Slots))
	s.placements = s.placements[:0]
	s.trail = s.trail[:0]
	for i, sl := range t.Slots {
		b, ok := s.corpus.Bucket(sl.Length)
		if !ok {
			return false
		}
		s.buckets[i] = b
		s.domains[i] = b.FullDomain()
	}
	return true
}

func (s *Solver) search(ctx context.Context) bool {
	if ctx.Err() != nil {
		return false
	}
	slot := s.SelectMRV()
	if slot < 0 {
		return true
	}
	values := s.orderValues(slot)
	for _, wordIdx := range values {
		if ctx.Err() != nil {
			return false
		}
		w := s.buckets[slot].Words[wordIdx]
		if _, ok := s.used[w.ID]; ok {
			continue
		}
		mark := len(s.trail)
		placeMark := len(s.placements)
		if s.assign(slot, wordIdx) && s.search(ctx) {
			return true
		}
		s.undo(mark)
		s.placements = s.placements[:placeMark]
		delete(s.used, w.ID)
		s.assigned[slot] = -1
	}
	return false
}

func (s *Solver) assign(slot, wordIdx int) bool {
	w := s.buckets[slot].Words[wordIdx]
	s.assigned[slot] = wordIdx
	s.used[w.ID] = struct{}{}
	s.placements = append(s.placements, Placed{Slot: s.t.Slots[slot], Word: w, Offset: wordIdx})

	for i := range s.domains[slot] {
		x := s.domains[slot][i]
		keep := uint64(0)
		if i == wordIdx>>6 {
			keep = uint64(1) << (wordIdx & 63)
		}
		remove := x &^ keep
		for remove != 0 {
			bit := remove & -remove
			idx := i*64 + bitsTrailing(bit)
			s.setDomainBit(slot, idx, false)
			remove &^= bit
		}
	}

	for _, cr := range s.t.Slots[slot].Crosses {
		if s.assigned[cr.OtherSlot] >= 0 {
			ow := s.buckets[cr.OtherSlot].Words[s.assigned[cr.OtherSlot]]
			if ow.Runes[cr.OtherPos] != w.Runes[cr.Pos] {
				return false
			}
			continue
		}
		mask := s.buckets[cr.OtherSlot].Mask(cr.OtherPos, w.Runes[cr.Pos])
		if mask == nil {
			return false
		}
		if !s.intersectDomain(cr.OtherSlot, mask) || s.activeCount(cr.OtherSlot) == 0 {
			return false
		}
	}
	return true
}

func bitsTrailing(v uint64) int {
	return bits.TrailingZeros64(v)
}

func (s *Solver) intersectDomain(slot int, mask []uint64) bool {
	for i := range s.domains[slot] {
		old := s.domains[slot][i]
		next := old & mask[i]
		removed := old &^ next
		for removed != 0 {
			bit := removed & -removed
			idx := i*64 + bitsTrailing(bit)
			s.setDomainBit(slot, idx, false)
			removed &^= bit
		}
	}
	return corpus.Count(s.domains[slot]) > 0
}

func (s *Solver) setDomainBit(slot, word int, on bool) {
	old := corpus.HasBit(s.domains[slot], word)
	if old == on {
		return
	}
	s.trail = append(s.trail, change{slot: slot, word: word, old: old})
	if on {
		corpus.SetBit(s.domains[slot], word)
	} else {
		corpus.ClearBit(s.domains[slot], word)
	}
}

func (s *Solver) undo(mark int) {
	for i := len(s.trail) - 1; i >= mark; i-- {
		ch := s.trail[i]
		if ch.old {
			corpus.SetBit(s.domains[ch.slot], ch.word)
		} else {
			corpus.ClearBit(s.domains[ch.slot], ch.word)
		}
	}
	s.trail = s.trail[:mark]
}

func (s *Solver) activeCount(slot int) int {
	total := 0
	b := s.buckets[slot]
	for wi, word := range b.Words {
		if corpus.HasBit(s.domains[slot], wi) {
			if _, used := s.used[word.ID]; !used || s.assigned[slot] == wi {
				total++
			}
		}
	}
	return total
}

func (s *Solver) SelectMRV() int {
	best := -1
	bestCount := math.MaxInt
	bestDegree := -1
	for i := range s.t.Slots {
		if s.assigned[i] >= 0 {
			continue
		}
		cnt := s.activeCount(i)
		deg := len(s.t.Slots[i].Crosses)
		if cnt < bestCount || (cnt == bestCount && deg > bestDegree) || (cnt == bestCount && deg == bestDegree && s.rng.Intn(2) == 0) {
			best = i
			bestCount = cnt
			bestDegree = deg
		}
	}
	return best
}

func (s *Solver) orderValues(slot int) []int {
	b := s.buckets[slot]
	vals := make([]int, 0, corpus.Count(s.domains[slot]))
	for i, w := range b.Words {
		if corpus.HasBit(s.domains[slot], i) {
			if _, used := s.used[w.ID]; !used {
				vals = append(vals, i)
			}
		}
	}
	type scored struct {
		idx int
		key float64
	}
	scoredVals := make([]scored, len(vals))
	for i, idx := range vals {
		score := b.Words[idx].Score
		if score < 1 {
			score = 1
		}
		noise := 0.65 + s.rng.Float64()*0.7
		scoredVals[i] = scored{idx: idx, key: float64(score)*noise + s.lcvScore(slot, idx)}
	}
	sort.Slice(scoredVals, func(i, j int) bool { return scoredVals[i].key > scoredVals[j].key })
	for i := range vals {
		vals[i] = scoredVals[i].idx
	}
	return vals
}

func (s *Solver) lcvScore(slot, wordIdx int) float64 {
	w := s.buckets[slot].Words[wordIdx]
	score := 0.0
	for _, cr := range s.t.Slots[slot].Crosses {
		if s.assigned[cr.OtherSlot] >= 0 {
			continue
		}
		mask := s.buckets[cr.OtherSlot].Mask(cr.OtherPos, w.Runes[cr.Pos])
		if mask == nil {
			return -1e9
		}
		kept := 0
		for i := range s.domains[cr.OtherSlot] {
			kept += popCount(s.domains[cr.OtherSlot][i] & mask[i])
		}
		score += float64(kept) * 0.01
	}
	return score
}

func popCount(v uint64) int {
	return bits.OnesCount64(v)
}

func NewRand(seed int64) *rand.Rand {
	if seed == 0 {
		seed = time.Now().UnixNano()
	}
	return rand.New(rand.NewSource(seed))
}
