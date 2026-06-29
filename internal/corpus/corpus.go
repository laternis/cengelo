package corpus

import (
	"context"
	"fmt"
	"sort"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Word struct {
	ID     int64
	Answer string
	Runes  []rune
	Length int
	Score  int
	Clue   string
	Clues  []Clue
}

type Clue struct {
	Text   string `json:"text"`
	Weight int    `json:"weight"`
}

type Bucket struct {
	Length       int
	Words        []Word
	PosCharIndex []map[rune][]uint64
}

type Corpus struct {
	Buckets map[int]*Bucket
}

func Load(ctx context.Context, dbURL string) (*Corpus, error) {
	pool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		return nil, err
	}
	defer pool.Close()

	const q = `
SELECT w.id, w.answer, w.length, w.score, c.text, c.weight
FROM word w
JOIN clue c ON c.word_id = w.id
WHERE w.answer <> '' AND w.length >= 2 AND c.weight >= 1 AND c.text <> ''
ORDER BY w.length, w.score DESC, w.id, c.weight DESC, c.id ASC`

	rows, err := pool.Query(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	byID := map[int64]*Word{}
	order := []int64{}
	for rows.Next() {
		var (
			id     int64
			answer string
			length int
			score  int
			text   string
			weight int
		)
		if err := rows.Scan(&id, &answer, &length, &score, &text, &weight); err != nil {
			return nil, err
		}
		runes := []rune(answer)
		if len(runes) != length {
			continue
		}
		w := byID[id]
		if w == nil {
			w = &Word{ID: id, Answer: answer, Runes: runes, Length: length, Score: score}
			byID[id] = w
			order = append(order, id)
		}
		w.Clues = append(w.Clues, Clue{Text: text, Weight: weight})
		if w.Clue == "" || weight > w.Clues[0].Weight {
			w.Clue = text
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	byLen := map[int][]Word{}
	for _, id := range order {
		w := byID[id]
		if w.Clue == "" {
			continue
		}
		sort.SliceStable(w.Clues, func(i, j int) bool {
			if w.Clues[i].Weight == w.Clues[j].Weight {
				return len([]rune(w.Clues[i].Text)) < len([]rune(w.Clues[j].Text))
			}
			return w.Clues[i].Weight > w.Clues[j].Weight
		})
		w.Clue = w.Clues[0].Text
		byLen[w.Length] = append(byLen[w.Length], *w)
	}
	return New(byLen), nil
}

func New(byLen map[int][]Word) *Corpus {
	c := &Corpus{Buckets: make(map[int]*Bucket, len(byLen))}
	for length, words := range byLen {
		for i := range words {
			if len(words[i].Clues) == 0 && words[i].Clue != "" {
				words[i].Clues = []Clue{{Text: words[i].Clue, Weight: 1}}
			}
		}
		sort.SliceStable(words, func(i, j int) bool {
			if words[i].Score == words[j].Score {
				return words[i].ID < words[j].ID
			}
			return words[i].Score > words[j].Score
		})
		b := &Bucket{
			Length:       length,
			Words:        words,
			PosCharIndex: make([]map[rune][]uint64, length),
		}
		for pos := 0; pos < length; pos++ {
			b.PosCharIndex[pos] = map[rune][]uint64{}
		}
		for i, w := range words {
			for pos, r := range w.Runes {
				bs := b.PosCharIndex[pos][r]
				if bs == nil {
					bs = make([]uint64, WordCount(len(words)))
					b.PosCharIndex[pos][r] = bs
				}
				SetBit(bs, i)
			}
		}
		c.Buckets[length] = b
	}
	return c
}

func (c *Corpus) Bucket(length int) (*Bucket, bool) {
	b, ok := c.Buckets[length]
	return b, ok && len(b.Words) > 0
}

func (c *Corpus) WordCount(length int) int {
	if b, ok := c.Bucket(length); ok {
		return len(b.Words)
	}
	return 0
}

func (b *Bucket) FullDomain() []uint64 {
	return NewFullBitset(len(b.Words))
}

func (b *Bucket) Mask(pos int, ch rune) []uint64 {
	if pos < 0 || pos >= len(b.PosCharIndex) {
		return nil
	}
	return b.PosCharIndex[pos][ch]
}

func (b *Bucket) Validate() error {
	for i, w := range b.Words {
		if len(w.Runes) != b.Length {
			return fmt.Errorf("word %d %q has %d runes, bucket length %d", i, w.Answer, len(w.Runes), b.Length)
		}
	}
	return nil
}
